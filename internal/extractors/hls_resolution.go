package extractors

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type videoResolution struct {
	Width  int
	Height int
}

func (r videoResolution) String() string {
	return fmt.Sprintf("%dx%d", r.Width, r.Height)
}

func (r videoResolution) area() int {
	return r.Width * r.Height
}

func (r videoResolution) evenAligned() videoResolution {
	w, h := r.Width, r.Height
	if w%2 != 0 {
		w++
	}
	if h%2 != 0 {
		h++
	}
	return videoResolution{Width: w, Height: h}
}

type mixedResolutionReport struct {
	Resolutions    []videoResolution
	Target         videoResolution
	Transitions    int
	NonTargetCount int
	TotalChecked   int
}

func (r mixedResolutionReport) IsMixed() bool {
	return len(r.Resolutions) > 1
}

func (r mixedResolutionReport) Summary() string {
	parts := make([]string, 0, len(r.Resolutions))
	for _, res := range r.Resolutions {
		parts = append(parts, res.String())
	}
	return strings.Join(parts, " / ")
}

type hlsMergeOptions struct {
	NormalizeMixedResolution bool
	ProgressCb               ProgressCallback
	OnCompletionNote         func(note string)
}

type hlsMergeOptionsKey struct{}
type completionNoteCallbackKey struct{}

// WithCompletionNoteCallback attaches an optional callback to receive post-merge informational notices.
func WithCompletionNoteCallback(ctx context.Context, fn func(string)) context.Context {
	if fn == nil {
		return ctx
	}
	return context.WithValue(ctx, completionNoteCallbackKey{}, fn)
}

func getHLSMergeOptions(ctx context.Context) hlsMergeOptions {
	if ctx == nil {
		return hlsMergeOptions{}
	}
	if opts, ok := ctx.Value(hlsMergeOptionsKey{}).(hlsMergeOptions); ok {
		return opts
	}
	return hlsMergeOptions{}
}

func emitCompletionNote(ctx context.Context, note string) {
	if strings.TrimSpace(note) == "" {
		return
	}
	opts := getHLSMergeOptions(ctx)
	if opts.OnCompletionNote != nil {
		opts.OnCompletionNote(note)
		return
	}
	if ctx != nil {
		if fn, ok := ctx.Value(completionNoteCallbackKey{}).(func(string)); ok && fn != nil {
			fn(note)
		}
	}
}

// inspectSegmentsResolutions quickly parses the leading H.264 SPS of each MPEG-TS segment
// to detect mixed-resolution HLS playlists (e.g. 720p streams with 480p fallback segments).
func inspectSegmentsResolutions(segmentFiles []string) mixedResolutionReport {
	var report mixedResolutionReport
	if len(segmentFiles) <= 1 {
		return report
	}

	counts := make(map[videoResolution]int)
	var prev videoResolution
	var hasPrev bool

	for _, path := range segmentFiles {
		res, ok := probeTSSegmentResolution(path)
		if !ok || res.Width <= 0 || res.Height <= 0 {
			continue
		}
		report.TotalChecked++
		counts[res]++
		if hasPrev && res != prev {
			report.Transitions++
		}
		prev = res
		hasPrev = true
	}

	if len(counts) == 0 {
		return report
	}

	unique := make([]videoResolution, 0, len(counts))
	for res := range counts {
		unique = append(unique, res)
	}
	sort.Slice(unique, func(i, j int) bool {
		if unique[i].area() != unique[j].area() {
			return unique[i].area() > unique[j].area()
		}
		if unique[i].Width != unique[j].Width {
			return unique[i].Width > unique[j].Width
		}
		return unique[i].Height > unique[j].Height
	})

	report.Resolutions = unique
	report.Target = unique[0].evenAligned()
	for res, c := range counts {
		if res != unique[0] {
			report.NonTargetCount += c
		}
	}
	return report
}

const tsProbeReadBytes = 128 * 1024

// probeTSSegmentResolution reads the prefix of an MPEG-TS segment and extracts the H.264 SPS dimensions.
func probeTSSegmentResolution(path string) (videoResolution, bool) {
	f, err := os.Open(path)
	if err != nil {
		return videoResolution{}, false
	}
	defer f.Close()

	buf := make([]byte, tsProbeReadBytes)
	n, err := io.ReadFull(f, buf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return videoResolution{}, false
	}
	data := buf[:n]
	return probeTSBytesResolution(data)
}

func probeTSBytesResolution(data []byte) (videoResolution, bool) {
	if len(data) < 188*3 {
		return videoResolution{}, false
	}

	syncOffset := findTSSyncOffset(data)
	if syncOffset < 0 {
		return videoResolution{}, false
	}

	pmtPID := -1
	videoPID := -1
	pesPayloads := make(map[int][]byte)
	const maxPIDBuffer = 64 * 1024

	for pos := syncOffset; pos+188 <= len(data); pos += 188 {
		pkt := data[pos : pos+188]
		if pkt[0] != 0x47 {
			// Resynchronize if a packet boundary shifted.
			next := findTSSyncOffset(data[pos:])
			if next < 0 {
				break
			}
			pos += next - 188
			continue
		}

		pusi := (pkt[1] & 0x40) != 0
		pid := int(pkt[1]&0x1F)<<8 | int(pkt[2])
		afc := (pkt[3] >> 4) & 0x03
		if afc == 0 || afc == 2 {
			continue
		}

		offset := 4
		if afc == 3 {
			adaptLen := int(pkt[4])
			offset = 5 + adaptLen
			if offset >= 188 {
				continue
			}
		}
		payload := pkt[offset:]
		if len(payload) == 0 {
			continue
		}

		if pid == 0 && pusi && pmtPID < 0 {
			if parsedPMT := parsePATForPMTPID(payload); parsedPMT > 0 {
				pmtPID = parsedPMT
			}
			continue
		}
		if pmtPID > 0 && pid == pmtPID && pusi && videoPID < 0 {
			if parsedVid := parsePMTForH264PID(payload); parsedVid > 0 {
				videoPID = parsedVid
			}
			continue
		}
		if pid == 0x1FFF || pid == 0 || pid == pmtPID {
			continue
		}
		if videoPID > 0 && pid != videoPID {
			continue
		}

		chunk := payload
		if pusi {
			chunk = stripPESHeader(payload)
		}
		if len(chunk) == 0 {
			continue
		}

		cur := pesPayloads[pid]
		if len(cur) < maxPIDBuffer {
			cur = append(cur, chunk...)
			pesPayloads[pid] = cur
			if res, ok := findH264SPSResolution(cur); ok {
				return res, true
			}
		}
	}

	if videoPID > 0 {
		if res, ok := findH264SPSResolution(pesPayloads[videoPID]); ok {
			return res, true
		}
	}
	for _, buf := range pesPayloads {
		if res, ok := findH264SPSResolution(buf); ok {
			return res, true
		}
	}
	return videoResolution{}, false
}

func findTSSyncOffset(data []byte) int {
	limit := len(data) - 188*2
	if limit > 188 {
		limit = 188
	}
	for i := 0; i < limit; i++ {
		if data[i] == 0x47 && data[i+188] == 0x47 && data[i+376] == 0x47 {
			return i
		}
	}
	return -1
}

func parsePATForPMTPID(payload []byte) int {
	if len(payload) < 13 {
		return -1
	}
	ptr := int(payload[0])
	start := 1 + ptr
	if start+12 >= len(payload) || payload[start] != 0x00 {
		return -1
	}
	sectionLen := int(payload[start+1]&0x0F)<<8 | int(payload[start+2])
	end := start + 3 + sectionLen - 4
	if end > len(payload) {
		end = len(payload)
	}
	for i := start + 8; i+4 <= end; i += 4 {
		progNum := int(payload[i])<<8 | int(payload[i+1])
		pid := int(payload[i+2]&0x1F)<<8 | int(payload[i+3])
		if progNum != 0 && pid != 0 {
			return pid
		}
	}
	return -1
}

func parsePMTForH264PID(payload []byte) int {
	if len(payload) < 16 {
		return -1
	}
	ptr := int(payload[0])
	start := 1 + ptr
	if start+12 >= len(payload) || payload[start] != 0x02 {
		return -1
	}
	sectionLen := int(payload[start+1]&0x0F)<<8 | int(payload[start+2])
	end := start + 3 + sectionLen - 4
	if end > len(payload) {
		end = len(payload)
	}
	progInfoLen := int(payload[start+10]&0x0F)<<8 | int(payload[start+11])
	pos := start + 12 + progInfoLen
	for pos+5 <= end {
		streamType := payload[pos]
		elemPID := int(payload[pos+1]&0x1F)<<8 | int(payload[pos+2])
		esInfoLen := int(payload[pos+3]&0x0F)<<8 | int(payload[pos+4])
		if streamType == 0x1B {
			return elemPID
		}
		pos += 5 + esInfoLen
	}
	return -1
}

func stripPESHeader(payload []byte) []byte {
	if len(payload) >= 9 && payload[0] == 0x00 && payload[1] == 0x00 && payload[2] == 0x01 {
		headerDataLen := int(payload[8])
		start := 9 + headerDataLen
		if start < len(payload) {
			return payload[start:]
		}
		return nil
	}
	return payload
}

// findH264SPSResolution scans an Annex-B byte stream for an H.264 SPS NAL unit (type 7)
// and parses its coded picture dimensions.
func findH264SPSResolution(stream []byte) (videoResolution, bool) {
	n := len(stream)
	for i := 0; i+4 < n; i++ {
		startCodeLen := 0
		if stream[i] == 0x00 && stream[i+1] == 0x00 {
			if stream[i+2] == 0x01 {
				startCodeLen = 3
			} else if stream[i+2] == 0x00 && i+3 < n && stream[i+3] == 0x01 {
				startCodeLen = 4
			}
		}
		if startCodeLen == 0 {
			continue
		}
		nalStart := i + startCodeLen
		if nalStart >= n {
			break
		}
		nalType := stream[nalStart] & 0x1F
		if nalType != 7 {
			i = nalStart
			continue
		}

		// Locate the end of this NAL unit.
		nalEnd := n
		for j := nalStart + 1; j+2 < n; j++ {
			if stream[j] == 0x00 && stream[j+1] == 0x00 && (stream[j+2] == 0x01 || (stream[j+2] == 0x00 && j+3 < n && stream[j+3] == 0x01)) {
				nalEnd = j
				break
			}
		}
		if nalEnd-nalStart < 4 {
			i = nalStart
			continue
		}
		rbsp := stripEmulationPrevention(stream[nalStart+1 : nalEnd])
		if res, ok := parseH264SPSDimensions(rbsp); ok {
			return res, true
		}
		i = nalEnd - 1
	}
	return videoResolution{}, false
}

func stripEmulationPrevention(src []byte) []byte {
	dst := make([]byte, 0, len(src))
	zeros := 0
	for _, b := range src {
		if zeros == 2 && b == 0x03 {
			zeros = 0
			continue
		}
		dst = append(dst, b)
		if b == 0x00 {
			zeros++
		} else {
			zeros = 0
		}
	}
	return dst
}

type h264BitReader struct {
	data   []byte
	bitPos int
	err    bool
}

func (r *h264BitReader) readBits(n int) uint32 {
	if r.err || n < 0 || n > 32 || r.bitPos+n > len(r.data)*8 {
		r.err = true
		return 0
	}
	var val uint32
	for i := 0; i < n; i++ {
		byteIdx := r.bitPos >> 3
		bitIdx := 7 - (r.bitPos & 7)
		val = (val << 1) | uint32((r.data[byteIdx]>>bitIdx)&1)
		r.bitPos++
	}
	return val
}

func (r *h264BitReader) readBit() uint32 {
	return r.readBits(1)
}

func (r *h264BitReader) readUE() uint32 {
	leadingZeros := 0
	for !r.err {
		b := r.readBit()
		if b == 1 {
			break
		}
		leadingZeros++
		if leadingZeros > 31 {
			r.err = true
			return 0
		}
	}
	if leadingZeros == 0 {
		return 0
	}
	suffix := r.readBits(leadingZeros)
	return (1<<leadingZeros - 1) + suffix
}

func (r *h264BitReader) readSE() int32 {
	u := r.readUE()
	if u%2 == 0 {
		return -int32(u / 2)
	}
	return int32((u + 1) / 2)
}

func (r *h264BitReader) skipScalingList(size int) {
	lastScale := int32(8)
	nextScale := int32(8)
	for j := 0; j < size && !r.err; j++ {
		if nextScale != 0 {
			delta := r.readSE()
			nextScale = (lastScale + delta + 256) % 256
		}
		if nextScale != 0 {
			lastScale = nextScale
		}
	}
}

// parseH264SPSDimensions decodes width and height from an H.264 SPS RBSP (excluding the NAL header byte).
func parseH264SPSDimensions(rbsp []byte) (videoResolution, bool) {
	if len(rbsp) < 4 {
		return videoResolution{}, false
	}
	br := &h264BitReader{data: rbsp}
	profileIDC := br.readBits(8)
	_ = br.readBits(8) // constraint flags
	_ = br.readBits(8) // level_idc
	_ = br.readUE()    // seq_parameter_set_id

	chromaFormatIDC := uint32(1)
	separateColourPlane := uint32(0)

	switch profileIDC {
	case 100, 110, 122, 244, 44, 83, 86, 118, 128, 138, 139, 134, 135:
		chromaFormatIDC = br.readUE()
		if chromaFormatIDC == 3 {
			separateColourPlane = br.readBit()
		}
		_ = br.readUE() // bit_depth_luma_minus8
		_ = br.readUE() // bit_depth_chroma_minus8
		_ = br.readBit()
		if br.readBit() == 1 { // seq_scaling_matrix_present_flag
			count := 8
			if chromaFormatIDC == 3 {
				count = 12
			}
			for i := 0; i < count; i++ {
				if br.readBit() == 1 {
					if i < 6 {
						br.skipScalingList(16)
					} else {
						br.skipScalingList(64)
					}
				}
			}
		}
	}

	_ = br.readUE() // log2_max_frame_num_minus4
	picOrderCntType := br.readUE()
	if picOrderCntType == 0 {
		_ = br.readUE() // log2_max_pic_order_cnt_lsb_minus4
	} else if picOrderCntType == 1 {
		_ = br.readBit()
		_ = br.readSE()
		_ = br.readSE()
		numRefFramesInCycle := br.readUE()
		if numRefFramesInCycle > 256 {
			return videoResolution{}, false
		}
		for i := uint32(0); i < numRefFramesInCycle; i++ {
			_ = br.readSE()
		}
	}

	_ = br.readUE() // max_num_ref_frames
	_ = br.readBit()
	picWidthInMbsMinus1 := br.readUE()
	picHeightInMapUnitsMinus1 := br.readUE()
	frameMbsOnlyFlag := br.readBit()
	if frameMbsOnlyFlag == 0 {
		_ = br.readBit() // mb_adaptive_frame_field_flag
	}
	_ = br.readBit() // direct_8x8_inference_flag

	var cropLeft, cropRight, cropTop, cropBottom uint32
	if br.readBit() == 1 { // frame_cropping_flag
		cropLeft = br.readUE()
		cropRight = br.readUE()
		cropTop = br.readUE()
		cropBottom = br.readUE()
	}
	if br.err {
		return videoResolution{}, false
	}

	width := int(picWidthInMbsMinus1+1) * 16
	height := int(picHeightInMapUnitsMinus1+1) * 16 * int(2-frameMbsOnlyFlag)

	cropUnitX := 1
	cropUnitY := int(2 - frameMbsOnlyFlag)
	if separateColourPlane == 0 {
		switch chromaFormatIDC {
		case 1: // 4:2:0
			cropUnitX = 2
			cropUnitY = 2 * int(2-frameMbsOnlyFlag)
		case 2: // 4:2:2
			cropUnitX = 2
			cropUnitY = int(2 - frameMbsOnlyFlag)
		}
	}

	width -= int(cropLeft+cropRight) * cropUnitX
	height -= int(cropTop+cropBottom) * cropUnitY
	if width <= 0 || height <= 0 || width > 16384 || height > 16384 {
		return videoResolution{}, false
	}
	return videoResolution{Width: width, Height: height}, true
}

var (
	hwEncoderCacheMu sync.Mutex
	hwEncoderCache   = make(map[string]string)
)

// detectPreferredH264Encoder probes hardware H.264 encoders once per ffmpeg binary and falls back to libx264.
func detectPreferredH264Encoder(ctx context.Context, ffmpegPath string) string {
	hwEncoderCacheMu.Lock()
	if cached, ok := hwEncoderCache[ffmpegPath]; ok {
		hwEncoderCacheMu.Unlock()
		return cached
	}
	hwEncoderCacheMu.Unlock()

	chosen := "libx264"
	for _, candidate := range []string{"h264_nvenc", "h264_qsv", "h264_amf"} {
		if ctx.Err() != nil {
			return "libx264"
		}
		probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		cmd := exec.CommandContext(
			probeCtx,
			ffmpegPath,
			"-hide_banner",
			"-loglevel", "error",
			"-f", "lavfi",
			"-i", "color=c=black:s=256x256:d=0.1",
			"-frames:v", "1",
			"-c:v", candidate,
			"-f", "null", "-",
		)
		hideCmdWindow(cmd)
		err := cmd.Run()
		cancel()
		if err == nil {
			chosen = candidate
			break
		}
	}

	hwEncoderCacheMu.Lock()
	hwEncoderCache[ffmpegPath] = chosen
	hwEncoderCacheMu.Unlock()
	return chosen
}

func buildNormalizeFFmpegArgs(inputPath, outputPath, encoder string, target videoResolution) []string {
	aligned := target.evenAligned()
	vf := fmt.Sprintf(
		"scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,setsar=1",
		aligned.Width, aligned.Height, aligned.Width, aligned.Height,
	)

	args := []string{
		"-y",
		"-hide_banner",
		"-i", inputPath,
		"-vf", vf,
	}

	switch encoder {
	case "h264_nvenc":
		args = append(args, "-c:v", "h264_nvenc", "-preset", "p4", "-cq", "22", "-pix_fmt", "yuv420p")
	case "h264_qsv":
		args = append(args, "-c:v", "h264_qsv", "-preset", "medium", "-global_quality", "22", "-pix_fmt", "nv12")
	case "h264_amf":
		args = append(args, "-c:v", "h264_amf", "-quality", "balanced", "-rc", "cqp", "-qp_i", "22", "-qp_p", "22", "-pix_fmt", "yuv420p")
	default:
		args = append(args, "-c:v", "libx264", "-preset", "veryfast", "-crf", "21", "-pix_fmt", "yuv420p")
	}

	args = append(args, "-c:a", "copy", "-max_muxing_queue_size", "4096", "-movflags", "+faststart", outputPath)
	return args
}

var (
	ffmpegDurationRegex = regexp.MustCompile(`Duration:\s*(\d+):(\d+):(\d+(?:\.\d+)?)`)
	ffmpegTimeRegex     = regexp.MustCompile(`time=(\d+):(\d+):(\d+(?:\.\d+)?)`)
)

func parseFFmpegTimestamp(h, m, s string) float64 {
	hf, _ := strconv.ParseFloat(h, 64)
	mf, _ := strconv.ParseFloat(m, 64)
	sf, _ := strconv.ParseFloat(s, 64)
	return hf*3600 + mf*60 + sf
}

func scanCRorLF(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func runFFmpegWithProgress(ctx context.Context, ffmpegPath string, args []string, progressCb ProgressCallback, label string) error {
	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	hideCmdWindow(cmd)

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	readDone := make(chan struct{})
	defer close(readDone)
	go func() {
		select {
		case <-readDone:
			return
		case <-ctx.Done():
			timer := time.NewTimer(2 * time.Second)
			defer timer.Stop()
			select {
			case <-readDone:
				return
			case <-timer.C:
				_ = stderr.Close()
			}
		}
	}()

	var totalSec float64
	lastReportPct := -1
	var tailLines []string

	scanner := bufio.NewScanner(stderr)
	scanner.Buffer(make([]byte, 0, 64*1024), 512*1024)
	scanner.Split(scanCRorLF)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		tailLines = append(tailLines, line)
		if len(tailLines) > 25 {
			tailLines = tailLines[len(tailLines)-25:]
		}
		if totalSec <= 0 {
			if m := ffmpegDurationRegex.FindStringSubmatch(line); len(m) == 4 {
				totalSec = parseFFmpegTimestamp(m[1], m[2], m[3])
			}
		}
		if totalSec > 0 && progressCb != nil {
			if m := ffmpegTimeRegex.FindStringSubmatch(line); len(m) == 4 {
				curSec := parseFFmpegTimestamp(m[1], m[2], m[3])
				ratio := curSec / totalSec
				if ratio < 0 {
					ratio = 0
				}
				if ratio > 1 {
					ratio = 1
				}
				encodePct := int(ratio * 100)
				if encodePct != lastReportPct && (encodePct%2 == 0 || encodePct == 100) {
					lastReportPct = encodePct
					overallPct := 92 + int(ratio*7)
					if overallPct > 99 {
						overallPct = 99
					}
					progressCb(overallPct, fmt.Sprintf("%s (%d%%)...", label, encodePct))
				}
			}
		}
	}

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.Join(tailLines, " | "))
	}
	return nil
}

func reencodeNormalizedMP4(ctx context.Context, ffmpegPath, combinedPath, tempOutput string, report mixedResolutionReport, progressCb ProgressCallback) (string, error) {
	encoder := detectPreferredH264Encoder(ctx, ffmpegPath)
	encoderLabel := encoder
	if encoder == "libx264" {
		encoderLabel = "CPU libx264"
	}
	label := fmt.Sprintf("检测到混杂分辨率 (%s)，正在使用 %s 统一重编码为 %s", report.Summary(), encoderLabel, report.Target)
	if progressCb != nil {
		progressCb(92, label+"...")
	}

	args := buildNormalizeFFmpegArgs(combinedPath, tempOutput, encoder, report.Target)
	err := runFFmpegWithProgress(ctx, ffmpegPath, args, progressCb, label)
	if err == nil || ctx.Err() != nil {
		return encoder, err
	}

	// Fallback to CPU libx264 if hardware encoder failed at runtime.
	if encoder != "libx264" {
		_ = os.Remove(tempOutput)
		fallbackLabel := fmt.Sprintf("硬编回退，正在使用 CPU libx264 统一重编码为 %s", report.Target)
		if progressCb != nil {
			progressCb(92, fallbackLabel+"...")
		}
		fallbackArgs := buildNormalizeFFmpegArgs(combinedPath, tempOutput, "libx264", report.Target)
		if fallbackErr := runFFmpegWithProgress(ctx, ffmpegPath, fallbackArgs, progressCb, fallbackLabel); fallbackErr == nil {
			return "libx264", nil
		} else {
			return "libx264", fallbackErr
		}
	}
	return encoder, err
}
