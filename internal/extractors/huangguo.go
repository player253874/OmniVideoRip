package extractors

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultHuangGuoAPIBase = "https://dqsibjrdsxx5r.cloudfront.net"

var (
	huangGuoNextFPushRegex   = regexp.MustCompile(`self\.__next_f\.push\(\[1,("(?:\\.|[^"\\])*")\]\)`)
	huangGuoChunkPathRegex   = regexp.MustCompile(`/_next/static/chunks/[a-zA-Z0-9/_%\-.]+\.js`)
	huangGuoAPIBaseRegex     = regexp.MustCompile(`apiBaseUrl\s*:\s*"(https?://[^"]+)"`)
	huangGuoMediaBaseRegex   = regexp.MustCompile(`mediaBaseUrl\s*:\s*"(https?://[^"]+)"`)
	huangGuoMetaPropRegex    = regexp.MustCompile(`(?is)<meta[^>]+(?:property|name)=["']([^"']+)["'][^>]+content=["']([^"']*)["'][^>]*>`)
	huangGuoMetaContentFirst = regexp.MustCompile(`(?is)<meta[^>]+content=["']([^"']*)["'][^>]+(?:property|name)=["']([^"']+)["'][^>]*>`)
	huangGuoTitleTagRegex    = regexp.MustCompile(`(?is)<title[^>]*>([^<]+)</title>`)
	huangGuoKeyAttrRegex     = regexp.MustCompile(`([A-Z0-9-]+)=("([^"]*)"|[^,\s]+)`)
)

type huangGuoAPIBaseCacheEntry struct {
	baseURL   string
	expiresAt time.Time
}

var huangGuoAPIBaseCache = struct {
	sync.Mutex
	entries map[string]huangGuoAPIBaseCacheEntry
}{entries: make(map[string]huangGuoAPIBaseCacheEntry)}

type huangGuoEpisode struct {
	ChapterID string  `json:"chapterId"`
	Episode   int     `json:"episode"`
	PlayTime  float64 `json:"playTime"`
	Title     string  `json:"title"`
	URL       string  `json:"url"`
}

type huangGuoVideoData struct {
	ID               string            `json:"id"`
	Title            string            `json:"title"`
	SEOSlug          string            `json:"seoSlug"`
	URL              string            `json:"url"`
	FirstChapterID   string            `json:"firstChapterId"`
	PlayTime         float64           `json:"playTime"`
	CurrentEpisode   int               `json:"currentEpisode"`
	TotalEpisode     int               `json:"totalEpisode"`
	FreeEpisodeCount int               `json:"freeEpisodeCount"`
	Episodes         []huangGuoEpisode `json:"episodes"`
}

type huangGuoPageInfo struct {
	VideoID     string
	Title       string
	Thumbnail   string
	DurationSec int
	Episode     huangGuoEpisode
	ChunkPaths  []string
}

type hlsKeySpec struct {
	Method string
	URI    string
	IV     []byte
}

type hlsSegmentSpec struct {
	URL      string
	Sequence uint64
	Key      *hlsKeySpec
}

type parsedHLSPlaylist struct {
	IsMaster      bool
	MasterBestURL string
	Segments      []hlsSegmentSpec
}

// extractNextFlightText concatenates decoded Next.js App Router RSC string chunks.
func extractNextFlightText(pageHTML []byte) string {
	matches := huangGuoNextFPushRegex.FindAllSubmatch(pageHTML, -1)
	if len(matches) == 0 {
		return string(pageHTML)
	}
	var sb strings.Builder
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		var decoded string
		if err := json.Unmarshal(m[1], &decoded); err == nil {
			sb.WriteString(decoded)
		}
	}
	return sb.String()
}

// extractJSONObjectAfter finds the first balanced JSON object following marker.
func extractJSONObjectAfter(text, marker string) (string, bool) {
	idx := strings.Index(text, marker)
	if idx < 0 {
		return "", false
	}
	start := strings.IndexByte(text[idx+len(marker):], '{')
	if start < 0 {
		return "", false
	}
	pos := idx + len(marker) + start
	depth := 0
	inString := false
	escaped := false

	for i := pos; i < len(text); i++ {
		ch := text[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		switch ch {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return text[pos : i+1], true
			}
		}
	}
	return "", false
}

func extractHTMLMetaMap(pageHTML string) map[string]string {
	meta := make(map[string]string)
	for _, m := range huangGuoMetaPropRegex.FindAllStringSubmatch(pageHTML, -1) {
		if len(m) >= 3 {
			k := strings.ToLower(strings.TrimSpace(m[1]))
			v := strings.TrimSpace(html.UnescapeString(m[2]))
			if k != "" && v != "" && meta[k] == "" {
				meta[k] = v
			}
		}
	}
	for _, m := range huangGuoMetaContentFirst.FindAllStringSubmatch(pageHTML, -1) {
		if len(m) >= 3 {
			k := strings.ToLower(strings.TrimSpace(m[2]))
			v := strings.TrimSpace(html.UnescapeString(m[1]))
			if k != "" && v != "" && meta[k] == "" {
				meta[k] = v
			}
		}
	}
	return meta
}

func cleanHuangGuoTitle(raw string) string {
	t := strings.TrimSpace(html.UnescapeString(raw))
	for _, suffix := range []string{" - 黄果短剧", " | 黄果短剧", "_黄果短剧"} {
		t = strings.TrimSuffix(t, suffix)
	}
	return strings.TrimSpace(t)
}

func requestedHuangGuoEpisode(pageURL string) int {
	parsed, err := url.Parse(pageURL)
	if err != nil {
		return 0
	}
	q := parsed.Query()
	for _, key := range []string{"episode", "ep", "e"} {
		if raw := strings.TrimSpace(q.Get(key)); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 {
				return n
			}
		}
	}
	return 0
}

func selectHuangGuoEpisode(video *huangGuoVideoData, requestedEp int) (huangGuoEpisode, error) {
	var valid []huangGuoEpisode
	seen := make(map[int]bool)
	for _, ep := range video.Episodes {
		u := strings.TrimSpace(ep.URL)
		if u == "" || ep.Episode < 1 || seen[ep.Episode] {
			continue
		}
		seen[ep.Episode] = true
		ep.URL = u
		valid = append(valid, ep)
	}
	sort.Slice(valid, func(i, j int) bool {
		return valid[i].Episode < valid[j].Episode
	})

	if len(valid) == 0 && strings.TrimSpace(video.URL) != "" {
		valid = append(valid, huangGuoEpisode{
			ChapterID: video.FirstChapterID,
			Episode:   1,
			PlayTime:  video.PlayTime,
			Title:     video.Title,
			URL:       strings.TrimSpace(video.URL),
		})
	}

	if len(valid) == 0 {
		return huangGuoEpisode{}, fmt.Errorf("未在该黄果短剧页面找到可公开播放的视频地址（该剧集可能需要登录或 App 解锁）")
	}

	if requestedEp > 0 {
		for _, ep := range valid {
			if ep.Episode == requestedEp {
				return ep, nil
			}
		}
		return huangGuoEpisode{}, fmt.Errorf("未找到第 %d 集的公开播放地址（该剧集可能需要登录或 App 解锁）", requestedEp)
	}
	return valid[0], nil
}

func extractHuangGuoVideoSlug(pageURL string) string {
	parsed, err := url.Parse(pageURL)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) >= 2 && strings.EqualFold(parts[0], "videos") {
		return strings.TrimSpace(parts[1])
	}
	if len(parts) > 0 {
		return strings.TrimSpace(parts[len(parts)-1])
	}
	return ""
}

func parseHuangGuoPage(pageURL string, pageHTML []byte) (*huangGuoPageInfo, error) {
	flightText := extractNextFlightText(pageHTML)
	rawObj, ok := extractJSONObjectAfter(flightText, `"initialVideo":`)
	if !ok {
		return nil, fmt.Errorf("未在黄果短剧页面找到视频数据 (initialVideo)，请确认链接为具体视频播放页")
	}

	var video huangGuoVideoData
	if err := json.Unmarshal([]byte(rawObj), &video); err != nil {
		return nil, fmt.Errorf("解析黄果短剧视频数据失败: %w", err)
	}

	ep, err := selectHuangGuoEpisode(&video, requestedHuangGuoEpisode(pageURL))
	if err != nil {
		return nil, err
	}

	htmlStr := string(pageHTML)
	meta := extractHTMLMetaMap(htmlStr)

	title := cleanHuangGuoTitle(video.Title)
	if title == "" {
		title = cleanHuangGuoTitle(ep.Title)
	}
	if title == "" {
		title = cleanHuangGuoTitle(meta["og:title"])
	}
	if title == "" {
		if m := huangGuoTitleTagRegex.FindStringSubmatch(htmlStr); len(m) >= 2 {
			title = cleanHuangGuoTitle(m[1])
		}
	}
	if title == "" {
		title = codeNameFromURL(pageURL, "HUANGGUO")
	}

	// Note: HuangGuo CDN covers (initialVideo.cover) use custom client-side obfuscation,
	// so fall back to the standard unencrypted og:image URL for clean UI rendering.
	thumb := meta["og:image"]
	if thumb == "" {
		thumb = meta["twitter:image"]
	}

	durationSec := int(ep.PlayTime)
	if durationSec <= 0 {
		durationSec = int(video.PlayTime)
	}
	if durationSec <= 0 {
		if d, parseErr := strconv.Atoi(strings.TrimSpace(meta["og:video:duration"])); parseErr == nil && d > 0 {
			durationSec = d
		}
	}

	videoID := strings.TrimSpace(video.ID)
	if videoID == "" {
		videoID = strings.TrimSpace(video.SEOSlug)
	}
	if videoID == "" {
		videoID = extractHuangGuoVideoSlug(pageURL)
	}

	chunkSeen := make(map[string]bool)
	var chunkPaths []string
	for _, match := range huangGuoChunkPathRegex.FindAllString(htmlStr, -1) {
		if !chunkSeen[match] {
			chunkSeen[match] = true
			chunkPaths = append(chunkPaths, match)
		}
	}

	return &huangGuoPageInfo{
		VideoID:     videoID,
		Title:       title,
		Thumbnail:   thumb,
		DurationSec: durationSec,
		Episode:     ep,
		ChunkPaths:  chunkPaths,
	}, nil
}

func buildHuangGuoPlaylistURL(apiBase, videoID, rawEpisodeURL string) (string, error) {
	epURL := strings.TrimSpace(rawEpisodeURL)
	if epURL == "" {
		return "", fmt.Errorf("视频流路径为空")
	}
	if strings.HasPrefix(epURL, "http://") || strings.HasPrefix(epURL, "https://") {
		return epURL, nil
	}
	base := strings.TrimRight(strings.TrimSpace(apiBase), "/")
	if base == "" {
		base = defaultHuangGuoAPIBase
	}
	cleanPath := strings.TrimLeft(epURL, "/")
	if strings.TrimSpace(videoID) != "" {
		return fmt.Sprintf("%s/officialWebsite/video/%s/m3u8/%s", base, url.PathEscape(strings.TrimSpace(videoID)), cleanPath), nil
	}
	return fmt.Sprintf("%s/api/app/vid/h5/m3u8/%s", base, cleanPath), nil
}

func cachedHuangGuoAPIBase(host string) string {
	huangGuoAPIBaseCache.Lock()
	defer huangGuoAPIBaseCache.Unlock()
	entry, ok := huangGuoAPIBaseCache.entries[host]
	if !ok || time.Now().After(entry.expiresAt) {
		delete(huangGuoAPIBaseCache.entries, host)
		return ""
	}
	return entry.baseURL
}

func storeHuangGuoAPIBase(host, baseURL string) {
	if host == "" || baseURL == "" {
		return
	}
	huangGuoAPIBaseCache.Lock()
	huangGuoAPIBaseCache.entries[host] = huangGuoAPIBaseCacheEntry{
		baseURL:   strings.TrimRight(baseURL, "/"),
		expiresAt: time.Now().Add(30 * time.Minute),
	}
	huangGuoAPIBaseCache.Unlock()
}

func discoverHuangGuoAPIBaseFromChunks(ctx context.Context, client *http.Client, pageURL string, chunkPaths []string) string {
	parsed, err := url.Parse(pageURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	origin := parsed.Scheme + "://" + parsed.Host

	for _, chunkPath := range chunkPaths {
		lower := strings.ToLower(chunkPath)
		if strings.Contains(lower, "webpack-") ||
			strings.Contains(lower, "polyfills-") ||
			strings.Contains(lower, "main-app-") ||
			strings.Contains(lower, "framework-") ||
			strings.Contains(lower, "/error-") ||
			strings.Contains(lower, "/not-found-") ||
			strings.Contains(lower, "/global-error-") {
			continue
		}
		chunkURL := origin + chunkPath
		body, fetchErr := fetchBytes(ctx, client, chunkURL, pageURL, maxPageBytes)
		if fetchErr != nil {
			continue
		}
		if m := huangGuoMediaBaseRegex.FindSubmatch(body); len(m) >= 2 && len(m[1]) > 0 {
			candidate := strings.TrimSpace(string(m[1]))
			if validateHTTPURL(candidate) == nil {
				storeHuangGuoAPIBase(parsed.Host, candidate)
				return candidate
			}
		}
		if m := huangGuoAPIBaseRegex.FindSubmatch(body); len(m) >= 2 && len(m[1]) > 0 {
			candidate := strings.TrimSpace(string(m[1]))
			if validateHTTPURL(candidate) == nil {
				storeHuangGuoAPIBase(parsed.Host, candidate)
				return candidate
			}
		}
	}
	return ""
}

// parseHLSKeyLine parses an #EXT-X-KEY attribute list.
func parseHLSKeyLine(playlistURL, line string) (*hlsKeySpec, error) {
	attrText := strings.TrimSpace(strings.TrimPrefix(line, "#EXT-X-KEY:"))
	spec := &hlsKeySpec{}
	for _, m := range huangGuoKeyAttrRegex.FindAllStringSubmatch(attrText, -1) {
		if len(m) < 3 {
			continue
		}
		key := strings.ToUpper(strings.TrimSpace(m[1]))
		val := m[2]
		if len(m) >= 4 && strings.HasPrefix(val, `"`) {
			val = m[3]
		}
		switch key {
		case "METHOD":
			spec.Method = strings.ToUpper(strings.TrimSpace(val))
		case "URI":
			if val != "" {
				resolved, err := resolveURL(playlistURL, val)
				if err != nil {
					return nil, fmt.Errorf("invalid EXT-X-KEY URI: %w", err)
				}
				spec.URI = resolved
			}
		case "IV":
			ivHex := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(val), "0x"), "0X")
			if len(ivHex) < 32 {
				ivHex = strings.Repeat("0", 32-len(ivHex)) + ivHex
			}
			ivBytes, err := hex.DecodeString(ivHex)
			if err != nil || len(ivBytes) != aes.BlockSize {
				return nil, fmt.Errorf("invalid EXT-X-KEY IV %q", val)
			}
			spec.IV = ivBytes
		}
	}
	if spec.Method == "" || spec.Method == "NONE" {
		return nil, nil
	}
	if spec.Method != "AES-128" {
		return nil, fmt.Errorf("unsupported HLS encryption method %q", spec.Method)
	}
	if spec.URI == "" {
		return nil, fmt.Errorf("AES-128 EXT-X-KEY missing URI")
	}
	return spec, nil
}

// parseHuangGuoPlaylist parses either a master or media HLS playlist including EXT-X-KEY state.
func parseHuangGuoPlaylist(playlistURL, playlistText string) (*parsedHLSPlaylist, error) {
	lines := strings.Split(strings.ReplaceAll(playlistText, "\r\n", "\n"), "\n")

	// Detect master playlist and select highest bandwidth variant.
	bestBandwidth := -1
	bestVariant := ""
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, "#EXT-X-STREAM-INF:") {
			continue
		}
		bw := 0
		for _, m := range huangGuoKeyAttrRegex.FindAllStringSubmatch(strings.TrimPrefix(line, "#EXT-X-STREAM-INF:"), -1) {
			if len(m) >= 3 && strings.EqualFold(m[1], "BANDWIDTH") {
				if v, err := strconv.Atoi(strings.TrimSpace(m[2])); err == nil {
					bw = v
				}
			}
		}
		for j := i + 1; j < len(lines); j++ {
			next := strings.TrimSpace(lines[j])
			if next == "" || strings.HasPrefix(next, "#") {
				continue
			}
			resolved, err := resolveURL(playlistURL, next)
			if err == nil && (bestVariant == "" || bw > bestBandwidth) {
				bestBandwidth = bw
				bestVariant = resolved
			}
			i = j
			break
		}
	}
	if bestVariant != "" {
		return &parsedHLSPlaylist{
			IsMaster:      true,
			MasterBestURL: bestVariant,
		}, nil
	}

	var mediaSeq uint64
	var currentKey *hlsKeySpec
	var segments []hlsSegmentSpec

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#EXT-X-MEDIA-SEQUENCE:") {
			rawSeq := strings.TrimSpace(strings.TrimPrefix(line, "#EXT-X-MEDIA-SEQUENCE:"))
			if parsedSeq, err := strconv.ParseUint(rawSeq, 10, 64); err == nil {
				mediaSeq = parsedSeq
			}
			continue
		}
		if strings.HasPrefix(line, "#EXT-X-KEY:") {
			keySpec, err := parseHLSKeyLine(playlistURL, line)
			if err != nil {
				return nil, err
			}
			currentKey = keySpec
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		resolved, err := resolveURL(playlistURL, line)
		if err != nil {
			return nil, fmt.Errorf("invalid segment URL %q: %w", line, err)
		}
		var segKey *hlsKeySpec
		if currentKey != nil {
			copied := *currentKey
			if len(currentKey.IV) > 0 {
				copied.IV = append([]byte(nil), currentKey.IV...)
			}
			segKey = &copied
		}
		segments = append(segments, hlsSegmentSpec{
			URL:      resolved,
			Sequence: mediaSeq + uint64(len(segments)),
			Key:      segKey,
		})
	}

	if len(segments) == 0 {
		return nil, fmt.Errorf("播放清单中未包含任何视频切片")
	}
	return &parsedHLSPlaylist{Segments: segments}, nil
}

// decryptAES128CBC decrypts a standard RFC 8216 HLS AES-128-CBC encrypted TS segment.
func decryptAES128CBC(ciphertext, key, explicitIV []byte, mediaSeq uint64) ([]byte, error) {
	if len(key) != aes.BlockSize {
		return nil, fmt.Errorf("invalid AES-128 key length %d", len(key))
	}
	if len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("invalid AES-128 ciphertext length %d", len(ciphertext))
	}
	iv := make([]byte, aes.BlockSize)
	if len(explicitIV) == aes.BlockSize {
		copy(iv, explicitIV)
	} else {
		binary.BigEndian.PutUint64(iv[8:], mediaSeq)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	plaintext := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plaintext, ciphertext)

	// Strip standard PKCS#7 padding if present and valid.
	padLen := int(plaintext[len(plaintext)-1])
	if padLen > 0 && padLen <= aes.BlockSize && padLen <= len(plaintext) {
		validPad := true
		for i := len(plaintext) - padLen; i < len(plaintext); i++ {
			if int(plaintext[i]) != padLen {
				validPad = false
				break
			}
		}
		if validPad {
			plaintext = plaintext[:len(plaintext)-padLen]
		}
	}
	return plaintext, nil
}

func downloadEncryptedSegmentWithRetry(ctx context.Context, client *http.Client, seg hlsSegmentSpec, keyBytes []byte, destPath, referer string) error {
	if seg.Key == nil {
		return downloadSegmentWithRetry(ctx, client, seg.URL, destPath, referer)
	}
	if err := validateHTTPURL(seg.URL); err != nil {
		return err
	}
	partPath := destPath + ".part"
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		_ = os.Remove(partPath)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, seg.URL, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
		req.Header.Set("Accept", "*/*")
		if referer != "" {
			req.Header.Set("Referer", referer)
		}
		resp, err := client.Do(req)
		if err == nil {
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				rawData, readErr := io.ReadAll(io.LimitReader(resp.Body, maxSegmentBytes+1))
				resp.Body.Close()
				if readErr == nil && int64(len(rawData)) > maxSegmentBytes {
					readErr = fmt.Errorf("segment exceeds size limit")
				}
				if readErr == nil && len(rawData) > 0 {
					decrypted, decErr := decryptAES128CBC(rawData, keyBytes, seg.Key.IV, seg.Sequence)
					if decErr != nil {
						lastErr = decErr
					} else if writeErr := os.WriteFile(partPath, decrypted, 0644); writeErr != nil {
						lastErr = writeErr
					} else if !segmentFileIsUsable(partPath) {
						lastErr = fmt.Errorf("decrypted segment is invalid media data")
					} else {
						_ = os.Remove(destPath)
						if renameErr := os.Rename(partPath, destPath); renameErr == nil {
							return nil
						} else {
							lastErr = renameErr
						}
					}
				} else if readErr != nil {
					lastErr = readErr
				} else {
					lastErr = fmt.Errorf("empty segment response")
				}
			} else {
				resp.Body.Close()
				lastErr = fmt.Errorf("unexpected HTTP status %s", resp.Status)
			}
		} else {
			lastErr = err
		}
		_ = os.Remove(partPath)
		backoff := time.Duration(attempt+1) * 300 * time.Millisecond
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	_ = os.Remove(partPath)
	return fmt.Errorf("download encrypted segment after 5 attempts: %w", lastErr)
}

func mergeSegmentsToMP3(ctx context.Context, segmentFiles []string, outDir, baseName, ffmpegPath string) (string, error) {
	if ffmpegPath == "" {
		return "", fmt.Errorf("提取 MP3 纯音频需要 FFmpeg 组件")
	}
	combined, err := os.CreateTemp(outDir, ".omnivideorip-*.ts")
	if err != nil {
		return "", err
	}
	combinedPath := combined.Name()
	defer os.Remove(combinedPath)
	for i, segmentPath := range segmentFiles {
		segment, err := os.Open(segmentPath)
		if err != nil {
			combined.Close()
			return "", fmt.Errorf("open segment %d: %w", i+1, err)
		}
		_, copyErr := io.Copy(combined, segment)
		closeErr := segment.Close()
		if copyErr != nil || closeErr != nil {
			combined.Close()
			return "", errors.Join(copyErr, closeErr)
		}
	}
	if err := combined.Close(); err != nil {
		return "", err
	}

	baseName = sanitizeFilename(baseName)
	if baseName == "" {
		baseName = fmt.Sprintf("VIDEO_%d", time.Now().Unix())
	}
	outputPath := filepath.Join(outDir, baseName+".mp3")
	tempOutput := outputPath + ".partial.mp3"
	_ = os.Remove(tempOutput)

	cmd := exec.CommandContext(ctx, ffmpegPath, "-y", "-i", combinedPath, "-vn", "-c:a", "libmp3lame", "-q:a", "2", tempOutput)
	hideCmdWindow(cmd)
	if output, err := cmd.CombinedOutput(); err != nil {
		_ = os.Remove(tempOutput)
		return "", fmt.Errorf("ffmpeg audio extract failed: %w: %s", err, strings.TrimSpace(string(output)))
	}
	_ = os.Remove(outputPath)
	if err := os.Rename(tempOutput, outputPath); err != nil {
		_ = os.Remove(tempOutput)
		return "", err
	}
	return outputPath, nil
}

// AnalyzeHuangGuo extracts metadata and available format presets for HuangGuo video pages.
func AnalyzeHuangGuo(ctx context.Context, pageURL string) (VideoMetaData, error) {
	if err := validateHTTPURL(pageURL); err != nil {
		return VideoMetaData{}, err
	}
	client := newSafeHTTPClient(25 * time.Second)
	bodyBytes, err := fetchBytes(ctx, client, pageURL, "https://huangguo.com/", maxPageBytes)
	if err != nil {
		return VideoMetaData{}, fmt.Errorf("连接黄果短剧页面失败: %w", err)
	}
	info, err := parseHuangGuoPage(pageURL, bodyBytes)
	if err != nil {
		return VideoMetaData{}, err
	}

	formats := []VideoFormatOption{
		{FormatID: "best", Resolution: "最佳画质 (原画 HLS 高清)", Extension: "mp4", Note: "Go 原生多线程 HLS 极速下载 (推荐)"},
		{FormatID: "audio", Resolution: "纯音频提取 (MP3)", Extension: "mp3", Note: "自动抽取原声音频"},
	}

	return VideoMetaData{
		Title:     info.Title,
		Thumbnail: info.Thumbnail,
		Duration:  formatDuration(info.DurationSec),
		Platform:  "huangguo",
		URL:       pageURL,
		Formats:   formats,
	}, nil
}

func fetchHuangGuoPlaylist(ctx context.Context, client *http.Client, pageURL string, info *huangGuoPageInfo) ([]byte, string, error) {
	host := ""
	if parsed, err := url.Parse(pageURL); err == nil {
		host = parsed.Host
	}
	apiBase := cachedHuangGuoAPIBase(host)
	if apiBase == "" {
		apiBase = defaultHuangGuoAPIBase
	}

	playlistURL, err := buildHuangGuoPlaylistURL(apiBase, info.VideoID, info.Episode.URL)
	if err != nil {
		return nil, "", err
	}

	body, finalURL, fetchErr := fetchBytesWithFinalURL(ctx, client, playlistURL, pageURL, maxPlaylistBytes)
	if fetchErr == nil && strings.HasPrefix(strings.TrimSpace(string(body)), "#EXTM3U") {
		return body, finalURL, nil
	}

	// Retry once with dynamically discovered apiBaseUrl from site chunks in case the CDN domain rotated.
	discovered := discoverHuangGuoAPIBaseFromChunks(ctx, client, pageURL, info.ChunkPaths)
	if discovered != "" && !strings.EqualFold(discovered, apiBase) {
		retryURL, buildErr := buildHuangGuoPlaylistURL(discovered, info.VideoID, info.Episode.URL)
		if buildErr == nil {
			body2, finalURL2, fetchErr2 := fetchBytesWithFinalURL(ctx, client, retryURL, pageURL, maxPlaylistBytes)
			if fetchErr2 == nil && strings.HasPrefix(strings.TrimSpace(string(body2)), "#EXTM3U") {
				return body2, finalURL2, nil
			}
			if fetchErr2 != nil {
				fetchErr = fetchErr2
			}
		}
	}

	if fetchErr != nil {
		return nil, "", fmt.Errorf("获取黄果短剧播放清单失败: %w", fetchErr)
	}
	return nil, "", fmt.Errorf("黄果短剧返回的播放清单无效（非标准 M3U8）")
}

// DownloadHuangGuo downloads, decrypts (standard HLS AES-128), and merges a HuangGuo video stream.
func DownloadHuangGuo(ctx context.Context, pageURL, outDir, ffmpegPath, formatID string, progressCb ProgressCallback) (string, error) {
	if err := validateHTTPURL(pageURL); err != nil {
		return "", err
	}
	if progressCb != nil {
		progressCb(5, "正在连接黄果短剧并解析播放索引...")
	}

	client := newSafeHTTPClient(90 * time.Second)
	bodyBytes, err := fetchBytes(ctx, client, pageURL, "https://huangguo.com/", maxPageBytes)
	if err != nil {
		return "", fmt.Errorf("连接黄果短剧页面失败: %w", err)
	}
	info, err := parseHuangGuoPage(pageURL, bodyBytes)
	if err != nil {
		return "", err
	}

	if progressCb != nil {
		progressCb(8, "正在获取 HLS 切片清单 (Playlist)...")
	}
	playlistBytes, finalPlaylistURL, err := fetchHuangGuoPlaylist(ctx, client, pageURL, info)
	if err != nil {
		return "", err
	}

	parsedPlaylist, err := parseHuangGuoPlaylist(finalPlaylistURL, string(playlistBytes))
	if err != nil {
		return "", err
	}
	if parsedPlaylist.IsMaster {
		playlistBytes, finalPlaylistURL, err = fetchBytesWithFinalURL(ctx, client, parsedPlaylist.MasterBestURL, pageURL, maxPlaylistBytes)
		if err != nil {
			return "", fmt.Errorf("获取子播放清单失败: %w", err)
		}
		parsedPlaylist, err = parseHuangGuoPlaylist(finalPlaylistURL, string(playlistBytes))
		if err != nil {
			return "", err
		}
	}

	// Pre-fetch all unique AES-128 decryption keys referenced by the playlist.
	keyCache := make(map[string][]byte)
	for _, seg := range parsedPlaylist.Segments {
		if seg.Key == nil {
			continue
		}
		if _, ok := keyCache[seg.Key.URI]; ok {
			continue
		}
		keyBytes, keyErr := fetchBytes(ctx, client, seg.Key.URI, pageURL, 1024)
		if keyErr != nil {
			return "", fmt.Errorf("获取 HLS 解密密钥失败: %w", keyErr)
		}
		if len(keyBytes) != aes.BlockSize {
			return "", fmt.Errorf("HLS 解密密钥长度异常: %d 字节", len(keyBytes))
		}
		keyCache[seg.Key.URI] = keyBytes
	}

	workDir := GetTaskResumeDir(outDir, "huangguo", pageURL)
	if err := os.MkdirAll(workDir, 0755); err != nil {
		return "", err
	}

	segmentURLs := make([]string, len(parsedPlaylist.Segments))
	segByURL := make(map[string]hlsSegmentSpec, len(parsedPlaylist.Segments))
	for i, seg := range parsedPlaylist.Segments {
		segmentURLs[i] = seg.URL
		segByURL[seg.URL] = seg
	}

	if progressCb != nil {
		progressCb(12, fmt.Sprintf("发现 %d 个分片，启动并发下载...", len(segmentURLs)))
	}

	segmentFiles, err := downloadSegments(ctx, segmentURLs, workDir, 8, progressCb, func(ctx context.Context, rawURL, destPath string) error {
		seg := segByURL[rawURL]
		var idx int
		if _, scanErr := fmt.Sscanf(filepath.Base(destPath), "seg_%d.ts", &idx); scanErr == nil && idx >= 0 && idx < len(parsedPlaylist.Segments) {
			seg = parsedPlaylist.Segments[idx]
		}
		var keyBytes []byte
		if seg.Key != nil {
			keyBytes = keyCache[seg.Key.URI]
		}
		return downloadEncryptedSegmentWithRetry(ctx, client, seg, keyBytes, destPath, pageURL)
	})
	if err != nil {
		return "", fmt.Errorf("下载黄果短剧切片失败: %w", err)
	}

	var outputPath string
	if strings.EqualFold(strings.TrimSpace(formatID), "audio") {
		if progressCb != nil {
			progressCb(92, "正在合并切片并提取 MP3 音频...")
		}
		outputPath, err = mergeSegmentsToMP3(ctx, segmentFiles, outDir, info.Title, ffmpegPath)
	} else {
		if progressCb != nil {
			progressCb(92, "正在合并视频切片并输出 MP4...")
		}
		outputPath, err = mergeSegments(ctx, segmentFiles, outDir, info.Title, ffmpegPath)
	}
	if err != nil {
		return "", err
	}

	_ = os.RemoveAll(workDir)
	if progressCb != nil {
		progressCb(100, "黄果短剧下载并合并完成！")
	}
	return outputPath, nil
}
