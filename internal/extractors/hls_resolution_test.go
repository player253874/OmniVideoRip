package extractors

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"videodownloader/internal/sidecars"
)

func TestVideoResolutionEvenAligned(t *testing.T) {
	if got := (videoResolution{Width: 853, Height: 479}).evenAligned(); got != (videoResolution{Width: 854, Height: 480}) {
		t.Fatalf("evenAligned() = %v; want 854x480", got)
	}
	if got := (videoResolution{Width: 1280, Height: 720}).evenAligned(); got != (videoResolution{Width: 1280, Height: 720}) {
		t.Fatalf("evenAligned() = %v; want 1280x720", got)
	}
}

func TestBuildNormalizeFFmpegArgsAndTimestamp(t *testing.T) {
	args := buildNormalizeFFmpegArgs("in.ts", "out.mp4", "h264_nvenc", videoResolution{Width: 1280, Height: 720})
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "scale=1280:720") || !strings.Contains(joined, "-c:v h264_nvenc") || !strings.Contains(joined, "-c:a copy") {
		t.Fatalf("unexpected nvenc args: %s", joined)
	}

	cpuArgs := buildNormalizeFFmpegArgs("in.ts", "out.mp4", "libx264", videoResolution{Width: 1280, Height: 720})
	if !strings.Contains(strings.Join(cpuArgs, " "), "-c:v libx264") {
		t.Fatalf("expected libx264 fallback args, got: %v", cpuArgs)
	}

	if sec := parseFFmpegTimestamp("01", "02", "03.50"); sec != 3723.5 {
		t.Fatalf("parseFFmpegTimestamp = %v; want 3723.5", sec)
	}

	scanner := bufio.NewScanner(strings.NewReader("frame=1 time=00:00:01.00\rframe=2 time=00:00:02.00\n"))
	scanner.Split(scanCRorLF)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if len(lines) != 2 {
		t.Fatalf("scanCRorLF got %d lines (%v); want 2", len(lines), lines)
	}
}

func makeSyntheticTSSegment(t *testing.T, ffmpegPath, outPath, size string) {
	t.Helper()
	cmd := exec.CommandContext(
		context.Background(),
		ffmpegPath, "-y", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc2=size="+size+":rate=24:duration=1",
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000:duration=1",
		"-c:v", "libx264", "-profile:v", "high", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "96k",
		"-f", "mpegts", outPath,
	)
	hideCmdWindow(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to generate synthetic TS %s (%s): %v: %s", outPath, size, err, string(out))
	}
}

func TestInspectAndMergeMixedResolutionSegments(t *testing.T) {
	ffPath, _ := sidecars.ResolveFFmpegPath("")
	if ffPath == "" {
		repoFF := filepath.Join("..", "..", "bin", "ffmpeg.exe")
		if _, err := os.Stat(repoFF); err == nil {
			ffPath, _ = filepath.Abs(repoFF)
		}
	}
	if ffPath == "" {
		t.Skip("ffmpeg binary not available in test environment")
	}

	dir := t.TempDir()
	seg0 := filepath.Join(dir, "seg_00000.ts")
	seg1 := filepath.Join(dir, "seg_00001.ts")
	seg2 := filepath.Join(dir, "seg_00002.ts")
	makeSyntheticTSSegment(t, ffPath, seg0, "1280x720")
	makeSyntheticTSSegment(t, ffPath, seg1, "854x480")
	makeSyntheticTSSegment(t, ffPath, seg2, "1280x720")

	if res, ok := probeTSSegmentResolution(seg0); !ok || res != (videoResolution{1280, 720}) {
		t.Fatalf("probeTSSegmentResolution(seg0) = (%v, %v); want (1280x720, true)", res, ok)
	}
	if res, ok := probeTSSegmentResolution(seg1); !ok || res != (videoResolution{854, 480}) {
		t.Fatalf("probeTSSegmentResolution(seg1) = (%v, %v); want (854x480, true)", res, ok)
	}

	report := inspectSegmentsResolutions([]string{seg0, seg1, seg2})
	if !report.IsMixed() {
		t.Fatalf("expected mixed resolution report, got %+v", report)
	}
	if report.Target != (videoResolution{1280, 720}) || report.Transitions != 2 || report.NonTargetCount != 1 {
		t.Fatalf("unexpected mixed report: %+v", report)
	}

	// Uniform segments must not trigger mixed warning.
	uniform := inspectSegmentsResolutions([]string{seg0, seg2})
	if uniform.IsMixed() {
		t.Fatalf("expected uniform report for identical segments, got %+v", uniform)
	}

	// 1. Default mode (NormalizeMixedResolution=false): lossless remux + warning completion note.
	var warnNote string
	warnCtx := context.WithValue(context.Background(), hlsMergeOptionsKey{}, hlsMergeOptions{
		NormalizeMixedResolution: false,
		OnCompletionNote:         func(note string) { warnNote = note },
	})
	warnOut, err := mergeSegments(warnCtx, []string{seg0, seg1, seg2}, dir, "mixed_warn", ffPath)
	if err != nil {
		t.Fatalf("mergeSegments (warn mode) failed: %v", err)
	}
	if !strings.Contains(warnNote, "⚠️") || !strings.Contains(warnNote, "1280x720") || !strings.Contains(warnNote, "854x480") {
		t.Fatalf("expected mixed-resolution warning note, got: %q", warnNote)
	}
	if filepath.Ext(warnOut) != ".mp4" {
		t.Fatalf("unexpected output path: %q", warnOut)
	}

	// 2. Normalized mode (NormalizeMixedResolution=true): re-encode to constant 1280x720.
	var normNote string
	var progressSeen bool
	normCtx := context.WithValue(context.Background(), hlsMergeOptionsKey{}, hlsMergeOptions{
		NormalizeMixedResolution: true,
		ProgressCb:               func(pct int, msg string) { progressSeen = true },
		OnCompletionNote:         func(note string) { normNote = note },
	})
	normOut, err := mergeSegments(normCtx, []string{seg0, seg1, seg2}, dir, "mixed_norm", ffPath)
	if err != nil {
		t.Fatalf("mergeSegments (normalize mode) failed: %v", err)
	}
	if !progressSeen {
		t.Fatalf("expected progress callback during re-encode")
	}
	if !strings.Contains(normNote, "已自动统一重编码为恒定 1280x720") {
		t.Fatalf("unexpected normalize completion note: %q", normNote)
	}

	// Verify every keyframe in the re-encoded MP4 is strictly 1280x720.
	probeCmd := exec.CommandContext(context.Background(), ffPath, "-hide_banner", "-skip_frame", "nokey", "-i", normOut, "-an", "-vf", "showinfo", "-f", "null", "-")
	hideCmdWindow(probeCmd)
	probeOut, err := probeCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to inspect normalized MP4: %v: %s", err, string(probeOut))
	}
	resRe := regexp.MustCompile(`s:(\d+x\d+)`)
	matches := resRe.FindAllStringSubmatch(string(probeOut), -1)
	if len(matches) == 0 {
		t.Fatalf("expected keyframes in normalized MP4, got none")
	}
	for _, m := range matches {
		if m[1] != "1280x720" {
			t.Fatalf("normalized MP4 still had non-target resolution %s", m[1])
		}
	}
}
