package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"videodownloader/internal/config"
	"videodownloader/internal/executor"
	"videodownloader/internal/extractors"
	"videodownloader/internal/sidecars"
	"videodownloader/internal/tasks"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const appVersion = "2.2.0"

type AppConfig struct {
	DownloadDir              string `json:"downloadDir"`
	CookieMode               string `json:"cookieMode,omitempty"`
	CookieBrowser            string `json:"cookieBrowser,omitempty"`
	CookieFile               string `json:"cookieFile,omitempty"`
	AutoCheckUpdate          *bool  `json:"autoCheckUpdate,omitempty"`
	NormalizeMixedResolution bool   `json:"normalizeMixedResolution,omitempty"`
}

type CookieConfig struct {
	Mode    string `json:"mode"`
	Browser string `json:"browser"`
	File    string `json:"file"`
}

type VersionInfo struct {
	AppVersion    string `json:"appVersion"`
	YTDLPVersion  string `json:"ytdlpVersion"`
	FFmpegVersion string `json:"ffmpegVersion"`
}

type App struct {
	taskMu       sync.Mutex
	cfgMu        sync.RWMutex
	ctx          context.Context
	logger       *log.Logger
	paths        config.Paths
	taskStore    *tasks.Store
	taskExecutor *executor.Executor
	ytdlpPath       string
	ffmpegPath      string
	cookieCfg         CookieConfig
	autoCheckUpdate   bool
	normalizeMixedRes bool
	updatedExePath    string

	verMu       sync.RWMutex
	cachedInfo  *VersionInfo
	sniffMu     sync.Mutex
	sniffCancel context.CancelFunc
}

func NewApp() *App {
	return &App{
		cookieCfg:       CookieConfig{Mode: "none"},
		autoCheckUpdate: true,
	}
}

func normalizeCookieConfig(mode, browser, file string) (CookieConfig, error) {
	m := strings.ToLower(strings.TrimSpace(mode))
	f := strings.TrimSpace(file)
	switch m {
	case "", "none":
		return CookieConfig{Mode: "none", File: f}, nil
	case "file":
		if f == "" {
			return CookieConfig{}, fmt.Errorf("cookies file path cannot be empty")
		}
		info, err := os.Stat(f)
		if err != nil || info.IsDir() {
			return CookieConfig{}, fmt.Errorf("cookies file not found: %s", f)
		}
		return CookieConfig{Mode: "file", File: f}, nil
	case "browser":
		// Direct browser DB reading is unreliable on Windows due to file locks and App-Bound Encryption; fallback cleanly.
		return CookieConfig{Mode: "none", File: f}, nil
	default:
		return CookieConfig{}, fmt.Errorf("unsupported cookie mode: %s", mode)
	}
}

func (a *App) LoadConfig() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	configPath := filepath.Join(configDir, "OmniVideoRip", "config.json")
	data, err := os.ReadFile(configPath)
	if err == nil {
		var cfg AppConfig
		if err := json.Unmarshal(data, &cfg); err == nil {
			if cfg.DownloadDir != "" {
				a.paths.DownloadsDir = cfg.DownloadDir
			}
			a.cfgMu.Lock()
			if normalized, normErr := normalizeCookieConfig(cfg.CookieMode, cfg.CookieBrowser, cfg.CookieFile); normErr == nil {
				a.cookieCfg = normalized
			} else {
				a.cookieCfg = CookieConfig{Mode: "none", Browser: cfg.CookieBrowser, File: cfg.CookieFile}
			}
			if cfg.AutoCheckUpdate != nil {
				a.autoCheckUpdate = *cfg.AutoCheckUpdate
			}
			a.normalizeMixedRes = cfg.NormalizeMixedResolution
			a.cfgMu.Unlock()
		}
	}
}

func (a *App) SaveConfig() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	appConfigDir := filepath.Join(configDir, "OmniVideoRip")
	_ = os.MkdirAll(appConfigDir, 0755)
	configPath := filepath.Join(appConfigDir, "config.json")
	a.cfgMu.RLock()
	cookieCfg := a.cookieCfg
	autoCheck := a.autoCheckUpdate
	normalizeMixed := a.normalizeMixedRes
	a.cfgMu.RUnlock()
	cfg := AppConfig{
		DownloadDir:              a.paths.DownloadsDir,
		CookieMode:               cookieCfg.Mode,
		CookieBrowser:            cookieCfg.Browser,
		CookieFile:               cookieCfg.File,
		AutoCheckUpdate:          &autoCheck,
		NormalizeMixedResolution: normalizeMixed,
	}
	data, _ := json.MarshalIndent(cfg, "", "  ")
	_ = os.WriteFile(configPath, data, 0644)
}

func (a *App) OnStartup(ctx context.Context) {
	a.ctx = ctx
	a.logger = log.New(os.Stdout, "[OmniVideoRip] ", log.LstdFlags)

	paths, err := config.ResolvePaths()
	if err != nil {
		a.logger.Printf("Failed to resolve paths: %v", err)
		return
	}
	_ = config.EnsureDirectories(paths)
	a.paths = paths

	a.LoadConfig()

	a.ytdlpPath, _ = sidecars.ResolveYTDLPPath("")
	a.ffmpegPath, _ = sidecars.ResolveFFmpegPath("")

	tasksFile := ""
	if configDir, err := os.UserConfigDir(); err == nil {
		appConfigDir := filepath.Join(configDir, "OmniVideoRip")
		_ = os.MkdirAll(appConfigDir, 0755)
		tasksFile = filepath.Join(appConfigDir, "tasks.json")
	}

	a.taskStore = tasks.NewStore(tasksFile)
	a.taskExecutor = executor.New(a.logger, a.taskStore, a.paths.DownloadsDir, a.ytdlpPath, a.ffmpegPath)
	a.cfgMu.RLock()
	cookieCfg := a.cookieCfg
	normalizeMixed := a.normalizeMixedRes
	a.cfgMu.RUnlock()
	a.taskExecutor.SetCookieOptions(cookieCfg.Mode, cookieCfg.Browser, cookieCfg.File)
	a.taskExecutor.SetNormalizeMixedResolution(normalizeMixed)
	a.taskExecutor.SetWailsContext(ctx)

	go a.warmupVersionInfo()
	go a.autoCheckAppUpdateOnStartup()
	go func() {
		if exePath, err := os.Executable(); err == nil {
			cleanupOldExecutableBackupsForPath(exePath)
		}
	}()
	go a.taskExecutor.Run(ctx)
}

// cleanupOldExecutableBackupsForPath removes leftover .old binaries created during locked in-place upgrades.
func cleanupOldExecutableBackupsForPath(exePath string) {
	cleanExe := strings.TrimSpace(exePath)
	if cleanExe == "" {
		return
	}
	dir := filepath.Dir(cleanExe)
	base := filepath.Base(cleanExe)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return
	}

	exactOld := filepath.Join(dir, base+".old")
	_ = os.Remove(exactOld)

	matches, err := filepath.Glob(filepath.Join(dir, base+".*.old"))
	if err != nil {
		return
	}
	for _, match := range matches {
		_ = os.Remove(match)
	}
}

func (a *App) UpdateYTDLPComponent() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application is not ready")
	}

	runtime.EventsEmit(a.ctx, "ytdlp:update:progress", map[string]interface{}{
		"percent": 5,
		"message": "正在检查官方最新发布版本...",
	})

	targetPath, err := sidecars.DownloadOrUpdateYTDLP(a.ctx, func(pct int, msg string) {
		runtime.EventsEmit(a.ctx, "ytdlp:update:progress", map[string]interface{}{
			"percent": pct,
			"message": msg,
		})
	})
	if err != nil {
		runtime.EventsEmit(a.ctx, "ytdlp:update:error", map[string]interface{}{
			"error": err.Error(),
		})
		return "", err
	}

	a.ytdlpPath = targetPath
	if a.taskExecutor != nil {
		a.taskExecutor.SetSidecarPaths(a.ytdlpPath, a.ffmpegPath)
	}

	newInfo := a.warmupVersionInfo()
	runtime.EventsEmit(a.ctx, "ytdlp:update:done", map[string]interface{}{
		"path":         targetPath,
		"ytdlpVersion": newInfo.YTDLPVersion,
		"message":      fmt.Sprintf("yt-dlp 已成功更新至最新版本 (%s)！", newInfo.YTDLPVersion),
	})
	return targetPath, nil
}

func (a *App) UpdateFFmpegComponent() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application is not ready")
	}

	info := a.GetVersionInfo()
	ffPath, _ := sidecars.ResolveFFmpegPath(a.ffmpegPath)
	current := false
	if ffPath != "" {
		var err error
		current, err = sidecars.IsFFmpegCurrent(a.ctx, ffPath)
		if err != nil {
			runtime.EventsEmit(a.ctx, "ffmpeg:update:error", map[string]interface{}{
				"error": err.Error(),
			})
			return "", fmt.Errorf("check official FFmpeg release: %w", err)
		}
	}
	if current {
		runtime.EventsEmit(a.ctx, "ffmpeg:update:done", map[string]interface{}{
			"path":          ffPath,
			"ffmpegVersion": info.FFmpegVersion,
			"message":       fmt.Sprintf("当前 FFmpeg 组件已就绪 (%s)，无需重复下载！", info.FFmpegVersion),
			"alreadyLatest": true,
		})
		return ffPath, nil
	}

	targetPath, err := sidecars.DownloadOrUpdateFFmpeg(a.ctx, func(pct int, msg string) {
		runtime.EventsEmit(a.ctx, "ffmpeg:update:progress", map[string]interface{}{
			"percent": pct,
			"message": msg,
		})
	})
	if err != nil {
		runtime.EventsEmit(a.ctx, "ffmpeg:update:error", map[string]interface{}{
			"error": err.Error(),
		})
		return "", err
	}

	a.ffmpegPath = targetPath
	if a.taskExecutor != nil {
		a.taskExecutor.SetSidecarPaths(a.ytdlpPath, a.ffmpegPath)
	}

	newInfo := a.warmupVersionInfo()
	runtime.EventsEmit(a.ctx, "ffmpeg:update:done", map[string]interface{}{
		"path":          targetPath,
		"ffmpegVersion": newInfo.FFmpegVersion,
		"message":       fmt.Sprintf("FFmpeg 已成功安装/更新至最新版本 (%s)！", newInfo.FFmpegVersion),
	})
	return targetPath, nil
}

func (a *App) CheckLatestYTDLP() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application is not ready")
	}
	return sidecars.CheckLatestYTDLPVersion(a.ctx)
}

func (a *App) CheckLatestFFmpeg() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application is not ready")
	}
	return sidecars.CheckLatestFFmpegVersion(a.ctx)
}

func (a *App) warmupVersionInfo() VersionInfo {
	info := VersionInfo{AppVersion: appVersion}

	ytPath, _ := sidecars.ResolveYTDLPPath(a.ytdlpPath)
	if ytPath != "" {
		a.ytdlpPath = ytPath
		info.YTDLPVersion = "已就绪"
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		cmd := exec.CommandContext(ctx, ytPath, "--version")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		if out, err := cmd.Output(); err == nil {
			v := strings.TrimSpace(string(out))
			if v != "" {
				info.YTDLPVersion = v
			}
		}
		cancel()
	}

	ffPath, _ := sidecars.ResolveFFmpegPath(a.ffmpegPath)
	if ffPath != "" {
		a.ffmpegPath = ffPath
		info.FFmpegVersion = "已就绪"
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		cmd := exec.CommandContext(ctx, ffPath, "-version")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		if out, err := cmd.Output(); err == nil {
			v := formatShortFFmpegVersion(string(out))
			if v != "" {
				info.FFmpegVersion = v
			}
		}
		cancel()
	}

	if a.taskExecutor != nil {
		a.taskExecutor.SetSidecarPaths(a.ytdlpPath, a.ffmpegPath)
	}

	a.verMu.Lock()
	a.cachedInfo = &info
	a.verMu.Unlock()

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "version:ready", info)
	}

	return info
}

func (a *App) GetVersionInfo() VersionInfo {
	a.verMu.RLock()
	if a.cachedInfo != nil {
		info := *a.cachedInfo
		a.verMu.RUnlock()
		return info
	}
	a.verMu.RUnlock()

	info := VersionInfo{AppVersion: appVersion}
	ytPath, _ := sidecars.ResolveYTDLPPath(a.ytdlpPath)
	if ytPath != "" {
		info.YTDLPVersion = "已就绪"
	}
	ffPath, _ := sidecars.ResolveFFmpegPath(a.ffmpegPath)
	if ffPath != "" {
		info.FFmpegVersion = "已就绪"
	}

	go a.warmupVersionInfo()

	return info
}

// GetSystemLocale returns the system UI locale (e.g. "zh-CN", "en-US", "ja-JP").
func (a *App) GetSystemLocale() string {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GetUserDefaultLocaleName")

	buf := make([]uint16, 85)
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if r == 0 {
		return "zh-CN"
	}
	return syscall.UTF16ToString(buf)
}

func formatShortFFmpegVersion(output string) string {
	firstLine := strings.SplitN(output, "\n", 2)[0]
	fields := strings.Fields(firstLine)
	for i, f := range fields {
		if strings.EqualFold(f, "version") && i+1 < len(fields) {
			rawVer := strings.Trim(fields[i+1], ",:; ")
			// If it's a date-based git build like 2024-05-02-git-...
			if len(rawVer) >= 10 && rawVer[4] == '-' && rawVer[7] == '-' {
				return rawVer[:10]
			}
			// If it's nightly build like N-92722-gf22fcd4483
			if strings.HasPrefix(rawVer, "N-") {
				parts := strings.Split(rawVer, "-")
				if len(parts) >= 2 {
					return parts[0] + "-" + parts[1]
				}
			}
			if len(rawVer) > 16 {
				return rawVer[:16]
			}
			return rawVer
		}
	}
	if len(firstLine) > 20 {
		return firstLine[:20]
	}
	return strings.TrimSpace(firstLine)
}

func (a *App) AnalyzeVideo(rawURL string) (extractors.VideoMetaData, error) {
	if a.ctx == nil {
		return extractors.VideoMetaData{}, fmt.Errorf("application is not ready")
	}
	router := extractors.NewRouter(a.paths.DownloadsDir, a.ytdlpPath, a.ffmpegPath)
	a.cfgMu.RLock()
	cookieCfg := a.cookieCfg
	a.cfgMu.RUnlock()
	router.SetCookieOptions(cookieCfg.Mode, cookieCfg.Browser, cookieCfg.File)
	return router.Analyze(a.ctx, rawURL)
}

func (a *App) GetCookieConfig() CookieConfig {
	a.cfgMu.RLock()
	defer a.cfgMu.RUnlock()
	return a.cookieCfg
}

func (a *App) SetCookieConfig(mode, browser, filePath string) (CookieConfig, error) {
	normalized, err := normalizeCookieConfig(mode, browser, filePath)
	if err != nil {
		return CookieConfig{}, err
	}
	a.cfgMu.Lock()
	a.cookieCfg = normalized
	a.cfgMu.Unlock()
	if a.taskExecutor != nil {
		a.taskExecutor.SetCookieOptions(normalized.Mode, normalized.Browser, normalized.File)
	}
	a.SaveConfig()
	return normalized, nil
}

func (a *App) GetNormalizeMixedResolution() bool {
	a.cfgMu.RLock()
	defer a.cfgMu.RUnlock()
	return a.normalizeMixedRes
}

func (a *App) SetNormalizeMixedResolution(enabled bool) bool {
	a.cfgMu.Lock()
	a.normalizeMixedRes = enabled
	a.cfgMu.Unlock()
	if a.taskExecutor != nil {
		a.taskExecutor.SetNormalizeMixedResolution(enabled)
	}
	a.SaveConfig()
	return enabled
}

func (a *App) SelectCookiesFile() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application is not ready")
	}
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择 Netscape cookies.txt 文件",
		Filters: []runtime.FileFilter{
			{DisplayName: "Cookies Text Files (*.txt)", Pattern: "*.txt"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
}

func (a *App) OpenSupJavVerificationWindow(rawURL string) error {
	if a.ctx == nil {
		return fmt.Errorf("application not ready")
	}
	if err := extractors.ValidateHTTPURL(rawURL); err != nil {
		return err
	}
	edgePaths := []string{
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
	}
	for _, p := range edgePaths {
		if _, err := os.Stat(p); err == nil {
			cmd := exec.Command(p, fmt.Sprintf("--app=%s", rawURL))
			return cmd.Start()
		}
	}
	runtime.BrowserOpenURL(a.ctx, rawURL)
	return nil
}

// AutoSniffStream launches an isolated Chromium/Edge CDP session to automatically capture the .m3u8 URL
// and Referer/Origin headers. mode="headless" runs silently in the background (stopping immediately if
// anti-bot verification is encountered); mode="window" opens a visible window so the user can pass any
// check or click play without opening DevTools (F12).
func (a *App) AutoSniffStream(rawURL, mode string) (extractors.SniffedStream, error) {
	if a.ctx == nil {
		return extractors.SniffedStream{}, fmt.Errorf("application not ready")
	}
	if err := extractors.ValidateHTTPURL(rawURL); err != nil {
		return extractors.SniffedStream{}, err
	}

	a.sniffMu.Lock()
	if a.sniffCancel != nil {
		a.sniffCancel()
	}
	sniffCtx, cancel := context.WithCancel(a.ctx)
	a.sniffCancel = cancel
	a.sniffMu.Unlock()

	defer func() {
		cancel()
		a.sniffMu.Lock()
		a.sniffCancel = nil
		a.sniffMu.Unlock()
	}()

	if strings.EqualFold(strings.TrimSpace(mode), "headless") {
		return extractors.SniffM3U8Headless(sniffCtx, rawURL, 16*time.Second)
	}
	return extractors.SniffM3U8InteractiveWindow(sniffCtx, rawURL, 180*time.Second)
}

// CancelAutoSniff cancels any active CDP stream sniffing session and closes its browser window.
func (a *App) CancelAutoSniff() {
	a.sniffMu.Lock()
	cancel := a.sniffCancel
	a.sniffCancel = nil
	a.sniffMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *App) OpenURLInBrowser(rawURL string) error {
	if a.ctx == nil {
		return fmt.Errorf("application not ready")
	}
	if err := extractors.ValidateHTTPURL(rawURL); err != nil {
		return err
	}
	runtime.BrowserOpenURL(a.ctx, rawURL)
	return nil
}

func (a *App) AnalyzeSupJavHTML(html, pageURL string) (extractors.VideoMetaData, error) {
	return extractors.AnalyzeSupJavHTML(html, pageURL)
}

func (a *App) ExtractSupJavLinksFromText(text string) []string {
	return extractors.ExtractEmbedLinksFromText(text)
}

func (a *App) SelectDirectory() (string, error) {
	selection, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "选择 OmniVideoRip 默认保存目录",
		DefaultDirectory: a.paths.DownloadsDir,
	})
	if err != nil {
		return "", err
	}
	return selection, nil
}

func (a *App) GetDefaultDownloadDir() string {
	return a.paths.DownloadsDir
}

func (a *App) SetDefaultDownloadDir(path string) error {
	if path == "" {
		return fmt.Errorf("path cannot be empty")
	}
	a.paths.DownloadsDir = path
	a.SaveConfig()
	return nil
}

func (a *App) SubmitDownload(rawURL, outputDir string) (tasks.Task, error) {
	return a.SubmitDownloadWithQuality(rawURL, outputDir, "best")
}

func (a *App) SubmitDownloadWithQuality(rawURL, outputDir, formatID string) (tasks.Task, error) {
	a.taskMu.Lock()
	defer a.taskMu.Unlock()
	if a.taskStore == nil || a.taskExecutor == nil {
		return tasks.Task{}, fmt.Errorf("application is not ready")
	}
	outDir := outputDir
	if outDir == "" {
		outDir = a.paths.DownloadsDir
	}

	req := tasks.CreateTaskRequest{
		URL:           strings.TrimSpace(rawURL),
		OutputDir:     outDir,
		Source:        "OmniVideoRip_Desktop",
		FormatID:      formatID,
		ClientVersion: appVersion,
	}

	task, err := a.taskStore.Create(req)
	if err != nil {
		return tasks.Task{}, err
	}

	// Attach formatID to executor
	if err := a.taskExecutor.EnqueueWithFormat(task.ID, formatID); err != nil {
		failedTask, _ := a.taskStore.Fail(task.ID, "queue_full", err.Error())
		return failedTask, err
	}

	currentTask, _ := a.taskStore.Get(task.ID)
	return currentTask, nil
}

func (a *App) SubmitBatchDownloads(rawURLsText, outputDir string) ([]tasks.Task, error) {
	return a.SubmitBatchDownloadsWithQuality(rawURLsText, outputDir, "best")
}

// SubmitBatchDownloadsWithQuality queues multiple URLs with a shared target quality preset.
func (a *App) SubmitBatchDownloadsWithQuality(rawURLsText, outputDir, formatID string) ([]tasks.Task, error) {
	a.taskMu.Lock()
	defer a.taskMu.Unlock()
	if a.taskStore == nil || a.taskExecutor == nil {
		return nil, fmt.Errorf("application is not ready")
	}
	outDir := outputDir
	if outDir == "" {
		outDir = a.paths.DownloadsDir
	}

	targetFormat := normalizeBatchFormat(formatID)
	lines := strings.Split(rawURLsText, "\n")
	var createdTasks []tasks.Task

	for _, line := range lines {
		parts := strings.Fields(line)
		for _, part := range parts {
			cleanURL := strings.TrimSpace(part)
			if cleanURL == "" || (!strings.HasPrefix(cleanURL, "http://") && !strings.HasPrefix(cleanURL, "https://")) {
				continue
			}

			req := tasks.CreateTaskRequest{
				URL:           cleanURL,
				OutputDir:     outDir,
				Source:        "OmniVideoRip_Batch",
				FormatID:      targetFormat,
				ClientVersion: appVersion,
			}

			task, err := a.taskStore.Create(req)
			if err != nil {
				continue
			}

			if err := a.taskExecutor.EnqueueWithFormat(task.ID, targetFormat); err == nil {
				currentTask, _ := a.taskStore.Get(task.ID)
				createdTasks = append(createdTasks, currentTask)
			} else {
				failedTask, _ := a.taskStore.Fail(task.ID, "queue_full", err.Error())
				createdTasks = append(createdTasks, failedTask)
			}
		}
	}

	if len(createdTasks) == 0 {
		return nil, fmt.Errorf("未检测到有效的视频下载地址")
	}

	return createdTasks, nil
}

func normalizeBatchFormat(formatID string) string {
	switch strings.ToLower(strings.TrimSpace(formatID)) {
	case "1080p", "720p", "480p", "audio":
		return strings.ToLower(strings.TrimSpace(formatID))
	default:
		return "best"
	}
}

func (a *App) GetAllTasks() []tasks.Task {
	if a.taskStore == nil {
		return []tasks.Task{}
	}
	return a.taskStore.List()
}

func (a *App) GetTaskStatus(taskId string) (tasks.Task, error) {
	if a.taskStore == nil {
		return tasks.Task{}, fmt.Errorf("application is not ready")
	}
	task, ok := a.taskStore.Get(taskId)
	if !ok {
		return tasks.Task{}, fmt.Errorf("task not found")
	}
	return task, nil
}

func (a *App) PauseTask(taskId string) (tasks.Task, error) {
	a.taskMu.Lock()
	defer a.taskMu.Unlock()
	if a.taskStore == nil || a.taskExecutor == nil {
		return tasks.Task{}, fmt.Errorf("application is not ready")
	}
	if err := a.taskExecutor.PauseTask(taskId); err != nil {
		return tasks.Task{}, err
	}
	task, _ := a.taskStore.Get(taskId)
	return task, nil
}

func (a *App) ResumeTask(taskId string) (tasks.Task, error) {
	a.taskMu.Lock()
	defer a.taskMu.Unlock()
	if a.taskStore == nil || a.taskExecutor == nil {
		return tasks.Task{}, fmt.Errorf("application is not ready")
	}
	if err := a.taskExecutor.ResumeTask(taskId); err != nil {
		return tasks.Task{}, err
	}
	task, _ := a.taskStore.Get(taskId)
	return task, nil
}

func (a *App) DeleteTask(taskId string) (bool, error) {
	a.taskMu.Lock()
	defer a.taskMu.Unlock()
	if a.taskStore == nil {
		return false, fmt.Errorf("application is not ready")
	}
	task, ok := a.taskStore.Get(taskId)
	if !ok {
		return false, nil
	}

	// 1. Cancel if active
	if a.taskExecutor != nil {
		a.taskExecutor.CancelAndWait(taskId)
	}
	deleted, err := a.taskStore.DeleteWithError(taskId)
	if err != nil {
		return false, fmt.Errorf("delete persisted task: %w", err)
	}
	if !deleted {
		return false, nil
	}

	// 2. If task was not successfully completed, clean up its uncompleted resume cache
	if task.Status != tasks.StatusCompleted {
		outDir := task.OutputDir
		if outDir == "" {
			outDir = a.paths.DownloadsDir
		}
		if cleanErr := extractors.CleanupTaskResumeCache(outDir, task.Platform, task.URL); cleanErr != nil {
			// On Windows, background processes may still hold handles briefly; retry asynchronously
			go func(targetDir, platform, rawURL, tid string) {
				for attempt := 0; attempt < 5; attempt++ {
					time.Sleep(150 * time.Millisecond)
					if err := extractors.CleanupTaskResumeCache(targetDir, platform, rawURL); err == nil {
						return
					}
				}
				if a.logger != nil {
					a.logger.Printf("Warning: resume cache cleanup for deleted task %s could not be completed: targetDir=%s", tid, targetDir)
				}
			}(outDir, task.Platform, task.URL, taskId)
		}
	}

	// 3. Remove from store
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "task:deleted", taskId)
	}
	return true, nil
}

// ClearQueueTasks clears non-running queue items while keeping all actively downloading tasks untouched.
// When includePending is false, only completed and failed tasks are removed (queued/paused tasks are preserved).
// When includePending is true, queued/paused tasks and their unfinished resume caches are also cleared.
func (a *App) ClearQueueTasks(includePending bool) error {
	a.taskMu.Lock()
	defer a.taskMu.Unlock()
	if a.taskStore == nil {
		return fmt.Errorf("application is not ready")
	}

	isRunningStatus := func(status tasks.Status) bool {
		return status == tasks.StatusRunning || status == "downloading" || status == "merging"
	}
	isPendingStatus := func(status tasks.Status) bool {
		return status == tasks.StatusQueued ||
			status == "pending" ||
			status == tasks.StatusPaused ||
			status == tasks.StatusCheckingDependencies ||
			status == tasks.StatusWaitingForSidecars
	}

	allTasks := a.taskStore.List()
	activeCacheKeys := make(map[string]bool)
	var targets []tasks.Task
	targetIDs := make(map[string]bool)

	for _, t := range allTasks {
		active := isRunningStatus(t.Status) || (a.taskExecutor != nil && a.taskExecutor.IsTaskActive(t.ID))
		if active {
			outDir := t.OutputDir
			if outDir == "" {
				outDir = a.paths.DownloadsDir
			}
			activeCacheKeys[strings.ToLower(filepath.Clean(outDir))+"\n"+t.URL] = true
			continue
		}
		if !includePending && isPendingStatus(t.Status) {
			continue
		}
		targets = append(targets, t)
		targetIDs[t.ID] = true
	}

	if len(targets) == 0 {
		return nil
	}

	if a.taskExecutor != nil {
		a.taskExecutor.RemovePendingTasks(targetIDs)
	}

	for _, t := range targets {
		if t.Status != tasks.StatusCompleted {
			outDir := t.OutputDir
			if outDir == "" {
				outDir = a.paths.DownloadsDir
			}
			cacheKey := strings.ToLower(filepath.Clean(outDir)) + "\n" + t.URL
			if !activeCacheKeys[cacheKey] {
				if err := extractors.CleanupTaskResumeCache(outDir, t.Platform, t.URL); err != nil && a.logger != nil {
					a.logger.Printf("Warning: resume cache cleanup for cleared task %s failed: %v", t.ID, err)
				}
			}
		}
		if _, err := a.taskStore.DeleteWithError(t.ID); err != nil {
			return fmt.Errorf("delete cleared task %s: %w", t.ID, err)
		}
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "task:deleted", t.ID)
		}
	}
	return nil
}

func (a *App) ClearAllTasksAndCaches() error {
	a.taskMu.Lock()
	defer a.taskMu.Unlock()
	if a.taskStore == nil {
		return fmt.Errorf("application is not ready")
	}

	action := func() error { return a.clearStoppedTasks() }
	if a.taskExecutor != nil {
		return a.taskExecutor.WithStoppedWorkers(action)
	}
	return action()
}

func (a *App) clearStoppedTasks() error {
	allTasks := a.taskStore.List()

	// 2. For uncompleted tasks, clean up individual resume caches
	for _, t := range allTasks {
		if t.Status != tasks.StatusCompleted {
			outDir := t.OutputDir
			if outDir == "" {
				outDir = a.paths.DownloadsDir
			}
			if err := extractors.CleanupTaskResumeCache(outDir, t.Platform, t.URL); err != nil {
				return err
			}
		}
	}

	// 4. Persist the empty store before telling the frontend the clear succeeded.
	if err := a.taskStore.Clear(); err != nil {
		return fmt.Errorf("clear persisted tasks: %w", err)
	}

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "tasks:cleared", true)
	}
	return nil
}

// ClearTasks keeps older frontend bindings compatible with the durable clear operation.
func (a *App) ClearTasks() error {
	return a.ClearAllTasksAndCaches()
}

func (a *App) OnShutdown(ctx context.Context) {
	a.CancelAutoSniff()
	a.taskMu.Lock()
	defer a.taskMu.Unlock()
	if a.taskExecutor != nil {
		a.taskExecutor.CancelAllAndWait()
	}
	if a.taskStore != nil {
		if err := a.taskStore.Flush(); err != nil && a.logger != nil {
			a.logger.Printf("Save task progress: %v", err)
		}
	}
}
