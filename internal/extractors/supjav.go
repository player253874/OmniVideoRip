package extractors

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

var (
	supjavServerRegex   = regexp.MustCompile(`(?i)<(?:div|button|a)[^>]*class="[^"]*btn-server[^"]*"[^>]*(?:data-link|data-src|data-file|data-url)=["']([^"']+)["']`)
	supjavIframeRegex   = regexp.MustCompile(`(?i)<iframe[^>]+src=["']([^"']+)["']`)
	supjavEntryTitle    = regexp.MustCompile(`(?i)<h1[^>]*class=["'][^"']*entry-title[^"']*["'][^>]*>([\s\S]*?)</h1>`)
	commonEmbedUrlRegex = regexp.MustCompile(`https?://[^\s"'<>]*(?:faststream\.to|fststream\.to|tvlogy\.to|streamtape\.com|streamwish\.to|voe\.sx)[^\s"'<>]*`)
	curlRefererRegex    = regexp.MustCompile(`(?i)(?:-H|--header)\s+['"]Referer:\s*([^'"]+)['"]`)
	curlOriginRegex     = regexp.MustCompile(`(?i)(?:-H|--header)\s+['"]Origin:\s*([^'"]+)['"]`)
)

func isSupJavEmbedURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return matchesDomain(host, "faststream.to") ||
		matchesDomain(host, "fststream.to") ||
		matchesDomain(host, "tvlogy.to") ||
		matchesDomain(host, "streamtape.com") ||
		matchesDomain(host, "streamwish.to") ||
		strings.Contains(rawURL, ".m3u8")
}

func normalizeCurlInput(text string) string {
	// Chrome/Edge "Copy as cURL (cmd)" escapes quotes and symbols with ^.
	if strings.Contains(text, `^"`) {
		replacer := strings.NewReplacer(
			"^\r\n", " ",
			"^\n", " ",
			`^"`, `"`,
			"^&", "&",
			"^%", "%",
			"^?", "?",
		)
		return replacer.Replace(text)
	}
	return text
}

func ExtractEmbedLinksFromText(text string) []string {
	normalized := normalizeCurlInput(text)
	var results []string
	seen := make(map[string]bool)

	var curlRef, curlOrigin string
	if m := curlRefererRegex.FindStringSubmatch(normalized); len(m) > 1 {
		curlRef = strings.TrimSpace(m[1])
	}
	if m := curlOriginRegex.FindStringSubmatch(normalized); len(m) > 1 {
		curlOrigin = strings.TrimSpace(m[1])
	}

	add := func(link string) {
		link = strings.TrimSpace(link)
		link = strings.TrimRight(link, `"'`+"`"+`,;)`)
		if link == "" || seen[link] {
			return
		}
		if (curlRef != "" || curlOrigin != "") && strings.Contains(strings.ToLower(link), ".m3u8") && !strings.Contains(link, "#") {
			var parts []string
			if curlRef != "" {
				parts = append(parts, fragmentRefererKey+"="+url.QueryEscape(curlRef))
			}
			if curlOrigin != "" {
				parts = append(parts, fragmentOriginKey+"="+url.QueryEscape(curlOrigin))
			}
			link = link + "#" + strings.Join(parts, "&")
		}
		seen[link] = true
		results = append(results, link)
	}

	// Prioritize direct .m3u8 stream links first
	for _, m := range m3u8Regex.FindAllString(normalized, -1) {
		add(m)
	}
	for _, m := range commonEmbedUrlRegex.FindAllString(normalized, -1) {
		add(m)
	}
	for _, e := range extractSupJavEmbeds(normalized) {
		add(e)
	}
	return results
}

func AnalyzeSupJavHTML(html, pageURL string) (VideoMetaData, error) {
	title, thumb := parseSupJavMetadata(html, pageURL)
	embeds := extractSupJavEmbeds(html)
	if len(embeds) == 0 {
		embeds = ExtractEmbedLinksFromText(html)
	}
	if len(embeds) == 0 {
		return VideoMetaData{}, fmt.Errorf("未在提供的内容中解析到有效的播放分流源")
	}

	formats := []VideoFormatOption{
		{FormatID: "best", Resolution: "最佳画质 (Best Quality)", Extension: "mp4", Note: "原生并发直下 (已解析分流源)"},
		{FormatID: "1080p", Resolution: "1080P 全高清", Extension: "mp4", Note: "1080P 极速分流"},
		{FormatID: "720p", Resolution: "720P 高清", Extension: "mp4", Note: "720P 高清画质"},
		{FormatID: "480p", Resolution: "480P 标清", Extension: "mp4", Note: "480P 标清画质"},
	}

	return VideoMetaData{
		Title:     title,
		Thumbnail: thumb,
		Platform:  "supjav",
		URL:       pageURL,
		Formats:   formats,
	}, nil
}

func isCloudflareChallenge(statusCode int, body string, header http.Header) bool {
	if statusCode == http.StatusForbidden || statusCode == http.StatusServiceUnavailable {
		if header.Get("Cf-Mitigated") == "challenge" {
			return true
		}
		if strings.Contains(body, "Just a moment...") || strings.Contains(body, "challenge-platform") || strings.Contains(body, "_cf_chl_opt") {
			return true
		}
	}
	return false
}

func extractSupJavEmbeds(html string) []string {
	var candidates []string
	seen := make(map[string]bool)

	addCandidate := func(link string) {
		link = strings.TrimSpace(link)
		if link == "" || seen[link] {
			return
		}
		// If base64 encoded URL
		if strings.HasPrefix(link, "aHR0cDov") || strings.HasPrefix(link, "aHR0cHM6") {
			if decoded, err := base64.StdEncoding.DecodeString(link); err == nil {
				link = string(decoded)
			}
		}
		if strings.HasPrefix(link, "//") {
			link = "https:" + link
		}
		if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
			seen[link] = true
			candidates = append(candidates, link)
		}
	}

	// 1. Check btn-server data attributes
	serverMatches := supjavServerRegex.FindAllStringSubmatch(html, -1)
	for _, m := range serverMatches {
		if len(m) > 1 {
			addCandidate(m[1])
		}
	}

	// 2. Check iframes
	iframeMatches := supjavIframeRegex.FindAllStringSubmatch(html, -1)
	for _, m := range iframeMatches {
		if len(m) > 1 {
			addCandidate(m[1])
		}
	}

	// 3. Check direct m3u8 in scripts
	m3u8Matches := m3u8Regex.FindAllString(html, -1)
	for _, m := range m3u8Matches {
		addCandidate(m)
	}

	return candidates
}

func parseSupJavMetadata(html, pageURL string) (string, string) {
	title := ""
	if m := supjavEntryTitle.FindStringSubmatch(html); len(m) > 1 {
		title = strings.TrimSpace(stripHTMLTags(m[1]))
	}
	if title == "" {
		if m := titlePattern.FindStringSubmatch(html); len(m) > 1 {
			title = strings.TrimSpace(m[1])
		}
	}
	if title == "" {
		title = codeNameFromURL(pageURL, "SUPJAV")
	} else {
		title = strings.TrimSuffix(title, " - SupJav")
		title = strings.TrimSuffix(title, " | SupJav")
		title = strings.TrimSuffix(title, " - 高清在线看")
		title = strings.TrimSpace(title)
	}

	thumb := ""
	if m := ogImgPattern.FindStringSubmatch(html); len(m) > 1 {
		thumb = strings.TrimSpace(m[1])
	}
	return title, thumb
}

func stripHTMLTags(s string) string {
	tagRe := regexp.MustCompile(`<[^>]*>`)
	return tagRe.ReplaceAllString(s, "")
}

func AnalyzeSupJav(ctx context.Context, pageURL string) (VideoMetaData, error) {
	return analyzeSupJavWithClient(ctx, newSafeHTTPClient(25*time.Second), pageURL)
}

func analyzeSupJavWithClient(ctx context.Context, client *http.Client, pageURL string) (VideoMetaData, error) {
	if err := validateHTTPURL(pageURL); err != nil {
		return VideoMetaData{}, err
	}

	if isSupJavEmbedURL(pageURL) {
		formats := []VideoFormatOption{
			{FormatID: "best", Resolution: "最佳画质 (Best Quality)", Extension: "mp4", Note: "分流原生并发直下 (推荐)"},
			{FormatID: "1080p", Resolution: "1080P 全高清", Extension: "mp4", Note: "1080P 分流"},
			{FormatID: "720p", Resolution: "720P 高清", Extension: "mp4", Note: "720P 分流"},
			{FormatID: "480p", Resolution: "480P 标清", Extension: "mp4", Note: "480P 标清画质"},
		}
		title := codeNameFromURL(pageURL, "SUPJAV_STREAM")
		return VideoMetaData{
			Title:    title,
			Platform: "supjav",
			URL:      pageURL,
			Formats:  formats,
		}, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return VideoMetaData{}, err
	}
	req.Header.Set("User-Agent", browserUserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
	req.Header.Set("Referer", "https://supjav.com/")

	resp, err := client.Do(req)
	if err != nil {
		return VideoMetaData{}, fmt.Errorf("连接 SupJav 页面失败: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxPageBytes+1))
	if err != nil {
		return VideoMetaData{}, fmt.Errorf("读取 SupJav 页面失败: %w", err)
	}

	bodyStr := string(bodyBytes)
	if isCloudflareChallenge(resp.StatusCode, bodyStr, resp.Header) {
		return VideoMetaData{}, fmt.Errorf("CLOUDFLARE_CHALLENGE_DETECTED: SupJav 站点当前开启了 Cloudflare Turnstile 人机验证拦截 (HTTP %d)。\n建议：请在软件中点击【打开独立验证窗口】完成人机验证，或直接复制播放器下方的分流源（如 FastStream / TVLogy 等）链接下载", resp.StatusCode)
	}

	if resp.StatusCode != http.StatusOK {
		return VideoMetaData{}, fmt.Errorf("SupJav 响应异常: HTTP %d", resp.StatusCode)
	}

	title, thumb := parseSupJavMetadata(bodyStr, pageURL)
	embeds := extractSupJavEmbeds(bodyStr)
	if len(embeds) == 0 {
		return VideoMetaData{}, fmt.Errorf("未在 SupJav 页面中发现可用的播放源，请检查视频是否已下架或需要登录")
	}

	formats := []VideoFormatOption{
		{FormatID: "best", Resolution: "最佳画质 (Best Quality)", Extension: "mp4", Note: "原生并发直下或分流转码 (推荐)"},
		{FormatID: "1080p", Resolution: "1080P 全高清", Extension: "mp4", Note: "1080P 极速分流"},
		{FormatID: "720p", Resolution: "720P 高清", Extension: "mp4", Note: "720P 高清画质"},
		{FormatID: "480p", Resolution: "480P 标清", Extension: "mp4", Note: "480P 标清画质"},
	}

	return VideoMetaData{
		Title:     title,
		Thumbnail: thumb,
		Platform:  "supjav",
		URL:       pageURL,
		Formats:   formats,
	}, nil
}

func DownloadSupJav(ctx context.Context, router *ExtractorRouter, pageURL, outDir, ffmpegPath, formatID string, progressCb ProgressCallback) (string, error) {
	if err := validateHTTPURL(pageURL); err != nil {
		return "", err
	}
	if progressCb != nil {
		progressCb(5, "正在连接 SupJav 页面并解析分流源...")
	}

	client := newSafeHTTPClient(30 * time.Second)

	if isSupJavEmbedURL(pageURL) {
		if strings.Contains(pageURL, ".m3u8") {
			return downloadSupJavHLS(ctx, client, pageURL, "https://supjav.com/", outDir, "SupJav_Video", ffmpegPath, formatID, progressCb)
		}
		if strings.Contains(pageURL, "tvlogy") || strings.Contains(pageURL, "faststream") || strings.Contains(pageURL, "fststream") {
			m3u8URL, ref, err := extractPlayableURLWithContext(ctx, client, []byte(`<iframe src="`+pageURL+`"></iframe>`))
			if err == nil && m3u8URL != "" {
				return downloadSupJavHLS(ctx, client, m3u8URL, ref, outDir, "SupJav_Video", ffmpegPath, formatID, progressCb)
			}
		}
		return router.downloadWithYTDLPAndFormat(ctx, pageURL, outDir, formatID, progressCb)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", browserUserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Referer", "https://supjav.com/")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("连接 SupJav 页面失败: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxPageBytes+1))
	if err != nil {
		return "", fmt.Errorf("读取 SupJav 页面失败: %w", err)
	}

	bodyStr := string(bodyBytes)
	if isCloudflareChallenge(resp.StatusCode, bodyStr, resp.Header) {
		return "", fmt.Errorf("CLOUDFLARE_CHALLENGE_DETECTED: SupJav 站点当前开启了 Cloudflare Turnstile 人机验证拦截 (HTTP %d)。\n建议：请在软件中点击【打开独立验证窗口】完成人机验证，或直接复制播放器下方的分流源（如 FastStream / TVLogy 等）链接下载", resp.StatusCode)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("SupJav 响应异常: HTTP %d", resp.StatusCode)
	}

	title, _ := parseSupJavMetadata(bodyStr, pageURL)
	embeds := extractSupJavEmbeds(bodyStr)
	if len(embeds) == 0 {
		return "", fmt.Errorf("未在 SupJav 页面中找到有效的分流源")
	}

	var lastErr error
	for idx, embedURL := range embeds {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if progressCb != nil {
			progressCb(10+idx*5, fmt.Sprintf("尝试解析分流源 [%d/%d]...", idx+1, len(embeds)))
		}

		// 1. If direct m3u8
		if strings.Contains(embedURL, ".m3u8") {
			out, err := downloadSupJavHLS(ctx, client, embedURL, pageURL, outDir, title, ffmpegPath, formatID, progressCb)
			if err == nil && out != "" {
				return out, nil
			}
			lastErr = err
			continue
		}

		// 2. If FastStream or TVLogy embed, try extracting HLS manifest
		if strings.Contains(embedURL, "tvlogy") || strings.Contains(embedURL, "faststream") || strings.Contains(embedURL, "fststream") {
			m3u8URL, ref, err := extractPlayableURLWithContext(ctx, client, []byte(`<iframe src="`+embedURL+`"></iframe>`))
			if err == nil && m3u8URL != "" {
				out, err := downloadSupJavHLS(ctx, client, m3u8URL, ref, outDir, title, ffmpegPath, formatID, progressCb)
				if err == nil && out != "" {
					return out, nil
				}
				lastErr = err
				continue
			}
		}

		// 3. Fallback to router yt-dlp handling for supported hosters (StreamTape, StreamWish, VOE, DoodStream, etc.)
		out, err := router.downloadWithYTDLPAndFormat(ctx, embedURL, outDir, formatID, progressCb)
		if err == nil && out != "" {
			return out, nil
		}
		lastErr = err
	}

	return "", fmt.Errorf("SupJav 所有分流源下载均未成功: %v", lastErr)
}

func fetchHLSBytes(ctx context.Context, client *http.Client, rawURL, referer, origin string, limit int64) ([]byte, error) {
	if err := validateHTTPURL(rawURL); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", browserUserAgent)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en-US;q=0.8,en;q=0.7,ja;q=0.6")
	req.Header.Set("Sec-Ch-Ua", `"Google Chrome";v="131", "Chromium";v="131", "Not_A Brand";v="24"`)
	req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
	req.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	reqOrigin := strings.TrimSpace(origin)
	if reqOrigin == "" {
		reqOrigin = originFromURL(referer)
	}
	if reqOrigin != "" {
		req.Header.Set("Origin", reqOrigin)
		if reqOrigin == originFromURL(rawURL) {
			req.Header.Set("Sec-Fetch-Site", "same-origin")
		} else {
			req.Header.Set("Sec-Fetch-Site", "cross-site")
		}
	} else {
		req.Header.Set("Sec-Fetch-Site", "none")
	}
	if strings.TrimSpace(referer) != "" {
		req.Header.Set("Referer", strings.TrimSpace(referer))
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	return readLimitedBody(resp, limit)
}

func downloadSupJavHLS(ctx context.Context, client *http.Client, playlistURL, referer, outDir, title, ffmpegPath, formatID string, progressCb ProgressCallback) (string, error) {
	return downloadHLSStreamWithHeaders(ctx, client, playlistURL, referer, originFromURL(referer), outDir, title, ffmpegPath, formatID, progressCb)
}

func downloadHLSStreamWithHeaders(ctx context.Context, client *http.Client, playlistURL, referer, origin, outDir, title, ffmpegPath, formatID string, progressCb ProgressCallback) (string, error) {
	masterPlaylistURL := playlistURL
	if progressCb != nil {
		progressCb(20, "正在获取 HLS 播放列表...")
	}

	playlistBytes, err := fetchHLSBytes(ctx, client, playlistURL, referer, origin, maxPlaylistBytes)
	if err != nil {
		return "", fmt.Errorf("获取播放列表失败: %w", err)
	}

	playlistText := string(playlistBytes)
	if subPath := parseQualityM3U8(playlistText, formatID); subPath != "" {
		subURL, resolveErr := resolveURL(playlistURL, subPath)
		if resolveErr != nil {
			return "", resolveErr
		}
		playlistBytes, err = fetchHLSBytes(ctx, client, subURL, referer, origin, maxPlaylistBytes)
		if err != nil {
			return "", fmt.Errorf("获取子播放列表失败: %w", err)
		}
		playlistURL = subURL
		playlistText = string(playlistBytes)
	}

	segmentURLs, err := parseSegmentURLs(playlistURL, playlistText)
	if err != nil {
		return "", err
	}

	workDir := GetTaskResumeDir(outDir, "m3u8", masterPlaylistURL)
	if taskCache, ok := ctx.Value(taskCacheKey{}).(string); ok && strings.TrimSpace(taskCache) != "" {
		workDir = taskCache
	}
	if err := os.MkdirAll(workDir, 0755); err != nil {
		return "", err
	}

	segmentFiles, err := downloadSegments(ctx, segmentURLs, workDir, 16, progressCb, func(ctx context.Context, rawURL, destPath string) error {
		return downloadSegmentWithHeaders(ctx, client, rawURL, destPath, referer, origin)
	})
	if err != nil {
		return "", fmt.Errorf("下载 HLS 切片失败: %w", err)
	}

	if progressCb != nil {
		progressCb(92, "正在合并视频切片为完整 MP4...")
	}
	baseName := title
	if strings.TrimSpace(baseName) == "" {
		baseName = "HLS_M3U8_Video"
	}
	outputPath, err := mergeSegments(ctx, segmentFiles, outDir, baseName, ffmpegPath)
	if err != nil {
		return "", err
	}
	_ = os.RemoveAll(workDir)
	if progressCb != nil {
		progressCb(100, "视频下载并合并完成！")
	}
	return outputPath, nil
}
