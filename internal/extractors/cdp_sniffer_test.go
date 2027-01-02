package extractors

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCDPSnifferURLAndChallengeGuards(t *testing.T) {
	if !isSniffableM3U8URL("https://c.surrit.com/abc/playlist.m3u8") {
		t.Fatalf("expected playlist.m3u8 to be sniffable")
	}
	if !isSniffableM3U8URL("https://cdn.example.com/hls/720p/video.m3u8?token=123") {
		t.Fatalf("expected query-bearing video.m3u8 to be sniffable")
	}
	if isSniffableM3U8URL("https://cdn.example.com/preview/preview.m3u8") {
		t.Fatalf("expected preview.m3u8 to be ignored")
	}
	if isSniffableM3U8URL("http://127.0.0.1/test.m3u8") {
		t.Fatalf("expected loopback URL to be rejected")
	}

	if !isAntiBotChallengeURL("https://challenges.cloudflare.com/turnstile/v0/api.js") {
		t.Fatalf("expected cloudflare turnstile URL to be detected as anti-bot challenge")
	}
	if !isAntiBotChallengeTitle("Just a moment...") || !isAntiBotChallengeTitle("请稍候...") || !isAntiBotChallengeTitle("請稍候...") {
		t.Fatalf("expected localized Cloudflare interstitial titles to be detected")
	}
	if isRealPageTitle("", "https://missav.live/ja/waaa-722") ||
		isRealPageTitle("about:blank", "https://missav.live/ja/waaa-722") ||
		isRealPageTitle("missav.live/ja/waaa-722", "https://missav.live/ja/waaa-722") ||
		isRealPageTitle("请稍候...", "https://missav.live/ja/waaa-722") {
		t.Fatalf("placeholder and challenge titles must not be treated as real content page titles")
	}
	if !isRealPageTitle("WAAA-722 标题 - MissAV", "https://missav.live/ja/waaa-722") {
		t.Fatalf("expected real video page title to pass isRealPageTitle")
	}
	if shouldAttachIframeTarget("https://challenges.cloudflare.com/cdn-cgi/challenge-platform/h/b/turnstile") ||
		shouldAttachIframeTarget("about:blank") ||
		shouldAttachIframeTarget("https://googleads.g.doubleclick.net/pagead") {
		t.Fatalf("expected challenge, blank, and ad iframes to be excluded from Target.attachToTarget")
	}
	if !shouldAttachIframeTarget("https://faststream.to/e/xyz123") {
		t.Fatalf("expected player iframe to be allowed for Target.attachToTarget")
	}
	if !shouldSkipAutoPlayTarget("https://challenges.cloudflare.com/turnstile/v0/api.js") || !shouldSkipAutoPlayTarget("https://googleads.g.doubleclick.net/pagead") || !shouldSkipAutoPlayTarget("about:blank") {
		t.Fatalf("expected anti-bot, ad, and blank targets to be skipped by auto-play")
	}
	if shouldSkipAutoPlayTarget("https://faststream.to/e/xyz123") || shouldSkipAutoPlayTarget("https://supjav.com/zh/12345.html") {
		t.Fatalf("expected valid video/player targets to allow auto-play")
	}
	if got := cleanSniffedTitle("请稍候...", "https://missav.live/ja/waaa-722"); got != "MissAV_WAAA-722" {
		t.Fatalf("cleanSniffedTitle('请稍候...') = %q; want MissAV_WAAA-722", got)
	}

	// Verify universal fallback policy: enabled for generic/HLS sites, blocked for YouTube/network/private errors.
	if !shouldFallbackToM3U8Sniffer("missav", errors.New("403 forbidden")) {
		t.Fatalf("expected missav 403 to allow silent M3U8 fallback")
	}
	if !shouldFallbackToM3U8Sniffer("supjav", errors.New("CLOUDFLARE_CHALLENGE_DETECTED")) {
		t.Fatalf("expected supjav to allow silent M3U8 fallback")
	}
	if !shouldFallbackToM3U8Sniffer("example-movie.com", errors.New("Unsupported URL")) {
		t.Fatalf("expected generic site Unsupported URL to allow silent M3U8 fallback")
	}
	if shouldFallbackToM3U8Sniffer("youtube", errors.New("YOUTUBE_BOT_CHECK: confirm")) {
		t.Fatalf("youtube must not fall back to browser M3U8 sniffer")
	}
	if shouldFallbackToM3U8Sniffer("bilibili", errors.New("HTTP Error 412")) {
		t.Fatalf("bilibili must not fall back to browser M3U8 sniffer")
	}
	if shouldFallbackToM3U8Sniffer("example-movie.com", errors.New("网络 / DNS 连接失败")) {
		t.Fatalf("network failure must not fall back to browser M3U8 sniffer")
	}
	if shouldFallbackToM3U8Sniffer("example-movie.com", errors.New("Private video")) {
		t.Fatalf("private video must not fall back to browser M3U8 sniffer")
	}

	decorated := buildDecoratedSniffedURL(
		"https://c.surrit.com/u/playlist.m3u8",
		"https://missav.live/fc2-ppv-4973824",
		"https://missav.live",
		"FC2-PPV-4973824",
	)
	clean, ref, orig, title, ok := parseDirectM3U8WithOrigin(decorated)
	if !ok || clean != "https://c.surrit.com/u/playlist.m3u8" || ref != "https://missav.live/fc2-ppv-4973824" || orig != "https://missav.live" || title != "FC2-PPV-4973824" {
		t.Fatalf("roundtrip parseDirectM3U8WithOrigin mismatch: clean=%q ref=%q orig=%q title=%q ok=%v", clean, ref, orig, title, ok)
	}
}

func startMockCDPServer(t *testing.T, handler func(conn net.Conn, send func(v interface{}))) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		br := bufio.NewReader(conn)
		var wsKey string
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				break
			}
			if strings.HasPrefix(strings.ToLower(trimmed), "sec-websocket-key:") {
				wsKey = strings.TrimSpace(trimmed[len("sec-websocket-key:"):])
			}
		}
		resp := "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + computeWSAccept(wsKey) + "\r\n\r\n"
		if _, err := conn.Write([]byte(resp)); err != nil {
			return
		}

		// Drain incoming client frames in background.
		go func() {
			_, _ = io.Copy(io.Discard, br)
		}()

		send := func(v interface{}) {
			payload, _ := json.Marshal(v)
			var hdr []byte
			hdr = append(hdr, 0x81) // FIN + text frame
			n := len(payload)
			if n < 126 {
				hdr = append(hdr, byte(n))
			} else {
				hdr = append(hdr, 126, byte(n>>8), byte(n))
			}
			_, _ = conn.Write(hdr)
			_, _ = conn.Write(payload)
		}

		handler(conn, send)
		time.Sleep(300 * time.Millisecond)
	}()

	return "ws://" + ln.Addr().String() + "/devtools/page/test"
}

func TestObserveCDPForM3U8CapturesMasterAndStopsOnHeadlessChallenge(t *testing.T) {
	// 1. Headless mode captures master playlist with Referer/Origin.
	wsURL := startMockCDPServer(t, func(_ net.Conn, send func(v interface{})) {
		time.Sleep(40 * time.Millisecond)
		send(map[string]interface{}{
			"method": "Network.requestWillBeSent",
			"params": map[string]interface{}{
				"documentURL": "https://missav.live/fc2-ppv-4973824",
				"request": map[string]interface{}{
					"url": "https://c.surrit.com/ad078744/playlist.m3u8",
					"headers": map[string]string{
						"Referer": "https://missav.live/",
						"Origin":  "https://missav.live",
					},
				},
			},
		})
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ws, err := dialCDPWebSocket(ctx, wsURL)
	if err != nil {
		t.Fatalf("dialCDPWebSocket failed: %v", err)
	}
	defer ws.Close()

	stream, err := observeCDPForM3U8(ctx, ws, "https://missav.live/fc2-ppv-4973824", false)
	if err != nil {
		t.Fatalf("observeCDPForM3U8 headless failed: %v", err)
	}
	if stream.RawURL != "https://c.surrit.com/ad078744/playlist.m3u8" || stream.Referer != "https://missav.live/" || stream.Origin != "https://missav.live" {
		t.Fatalf("unexpected captured stream: %+v", stream)
	}

	// 2. Headless mode immediately stops on anti-bot challenge without attempting bypass.
	challengeURL := startMockCDPServer(t, func(_ net.Conn, send func(v interface{})) {
		time.Sleep(40 * time.Millisecond)
		send(map[string]interface{}{
			"method": "Network.requestWillBeSent",
			"params": map[string]interface{}{
				"documentURL": "https://supjav.com/12345.html",
				"request": map[string]interface{}{
					"url":     "https://challenges.cloudflare.com/turnstile/v0/api.js",
					"headers": map[string]string{},
				},
			},
		})
	})
	ws2, err := dialCDPWebSocket(ctx, challengeURL)
	if err != nil {
		t.Fatalf("dialCDPWebSocket(2) failed: %v", err)
	}
	defer ws2.Close()

	if _, err := observeCDPForM3U8(ctx, ws2, "https://supjav.com/12345.html", false); err == nil || !strings.Contains(err.Error(), "CLOUDFLARE_CHALLENGE_DETECTED") {
		t.Fatalf("expected CLOUDFLARE_CHALLENGE_DETECTED in headless mode, got: %v", err)
	}

	// 3. Interactive window mode waits through user-solved challenge until real .m3u8 fires.
	interactiveURL := startMockCDPServer(t, func(_ net.Conn, send func(v interface{})) {
		time.Sleep(30 * time.Millisecond)
		send(map[string]interface{}{
			"method": "Network.requestWillBeSent",
			"params": map[string]interface{}{
				"documentURL": "https://missav.live/en/fc2-ppv-4989361",
				"request": map[string]interface{}{
					"url":     "https://challenges.cloudflare.com/turnstile/v0/api.js",
					"headers": map[string]string{},
				},
			},
		})
		time.Sleep(60 * time.Millisecond)
		send(map[string]interface{}{
			"method": "Network.requestWillBeSent",
			"params": map[string]interface{}{
				"documentURL": "https://missav.live/en/fc2-ppv-4989361",
				"request": map[string]interface{}{
					"url": "https://c.surrit.com/1d335a00/720p/video.m3u8",
					"headers": map[string]string{
						"Referer": "https://missav.live/",
						"Origin":  "https://missav.live",
					},
				},
			},
		})
	})
	ws3, err := dialCDPWebSocket(ctx, interactiveURL)
	if err != nil {
		t.Fatalf("dialCDPWebSocket(3) failed: %v", err)
	}
	defer ws3.Close()

	stream3, err := observeCDPForM3U8(ctx, ws3, "https://missav.live/en/fc2-ppv-4989361", true)
	if err != nil {
		t.Fatalf("observeCDPForM3U8 interactive failed: %v", err)
	}
	if stream3.RawURL != "https://c.surrit.com/1d335a00/720p/video.m3u8" || stream3.Mode != "window" {
		t.Fatalf("unexpected interactive stream: %+v", stream3)
	}

	// 4. Nested iframe + non-.m3u8 HLS MIME type (e.g. SupJav master.txt with application/vnd.apple.mpegurl)
	//    + live Target.targetInfoChanged title update.
	nestedURL := startMockCDPServer(t, func(_ net.Conn, send func(v interface{})) {
		time.Sleep(30 * time.Millisecond)
		send(map[string]interface{}{
			"method": "Target.targetInfoChanged",
			"params": map[string]interface{}{
				"targetInfo": map[string]interface{}{
					"type":  "page",
					"title": "[无码破解]IDPC-042 演示视频 - SupJav",
					"url":   "https://supjav.com/zh/12345.html",
				},
			},
		})
		send(map[string]interface{}{
			"method": "Target.attachedToTarget",
			"params": map[string]interface{}{
				"sessionId": "S1",
				"targetInfo": map[string]interface{}{
					"targetId": "iframe-1",
					"type":     "iframe",
					"url":      "https://lk1.supremejav.com/embed/abc",
				},
			},
		})
		time.Sleep(30 * time.Millisecond)
		send(map[string]interface{}{
			"sessionId": "S2",
			"method":    "Network.requestWillBeSent",
			"params": map[string]interface{}{
				"requestId":   "req-42",
				"documentURL": "https://faststream.to/e/xyz",
				"request": map[string]interface{}{
					"url": "https://cdn.faststream.to/hls/master.txt?token=abc",
					"headers": map[string]string{
						"Referer": "https://faststream.to/",
						"Origin":  "https://faststream.to",
					},
				},
			},
		})
		send(map[string]interface{}{
			"sessionId": "S2",
			"method":    "Network.responseReceived",
			"params": map[string]interface{}{
				"requestId": "req-42",
				"response": map[string]interface{}{
					"url":      "https://cdn.faststream.to/hls/master.txt?token=abc",
					"status":   200,
					"mimeType": "application/vnd.apple.mpegurl",
				},
			},
		})
	})
	ws4, err := dialCDPWebSocket(ctx, nestedURL)
	if err != nil {
		t.Fatalf("dialCDPWebSocket(4) failed: %v", err)
	}
	defer ws4.Close()

	stream4, err := observeCDPForM3U8(ctx, ws4, "https://supjav.com/zh/12345.html", true)
	if err != nil {
		t.Fatalf("observeCDPForM3U8 nested/MIME failed: %v", err)
	}
	if stream4.RawURL != "https://cdn.faststream.to/hls/master.txt?token=abc" {
		t.Fatalf("unexpected MIME stream RawURL: %q", stream4.RawURL)
	}
	if !strings.Contains(stream4.StreamURL, "omni_hls=1") {
		t.Fatalf("expected non-.m3u8 HLS stream to carry omni_hls=1, got %q", stream4.StreamURL)
	}
	clean4, ref4, orig4, title4, ok4 := parseDirectM3U8WithOrigin(stream4.StreamURL)
	if !ok4 || clean4 != stream4.RawURL || ref4 != "https://faststream.to/" || orig4 != "https://faststream.to" || !strings.Contains(title4, "IDPC-042") {
		t.Fatalf("parseDirectM3U8WithOrigin failed for MIME stream: ok=%v clean=%q ref=%q orig=%q title=%q", ok4, clean4, ref4, orig4, title4)
	}
	_ = binary.BigEndian
}

type recordedCDPCommand struct {
	SessionID string                 `json:"sessionId,omitempty"`
	Method    string                 `json:"method"`
	Params    map[string]interface{} `json:"params,omitempty"`
}

func startRecordingMockCDPServer(t *testing.T, handler func(send func(v interface{}), getCmds func() []recordedCDPCommand)) (string, func() []recordedCDPCommand) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	var (
		mu   sync.Mutex
		cmds []recordedCDPCommand
	)
	getCmds := func() []recordedCDPCommand {
		mu.Lock()
		defer mu.Unlock()
		out := make([]recordedCDPCommand, len(cmds))
		copy(out, cmds)
		return out
	}

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		br := bufio.NewReader(conn)
		var wsKey string
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				break
			}
			if strings.HasPrefix(strings.ToLower(trimmed), "sec-websocket-key:") {
				wsKey = strings.TrimSpace(trimmed[len("sec-websocket-key:"):])
			}
		}
		resp := "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + computeWSAccept(wsKey) + "\r\n\r\n"
		if _, err := conn.Write([]byte(resp)); err != nil {
			return
		}

		// Parse masked client WebSocket frames to record every CDP command sent by observeCDPForM3U8.
		go func() {
			for {
				var hdr [2]byte
				if _, err := io.ReadFull(br, hdr[:]); err != nil {
					return
				}
				masked := (hdr[1] & 0x80) != 0
				length := uint64(hdr[1] & 0x7F)
				switch length {
				case 126:
					var ext [2]byte
					if _, err := io.ReadFull(br, ext[:]); err != nil {
						return
					}
					length = uint64(binary.BigEndian.Uint16(ext[:]))
				case 127:
					var ext [8]byte
					if _, err := io.ReadFull(br, ext[:]); err != nil {
						return
					}
					length = binary.BigEndian.Uint64(ext[:])
				}
				var maskKey [4]byte
				if masked {
					if _, err := io.ReadFull(br, maskKey[:]); err != nil {
						return
					}
				}
				payload := make([]byte, length)
				if length > 0 {
					if _, err := io.ReadFull(br, payload); err != nil {
						return
					}
					if masked {
						for i := uint64(0); i < length; i++ {
							payload[i] ^= maskKey[i%4]
						}
					}
				}
				var cmd recordedCDPCommand
				if json.Unmarshal(payload, &cmd) == nil && cmd.Method != "" {
					mu.Lock()
					cmds = append(cmds, cmd)
					mu.Unlock()
				}
			}
		}()

		send := func(v interface{}) {
			payload, _ := json.Marshal(v)
			var hdr []byte
			hdr = append(hdr, 0x81)
			n := len(payload)
			if n < 126 {
				hdr = append(hdr, byte(n))
			} else {
				hdr = append(hdr, 126, byte(n>>8), byte(n))
			}
			_, _ = conn.Write(hdr)
			_, _ = conn.Write(payload)
		}

		handler(send, getCmds)
		time.Sleep(250 * time.Millisecond)
	}()

	return "ws://" + ln.Addr().String() + "/devtools/browser/test", getCmds
}

func TestObserveCDPZeroInterferenceDuringCloudflareChallenge(t *testing.T) {
	wsURL, getCmds := startRecordingMockCDPServer(t, func(send func(v interface{}), _ func() []recordedCDPCommand) {
		time.Sleep(40 * time.Millisecond)
		// Main MissAV page enters Cloudflare Turnstile interstitial.
		send(map[string]interface{}{
			"method": "Target.targetCreated",
			"params": map[string]interface{}{
				"targetInfo": map[string]interface{}{
					"targetId": "page-missav",
					"type":     "page",
					"title":    "请稍候...",
					"url":      "https://missav.live/ja/waaa-722",
				},
			},
		})
		send(map[string]interface{}{
			"method": "Target.attachedToTarget",
			"params": map[string]interface{}{
				"sessionId": "S-page",
				"targetInfo": map[string]interface{}{
					"targetId": "page-missav",
					"type":     "page",
					"title":    "请稍候...",
					"url":      "https://missav.live/ja/waaa-722",
				},
			},
		})
		// Cloudflare Turnstile cross-origin iframe appears.
		send(map[string]interface{}{
			"method": "Target.targetCreated",
			"params": map[string]interface{}{
				"targetInfo": map[string]interface{}{
					"targetId": "iframe-cf-turnstile",
					"type":     "iframe",
					"title":    "",
					"url":      "https://challenges.cloudflare.com/cdn-cgi/challenge-platform/h/b/turnstile/f/ov2/av0/rch/test",
				},
			},
		})
		send(map[string]interface{}{
			"sessionId": "S-page",
			"method":    "Network.requestWillBeSent",
			"params": map[string]interface{}{
				"requestId":   "cf-1",
				"documentURL": "https://missav.live/ja/waaa-722",
				"request": map[string]interface{}{
					"url":     "https://challenges.cloudflare.com/turnstile/v0/api.js",
					"headers": map[string]string{},
				},
			},
		})

		// Simulate user completing verification; Turnstile iframe disappears and real page loads.
		time.Sleep(180 * time.Millisecond)
		send(map[string]interface{}{
			"method": "Target.targetDestroyed",
			"params": map[string]interface{}{
				"targetId": "iframe-cf-turnstile",
			},
		})
		send(map[string]interface{}{
			"method": "Target.targetInfoChanged",
			"params": map[string]interface{}{
				"targetInfo": map[string]interface{}{
					"targetId": "page-missav",
					"type":     "page",
					"title":    "WAAA-722 测试标题 - MissAV",
					"url":      "https://missav.live/ja/waaa-722",
					"attached": true,
				},
			},
		})
		send(map[string]interface{}{
			"sessionId": "S-page",
			"method":    "Network.requestWillBeSent",
			"params": map[string]interface{}{
				"requestId":   "m3u8-1",
				"documentURL": "https://missav.live/ja/waaa-722",
				"request": map[string]interface{}{
					"url": "https://c.surrit.com/waaa-722/playlist.m3u8",
					"headers": map[string]string{
						"Referer": "https://missav.live/",
						"Origin":  "https://missav.live",
					},
				},
			},
		})
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ws, err := dialCDPWebSocket(ctx, wsURL)
	if err != nil {
		t.Fatalf("dialCDPWebSocket failed: %v", err)
	}
	defer ws.Close()

	stream, err := observeCDPForM3U8(ctx, ws, "https://missav.live/ja/waaa-722", true)
	if err != nil {
		t.Fatalf("observeCDPForM3U8 failed: %v", err)
	}
	if stream.RawURL != "https://c.surrit.com/waaa-722/playlist.m3u8" || !strings.Contains(stream.Title, "WAAA-722") {
		t.Fatalf("unexpected captured stream: %+v", stream)
	}

	cmds := getCmds()
	sawDiscoverWithFilter := false
	for _, c := range cmds {
		if c.Method == "Target.setDiscoverTargets" {
			if f, ok := c.Params["filter"].([]interface{}); ok && len(f) >= 2 {
				sawDiscoverWithFilter = true
			}
		}
		if c.Method == "Runtime.evaluate" {
			t.Fatalf("must NOT send Runtime.evaluate during Cloudflare challenge or before stream capture; sent: %+v", c)
		}
		if c.Method == "Target.setAutoAttach" && c.SessionID == "" {
			t.Fatalf("must NOT enable root Target.setAutoAttach (contaminates Turnstile OOPIFs); sent: %+v", c)
		}
		if c.Method == "Target.attachToTarget" {
			if tid, _ := c.Params["targetId"].(string); tid == "iframe-cf-turnstile" {
				t.Fatalf("must NOT attach to Cloudflare Turnstile iframe; sent: %+v", c)
			}
		}
		if c.SessionID == "S-page" && (c.Method == "Page.enable" || c.Method == "Target.setAutoAttach") {
			t.Fatalf("main page session should only enable Network observation; got unexpected command %+v", c)
		}
	}
	if !sawDiscoverWithFilter {
		t.Fatalf("expected Target.setDiscoverTargets to include page+iframe filter for OOPIF discovery")
	}

	// Verify non-challenge third-party player iframes (e.g. SupJav -> FastStream) are still attached selectively,
	// while browser-internal edge:// pages and ad iframes are ignored.
	wsURL2, getCmds2 := startRecordingMockCDPServer(t, func(send func(v interface{}), _ func() []recordedCDPCommand) {
		time.Sleep(30 * time.Millisecond)
		send(map[string]interface{}{
			"method": "Target.targetCreated",
			"params": map[string]interface{}{
				"targetInfo": map[string]interface{}{
					"targetId": "page-edge-sync",
					"type":     "page",
					"title":    "同步用户配置",
					"url":      "edge://sync-confirmation/",
				},
			},
		})
		send(map[string]interface{}{
			"method": "Target.targetCreated",
			"params": map[string]interface{}{
				"targetInfo": map[string]interface{}{
					"targetId": "iframe-ad",
					"type":     "iframe",
					"url":      "https://googleads.g.doubleclick.net/pagead/ads",
				},
			},
		})
		send(map[string]interface{}{
			"method": "Target.targetInfoChanged",
			"params": map[string]interface{}{
				"targetInfo": map[string]interface{}{
					"targetId": "page-supjav",
					"type":     "page",
					"title":    "[无码破解]IDPC-042 测试 - SupJav",
					"url":      "https://supjav.com/zh/12345.html",
				},
			},
		})
		send(map[string]interface{}{
			"method": "Target.targetInfoChanged",
			"params": map[string]interface{}{
				"targetInfo": map[string]interface{}{
					"targetId": "iframe-player",
					"type":     "iframe",
					"url":      "https://faststream.to/e/xyz123",
				},
			},
		})
		time.Sleep(40 * time.Millisecond)
		send(map[string]interface{}{
			"sessionId": "S-player",
			"method":    "Network.requestWillBeSent",
			"params": map[string]interface{}{
				"requestId":   "req-1",
				"documentURL": "https://faststream.to/e/xyz123",
				"request": map[string]interface{}{
					"url": "https://cdn.faststream.to/hls/master.txt?k=1",
					"headers": map[string]string{
						"Referer": "https://faststream.to/",
						"Origin":  "https://faststream.to",
					},
				},
			},
		})
		send(map[string]interface{}{
			"sessionId": "S-player",
			"method":    "Network.responseReceived",
			"params": map[string]interface{}{
				"requestId": "req-1",
				"response": map[string]interface{}{
					"url":      "https://cdn.faststream.to/hls/master.txt?k=1",
					"status":   200,
					"mimeType": "application/vnd.apple.mpegurl",
				},
			},
		})
	})

	ws2, err := dialCDPWebSocket(ctx, wsURL2)
	if err != nil {
		t.Fatalf("dialCDPWebSocket(2) failed: %v", err)
	}
	defer ws2.Close()

	stream2, err := observeCDPForM3U8(ctx, ws2, "https://supjav.com/zh/12345.html", true)
	if err != nil {
		t.Fatalf("observeCDPForM3U8(supjav) failed: %v", err)
	}
	if stream2.RawURL != "https://cdn.faststream.to/hls/master.txt?k=1" {
		t.Fatalf("unexpected supjav stream: %+v", stream2)
	}
	attachedPlayer := false
	for _, c := range getCmds2() {
		if c.Method == "Target.attachToTarget" {
			tid, _ := c.Params["targetId"].(string)
			if tid == "page-edge-sync" || tid == "iframe-ad" {
				t.Fatalf("must NOT attach to internal edge:// or ad iframe; got %q", tid)
			}
			if tid == "iframe-player" {
				attachedPlayer = true
			}
		}
	}
	if !attachedPlayer {
		t.Fatalf("expected selective Target.attachToTarget for legitimate player iframe")
	}
}

func TestLiveMissAVDirectAndHeadlessSniff(t *testing.T) {
	if os.Getenv("OMNIVIDEORIP_LIVE_TESTS") != "1" {
		t.Skip("set OMNIVIDEORIP_LIVE_TESTS=1 to run live MissAV/CDP verification")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	target := "https://missav.live/fc2-ppv-4973824"
	if meta, err := AnalyzeMissAV(ctx, target); err != nil {
		t.Logf("Direct AnalyzeMissAV returned (may be TLS/CF gated): %v", err)
	} else {
		t.Logf("Direct AnalyzeMissAV OK: title=%q formats=%d", meta.Title, len(meta.Formats))
	}

	sniffed, err := SniffM3U8Headless(ctx, target, 18*time.Second)
	if err != nil {
		t.Logf("Headless CDP sniff returned: %v", err)
		return
	}
	t.Logf("Headless CDP sniff OK: raw=%s ref=%s orig=%s title=%q", sniffed.RawURL, sniffed.Referer, sniffed.Origin, sniffed.Title)
}
