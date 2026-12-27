package extractors

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func buildTestRouPNG(payload []byte, compressed bool) []byte {
	var body bytes.Buffer
	if compressed {
		body.WriteByte(1)
		zw := zlib.NewWriter(&body)
		_, _ = zw.Write(payload)
		_ = zw.Close()
	} else {
		body.WriteByte(0)
		body.Write(payload)
	}
	var out bytes.Buffer
	out.Write(rouPNGMagic)
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(body.Len()))
	out.Write(lenBuf[:])
	var typeBuf [4]byte
	binary.BigEndian.PutUint32(typeBuf[:], rouPNGChunkID)
	out.Write(typeBuf[:])
	out.Write(body.Bytes())
	out.Write([]byte{0, 0, 0, 0}) // CRC placeholder
	return out.Bytes()
}

func TestUnwrapRouPNGPayload(t *testing.T) {
	plain := []byte("#EXTM3U\n#EXTINF:4.0,\nseg0.ts\n")
	wrappedCompressed := buildTestRouPNG(plain, true)
	got, err := unwrapRouPNGPayload(wrappedCompressed, maxPlaylistBytes)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("compressed roUd unwrap mismatch: got=%q err=%v", string(got), err)
	}

	wrappedRaw := buildTestRouPNG(plain, false)
	gotRaw, err := unwrapRouPNGPayload(wrappedRaw, maxPlaylistBytes)
	if err != nil || !bytes.Equal(gotRaw, plain) {
		t.Fatalf("uncompressed roUd unwrap mismatch: got=%q err=%v", string(gotRaw), err)
	}

	passThrough, err := unwrapRouPNGPayload(plain, maxPlaylistBytes)
	if err != nil || !bytes.Equal(passThrough, plain) {
		t.Fatalf("plain passthrough mismatch: got=%q err=%v", string(passThrough), err)
	}
}

func TestParseRouTSRDataAndDecryptEv(t *testing.T) {
	// Real TanStack Router serialization shape emitted by rou.video after migrating off Next.js.
	sampleHTML := []byte(`<!DOCTYPE html><html><head>
<script type="application/ld+json">{"@context":"https://schema.org","@type":"VideoObject","name":"Fallback Title","thumbnailUrl":["https://v.rn252.xyz/cover.jpg"],"duration":"PT1391S"}</script>
</head><body>
<script data-tsr-stream-part="">$_TSR.router=($R=>$R[0]={matches:$R[10]=[$R[14]={i:"#v#$id##v#cmy4mzj1i0000s6kbbumkcxha#",l:$R[15]={video:$R[16]={id:"cmy4mzj1i0000s6kbbumkcxha",name:"和炮友各種高難度姿勢啪啪 九九橙",ref:"https://ppp.porn/v/e7cfj8/",duration:1391.04,coverImageUrl:"https://v.rn252.xyz/cover.jpg",nameZh:"和炮友各种高难度姿势啪啪 九九橙"},ev:$R[96]={d:"jjWJfHd4gmiFfzVNNUJ0g3xCe3+GQnaAjEeAjX1EfENDQ0OGSX51dYiAfnaLe3Q1PzWHe4iAdWlnZ2iFfzVNNUJ0g3xCe3+GQnaAjEeAjX1EfENDQ0OGSX51dYiAfnaLe3RSfnyBd1CHe4iAdYY1kA==",k:19}}}]})($R["tsr"])</script>
</body></html>`)

	parsed, err := parseRouNextData(sampleHTML)
	if err != nil {
		t.Fatalf("parseRouNextData failed on TSR HTML: %v", err)
	}
	v := parsed.Props.PageProps.Video
	if v.ID != "cmy4mzj1i0000s6kbbumkcxha" || v.NameZh != "和炮友各种高难度姿势啪啪 九九橙" || v.Ref != "https://ppp.porn/v/e7cfj8/" {
		t.Fatalf("unexpected parsed video metadata: %+v", v)
	}
	if int(v.Duration) != 1391 {
		t.Fatalf("expected duration ~1391, got %v", v.Duration)
	}
	ev, err := decryptRouEv(parsed.Props.PageProps.Ev.D, parsed.Props.PageProps.Ev.K)
	if err != nil {
		t.Fatalf("decryptRouEv failed: %v", err)
	}
	if !strings.HasPrefix(ev.VideoURL, "/api/hls/") && !strings.HasPrefix(ev.VideoURL, "https://") {
		t.Fatalf("expected valid videoUrl, got %q", ev.VideoURL)
	}
}

func TestLiveRouVideoAnalyze(t *testing.T) {
	if os.Getenv("OMNIVIDEORIP_LIVE_TESTS") != "1" {
		t.Skip("set OMNIVIDEORIP_LIVE_TESTS=1 to run live site checks")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	targetURL := "https://rou.video/v/cmy4mzj1i0000s6kbbumkcxha"
	meta, err := AnalyzeRouVideo(ctx, targetURL)
	if err != nil {
		t.Fatalf("AnalyzeRouVideo failed: %v", err)
	}
	if meta.Platform != "rouvideo" || meta.Title == "" {
		t.Fatalf("unexpected RouVideo metadata: %+v", meta)
	}
	t.Logf("Metadata: Title=%q, Duration=%q, Thumb=%q", meta.Title, meta.Duration, meta.Thumbnail)

	// Verify decrypted HLS playlist (including PNG roUd unwrapping) and first segment download.
	client := newSafeHTTPClient(25 * time.Second)
	bodyBytes, err := fetchBytes(ctx, client, targetURL, "https://rou.video/", maxPageBytes)
	if err != nil {
		t.Fatalf("fetch page failed: %v", err)
	}
	nd, err := parseRouNextData(bodyBytes)
	if err != nil {
		t.Fatalf("parseRouNextData failed: %v", err)
	}
	ev, err := decryptRouEv(nd.Props.PageProps.Ev.D, nd.Props.PageProps.Ev.K)
	if err != nil {
		t.Fatalf("decryptRouEv failed: %v", err)
	}
	playlistURL, err := resolveURL(targetURL, ev.VideoURL)
	if err != nil {
		t.Fatalf("resolveURL failed: %v", err)
	}
	rawPL, finalPL, err := fetchBytesWithFinalURL(ctx, client, playlistURL, targetURL, maxPlaylistBytes)
	if err != nil {
		t.Fatalf("fetch playlist %s failed: %v", playlistURL, err)
	}
	plBytes, err := unwrapRouPNGPayload(rawPL, maxPlaylistBytes)
	if err != nil {
		t.Fatalf("unwrapRouPNGPayload failed: %v", err)
	}
	segs, err := parseSegmentURLs(finalPL, string(plBytes))
	if err != nil || len(segs) == 0 {
		t.Fatalf("parseSegmentURLs failed (len=%d): %v", len(segs), err)
	}
	segPath := filepath.Join(t.TempDir(), "seg0.ts")
	if err := downloadRouSegmentWithRetry(ctx, client, segs[0], segPath, targetURL); err != nil {
		t.Fatalf("downloadRouSegmentWithRetry failed on %s: %v", segs[0], err)
	}
	segBytes, err := os.ReadFile(segPath)
	if err != nil || len(segBytes) < 188 || segBytes[0] != 0x47 {
		t.Fatalf("first segment invalid: len=%d firstByte=0x%x err=%v", len(segBytes), segBytes[0], err)
	}
	t.Logf("Verified live RouVideo playlist: %s (%d segments, seg0=%d bytes, MPEG-TS sync OK)", finalPL, len(segs), len(segBytes))
}
func TestLiveRouReferenceStream(t *testing.T) {
	if os.Getenv("OMNIVIDEORIP_LIVE_TESTS") != "1" {
		t.Skip("set OMNIVIDEORIP_LIVE_TESTS=1 to run live site checks")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := newSafeHTTPClient(30 * time.Second)
	refURL := "https://ppp.porn/v/yw6bqv/"
	body, finalURL, err := fetchBytesWithFinalURL(ctx, client, refURL, "https://rou.video/", maxPageBytes)
	if err != nil {
		t.Fatalf("fetch reference page failed: %v", err)
	}
	match := rouReferenceStreamRegex.FindSubmatch(body)
	if len(match) < 2 {
		t.Fatal("reference page did not expose an HLS stream")
	}
	streamURL, err := resolveURL(finalURL, string(match[1]))
	if err != nil {
		t.Fatal(err)
	}
	playlist, err := fetchBytes(ctx, client, streamURL, finalURL, maxPlaylistBytes)
	if err != nil {
		t.Fatalf("fetch reference playlist failed: %v", err)
	}
	if !strings.Contains(string(playlist), "#EXTM3U") {
		t.Fatal("reference stream did not return an HLS playlist")
	}
	t.Logf("Reference HLS: %s", streamURL)
}
