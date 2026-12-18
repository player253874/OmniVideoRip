package extractors

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseHuangGuoPageAndEpisodeSelection(t *testing.T) {
	sampleHTML := []byte(`<!DOCTYPE html>
<html>
<head>
<title>仙子的修行 第一集 - 黄果短剧</title>
<meta property="og:title" content="仙子的修行 第一集 - 黄果短剧"/>
<meta property="og:image" content="https://huangguo.com/og-image.jpg"/>
<meta name="og:video:duration" content="1760"/>
<script src="/_next/static/chunks/688-abc123.js"></script>
</head>
<body>
<script>self.__next_f.push([1,"5:[\"$\",\"$L18\",null,{\"videoId\":\"xzdxxdyj\",\"initialVideo\":{\"id\":\"6ae5f090a4415d7a76962b73\",\"title\":\"仙子的修行\",\"playTime\":1760,\"episodes\":[{\"chapterId\":\"c1\",\"episode\":1,\"playTime\":1760,\"title\":\"仙子的修行 第一集\",\"url\":\"bktadminup/sp/el/06/d2/g9/ep1.m3u8\"},{\"chapterId\":\"c2\",\"episode\":2,\"playTime\":900,\"title\":\"仙子的修行 第二集\",\"url\":\"bktadminup/sp/el/06/d2/g9/ep2.m3u8\"}]}}]\n"])</script>
</body>
</html>`)

	info, err := parseHuangGuoPage("https://huangguo.com/videos/xzdxxdyj", sampleHTML)
	if err != nil {
		t.Fatalf("parseHuangGuoPage failed: %v", err)
	}
	if info.VideoID != "6ae5f090a4415d7a76962b73" {
		t.Fatalf("VideoID = %q; want 6ae5f090a4415d7a76962b73", info.VideoID)
	}
	if info.Title != "仙子的修行" {
		t.Fatalf("Title = %q; want 仙子的修行", info.Title)
	}
	if info.Thumbnail != "https://huangguo.com/og-image.jpg" {
		t.Fatalf("Thumbnail = %q; want https://huangguo.com/og-image.jpg", info.Thumbnail)
	}
	if info.DurationSec != 1760 {
		t.Fatalf("DurationSec = %d; want 1760", info.DurationSec)
	}
	if info.Episode.Episode != 1 || info.Episode.URL != "bktadminup/sp/el/06/d2/g9/ep1.m3u8" {
		t.Fatalf("unexpected default episode: %+v", info.Episode)
	}
	if len(info.ChunkPaths) != 1 || info.ChunkPaths[0] != "/_next/static/chunks/688-abc123.js" {
		t.Fatalf("unexpected ChunkPaths: %+v", info.ChunkPaths)
	}

	infoEp2, err := parseHuangGuoPage("https://huangguo.com/videos/xzdxxdyj?episode=2", sampleHTML)
	if err != nil {
		t.Fatalf("parseHuangGuoPage ep2 failed: %v", err)
	}
	if infoEp2.Episode.Episode != 2 || infoEp2.Episode.URL != "bktadminup/sp/el/06/d2/g9/ep2.m3u8" || infoEp2.DurationSec != 900 {
		t.Fatalf("unexpected ep2 info: %+v", infoEp2)
	}

	if _, err := parseHuangGuoPage("https://huangguo.com/videos/xzdxxdyj?episode=9", sampleHTML); err == nil {
		t.Fatalf("expected error for unavailable episode 9")
	}
}

func TestBuildHuangGuoPlaylistURL(t *testing.T) {
	got, err := buildHuangGuoPlaylistURL("https://dqsibjrdsxx5r.cloudfront.net/", "6ae5f090a4415d7a76962b73", "/bktadminup/sp/a.m3u8")
	if err != nil {
		t.Fatalf("buildHuangGuoPlaylistURL failed: %v", err)
	}
	want := "https://dqsibjrdsxx5r.cloudfront.net/officialWebsite/video/6ae5f090a4415d7a76962b73/m3u8/bktadminup/sp/a.m3u8"
	if got != want {
		t.Fatalf("got %q; want %q", got, want)
	}

	absURL := "https://cdn.example.com/direct/video.m3u8"
	gotAbs, err := buildHuangGuoPlaylistURL("https://dqsibjrdsxx5r.cloudfront.net", "id", absURL)
	if err != nil || gotAbs != absURL {
		t.Fatalf("absolute url got (%q, %v); want %q", gotAbs, err, absURL)
	}
}

func TestParseHuangGuoPlaylistAndDecryptAES128(t *testing.T) {
	playlist := `#EXTM3U
#EXT-X-VERSION:3
#EXT-X-KEY:METHOD=AES-128,URI="/api/app/vid/sec"
#EXT-X-MEDIA-SEQUENCE:5
#EXT-X-TARGETDURATION:10
#EXTINF:5.0,
https://cdn.example.com/seg0.ts?md=abc
#EXTINF:5.0,
https://cdn.example.com/seg1.ts?md=def
`
	parsed, err := parseHuangGuoPlaylist("https://dqsibjrdsxx5r.cloudfront.net/officialWebsite/video/123/m3u8/test.m3u8", playlist)
	if err != nil {
		t.Fatalf("parseHuangGuoPlaylist failed: %v", err)
	}
	if parsed.IsMaster {
		t.Fatalf("expected media playlist, got master")
	}
	if len(parsed.Segments) != 2 {
		t.Fatalf("segments len = %d; want 2", len(parsed.Segments))
	}
	if parsed.Segments[0].Sequence != 5 || parsed.Segments[1].Sequence != 6 {
		t.Fatalf("unexpected sequences: %d, %d", parsed.Segments[0].Sequence, parsed.Segments[1].Sequence)
	}
	if parsed.Segments[0].Key == nil || parsed.Segments[0].Key.URI != "https://dqsibjrdsxx5r.cloudfront.net/api/app/vid/sec" {
		t.Fatalf("unexpected key spec: %+v", parsed.Segments[0].Key)
	}

	// Encrypt synthetic MPEG-TS payload (starting with sync byte 0x47) and verify AES-128-CBC decryption.
	key := []byte("0123456789abcdef")
	plain := append([]byte{0x47, 0x40, 0x11, 0x10}, bytes.Repeat([]byte("A"), 184)...)
	padLen := aes.BlockSize - (len(plain) % aes.BlockSize)
	padded := append(append([]byte(nil), plain...), bytes.Repeat([]byte{byte(padLen)}, padLen)...)

	iv := make([]byte, aes.BlockSize)
	binary.BigEndian.PutUint64(iv[8:], 5)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	ciphertext := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ciphertext, padded)

	decrypted, err := decryptAES128CBC(ciphertext, key, nil, 5)
	if err != nil {
		t.Fatalf("decryptAES128CBC failed: %v", err)
	}
	if !bytes.Equal(decrypted, plain) {
		t.Fatalf("decrypted payload mismatch: len %d vs %d", len(decrypted), len(plain))
	}
}

func TestHuangGuoLiveAnalyzeAndFirstSegment(t *testing.T) {
	if os.Getenv("HUANGGUO_LIVE_TEST") != "1" {
		t.Skip("set HUANGGUO_LIVE_TEST=1 to run live huangguo.com verification")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	targetURL := "https://huangguo.com/videos/xzdxxdyj"
	meta, err := AnalyzeHuangGuo(ctx, targetURL)
	if err != nil {
		t.Fatalf("AnalyzeHuangGuo failed: %v", err)
	}
	if meta.Platform != "huangguo" || meta.Title == "" || meta.Duration == "" {
		t.Fatalf("unexpected meta: %+v", meta)
	}
	t.Logf("Live meta: title=%q duration=%q thumb=%q formats=%d", meta.Title, meta.Duration, meta.Thumbnail, len(meta.Formats))

	client := newSafeHTTPClient(30 * time.Second)
	pageBytes, err := fetchBytes(ctx, client, targetURL, "https://huangguo.com/", maxPageBytes)
	if err != nil {
		t.Fatalf("fetchBytes page failed: %v", err)
	}
	info, err := parseHuangGuoPage(targetURL, pageBytes)
	if err != nil {
		t.Fatalf("parseHuangGuoPage failed: %v", err)
	}
	plBytes, finalURL, err := fetchHuangGuoPlaylist(ctx, client, targetURL, info)
	if err != nil {
		t.Fatalf("fetchHuangGuoPlaylist failed: %v", err)
	}
	parsed, err := parseHuangGuoPlaylist(finalURL, string(plBytes))
	if err != nil {
		t.Fatalf("parseHuangGuoPlaylist failed: %v", err)
	}
	if len(parsed.Segments) == 0 {
		t.Fatalf("no segments parsed")
	}
	firstSeg := parsed.Segments[0]
	var keyBytes []byte
	if firstSeg.Key != nil {
		keyBytes, err = fetchBytes(ctx, client, firstSeg.Key.URI, targetURL, 1024)
		if err != nil {
			t.Fatalf("fetch key failed: %v", err)
		}
	}
	dest := filepath.Join(t.TempDir(), "seg_00000.ts")
	if err := downloadEncryptedSegmentWithRetry(ctx, client, firstSeg, keyBytes, dest, targetURL); err != nil {
		t.Fatalf("downloadEncryptedSegmentWithRetry failed: %v", err)
	}
	data, err := os.ReadFile(dest)
	if err != nil || len(data) < 189 || data[0] != 0x47 || data[188] != 0x47 {
		t.Fatalf("decrypted segment invalid MPEG-TS: err=%v len=%d", err, len(data))
	}
	t.Logf("Live playlist verified: segments=%d first_seg_decrypted_bytes=%d", len(parsed.Segments), len(data))
}
