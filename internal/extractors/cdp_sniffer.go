package extractors

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// SniffedStream holds a captured HLS stream URL along with request headers and page title.
type SniffedStream struct {
	StreamURL string `json:"streamUrl"`
	RawURL    string `json:"rawUrl"`
	Referer   string `json:"referer"`
	Origin    string `json:"origin"`
	Title     string `json:"title"`
	Mode      string `json:"mode"` // "headless" or "window"
}

// SniffM3U8Headless launches an isolated headless Chromium/Edge instance via CDP to observe
// network requests for an .m3u8 playlist. If an anti-bot/CAPTCHA challenge is detected, it stops
// immediately without attempting to solve or bypass the challenge.
func SniffM3U8Headless(ctx context.Context, pageURL string, timeout time.Duration) (SniffedStream, error) {
	if timeout <= 0 {
		timeout = 14 * time.Second
	}
	return sniffM3U8WithCDP(ctx, pageURL, false, timeout)
}

// SniffM3U8InteractiveWindow opens a visible app window backed by CDP network observation so the
// user can complete any verification or click play while the .m3u8 URL and headers are captured
// automatically without manually opening DevTools (F12).
func SniffM3U8InteractiveWindow(ctx context.Context, pageURL string, timeout time.Duration) (SniffedStream, error) {
	if timeout <= 0 {
		timeout = 180 * time.Second
	}
	return sniffM3U8WithCDP(ctx, pageURL, true, timeout)
}

func findChromiumBrowserPath() string {
	candidates := []string{
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files\BraveSoftware\Brave-Browser\Application\brave.exe`,
	}
	if localAppData := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localAppData != "" {
		candidates = append(candidates,
			filepath.Join(localAppData, `Microsoft\Edge\Application\msedge.exe`),
			filepath.Join(localAppData, `Google\Chrome\Application\chrome.exe`),
			filepath.Join(localAppData, `BraveSoftware\Brave-Browser\Application\brave.exe`),
		)
	}
	for _, p := range candidates {
		if p == "" {
			continue
		}
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	for _, bin := range []string{"msedge", "chrome", "chromium", "chromium-browser", "brave"} {
		if found, err := exec.LookPath(bin); err == nil && found != "" {
			return found
		}
	}
	return ""
}

func pickFreeLocalPort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port, nil
}

func isAntiBotChallengeURL(rawURL string) bool {
	lower := strings.ToLower(strings.TrimSpace(rawURL))
	return strings.Contains(lower, "challenges.cloudflare.com") ||
		strings.Contains(lower, "/cdn-cgi/challenge-platform/") ||
		strings.Contains(lower, "google.com/recaptcha") ||
		strings.Contains(lower, "hcaptcha.com/1/api.js") ||
		strings.Contains(lower, "js.hcaptcha.com")
}

func isAntiBotChallengeTitle(title string) bool {
	lower := strings.ToLower(strings.TrimSpace(title))
	return strings.Contains(lower, "just a moment") ||
		strings.Contains(lower, "one moment") ||
		strings.Contains(lower, "attention required") ||
		strings.Contains(lower, "verify you are human") ||
		strings.Contains(lower, "checking your browser") ||
		strings.Contains(lower, "security check") ||
		strings.Contains(lower, "ddos-guard") ||
		strings.Contains(lower, "请稍候") ||
		strings.Contains(lower, "請稍候") ||
		strings.Contains(lower, "しばらくお待ちください")
}

// isRealPageTitle returns true only when a page title represents an actual loaded content document
// rather than an empty/blank placeholder, raw URL, or anti-bot interstitial title.
func isRealPageTitle(title, pageURL string) bool {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" || isAntiBotChallengeTitle(trimmed) {
		return false
	}
	lower := strings.ToLower(trimmed)
	if lower == "about:blank" || lower == "untitled" || lower == "loading..." || lower == "正在加载" || lower == "正在加载..." {
		return false
	}
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return false
	}
	if u, err := url.Parse(strings.TrimSpace(pageURL)); err == nil && u.Host != "" {
		hostAndPath := strings.ToLower(strings.TrimRight(u.Host+u.Path, "/"))
		normTitle := strings.TrimRight(lower, "/")
		if normTitle == strings.ToLower(u.Host) || normTitle == hostAndPath {
			return false
		}
	}
	return true
}

// shouldAttachIframeTarget returns true only for legitimate third-party HTTP(S) iframes,
// strictly excluding anti-bot/CAPTCHA frames, ad networks, and blank/internal frames.
func shouldAttachIframeTarget(targetURL string) bool {
	trimmed := strings.TrimSpace(targetURL)
	if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
		return false
	}
	return !shouldSkipAutoPlayTarget(trimmed)
}

func isSniffableM3U8URL(rawURL string) bool {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" || (!strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://")) {
		return false
	}
	if validateHTTPURL(trimmed) != nil {
		return false
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return false
	}
	lowerPath := strings.ToLower(u.Path)
	lowerQuery := strings.ToLower(u.RawQuery)
	if !strings.HasSuffix(lowerPath, ".m3u8") && !strings.Contains(lowerPath, ".m3u8/") && !strings.Contains(lowerQuery, ".m3u8") {
		return false
	}
	// Ignore tiny preview/ad manifests if explicitly marked.
	lowerFull := strings.ToLower(trimmed)
	if strings.Contains(lowerFull, "/preview/") || strings.Contains(lowerFull, "preview.m3u8") {
		return false
	}
	return true
}

func isPreferredMasterPlaylist(rawURL string) bool {
	lower := strings.ToLower(rawURL)
	return strings.Contains(lower, "playlist.m3u8") ||
		strings.Contains(lower, "master.m3u8") ||
		strings.Contains(lower, "index.m3u8") ||
		strings.Contains(lower, "master.txt")
}

func isHLSMimeType(mimeType string) bool {
	lower := strings.ToLower(strings.TrimSpace(mimeType))
	return strings.Contains(lower, "mpegurl") ||
		strings.Contains(lower, "vnd.apple.mpegurl") ||
		strings.Contains(lower, "x-mpegurl")
}

func shouldSkipAutoPlayTarget(targetURL string) bool {
	lower := strings.ToLower(strings.TrimSpace(targetURL))
	if lower == "" || strings.HasPrefix(lower, "about:") || strings.HasPrefix(lower, "chrome:") || strings.HasPrefix(lower, "edge:") || strings.HasPrefix(lower, "devtools:") {
		return true
	}
	if isAntiBotChallengeURL(lower) {
		return true
	}
	for _, adToken := range []string{
		"doubleclick.net",
		"googlesyndication.com",
		"googletagmanager.com",
		"wheelroot.com",
		"exoclick.com",
		"juicyads.com",
		"popads.net",
		"adsterra.com",
		"trafficjunky",
	} {
		if strings.Contains(lower, adToken) {
			return true
		}
	}
	return false
}

// autoPlayMediaJS safely scrolls to the video player and triggers muted playback via standard
// HTML5/JWPlayer/Plyr/Video.js APIs. It strictly aborts without touching anything if any
// anti-bot/CAPTCHA/Turnstile challenge is present on the page.
const autoPlayMediaJS = `(function() {
  try {
    var title = (document.title || '').toLowerCase();
    if (title.indexOf('just a moment') !== -1 || title.indexOf('one moment') !== -1 ||
        title.indexOf('attention required') !== -1 || title.indexOf('verify you are human') !== -1 ||
        title.indexOf('请稍候') !== -1 || title.indexOf('請稍候') !== -1 ||
        title.indexOf('しばらくお待ちください') !== -1) {
      return 'challenge_present';
    }
    if (document.querySelector('iframe[src*="challenges.cloudflare.com"], iframe[src*="recaptcha"], iframe[src*="hcaptcha"], .cf-turnstile, #challenge-form, #cf-wrapper')) {
      return 'challenge_present';
    }

    // 1. Scroll lazy-loaded player iframe or video container into view.
    var playerFrames = document.querySelectorAll('iframe[src], video');
    for (var i = 0; i < playerFrames.length; i++) {
      var el = playerFrames[i];
      var src = (el.getAttribute('src') || '').toLowerCase();
      if (src.indexOf('challenge') !== -1 || src.indexOf('captcha') !== -1 || src.indexOf('ads') !== -1) {
        continue;
      }
      var rect = el.getBoundingClientRect();
      if (rect.width >= 260 && rect.height >= 150) {
        el.scrollIntoView({ behavior: 'instant', block: 'center' });
        break;
      }
    }

    // 2. Try standard JWPlayer API (used by FastStream / FstStream / StreamWish / TVLogy without triggering ad overlays).
    if (typeof window.jwplayer === 'function') {
      try {
        var jw = window.jwplayer();
        if (jw && typeof jw.play === 'function') {
          if (typeof jw.setMute === 'function') jw.setMute(true);
          jw.play(true);
          return 'jwplayer_play';
        }
      } catch (e) {}
    }

    // 3. Try Plyr / global player instance.
    if (window.player && typeof window.player.play === 'function') {
      try {
        window.player.muted = true;
        window.player.play();
        return 'window_player_play';
      } catch (e) {}
    }

    // 4. Trigger muted HTML5 <video> playback directly.
    var videos = document.querySelectorAll('video');
    for (var v = 0; v < videos.length; v++) {
      try {
        videos[v].muted = true;
        var p = videos[v].play();
        if (p && typeof p.catch === 'function') p.catch(function(){});
        return 'html5_video_play';
      } catch (e) {}
    }

    // 5. Click well-known open-source player play buttons (strictly excluding ad/captcha nodes).
    var selectors = [
      '.jw-icon-display',
      '.jw-display-icon-container',
      '.vjs-big-play-button',
      '.plyr__control--overlaid',
      '.dplayer-play-icon',
      '.art-icon-state',
      'button.play-btn'
    ];
    for (var s = 0; s < selectors.length; s++) {
      var btn = document.querySelector(selectors[s]);
      if (!btn) continue;
      var cls = String(btn.className || '').toLowerCase();
      if (cls.indexOf('ad') !== -1 || cls.indexOf('captcha') !== -1 || cls.indexOf('turnstile') !== -1) continue;
      var r = btn.getBoundingClientRect();
      if (r.width > 0 && r.height > 0) {
        btn.click();
        return 'player_button_click:' + selectors[s];
      }
    }

    // 6. On server-list pages (e.g. SupJav) with no loaded player iframe yet, select the first HLS-friendly server button once.
    if (!window.__omniServerClicked) {
      var servers = document.querySelectorAll('.btn-server');
      if (servers.length > 0) {
        var hasLoadedIframe = false;
        var iframes = document.querySelectorAll('iframe');
        for (var k = 0; k < iframes.length; k++) {
          var isrc = (iframes[k].getAttribute('src') || '').toLowerCase();
          if (isrc.indexOf('http') === 0 && isrc.indexOf('challenge') === -1 && isrc.indexOf('ads') === -1) {
            var ir = iframes[k].getBoundingClientRect();
            if (ir.width >= 260 && ir.height >= 150) {
              hasLoadedIframe = true;
              break;
            }
          }
        }
        if (!hasLoadedIframe) {
          var chosen = servers[0];
          for (var j = 0; j < servers.length; j++) {
            var txt = (servers[j].textContent || '').trim().toUpperCase();
            if (txt === 'FST' || txt === 'TV' || txt === 'SW' || txt === 'VOE') {
              chosen = servers[j];
              break;
            }
          }
          window.__omniServerClicked = true;
          chosen.scrollIntoView({ behavior: 'instant', block: 'center' });
          chosen.click();
          return 'server_button_click';
        }
      }
    }

    return 'noop';
  } catch (err) {
    return 'err';
  }
})()`

func isSniffableHLSResponse(respURL, mimeType string) bool {
	if isSniffableM3U8URL(respURL) {
		return true
	}
	if !isHLSMimeType(mimeType) {
		return false
	}
	trimmed := strings.TrimSpace(respURL)
	if trimmed == "" || (!strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://")) {
		return false
	}
	if validateHTTPURL(trimmed) != nil {
		return false
	}
	lowerFull := strings.ToLower(trimmed)
	if strings.Contains(lowerFull, "/preview/") || strings.Contains(lowerFull, "preview.") {
		return false
	}
	return true
}

func cleanSniffedTitle(pageTitle, pageURL string) string {
	title := strings.TrimSpace(pageTitle)
	for _, suffix := range []string{
		" - MissAV", " | MissAV", " - SupJav", " | SupJav",
		" - 高清在线看", " - Free JAV", " - Watch",
	} {
		if idx := strings.Index(title, suffix); idx > 0 {
			title = strings.TrimSpace(title[:idx])
		}
	}
	if title == "" || isAntiBotChallengeTitle(title) {
		platform := detectPlatform(pageURL)
		code := codeNameFromURL(pageURL, strings.ToUpper(platform))
		switch platform {
		case "missav":
			return "MissAV_" + code
		case "supjav":
			return "SupJav_" + code
		default:
			return code
		}
	}
	return sanitizeFilename(title)
}

func buildDecoratedSniffedURL(rawStreamURL, referer, origin, title string) string {
	cleanStream := strings.TrimSpace(rawStreamURL)
	if idx := strings.Index(cleanStream, "#"); idx >= 0 {
		cleanStream = cleanStream[:idx]
	}
	var parts []string
	if !strings.Contains(strings.ToLower(cleanStream), ".m3u8") {
		parts = append(parts, fragmentHLSKey+"=1")
	}
	if strings.TrimSpace(referer) != "" && validateHTTPURL(referer) == nil {
		parts = append(parts, fragmentRefererKey+"="+url.QueryEscape(strings.TrimSpace(referer)))
	}
	cleanOrigin := originFromURL(origin)
	if cleanOrigin == "" {
		cleanOrigin = originFromURL(referer)
	}
	if cleanOrigin != "" {
		parts = append(parts, fragmentOriginKey+"="+url.QueryEscape(cleanOrigin))
	}
	if cleanTitle := sanitizeFilename(strings.TrimSpace(title)); cleanTitle != "" {
		parts = append(parts, fragmentTitleKey+"="+url.QueryEscape(cleanTitle))
	}
	if len(parts) == 0 {
		return cleanStream
	}
	return cleanStream + "#" + strings.Join(parts, "&")
}

func sniffM3U8WithCDP(parentCtx context.Context, pageURL string, interactive bool, timeout time.Duration) (SniffedStream, error) {
	if err := validateHTTPURL(pageURL); err != nil {
		return SniffedStream{}, fmt.Errorf("invalid URL: %w", err)
	}
	browserPath := findChromiumBrowserPath()
	if browserPath == "" {
		return SniffedStream{}, fmt.Errorf("未检测到 Microsoft Edge 或 Chrome 浏览器，无法启用自动抓流")
	}

	port, err := pickFreeLocalPort()
	if err != nil {
		return SniffedStream{}, fmt.Errorf("分配本地调试端口失败: %w", err)
	}

	profileDir, cleanupProfile, err := prepareCDPProfileDir(interactive)
	if err != nil {
		return SniffedStream{}, fmt.Errorf("创建临时浏览器目录失败: %w", err)
	}
	defer cleanupProfile()

	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	defer cancel()

	args := []string{
		fmt.Sprintf("--remote-debugging-port=%d", port),
		"--remote-allow-origins=*",
		"--user-data-dir=" + profileDir,
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-background-networking",
		"--disable-sync",
		"--disable-translate",
		"--autoplay-policy=no-user-gesture-required",
	}

	if parsed, parseErr := url.Parse(pageURL); parseErr == nil {
		if proxyURL, _ := GetSystemProxyURL(parsed); proxyURL != nil {
			args = append(args, "--proxy-server="+proxyURL.String())
		}
	}

	if interactive {
		args = append(args,
			"--window-size=1120,760",
			"--app="+pageURL,
		)
	} else {
		args = append(args,
			"--headless=new",
			"--disable-gpu",
			"--mute-audio",
			pageURL,
		)
	}

	cmd := exec.CommandContext(ctx, browserPath, args...)
	if !interactive {
		hideCmdWindow(cmd)
	} else {
		// Still ensure process tree teardown when context is canceled.
		cmd.WaitDelay = 2 * time.Second
		cmd.Cancel = func() error {
			if cmd.Process == nil {
				return nil
			}
			killCmd := exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprintf("%d", cmd.Process.Pid))
			hideCmdWindow(killCmd)
			if err := killCmd.Run(); err != nil {
				return cmd.Process.Kill()
			}
			return nil
		}
	}

	if err := cmd.Start(); err != nil {
		return SniffedStream{}, fmt.Errorf("启动自动抓流浏览器失败: %w", err)
	}

	procDone := make(chan error, 1)
	go func() {
		procDone <- cmd.Wait()
	}()
	defer func() {
		cancel()
		select {
		case <-procDone:
		case <-time.After(3 * time.Second):
		}
	}()

	wsURL, err := waitForCDPWebSocket(ctx, port, procDone)
	if err != nil {
		return SniffedStream{}, err
	}

	ws, err := dialCDPWebSocket(ctx, wsURL)
	if err != nil {
		return SniffedStream{}, fmt.Errorf("连接浏览器 CDP 监听通道失败: %w", err)
	}
	defer ws.Close()

	// Ensure context cancellation unblocks WebSocket ReadMessage immediately.
	watchDone := make(chan struct{})
	defer close(watchDone)
	go func() {
		select {
		case <-ctx.Done():
			_ = ws.Close()
		case <-procDone:
			cancel()
			_ = ws.Close()
		case <-watchDone:
		}
	}()

	return observeCDPForM3U8(ctx, ws, pageURL, interactive)
}

func prepareCDPProfileDir(_ bool) (string, func(), error) {
	if cacheDir, err := os.UserCacheDir(); err == nil && strings.TrimSpace(cacheDir) != "" {
		dir := filepath.Join(cacheDir, "OmniVideoRip", "cdp-browser-profile")
		if mkErr := os.MkdirAll(dir, 0755); mkErr == nil {
			// Guard the persistent profile with a lock file so concurrent sniffer calls never collide.
			lockPath := filepath.Join(dir, ".omnivideorip.lock")
			if info, statErr := os.Stat(lockPath); statErr == nil && time.Since(info.ModTime()) > 10*time.Minute {
				_ = os.Remove(lockPath)
			}
			if f, openErr := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600); openErr == nil {
				_ = f.Close()
				return dir, func() { _ = os.Remove(lockPath) }, nil
			}
		}
	}
	tmpDir, err := os.MkdirTemp("", "omnivideorip-cdp-*")
	if err != nil {
		return "", func() {}, err
	}
	return tmpDir, func() {
		// Brief retry on Windows while Edge releases profile file handles.
		for i := 0; i < 6; i++ {
			if os.RemoveAll(tmpDir) == nil {
				return
			}
			time.Sleep(150 * time.Millisecond)
		}
	}, nil
}

type cdpTargetInfo struct {
	ID                   string `json:"id"`
	Type                 string `json:"type"`
	Title                string `json:"title"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

type cdpVersionInfo struct {
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

// waitForCDPWebSocket prefers the browser-level CDP endpoint so nested cross-origin iframes
// (e.g. SupJav -> player relay -> stream host) and newly opened tabs are all observed recursively.
func waitForCDPWebSocket(ctx context.Context, port int, procDone <-chan error) (string, error) {
	versionURL := fmt.Sprintf("http://127.0.0.1:%d/json/version", port)
	listURL := fmt.Sprintf("http://127.0.0.1:%d/json/list", port)
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(10 * time.Second)

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case err := <-procDone:
			if err != nil {
				return "", fmt.Errorf("抓流浏览器提前退出: %w", err)
			}
			return "", fmt.Errorf("抓流浏览器窗口已关闭")
		default:
		}

		// Prefer browser-level target to observe all pages, tabs, and nested OOPIFs.
		vReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, versionURL, nil)
		if vResp, err := client.Do(vReq); err == nil {
			vBody, readErr := io.ReadAll(io.LimitReader(vResp.Body, 128*1024))
			vResp.Body.Close()
			if readErr == nil && vResp.StatusCode == http.StatusOK {
				var ver cdpVersionInfo
				if json.Unmarshal(vBody, &ver) == nil && ver.WebSocketDebuggerURL != "" {
					return ver.WebSocketDebuggerURL, nil
				}
			}
		}

		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, listURL, nil)
		resp, err := client.Do(req)
		if err == nil {
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
			resp.Body.Close()
			if readErr == nil && resp.StatusCode == http.StatusOK {
				var targets []cdpTargetInfo
				if json.Unmarshal(body, &targets) == nil {
					for _, t := range targets {
						if t.Type == "page" && t.WebSocketDebuggerURL != "" {
							return t.WebSocketDebuggerURL, nil
						}
					}
				}
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	return "", fmt.Errorf("等待浏览器调试端口就绪超时")
}

type cdpEnvelope struct {
	ID        int             `json:"id,omitempty"`
	SessionID string          `json:"sessionId,omitempty"`
	Method    string          `json:"method,omitempty"`
	Params    json.RawMessage `json:"params,omitempty"`
	Result    json.RawMessage `json:"result,omitempty"`
}

func observeCDPForM3U8(ctx context.Context, ws *cdpWSConn, pageURL string, interactive bool) (SniffedStream, error) {
	var writeMu sync.Mutex
	nextID := 1
	sendCmd := func(sessionID, method string, params map[string]interface{}) (int, error) {
		writeMu.Lock()
		defer writeMu.Unlock()
		id := nextID
		nextID++
		payload := map[string]interface{}{
			"id":     id,
			"method": method,
		}
		if sessionID != "" {
			payload["sessionId"] = sessionID
		}
		if params != nil {
			payload["params"] = params
		}
		raw, err := json.Marshal(payload)
		if err != nil {
			return 0, err
		}
		return id, ws.WriteText(raw)
	}

	// Passively discover pages and cross-origin OOPIFs without root Target.setAutoAttach so
	// anti-bot/Turnstile iframes (challenges.cloudflare.com) are NEVER attached or touched by CDP.
	targetFilter := []map[string]interface{}{
		{"type": "page"},
		{"type": "iframe"},
	}
	if _, err := sendCmd("", "Target.setDiscoverTargets", map[string]interface{}{
		"discover": true,
		"filter":   targetFilter,
	}); err != nil {
		return SniffedStream{}, err
	}
	getTargetsCmdID, _ := sendCmd("", "Target.getTargets", map[string]interface{}{
		"filter": targetFilter,
	})
	// Also enable Network on root for page-level fallback / mock CDP connections (ignored by browser target).
	_, _ = sendCmd("", "Network.enable", map[string]interface{}{})

	modeStr := "headless"
	if interactive {
		modeStr = "window"
	}

	type trackedReqMeta struct {
		Referer     string
		Origin      string
		DocumentURL string
	}

	const challengeCooldown = 2500 * time.Millisecond

	var (
		stateMu          sync.Mutex
		capturedTitle    string
		pageHasRealTitle bool
		lastChallengeAt  time.Time
		attachedTargets  = make(map[string]bool)
		challengeTargets = make(map[string]bool)
		pendingIframes   = make(map[string]string)
		targetToSession  = make(map[string]string)
		sessionURLs      = make(map[string]string)
		sessionTypes     = make(map[string]string)
		autoPlayCounts   = make(map[string]int)
		trackedReqs      = make(map[string]trackedReqMeta)
		fallbackStream   *SniffedStream
		fallbackTimer    *time.Timer
		fallbackReady    = make(chan struct{}, 1)
	)
	stopFallbackTimer := func() {
		if fallbackTimer != nil {
			fallbackTimer.Stop()
		}
	}
	defer stopFallbackTimer()

	isChallengeBlockingLocked := func() bool {
		if len(challengeTargets) > 0 {
			return true
		}
		if !lastChallengeAt.IsZero() && time.Since(lastChallengeAt) < challengeCooldown {
			return true
		}
		return false
	}

	canEvaluateAutoPlayLocked := func(sessionID string) bool {
		if isChallengeBlockingLocked() || !pageHasRealTitle {
			return false
		}
		targetURL := sessionURLs[sessionID]
		if targetURL == "" || shouldSkipAutoPlayTarget(targetURL) {
			return false
		}
		return true
	}

	// Never send Runtime.evaluate while any anti-bot/Turnstile challenge is active or before a real
	// content page title is observed; re-check live state right before firing to avoid race windows.
	scheduleAutoPlay := func(sessionID string, delay time.Duration) {
		stateMu.Lock()
		if autoPlayCounts[sessionID] >= 3 {
			stateMu.Unlock()
			return
		}
		targetURL := sessionURLs[sessionID]
		if targetURL != "" && shouldSkipAutoPlayTarget(targetURL) {
			stateMu.Unlock()
			return
		}
		autoPlayCounts[sessionID]++
		stateMu.Unlock()

		go func() {
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				stateMu.Lock()
				allowed := canEvaluateAutoPlayLocked(sessionID)
				stateMu.Unlock()
				if !allowed {
					return
				}
				_, _ = sendCmd(sessionID, "Runtime.evaluate", map[string]interface{}{
					"expression":    autoPlayMediaJS,
					"userGesture":   true,
					"returnByValue": true,
				})
			}
		}()
	}

	attachPendingSafeIframes := func() {
		stateMu.Lock()
		if isChallengeBlockingLocked() || !pageHasRealTitle {
			stateMu.Unlock()
			return
		}
		var toAttach []string
		for tid, turl := range pendingIframes {
			if !attachedTargets[tid] && shouldAttachIframeTarget(turl) {
				attachedTargets[tid] = true
				toAttach = append(toAttach, tid)
			}
			delete(pendingIframes, tid)
		}
		stateMu.Unlock()
		for _, tid := range toAttach {
			_, _ = sendCmd("", "Target.attachToTarget", map[string]interface{}{
				"targetId": tid,
				"flatten":  true,
			})
		}
	}

	handleDiscoveredTarget := func(targetID, targetType, title, targetURL string, alreadyAttached bool) error {
		if isAntiBotChallengeURL(targetURL) {
			if !interactive {
				return fmt.Errorf("CLOUDFLARE_CHALLENGE_DETECTED: 检测到站点开启了人机验证，无法后台静默抓取，请使用可见窗口手动完成验证后自动抓流")
			}
			var detachSID string
			stateMu.Lock()
			if targetID != "" {
				challengeTargets[targetID] = true
				delete(pendingIframes, targetID)
				if sid := targetToSession[targetID]; sid != "" {
					detachSID = sid
					delete(targetToSession, targetID)
					delete(sessionURLs, sid)
					delete(sessionTypes, sid)
				}
			}
			lastChallengeAt = time.Now()
			stateMu.Unlock()
			if detachSID != "" {
				_, _ = sendCmd("", "Target.detachFromTarget", map[string]interface{}{
					"sessionId": detachSID,
				})
			}
			return nil
		}

		if targetType == "page" && strings.TrimSpace(title) != "" {
			if isAntiBotChallengeTitle(title) {
				if !interactive {
					return fmt.Errorf("CLOUDFLARE_CHALLENGE_DETECTED: 检测到站点开启了人机验证（%s），无法后台静默抓取，请使用可见窗口手动完成验证后自动抓流", strings.TrimSpace(title))
				}
				stateMu.Lock()
				pageHasRealTitle = false
				lastChallengeAt = time.Now()
				stateMu.Unlock()
			} else if isRealPageTitle(title, targetURL) {
				var pageSID string
				stateMu.Lock()
				capturedTitle = title
				wasReal := pageHasRealTitle
				pageHasRealTitle = true
				if targetID != "" {
					pageSID = targetToSession[targetID]
				}
				stateMu.Unlock()
				attachPendingSafeIframes()
				// On pages that don't auto-play after loading (e.g. SupJav), schedule a delayed check
				// after any challenge cooldown so auto-playing sites (e.g. MissAV) capture cleanly with zero JS.
				if !wasReal && pageSID != "" {
					scheduleAutoPlay(pageSID, 2800*time.Millisecond)
				}
			}
		}

		if targetID == "" {
			return nil
		}

		stateMu.Lock()
		if sid := targetToSession[targetID]; sid != "" && targetURL != "" {
			sessionURLs[sid] = targetURL
		}
		if alreadyAttached || attachedTargets[targetID] {
			stateMu.Unlock()
			return nil
		}

		switch targetType {
		case "page":
			lowerURL := strings.ToLower(strings.TrimSpace(targetURL))
			if strings.HasPrefix(lowerURL, "edge://") || strings.HasPrefix(lowerURL, "chrome://") ||
				strings.HasPrefix(lowerURL, "chrome-extension://") || strings.HasPrefix(lowerURL, "devtools://") {
				stateMu.Unlock()
				return nil
			}
			attachedTargets[targetID] = true
			stateMu.Unlock()
			_, _ = sendCmd("", "Target.attachToTarget", map[string]interface{}{
				"targetId": targetID,
				"flatten":  true,
			})
		case "iframe":
			if !shouldAttachIframeTarget(targetURL) {
				stateMu.Unlock()
				return nil
			}
			if isChallengeBlockingLocked() {
				pendingIframes[targetID] = targetURL
				stateMu.Unlock()
				return nil
			}
			attachedTargets[targetID] = true
			stateMu.Unlock()
			_, _ = sendCmd("", "Target.attachToTarget", map[string]interface{}{
				"targetId": targetID,
				"flatten":  true,
			})
		default:
			stateMu.Unlock()
		}
		return nil
	}

	emitCandidateStream := func(reqURL, ref, orig, docURL string) (SniffedStream, bool) {
		if ref == "" {
			if strings.HasPrefix(docURL, "http") {
				ref = docURL
			} else {
				ref = pageURL
			}
		}
		if orig == "" {
			orig = originFromURL(ref)
		}
		stateMu.Lock()
		currentTitle := capturedTitle
		stateMu.Unlock()
		title := cleanSniffedTitle(currentTitle, pageURL)
		stream := SniffedStream{
			StreamURL: buildDecoratedSniffedURL(reqURL, ref, orig, title),
			RawURL:    reqURL,
			Referer:   ref,
			Origin:    orig,
			Title:     title,
			Mode:      modeStr,
		}
		if isPreferredMasterPlaylist(reqURL) {
			return stream, true
		}
		// Variant or non-.m3u8 HLS playlist detected; wait briefly in case a master playlist arrives right after.
		if fallbackStream == nil {
			copied := stream
			fallbackStream = &copied
			fallbackTimer = time.AfterFunc(450*time.Millisecond, func() {
				select {
				case fallbackReady <- struct{}{}:
				default:
				}
			})
		}
		return SniffedStream{}, false
	}

	msgCh := make(chan []byte, 64)
	errCh := make(chan error, 1)
	go func() {
		for {
			msg, err := ws.ReadMessage()
			if err != nil {
				errCh <- err
				return
			}
			select {
			case msgCh <- msg:
			case <-ctx.Done():
				return
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			if fallbackStream != nil {
				return *fallbackStream, nil
			}
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				if interactive {
					return SniffedStream{}, fmt.Errorf("自动抓流超时：尚未检测到视频播放流，请向下滚动页面点击播放按钮或切换播放线路后重试")
				}
				return SniffedStream{}, fmt.Errorf("后台静默抓流超时：未检测到自动加载的 .m3u8 播放流")
			}
			return SniffedStream{}, fmt.Errorf("已取消自动抓流")

		case <-fallbackReady:
			if fallbackStream != nil {
				return *fallbackStream, nil
			}

		case readErr := <-errCh:
			if fallbackStream != nil {
				return *fallbackStream, nil
			}
			if ctx.Err() != nil {
				return SniffedStream{}, fmt.Errorf("已取消自动抓流")
			}
			return SniffedStream{}, fmt.Errorf("抓流窗口已关闭或连接断开: %w", readErr)

		case rawMsg := <-msgCh:
			var env cdpEnvelope
			if json.Unmarshal(rawMsg, &env) != nil {
				continue
			}

			if env.ID != 0 && env.ID == getTargetsCmdID && len(env.Result) > 0 {
				var targetList struct {
					TargetInfos []struct {
						TargetID string `json:"targetId"`
						Type     string `json:"type"`
						Title    string `json:"title"`
						URL      string `json:"url"`
						Attached bool   `json:"attached"`
					} `json:"targetInfos"`
				}
				if json.Unmarshal(env.Result, &targetList) == nil {
					for _, ti := range targetList.TargetInfos {
						if err := handleDiscoveredTarget(ti.TargetID, ti.Type, ti.Title, ti.URL, ti.Attached); err != nil {
							return SniffedStream{}, err
						}
					}
				}
				continue
			}

			switch env.Method {
			case "Target.targetCreated", "Target.targetInfoChanged":
				var ev struct {
					TargetInfo struct {
						TargetID string `json:"targetId"`
						Type     string `json:"type"`
						Title    string `json:"title"`
						URL      string `json:"url"`
						Attached bool   `json:"attached"`
					} `json:"targetInfo"`
				}
				if json.Unmarshal(env.Params, &ev) == nil {
					if err := handleDiscoveredTarget(ev.TargetInfo.TargetID, ev.TargetInfo.Type, ev.TargetInfo.Title, ev.TargetInfo.URL, ev.TargetInfo.Attached); err != nil {
						return SniffedStream{}, err
					}
				}

			case "Target.targetDestroyed":
				var destroyed struct {
					TargetID string `json:"targetId"`
				}
				if json.Unmarshal(env.Params, &destroyed) == nil && destroyed.TargetID != "" {
					stateMu.Lock()
					wasChallenge := challengeTargets[destroyed.TargetID]
					delete(challengeTargets, destroyed.TargetID)
					delete(attachedTargets, destroyed.TargetID)
					delete(pendingIframes, destroyed.TargetID)
					if sid := targetToSession[destroyed.TargetID]; sid != "" {
						delete(targetToSession, destroyed.TargetID)
						delete(sessionURLs, sid)
						delete(sessionTypes, sid)
					}
					stateMu.Unlock()
					if wasChallenge {
						attachPendingSafeIframes()
					}
				}

			case "Target.attachedToTarget":
				var attached struct {
					SessionID  string `json:"sessionId"`
					TargetInfo struct {
						TargetID string `json:"targetId"`
						Type     string `json:"type"`
						Title    string `json:"title"`
						URL      string `json:"url"`
					} `json:"targetInfo"`
				}
				if json.Unmarshal(env.Params, &attached) == nil && attached.SessionID != "" {
					if isAntiBotChallengeURL(attached.TargetInfo.URL) {
						if !interactive {
							return SniffedStream{}, fmt.Errorf("CLOUDFLARE_CHALLENGE_DETECTED: 检测到站点开启了人机验证，无法后台静默抓取，请使用可见窗口手动完成验证后自动抓流")
						}
						stateMu.Lock()
						if attached.TargetInfo.TargetID != "" {
							challengeTargets[attached.TargetInfo.TargetID] = true
						}
						lastChallengeAt = time.Now()
						stateMu.Unlock()
						// Immediately detach without enabling any CDP domain inside anti-bot frames.
						_, _ = sendCmd("", "Target.detachFromTarget", map[string]interface{}{
							"sessionId": attached.SessionID,
						})
						continue
					}

					stateMu.Lock()
					if attached.TargetInfo.TargetID != "" {
						attachedTargets[attached.TargetInfo.TargetID] = true
						targetToSession[attached.TargetInfo.TargetID] = attached.SessionID
					}
					sessionURLs[attached.SessionID] = attached.TargetInfo.URL
					sessionTypes[attached.SessionID] = attached.TargetInfo.Type
					blocking := isChallengeBlockingLocked()
					stateMu.Unlock()

					// Main pages only enable passive Network observation (no Page.enable, no Target.setAutoAttach)
					// so Cloudflare Turnstile challenges run with zero CDP/Runtime interference.
					_, _ = sendCmd(attached.SessionID, "Network.enable", map[string]interface{}{})

					if attached.TargetInfo.Type == "iframe" && shouldAttachIframeTarget(attached.TargetInfo.URL) {
						_, _ = sendCmd(attached.SessionID, "Page.enable", map[string]interface{}{})
						if !blocking {
							_, _ = sendCmd(attached.SessionID, "Target.setAutoAttach", map[string]interface{}{
								"autoAttach":             true,
								"waitForDebuggerOnStart": false,
								"flatten":                true,
							})
							scheduleAutoPlay(attached.SessionID, 1500*time.Millisecond)
						}
					} else if attached.TargetInfo.Type == "page" && strings.TrimSpace(attached.TargetInfo.Title) != "" {
						if isAntiBotChallengeTitle(attached.TargetInfo.Title) {
							if !interactive {
								return SniffedStream{}, fmt.Errorf("CLOUDFLARE_CHALLENGE_DETECTED: 检测到站点开启了人机验证（%s），无法后台静默抓取，请使用可见窗口手动完成验证后自动抓流", strings.TrimSpace(attached.TargetInfo.Title))
							}
							stateMu.Lock()
							pageHasRealTitle = false
							lastChallengeAt = time.Now()
							stateMu.Unlock()
						} else if isRealPageTitle(attached.TargetInfo.Title, attached.TargetInfo.URL) {
							stateMu.Lock()
							capturedTitle = attached.TargetInfo.Title
							pageHasRealTitle = true
							stateMu.Unlock()
							attachPendingSafeIframes()
							scheduleAutoPlay(attached.SessionID, 2800*time.Millisecond)
						}
					}
				}

			case "Page.loadEventFired":
				// Only iframes enable Page.loadEventFired; still strictly gated by canEvaluateAutoPlayLocked.
				scheduleAutoPlay(env.SessionID, 1200*time.Millisecond)

			case "Network.requestWillBeSent":
				var reqEvent struct {
					RequestID   string `json:"requestId"`
					DocumentURL string `json:"documentURL"`
					Request     struct {
						URL     string            `json:"url"`
						Headers map[string]string `json:"headers"`
					} `json:"request"`
				}
				if json.Unmarshal(env.Params, &reqEvent) != nil {
					continue
				}
				reqURL := strings.TrimSpace(reqEvent.Request.URL)
				if isAntiBotChallengeURL(reqURL) {
					if !interactive {
						return SniffedStream{}, fmt.Errorf("CLOUDFLARE_CHALLENGE_DETECTED: 检测到站点开启了人机验证，无法后台静默抓取，请使用可见窗口手动完成验证后自动抓流")
					}
					stateMu.Lock()
					lastChallengeAt = time.Now()
					stateMu.Unlock()
				}
				ref := headerCaseInsensitive(reqEvent.Request.Headers, "Referer")
				orig := headerCaseInsensitive(reqEvent.Request.Headers, "Origin")
				if reqEvent.RequestID != "" {
					if len(trackedReqs) > 600 {
						trackedReqs = make(map[string]trackedReqMeta)
					}
					trackedReqs[env.SessionID+":"+reqEvent.RequestID] = trackedReqMeta{
						Referer:     ref,
						Origin:      orig,
						DocumentURL: reqEvent.DocumentURL,
					}
				}
				if !isSniffableM3U8URL(reqURL) {
					continue
				}
				if stream, ready := emitCandidateStream(reqURL, ref, orig, reqEvent.DocumentURL); ready {
					return stream, nil
				}

			case "Network.responseReceived":
				var respEvent struct {
					RequestID string `json:"requestId"`
					Response  struct {
						URL      string            `json:"url"`
						Status   int               `json:"status"`
						MimeType string            `json:"mimeType"`
						Headers  map[string]string `json:"headers"`
					} `json:"response"`
				}
				if json.Unmarshal(env.Params, &respEvent) != nil {
					continue
				}
				if respEvent.Response.Status >= 400 {
					continue
				}
				mimeType := respEvent.Response.MimeType
				if mimeType == "" {
					mimeType = headerCaseInsensitive(respEvent.Response.Headers, "Content-Type")
				}
				respURL := strings.TrimSpace(respEvent.Response.URL)
				if !isSniffableHLSResponse(respURL, mimeType) {
					continue
				}
				meta := trackedReqs[env.SessionID+":"+respEvent.RequestID]
				if stream, ready := emitCandidateStream(respURL, meta.Referer, meta.Origin, meta.DocumentURL); ready {
					return stream, nil
				}
			}
		}
	}
}

func headerCaseInsensitive(headers map[string]string, name string) string {
	for k, v := range headers {
		if strings.EqualFold(k, name) {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// cdpWSConn is a minimal RFC 6455 WebSocket client used solely for local 127.0.0.1 CDP connections.
type cdpWSConn struct {
	conn net.Conn
	br   *bufio.Reader
	mu   sync.Mutex
}

func dialCDPWebSocket(ctx context.Context, rawWSURL string) (*cdpWSConn, error) {
	u, err := url.Parse(rawWSURL)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "ws" {
		return nil, fmt.Errorf("unsupported CDP scheme: %s", u.Scheme)
	}
	host := u.Hostname()
	if host != "127.0.0.1" && host != "localhost" {
		return nil, fmt.Errorf("refusing non-loopback CDP host: %s", host)
	}

	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", u.Host)
	if err != nil {
		return nil, err
	}

	keyBytes := make([]byte, 16)
	_, _ = rand.Read(keyBytes)
	wsKey := base64.StdEncoding.EncodeToString(keyBytes)

	reqURI := u.RequestURI()
	if reqURI == "" {
		reqURI = "/"
	}
	handshake := fmt.Sprintf(
		"GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		reqURI, u.Host, wsKey,
	)
	if _, err := conn.Write([]byte(handshake)); err != nil {
		_ = conn.Close()
		return nil, err
	}

	br := bufio.NewReaderSize(conn, 64*1024)
	statusLine, err := br.ReadString('\n')
	if err != nil || !strings.Contains(statusLine, "101") {
		_ = conn.Close()
		return nil, fmt.Errorf("websocket upgrade failed: %q (%v)", strings.TrimSpace(statusLine), err)
	}

	expectedAccept := computeWSAccept(wsKey)
	gotAccept := ""
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			_ = conn.Close()
			return nil, err
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			break
		}
		if idx := strings.IndexByte(trimmed, ':'); idx > 0 {
			if strings.EqualFold(strings.TrimSpace(trimmed[:idx]), "Sec-WebSocket-Accept") {
				gotAccept = strings.TrimSpace(trimmed[idx+1:])
			}
		}
	}
	if gotAccept != "" && gotAccept != expectedAccept {
		_ = conn.Close()
		return nil, fmt.Errorf("invalid Sec-WebSocket-Accept header")
	}

	return &cdpWSConn{conn: conn, br: br}, nil
}

func computeWSAccept(key string) string {
	h := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	return base64.StdEncoding.EncodeToString(h[:])
}

func (c *cdpWSConn) Close() error {
	return c.conn.Close()
}

func (c *cdpWSConn) WriteText(payload []byte) error {
	return c.writeFrame(0x1, payload)
}

func (c *cdpWSConn) writeFrame(opcode byte, payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var header []byte
	header = append(header, 0x80|opcode)
	n := len(payload)
	switch {
	case n < 126:
		header = append(header, 0x80|byte(n))
	case n <= 65535:
		header = append(header, 0x80|126, byte(n>>8), byte(n))
	default:
		var lenBuf [8]byte
		binary.BigEndian.PutUint64(lenBuf[:], uint64(n))
		header = append(header, 0x80|127)
		header = append(header, lenBuf[:]...)
	}

	var maskKey [4]byte
	_, _ = rand.Read(maskKey[:])
	header = append(header, maskKey[:]...)

	masked := make([]byte, n)
	for i := 0; i < n; i++ {
		masked[i] = payload[i] ^ maskKey[i%4]
	}
	if _, err := c.conn.Write(header); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.conn.Write(masked); err != nil {
			return err
		}
	}
	return nil
}

func (c *cdpWSConn) ReadMessage() ([]byte, error) {
	var assembled []byte
	for {
		var hdr [2]byte
		if _, err := io.ReadFull(c.br, hdr[:]); err != nil {
			return nil, err
		}
		fin := (hdr[0] & 0x80) != 0
		opcode := hdr[0] & 0x0F
		masked := (hdr[1] & 0x80) != 0
		length := uint64(hdr[1] & 0x7F)

		switch length {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(c.br, ext[:]); err != nil {
				return nil, err
			}
			length = uint64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(c.br, ext[:]); err != nil {
				return nil, err
			}
			length = binary.BigEndian.Uint64(ext[:])
		}
		if length > 16<<20 {
			return nil, fmt.Errorf("CDP message exceeds 16MB limit")
		}

		var maskKey [4]byte
		if masked {
			if _, err := io.ReadFull(c.br, maskKey[:]); err != nil {
				return nil, err
			}
		}

		payload := make([]byte, length)
		if length > 0 {
			if _, err := io.ReadFull(c.br, payload); err != nil {
				return nil, err
			}
			if masked {
				for i := uint64(0); i < length; i++ {
					payload[i] ^= maskKey[i%4]
				}
			}
		}

		switch opcode {
		case 0x8: // Close
			return nil, io.EOF
		case 0x9: // Ping
			_ = c.writeFrame(0xA, payload)
			continue
		case 0xA: // Pong
			continue
		case 0x1, 0x2, 0x0:
			assembled = append(assembled, payload...)
			if fin {
				return assembled, nil
			}
		}
	}
}
