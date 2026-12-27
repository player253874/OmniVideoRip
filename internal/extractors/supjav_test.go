package extractors

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectPlatformSupJav(t *testing.T) {
	cases := []struct {
		url      string
		expected string
	}{
		{"https://supjav.com/zh/390226.html", "supjav"},
		{"https://supjav.com/en/12345.html", "supjav"},
		{"https://www.supjav.com/390226.html", "supjav"},
	}
	for _, tc := range cases {
		if got := detectPlatform(tc.url); got != tc.expected {
			t.Errorf("detectPlatform(%q) = %q, want %q", tc.url, got, tc.expected)
		}
	}
}

func TestExtractSupJavEmbeds(t *testing.T) {
	html := `
	<div class="video-container">
		<div class="btn-server" data-link="https://faststream.in/embed-123">FST</div>
		<div class="btn-server" data-src="aHR0cHM6Ly9zdHJlYW10YXBlLmNvbS9lLzQ1Njc4">ST</div>
		<div class="btn-server" data-file="https://tvlogy.to/e/98765">TV</div>
		<iframe src="https://voe.sx/e/voe123"></iframe>
		<script>var stream = "https://cdn.example.com/hls/master.m3u8";</script>
	</div>
	`
	embeds := extractSupJavEmbeds(html)
	if len(embeds) < 5 {
		t.Fatalf("expected at least 5 embeds, got %d: %v", len(embeds), embeds)
	}

	hasFst := false
	hasSt := false
	hasTv := false
	hasVoe := false
	hasM3u8 := false

	for _, e := range embeds {
		if strings.Contains(e, "faststream.in") {
			hasFst = true
		}
		if strings.Contains(e, "streamtape.com") {
			hasSt = true
		}
		if strings.Contains(e, "tvlogy.to") {
			hasTv = true
		}
		if strings.Contains(e, "voe.sx") {
			hasVoe = true
		}
		if strings.Contains(e, "master.m3u8") {
			hasM3u8 = true
		}
	}

	if !hasFst || !hasSt || !hasTv || !hasVoe || !hasM3u8 {
		t.Errorf("missing expected embed candidates, got: %v", embeds)
	}
}

func TestParseSupJavMetadata(t *testing.T) {
	html := `
	<!DOCTYPE html>
	<html>
	<head>
		<title>IPX-999 超绝美少女 - SupJav</title>
		<meta property="og:image" content="https://img.supjav.com/covers/ipx999.jpg" />
	</head>
	<body>
		<h1 class="entry-title">IPX-999 超绝美少女</h1>
	</body>
	</html>
	`
	title, thumb := parseSupJavMetadata(html, "https://supjav.com/zh/390226.html")
	if title != "IPX-999 超绝美少女" {
		t.Errorf("title mismatch: got %q", title)
	}
	if thumb != "https://img.supjav.com/covers/ipx999.jpg" {
		t.Errorf("thumb mismatch: got %q", thumb)
	}
}

func TestIsCloudflareChallenge(t *testing.T) {
	header := make(http.Header)
	header.Set("Cf-Mitigated", "challenge")
	if !isCloudflareChallenge(http.StatusForbidden, "<html>Just a moment...</html>", header) {
		t.Errorf("expected cloudflare challenge detected")
	}

	header2 := make(http.Header)
	if !isCloudflareChallenge(http.StatusForbidden, "<html><title>Just a moment...</title></html>", header2) {
		t.Errorf("expected cloudflare challenge detected by title")
	}

	if isCloudflareChallenge(http.StatusOK, "<html>normal</html>", header2) {
		t.Errorf("normal page falsely marked as cloudflare challenge")
	}
}

type supjavRoundTrip func(*http.Request) (*http.Response, error)

func (f supjavRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAnalyzeSupJavCloudflareError(t *testing.T) {
	client := &http.Client{
		Transport: supjavRoundTrip(func(r *http.Request) (*http.Response, error) {
			header := make(http.Header)
			header.Set("Cf-Mitigated", "challenge")
			return &http.Response{
				StatusCode: http.StatusForbidden,
				Header:     header,
				Body:       io.NopCloser(strings.NewReader("<!DOCTYPE html><html><head><title>Just a moment...</title></head><body>Enable JavaScript and cookies to continue</body></html>")),
			}, nil
		}),
	}

	_, err := analyzeSupJavWithClient(context.Background(), client, "https://supjav.com/zh/390226.html")
	if err == nil {
		t.Fatal("expected error for Cloudflare challenge page, got nil")
	}
	if !strings.Contains(err.Error(), "Cloudflare Turnstile") {
		t.Errorf("expected Cloudflare Turnstile error message, got: %v", err)
	}
}

func TestAnalyzeSupJavSuccess(t *testing.T) {
	client := &http.Client{
		Transport: supjavRoundTrip(func(r *http.Request) (*http.Response, error) {
			html := `<!DOCTYPE html>
			<html>
			<head>
				<title>SSIS-123 测试视频 - SupJav</title>
				<meta property="og:image" content="https://img.example.com/cover.jpg" />
			</head>
			<body>
				<h1 class="entry-title">SSIS-123 测试视频</h1>
				<div class="btn-server" data-link="https://faststream.in/embed-abc">FST</div>
			</body>
			</html>`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(html)),
			}, nil
		}),
	}

	meta, err := analyzeSupJavWithClient(context.Background(), client, "https://supjav.com/zh/390226.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if meta.Title != "SSIS-123 测试视频" {
		t.Errorf("title mismatch: %q", meta.Title)
	}
	if meta.Thumbnail != "https://img.example.com/cover.jpg" {
		t.Errorf("thumb mismatch: %q", meta.Thumbnail)
	}
	if meta.Platform != "supjav" {
		t.Errorf("platform mismatch: %q", meta.Platform)
	}
}

func TestAnalyzeSupJavEmbedURL(t *testing.T) {
	meta, err := AnalyzeSupJav(context.Background(), "https://faststream.to/embed-test123.html")
	if err != nil {
		t.Fatalf("AnalyzeSupJav on embed URL failed: %v", err)
	}
	if len(meta.Formats) == 0 {
		t.Errorf("expected non-empty formats")
	}
}

func TestAnalyzeSupJavHTML(t *testing.T) {
	html := `<html><body>
		<h1 class="entry-title">TEST-001 Title</h1>
		<div class="btn-server" data-link="https://faststream.to/embed-123">Server 1</div>
	</body></html>`
	meta, err := AnalyzeSupJavHTML(html, "https://supjav.com/zh/390226.html")
	if err != nil {
		t.Fatalf("AnalyzeSupJavHTML failed: %v", err)
	}
	if meta.Title != "TEST-001 Title" {
		t.Errorf("expected title 'TEST-001 Title', got %q", meta.Title)
	}
}

func TestExtractEmbedLinksFromText(t *testing.T) {
	text := `Here is the link: https://faststream.to/embed-abc.html and another https://tvlogy.to/e/xyz and master https://cdn.test/test.m3u8`
	links := ExtractEmbedLinksFromText(text)
	if len(links) < 3 {
		t.Fatalf("expected at least 3 links, got %d: %v", len(links), links)
	}
	if !strings.Contains(links[0], "test.m3u8") {
		t.Errorf("expected m3u8 link to be prioritized first, got %q", links[0])
	}
}

func TestParseDirectM3U8AndAnalyze(t *testing.T) {
	raw := "https://arbitrary-cdn-123.example.net/hls/stream/master.m3u8?token=abc#omni_referer=https%3A%2F%2Fsupjav.com%2F&omni_title=SupJav_390226"
	clean, ref, title, ok := parseDirectM3U8(raw)
	if !ok {
		t.Fatalf("expected parseDirectM3U8 to succeed")
	}
	if clean != "https://arbitrary-cdn-123.example.net/hls/stream/master.m3u8?token=abc" {
		t.Errorf("unexpected clean URL: %q", clean)
	}
	if ref != "https://supjav.com/" {
		t.Errorf("unexpected referer: %q", ref)
	}
	if title != "SupJav_390226" {
		t.Errorf("unexpected title: %q", title)
	}

	router := NewRouter(t.TempDir(), "", "")
	meta, err := router.Analyze(context.Background(), raw)
	if err != nil {
		t.Fatalf("router.Analyze on direct m3u8 failed: %v", err)
	}
	if meta.Platform != "m3u8" {
		t.Errorf("expected platform m3u8, got %q", meta.Platform)
	}
	if len(meta.Formats) < 4 {
		t.Errorf("expected multiple quality formats, got %d", len(meta.Formats))
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestExtractEmbedLinksFromCurlCmdAndOrigin(t *testing.T) {
	cmdCurl := "curl ^\"https://surrit.com/11111111-2222-3333-4444-555555555555/720p/video.m3u8^\" ^\r\n" +
		"  -H ^\"origin: https://missav.ws^\" ^\r\n" +
		"  -H ^\"referer: https://missav.ws/^\" ^\r\n"
	links := ExtractEmbedLinksFromText(cmdCurl)
	if len(links) == 0 {
		t.Fatalf("expected link extracted from cmd cURL")
	}
	clean, ref, origin, _, ok := parseDirectM3U8WithOrigin(links[0])
	if !ok {
		t.Fatalf("parseDirectM3U8WithOrigin failed on %q", links[0])
	}
	if clean != "https://surrit.com/11111111-2222-3333-4444-555555555555/720p/video.m3u8" {
		t.Fatalf("unexpected clean url: %q", clean)
	}
	if ref != "https://missav.ws/" || origin != "https://missav.ws" {
		t.Fatalf("expected ref=https://missav.ws/ origin=https://missav.ws, got ref=%q origin=%q", ref, origin)
	}
}

func TestBuildDirectM3U8HeaderCandidatesForMissAV(t *testing.T) {
	cands := buildDirectM3U8HeaderCandidates(
		"https://surrit.com/11111111-2222-3333-4444-555555555555/720p/video.m3u8",
		"https://missav.live/en/fc2-ppv-4989361",
		"",
	)
	if len(cands) < 4 {
		t.Fatalf("expected multiple candidates, got %v", cands)
	}
	// First candidate should be browser-style origin-only Referer + Origin.
	if cands[0].Referer != "https://missav.live/" || cands[0].Origin != "https://missav.live" {
		t.Fatalf("expected first candidate to be origin-only missav.live, got %+v", cands[0])
	}
	hasMirrorWS := false
	hasEmpty := false
	for _, c := range cands {
		if c.Referer == "https://missav.ws/" && c.Origin == "https://missav.ws" {
			hasMirrorWS = true
		}
		if c.Referer == "" && c.Origin == "" {
			hasEmpty = true
		}
	}
	if !hasMirrorWS || !hasEmpty {
		t.Fatalf("expected missav.ws mirror and empty fallback in %+v", cands)
	}
}

func TestFetchHLSBytesSendsCORSAndOriginHeaders(t *testing.T) {
	var gotOrigin, gotReferer, gotMode, gotDest, gotSite, gotAccept string
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			gotOrigin = req.Header.Get("Origin")
			gotReferer = req.Header.Get("Referer")
			gotMode = req.Header.Get("Sec-Fetch-Mode")
			gotDest = req.Header.Get("Sec-Fetch-Dest")
			gotSite = req.Header.Get("Sec-Fetch-Site")
			gotAccept = req.Header.Get("Accept")
			return &http.Response{
				StatusCode: http.StatusOK,
				Status:     "200 OK",
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader("#EXTM3U\n#EXTINF:4.0,\nseg0.ts\n")),
				Request:    req,
			}, nil
		}),
	}

	data, err := fetchHLSBytes(
		context.Background(),
		client,
		"https://surrit.com/11111111-2222-3333-4444-555555555555/720p/video.m3u8",
		"https://missav.live/",
		"https://missav.live",
		maxPlaylistBytes,
	)
	if err != nil {
		t.Fatalf("fetchHLSBytes failed: %v", err)
	}
	if !strings.Contains(string(data), "#EXTM3U") {
		t.Fatalf("unexpected playlist body: %q", string(data))
	}
	if gotOrigin != "https://missav.live" || gotReferer != "https://missav.live/" {
		t.Fatalf("unexpected Origin/Referer: %q / %q", gotOrigin, gotReferer)
	}
	if gotMode != "cors" || gotDest != "empty" || gotSite != "cross-site" || gotAccept != "*/*" {
		t.Fatalf("unexpected CORS headers: mode=%q dest=%q site=%q accept=%q", gotMode, gotDest, gotSite, gotAccept)
	}
}

func TestDirectM3U8ResumeCacheCleanupAlignmentAndUniqueFallbackTitle(t *testing.T) {
	_, _, title1, ok1 := parseDirectM3U8("https://surrit.com/aaaa-1111/720p/video.m3u8")
	_, _, title2, ok2 := parseDirectM3U8("https://surrit.com/bbbb-2222/720p/video.m3u8")
	if !ok1 || !ok2 || title1 == "" || title2 == "" || title1 == title2 {
		t.Fatalf("expected distinct fallback titles for generic video.m3u8 paths, got %q vs %q", title1, title2)
	}

	outDir := t.TempDir()
	rawTaskURL := "https://surrit.com/aaaa-1111/720p/video.m3u8#omni_referer=https%3A%2F%2Fmissav.ws%2F&omni_title=MissAV_fc2-ppv-4989361"
	cleanURL, _, _, ok := parseDirectM3U8(rawTaskURL)
	if !ok {
		t.Fatal("parseDirectM3U8 failed")
	}

	// Downloader creates resume cache under ("m3u8", cleanURL), while tasks.Store records ("surrit.com", rawTaskURL).
	workDir := GetTaskResumeDir(outDir, "m3u8", cleanURL)
	if err := os.MkdirAll(workDir, 0755); err != nil {
		t.Fatal(err)
	}
	dummySeg := filepath.Join(workDir, "seg_00000.ts")
	if err := os.WriteFile(dummySeg, []byte("partial"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := CleanupTaskResumeCache(outDir, "surrit.com", rawTaskURL); err != nil {
		t.Fatalf("CleanupTaskResumeCache failed: %v", err)
	}
	if _, err := os.Stat(workDir); !os.IsNotExist(err) {
		t.Fatalf("expected direct m3u8 resume cache %q to be removed when task is deleted, stat err=%v", workDir, err)
	}
}

