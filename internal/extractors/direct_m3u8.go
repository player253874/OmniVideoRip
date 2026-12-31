package extractors

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/url"
	"path"
	"strings"
	"time"
	"videodownloader/internal/sidecars"
)

// Direct HLS links may carry download hints in the URL fragment, which is never sent over the network:
//   https://cdn.example.com/master.m3u8#omni_referer=https%3A%2F%2Fplayer.example%2F&omni_origin=https%3A%2F%2Fplayer.example&omni_title=SupJav_390226
const (
	fragmentRefererKey = "omni_referer"
	fragmentOriginKey  = "omni_origin"
	fragmentTitleKey   = "omni_title"
	fragmentHLSKey     = "omni_hls"
)

type hlsHeaderPair struct {
	Referer string
	Origin  string
}

func originFromURL(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// parseDirectM3U8 reports whether rawURL points directly at an HLS playlist and extracts fragment hints.
func parseDirectM3U8(rawURL string) (cleanURL, referer, title string, ok bool) {
	cleanURL, referer, _, title, ok = parseDirectM3U8WithOrigin(rawURL)
	return cleanURL, referer, title, ok
}

func parseDirectM3U8WithOrigin(rawURL string) (cleanURL, referer, origin, title string, ok bool) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", "", "", "", false
	}
	lowerPath := strings.ToLower(u.Path)
	lowerQuery := strings.ToLower(u.RawQuery)
	hasM3U8URL := strings.HasSuffix(lowerPath, ".m3u8") || strings.Contains(lowerPath, ".m3u8/") || strings.Contains(lowerQuery, ".m3u8")
	var explicitHLS bool
	if hints, err := url.ParseQuery(u.Fragment); err == nil {
		referer = strings.TrimSpace(hints.Get(fragmentRefererKey))
		origin = strings.TrimSpace(hints.Get(fragmentOriginKey))
		title = strings.TrimSpace(hints.Get(fragmentTitleKey))
		explicitHLS = hints.Get(fragmentHLSKey) == "1"
	}
	if !hasM3U8URL && !explicitHLS {
		return "", "", "", "", false
	}
	if referer != "" && validateHTTPURL(referer) != nil {
		referer = ""
	}
	if origin != "" {
		if validateHTTPURL(origin) != nil {
			origin = ""
		} else {
			origin = originFromURL(origin)
		}
	}
	u.Fragment = ""
	u.RawFragment = ""
	if title == "" {
		base := strings.TrimSuffix(path.Base(u.Path), path.Ext(u.Path))
		lowerBase := strings.ToLower(base)
		if base == "" || lowerBase == "master" || lowerBase == "index" || lowerBase == "playlist" || lowerBase == "video" || lowerBase == "manifest" {
			sum := sha256.Sum256([]byte(u.Host + u.Path))
			title = fmt.Sprintf("HLS_Video_%x", sum[:4])
		} else {
			title = base
		}
	}
	return u.String(), referer, origin, sanitizeFilename(title), true
}

func buildDirectM3U8HeaderCandidates(playlistURL, referer, explicitOrigin string) []hlsHeaderPair {
	var candidates []hlsHeaderPair
	seen := make(map[hlsHeaderPair]bool)
	add := func(ref, orig string) {
		p := hlsHeaderPair{Referer: strings.TrimSpace(ref), Origin: strings.TrimSpace(orig)}
		if !seen[p] {
			seen[p] = true
			candidates = append(candidates, p)
		}
	}

	refOrigin := originFromURL(referer)
	if explicitOrigin != "" {
		if referer != "" {
			add(referer, explicitOrigin)
		}
		add(explicitOrigin+"/", explicitOrigin)
	}
	if refOrigin != "" {
		// Modern browsers default to strict-origin-when-cross-origin for cross-site XHR/fetch.
		add(refOrigin+"/", refOrigin)
		add(referer, refOrigin)
	} else if referer != "" {
		add(referer, "")
	}

	// MissAV mirrors frequently redirect across missav.live / missav.ws / missav.ai / missav123.com.
	lowerURL := strings.ToLower(playlistURL)
	lowerRef := strings.ToLower(referer + " " + explicitOrigin)
	if strings.Contains(lowerURL, "surrit.com") || strings.Contains(lowerRef, "missav") {
		for _, mirrorOrigin := range []string{
			"https://missav.ws",
			"https://missav.ai",
			"https://missav.live",
			"https://missav123.com",
		} {
			add(mirrorOrigin+"/", mirrorOrigin)
		}
	}

	// Allow direct requests with no Referer/Origin (some CDNs reject mismatched referers).
	add("", "")

	if plOrigin := originFromURL(playlistURL); plOrigin != "" {
		add(plOrigin+"/", plOrigin)
	}
	if referer == "" && explicitOrigin == "" {
		add("https://supjav.com/", "https://supjav.com")
	}

	return candidates
}

func analyzeDirectM3U8(pageURL, title string) VideoMetaData {
	return VideoMetaData{
		Title:    title,
		Duration: formatDuration(0),
		Platform: "m3u8",
		URL:      pageURL,
		Formats: []VideoFormatOption{
			{FormatID: "best", Resolution: "最佳画质 (Best Quality)", Extension: "mp4", Note: "16线程 HLS 原生并发直下 (推荐)"},
			{FormatID: "1080p", Resolution: "1080P 全高清", Extension: "mp4", Note: "1080P M3U8 流"},
			{FormatID: "720p", Resolution: "720P 高清", Extension: "mp4", Note: "720P M3U8 流"},
			{FormatID: "480p", Resolution: "480P 标清", Extension: "mp4", Note: "480P M3U8 流"},
		},
	}
}

func (r *ExtractorRouter) downloadDirectM3U8(ctx context.Context, playlistURL, referer, explicitOrigin, title, outDir, ffPath, formatID string, progressCb ProgressCallback) (string, error) {
	client := newSafeHTTPClient(30 * time.Second)
	candidates := buildDirectM3U8HeaderCandidates(playlistURL, referer, explicitOrigin)

	var bestPair hlsHeaderPair
	var probeErr error
	var probed bool
	for _, cand := range candidates {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		data, err := fetchHLSBytes(ctx, client, playlistURL, cand.Referer, cand.Origin, maxPlaylistBytes)
		if err == nil && strings.Contains(string(data), "#EXTM3U") {
			bestPair = cand
			probed = true
			break
		}
		if probeErr == nil {
			probeErr = err
		}
	}

	if probed {
		out, err := downloadHLSStreamWithHeaders(ctx, client, playlistURL, bestPair.Referer, bestPair.Origin, outDir, title, ffmpegPathOrEmpty(ffPath), formatID, progressCb)
		if err == nil || ctx.Err() != nil {
			return out, err
		}
		probeErr = err
	} else if len(candidates) > 0 {
		bestPair = candidates[0]
	}

	// Native downloader cannot handle every playlist (e.g. AES-128 encrypted segments or TLS-fingerprinted CDNs);
	// let yt-dlp try with impersonation, custom output title, and header candidates.
	ytPath, _ := sidecars.ResolveYTDLPPath(r.ytdlpPath)
	if ytPath == "" {
		return "", probeErr
	}

	var ytCandidates []hlsHeaderPair
	if probed {
		ytCandidates = []hlsHeaderPair{bestPair}
	} else {
		seenOrigin := make(map[string]bool)
		for _, c := range candidates {
			key := fmt.Sprintf("%s|%t", c.Origin, c.Referer == "")
			if !seenOrigin[key] {
				seenOrigin[key] = true
				ytCandidates = append(ytCandidates, c)
				if len(ytCandidates) >= 3 {
					break
				}
			}
		}
		if len(ytCandidates) == 0 {
			ytCandidates = []hlsHeaderPair{{}}
		}
	}

	var lastYTErr error
	for idx, pair := range ytCandidates {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if progressCb != nil {
			progressCb(0, "正在切换兼容下载引擎 (yt-dlp)...")
		}
		out, err := r.runYTDLPWithHeaders(ctx, ytPath, ffPath, playlistURL, outDir, formatID, "", pair.Referer, pair.Origin, title, progressCb)
		if err == nil {
			return out, nil
		}
		lastYTErr = err
		// Only retry next header candidate if this failed due to HTTP 403 Forbidden.
		if idx+1 >= len(ytCandidates) || !strings.Contains(err.Error(), "403") {
			break
		}
	}
	return "", lastYTErr
}

func ffmpegPathOrEmpty(ffPath string) string {
	return strings.TrimSpace(ffPath)
}
