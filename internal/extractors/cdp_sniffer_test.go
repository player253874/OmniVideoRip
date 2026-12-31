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
