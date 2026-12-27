package extractors

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"videodownloader/internal/sidecars"
)

var (
	rouNextDataRegex        = regexp.MustCompile(`<script id="__NEXT_DATA__" type="application/json">([\s\S]*?)</script>`)
	rouLDJSONRegex          = regexp.MustCompile(`(?i)<script[^>]+type=["']application/ld\+json["'][^>]*>([\s\S]*?)</script>`)
	rouTSRVideoStartRegex   = regexp.MustCompile(`video:(?:\$R\[\d+\]=)?\{`)
	rouTSREvDKRegex         = regexp.MustCompile(`ev:(?:\$R\[\d+\]=)?\{\s*d:\s*"([^"]+)"\s*,\s*k:\s*(-?\d+)\s*\}`)
	rouTSREvKDRegex         = regexp.MustCompile(`ev:(?:\$R\[\d+\]=)?\{\s*k:\s*(-?\d+)\s*,\s*d:\s*"([^"]+)"\s*\}`)
	rouReferenceStreamRegex = regexp.MustCompile(`(?i)var\s+stream\s*=\s*['"]([^'"]+\.m3u8[^'"]*)['"]`)
)

type rouNextData struct {
	Props struct {
		PageProps struct {
			Video struct {
				ID            string  `json:"id"`
				Name          string  `json:"name"`
				NameZh        string  `json:"nameZh"`
				Duration      float64 `json:"duration"`
				CoverImageUrl string  `json:"coverImageUrl"`
				Ref           string  `json:"ref"`
			} `json:"video"`
			Ev struct {
				D string `json:"d"`
				K int    `json:"k"`
			} `json:"ev"`
		} `json:"pageProps"`
	} `json:"props"`
}

type rouDecryptedEv struct {
	VideoURL    string `json:"videoUrl"`
	ThumbVTTURL string `json:"thumbVTTUrl"`
}

func parseRouNextData(pageHTML []byte) (*rouNextData, error) {
	if match := rouNextDataRegex.FindSubmatch(pageHTML); len(match) >= 2 {
		var data rouNextData
		if err := json.Unmarshal(match[1], &data); err != nil {
			return nil, fmt.Errorf("解析 RouVideo 数据 JSON 失败: %w", err)
		}
		return &data, nil
	}
	if data, err := parseRouTSRData(pageHTML); err == nil {
		return data, nil
	} else {
		return nil, err
	}
}

// extractJSObjectBody slices a balanced {...} JS object literal starting at openBraceIdx.
func extractJSObjectBody(src string, openBraceIdx int) (string, bool) {
	if openBraceIdx < 0 || openBraceIdx >= len(src) || src[openBraceIdx] != '{' {
		return "", false
	}
	depth := 0
	inStr := byte(0)
	escaped := false
	for i := openBraceIdx; i < len(src); i++ {
		ch := src[i]
		if inStr != 0 {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == inStr {
				inStr = 0
			}
			continue
		}
		switch ch {
		case '"', '\'':
			inStr = ch
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return src[openBraceIdx : i+1], true
			}
		}
	}
	return "", false
}

// extractJSStringField reads a top-level string field like name:"..." from a JS object literal.
func extractJSStringField(obj, field string) string {
	// Match field:"..." preceded by '{' or ',' so nested/prefixed keys do not collide.
	re := regexp.MustCompile(`(?:^|[{,\s])` + regexp.QuoteMeta(field) + `:\s*"((?:\\.|[^"\\])*)"`)
	m := re.FindStringSubmatch(obj)
	if len(m) < 2 {
		return ""
	}
	var unescaped string
	if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &unescaped); err == nil {
		return unescaped
	}
	return m[1]
}

// extractJSNumberField reads a numeric field like duration:1391.04 from a JS object literal.
func extractJSNumberField(obj, field string) float64 {
	re := regexp.MustCompile(`(?:^|[{,\s])` + regexp.QuoteMeta(field) + `:\s*(-?\d+(?:\.\d+)?)`)
	m := re.FindStringSubmatch(obj)
	if len(m) < 2 {
		return 0
	}
	v, _ := strconv.ParseFloat(m[1], 64)
	return v
}

func parseISO8601DurationSeconds(raw string) float64 {
	s := strings.ToUpper(strings.TrimSpace(raw))
	if !strings.HasPrefix(s, "PT") {
		return 0
	}
	s = strings.TrimPrefix(s, "PT")
	var total float64
	re := regexp.MustCompile(`(\d+(?:\.\d+)?)([HMS])`)
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		val, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			continue
		}
		switch m[2] {
		case "H":
			total += val * 3600
		case "M":
			total += val * 60
		case "S":
			total += val
		}
	}
	return total
}

func parseRouTSRData(pageHTML []byte) (*rouNextData, error) {
	src := string(pageHTML)
	var data rouNextData
	foundAny := false

	// 1. Parse TanStack Router serialized video object: video:$R[16]={id:"...",name:"...",...}
	if loc := rouTSRVideoStartRegex.FindStringIndex(src); loc != nil {
		if obj, ok := extractJSObjectBody(src, loc[1]-1); ok {
			data.Props.PageProps.Video.ID = extractJSStringField(obj, "id")
			data.Props.PageProps.Video.Name = extractJSStringField(obj, "name")
			data.Props.PageProps.Video.NameZh = extractJSStringField(obj, "nameZh")
			data.Props.PageProps.Video.CoverImageUrl = extractJSStringField(obj, "coverImageUrl")
			data.Props.PageProps.Video.Ref = extractJSStringField(obj, "ref")
			data.Props.PageProps.Video.Duration = extractJSNumberField(obj, "duration")
			if data.Props.PageProps.Video.ID != "" || data.Props.PageProps.Video.Name != "" || data.Props.PageProps.Video.NameZh != "" {
				foundAny = true
			}
		}
	}

	// 2. Parse TanStack Router serialized ev object: ev:$R[96]={d:"...",k:19}
	if m := rouTSREvDKRegex.FindStringSubmatch(src); len(m) >= 3 {
		k, err := strconv.Atoi(m[2])
		if err == nil {
			data.Props.PageProps.Ev.D = m[1]
			data.Props.PageProps.Ev.K = k
			foundAny = true
		}
	} else if m := rouTSREvKDRegex.FindStringSubmatch(src); len(m) >= 3 {
		k, err := strconv.Atoi(m[1])
		if err == nil {
			data.Props.PageProps.Ev.D = m[2]
			data.Props.PageProps.Ev.K = k
			foundAny = true
		}
	}

	// 3. Fill any missing metadata from Schema.org VideoObject JSON-LD.
	for _, ldMatch := range rouLDJSONRegex.FindAllSubmatch(pageHTML, -1) {
		if len(ldMatch) < 2 {
			continue
		}
		var ld struct {
			Type         string      `json:"@type"`
			Name         string      `json:"name"`
			Duration     string      `json:"duration"`
			ThumbnailURL interface{} `json:"thumbnailUrl"`
		}
		if err := json.Unmarshal(ldMatch[1], &ld); err != nil || !strings.EqualFold(ld.Type, "VideoObject") {
			continue
		}
		if data.Props.PageProps.Video.Name == "" && ld.Name != "" {
			data.Props.PageProps.Video.Name = strings.TrimSpace(ld.Name)
		}
		if data.Props.PageProps.Video.Duration <= 0 && ld.Duration != "" {
			data.Props.PageProps.Video.Duration = parseISO8601DurationSeconds(ld.Duration)
		}
		if data.Props.PageProps.Video.CoverImageUrl == "" {
			switch tv := ld.ThumbnailURL.(type) {
			case string:
				data.Props.PageProps.Video.CoverImageUrl = strings.TrimSpace(tv)
			case []interface{}:
				if len(tv) > 0 {
					if first, ok := tv[0].(string); ok {
						data.Props.PageProps.Video.CoverImageUrl = strings.TrimSpace(first)
					}
				}
			}
		}
		if data.Props.PageProps.Video.Name != "" {
			foundAny = true
		}
		break
	}

	if !foundAny {
		return nil, fmt.Errorf("未找到 RouVideo 页面核心数据 (__NEXT_DATA__ / $_TSR)")
	}
	return &data, nil
}

func decryptRouEv(d string, k int) (*rouDecryptedEv, error) {
	if d == "" {
		return nil, fmt.Errorf("RouVideo 视频加密数据为空")
	}
	rawBytes, err := base64.StdEncoding.DecodeString(d)
	if err != nil {
		return nil, fmt.Errorf("Base64 解码失败: %w", err)
	}
	decrypted := make([]byte, len(rawBytes))
	for i, b := range rawBytes {
		decrypted[i] = byte((int(b) - k + 256) % 256)
	}
	var ev rouDecryptedEv
	if err := json.Unmarshal(decrypted, &ev); err != nil {
		return nil, fmt.Errorf("解析解密后的播放数据失败: %w", err)
	}
	return &ev, nil
}

// AnalyzeRouVideo extracts metadata and playback URLs for RouVideo.
func AnalyzeRouVideo(ctx context.Context, pageURL string) (VideoMetaData, error) {
	if err := validateHTTPURL(pageURL); err != nil {
		return VideoMetaData{}, err
	}

	client := newSafeHTTPClient(25 * time.Second)
	bodyBytes, err := fetchBytes(ctx, client, pageURL, "https://rou.video/", maxPageBytes)
	if err != nil {
		return VideoMetaData{}, fmt.Errorf("连接 RouVideo 页面失败: %w", err)
	}

	nextData, err := parseRouNextData(bodyBytes)
	if err != nil {
		return VideoMetaData{}, err
	}

	title := nextData.Props.PageProps.Video.NameZh
	if title == "" {
		title = nextData.Props.PageProps.Video.Name
	}
	if title == "" {
		title = "RouVideo 视频"
	}

	thumb := nextData.Props.PageProps.Video.CoverImageUrl
	durationSec := int(nextData.Props.PageProps.Video.Duration)
	durationStr := formatDuration(durationSec)

	formats := []VideoFormatOption{
		{FormatID: "best", Resolution: "最佳画质 (原画 HLS / 720P / 1080P)", Extension: "mp4", Note: "Go 原生 16 线程满速切片直下 (推荐)"},
		{FormatID: "audio", Resolution: "纯音频提取 (MP3)", Extension: "mp3", Note: "自动抽取原声无损音频"},
	}

	return VideoMetaData{
		Title:     title,
		Thumbnail: thumb,
		Duration:  durationStr,
		Platform:  "rouvideo",
		URL:       pageURL,
		Formats:   formats,
	}, nil
}

var (
	rouPNGMagic   = []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	rouPNGChunkID = uint32(0x726f5564) // "roUd"
)

func isRouPNGWrapped(data []byte) bool {
	return len(data) >= len(rouPNGMagic) && bytes.Equal(data[:len(rouPNGMagic)], rouPNGMagic)
}

// unwrapRouPNGPayload extracts the HLS manifest or segment payload from rou.video's PNG "roUd" chunk.
// Plain non-PNG responses are returned unmodified for backward compatibility.
func unwrapRouPNGPayload(data []byte, maxBytes int64) ([]byte, error) {
	if !isRouPNGWrapped(data) {
		return data, nil
	}
	offset := len(rouPNGMagic)
	for offset+8 <= len(data) {
		chunkLen := int(binary.BigEndian.Uint32(data[offset : offset+4]))
		chunkType := binary.BigEndian.Uint32(data[offset+4 : offset+8])
		dataStart := offset + 8
		if chunkLen < 0 || dataStart+chunkLen > len(data) {
			break
		}
		if chunkType == rouPNGChunkID {
			if chunkLen < 1 {
				return nil, fmt.Errorf("PNG roUd payload chunk is empty")
			}
			flags := data[dataStart]
			payload := data[dataStart+1 : dataStart+chunkLen]
			if flags&1 != 0 {
				zr, err := zlib.NewReader(bytes.NewReader(payload))
				if err != nil {
					return nil, fmt.Errorf("inflate roUd payload: %w", err)
				}
				out, readErr := io.ReadAll(io.LimitReader(zr, maxBytes+1))
				closeErr := zr.Close()
				if readErr != nil {
					return nil, fmt.Errorf("read inflated roUd payload: %w", readErr)
				}
				if closeErr != nil {
					return nil, fmt.Errorf("close inflated roUd payload: %w", closeErr)
				}
				if int64(len(out)) > maxBytes {
					return nil, fmt.Errorf("inflated roUd payload exceeds %d byte limit", maxBytes)
				}
				return out, nil
			}
			out := make([]byte, len(payload))
			copy(out, payload)
			return out, nil
		}
		offset = dataStart + chunkLen + 4
	}
	return nil, fmt.Errorf("PNG-wrapped response has no roUd payload chunk")
}

func downloadRouSegmentWithRetry(ctx context.Context, client *http.Client, urlStr, destPath, referer string) error {
	if err := validateHTTPURL(urlStr); err != nil {
		return err
	}
	partPath := destPath + ".part"
	refOrigin := originFromURL(referer)
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		_ = os.Remove(partPath)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", browserUserAgent)
		req.Header.Set("Accept", "*/*")
		req.Header.Set("Accept-Language", "en-US,en;q=0.9,zh-CN;q=0.8")
		req.Header.Set("Sec-Fetch-Dest", "empty")
		req.Header.Set("Sec-Fetch-Mode", "cors")
		if refOrigin != "" {
			req.Header.Set("Origin", refOrigin)
			if refOrigin == originFromURL(urlStr) {
				req.Header.Set("Sec-Fetch-Site", "same-origin")
			} else {
				req.Header.Set("Sec-Fetch-Site", "cross-site")
			}
		}
		if referer != "" {
			req.Header.Set("Referer", referer)
		}

		resp, err := client.Do(req)
		if err == nil {
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				contentType := strings.ToLower(resp.Header.Get("Content-Type"))
				rawData, readErr := io.ReadAll(io.LimitReader(resp.Body, maxSegmentBytes+1))
				resp.Body.Close()
				if readErr != nil {
					lastErr = readErr
				} else if int64(len(rawData)) > maxSegmentBytes {
					lastErr = fmt.Errorf("segment exceeds size limit")
				} else if len(rawData) == 0 || strings.Contains(contentType, "text/html") {
					lastErr = fmt.Errorf("segment response is empty or HTML")
				} else {
					payload, unwrapErr := unwrapRouPNGPayload(rawData, maxSegmentBytes)
					if unwrapErr != nil {
						lastErr = unwrapErr
					} else if err := os.WriteFile(partPath, payload, 0644); err != nil {
						lastErr = err
					} else if !segmentFileIsUsable(partPath) {
						lastErr = fmt.Errorf("unwrapped segment is not valid media data")
					} else {
						_ = os.Remove(destPath)
						if renameErr := os.Rename(partPath, destPath); renameErr == nil {
							return nil
						} else {
							lastErr = renameErr
						}
					}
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
	return fmt.Errorf("download rou segment after 5 attempts: %w", errors.Join(lastErr))
}

func downloadRouPlaylist(ctx context.Context, playlistURL, pageURL, outDir, title, ffmpegPath string, progressCb ProgressCallback) (string, error) {
	client := newSafeHTTPClient(90 * time.Second)
	rawPlaylistBytes, finalPlaylistURL, err := fetchBytesWithFinalURL(ctx, client, playlistURL, pageURL, maxPlaylistBytes)
	if err != nil {
		return "", fmt.Errorf("获取播放清单失败: %w", err)
	}
	playlistBytes, err := unwrapRouPNGPayload(rawPlaylistBytes, maxPlaylistBytes)
	if err != nil {
		return "", fmt.Errorf("解包播放清单失败: %w", err)
	}
	segmentURLs, err := parseSegmentURLs(finalPlaylistURL, string(playlistBytes))
	if err != nil {
		return "", err
	}

	workDir := GetTaskResumeDir(outDir, "rouvideo", pageURL)
	if err := os.MkdirAll(workDir, 0755); err != nil {
		return "", err
	}
	if progressCb != nil {
		progressCb(12, fmt.Sprintf("发现 %d 个分片，启动稳定并发下载...", len(segmentURLs)))
	}
	segmentFiles, err := downloadSegments(ctx, segmentURLs, workDir, 8, progressCb, func(ctx context.Context, rawURL, destPath string) error {
		return downloadRouSegmentWithRetry(ctx, client, rawURL, destPath, pageURL)
	})
	if err != nil {
		return "", fmt.Errorf("下载 RouVideo 切片失败: %w", err)
	}
	if progressCb != nil {
		progressCb(92, "正在合并视频切片并输出 MP4...")
	}
	outputPath, err := mergeSegments(ctx, segmentFiles, outDir, title, ffmpegPath)
	if err != nil {
		return "", err
	}
	_ = os.RemoveAll(workDir)
	return outputPath, nil
}

func downloadRouReference(ctx context.Context, router *ExtractorRouter, refURL, pageURL, outDir, ffmpegPath, formatID string, progressCb ProgressCallback) (string, error) {
	if err := validateHTTPURL(refURL); err != nil {
		return "", fmt.Errorf("RouVideo 备用来源无效: %w", err)
	}
	if progressCb != nil {
		progressCb(15, "主 CDN 当前网络不可用，正在切换原始来源线路...")
	}
	client := newSafeHTTPClient(60 * time.Second)
	body, finalRefURL, err := fetchBytesWithFinalURL(ctx, client, refURL, pageURL, maxPageBytes)
	if err != nil {
		return "", fmt.Errorf("连接 RouVideo 原始来源失败: %w", err)
	}
	match := rouReferenceStreamRegex.FindSubmatch(body)
	if len(match) < 2 {
		return "", fmt.Errorf("原始来源页面未提供可下载的 HLS 流")
	}
	streamURL := html.UnescapeString(strings.TrimSpace(string(match[1])))
	streamURL, err = resolveURL(finalRefURL, streamURL)
	if err != nil {
		return "", fmt.Errorf("原始来源 HLS 地址无效: %w", err)
	}
	ytPath, _ := sidecars.ResolveYTDLPPath(router.ytdlpPath)
	if ytPath == "" {
		return "", fmt.Errorf("未找到 yt-dlp 解析组件")
	}
	return router.runYTDLPWithReferer(ctx, ytPath, ffmpegPath, streamURL, outDir, formatID, "", finalRefURL, progressCb)
}

// DownloadRouVideo downloads and merges the RouVideo HLS stream.
func DownloadRouVideo(ctx context.Context, router *ExtractorRouter, pageURL, outDir, ffmpegPath, formatID string, progressCb ProgressCallback) (string, error) {
	if err := validateHTTPURL(pageURL); err != nil {
		return "", err
	}
	if progressCb != nil {
		progressCb(5, "正在连接 RouVideo 并解密流媒体播放索引...")
	}

	client := newSafeHTTPClient(60 * time.Second)
	bodyBytes, err := fetchBytes(ctx, client, pageURL, "https://rou.video/", maxPageBytes)
	if err != nil {
		return "", fmt.Errorf("连接 RouVideo 页面失败: %w", err)
	}

	nextData, err := parseRouNextData(bodyBytes)
	if err != nil {
		return "", err
	}

	evData, err := decryptRouEv(nextData.Props.PageProps.Ev.D, nextData.Props.PageProps.Ev.K)
	if err != nil {
		return "", err
	}
	if evData.VideoURL == "" {
		return "", fmt.Errorf("未找到有效视频流地址")
	}

	title := nextData.Props.PageProps.Video.NameZh
	if title == "" {
		title = nextData.Props.PageProps.Video.Name
	}
	if title == "" {
		title = nextData.Props.PageProps.Video.ID
	}
	if title == "" {
		title = codeNameFromURL(pageURL, "ROUVIDEO")
	}

	if progressCb != nil {
		progressCb(10, "正在解析 HLS 切片清单 (Playlist)...")
	}

	playlistURL, resolveErr := resolveURL(pageURL, evData.VideoURL)
	var primaryErr error
	if resolveErr == nil {
		outputPath, err := downloadRouPlaylist(ctx, playlistURL, pageURL, outDir, title, ffmpegPath, progressCb)
		if err == nil {
			if progressCb != nil {
				progressCb(100, "RouVideo 视频下载并合并完成！")
			}
			return outputPath, nil
		}
		primaryErr = err
	} else {
		primaryErr = fmt.Errorf("RouVideo HLS 地址无效: %w", resolveErr)
	}

	if refURL := strings.TrimSpace(nextData.Props.PageProps.Video.Ref); refURL != "" {
		outputPath, fallbackErr := downloadRouReference(ctx, router, refURL, pageURL, outDir, ffmpegPath, formatID, progressCb)
		if fallbackErr == nil {
			if progressCb != nil {
				progressCb(100, "RouVideo 已通过原始来源线路下载完成！")
			}
			return outputPath, nil
		}
		return "", fmt.Errorf("RouVideo 主线路失败: %v; 备用线路失败: %w", primaryErr, fallbackErr)
	}
	return "", primaryErr
}
