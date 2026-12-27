package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"videodownloader/internal/extractors"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	appReleaseRepo      = "player253874/OmniVideoRip"
	appReleaseAssetName = "OmniVideoRip.exe"
	appChecksumAsset    = "SHA256SUMS.txt"
	maxAppUpdateBytes   = 256 << 20
)

var appSelfUpdateMu sync.Mutex

// AppUpdateInfo describes the latest release status for the OmniVideoRip desktop client.
type AppUpdateInfo struct {
	CurrentVersion  string `json:"currentVersion"`
	LatestVersion   string `json:"latestVersion"`
	HasUpdate       bool   `json:"hasUpdate"`
	ReleaseURL      string `json:"releaseUrl"`
	DownloadURL     string `json:"downloadUrl"`
	AssetSize       int64  `json:"assetSize"`
	ExpectedSHA256  string `json:"expectedSha256"`
	ReleaseNotes    string `json:"releaseNotes"`
	AutoCheckUpdate bool   `json:"autoCheckUpdate"`
}

func newAppUpdaterHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy: func(req *http.Request) (*url.URL, error) {
				return extractors.GetSystemProxyURL(req.URL)
			},
			ResponseHeaderTimeout: 25 * time.Second,
			TLSHandshakeTimeout:   15 * time.Second,
		},
	}
}

func normalizeVersionTag(raw string) string {
	v := strings.TrimSpace(raw)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	return v
}

func parseSemverParts(raw string) [3]int {
	clean := normalizeVersionTag(raw)
	if idx := strings.IndexAny(clean, "-+"); idx >= 0 {
		clean = clean[:idx]
	}
	parts := strings.Split(clean, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		if n, err := strconv.Atoi(strings.TrimSpace(parts[i])); err == nil && n >= 0 {
			out[i] = n
		}
	}
	return out
}

// compareSemver returns 1 if a > b, -1 if a < b, and 0 if equal.
func compareSemver(a, b string) int {
	pa := parseSemverParts(a)
	pb := parseSemverParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	return 0
}

func isAllowedAppReleaseAssetURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" || u.User != nil {
		return false
	}
	return strings.HasPrefix(u.Path, "/"+appReleaseRepo+"/releases/download/")
}

func parseSHA256FromChecksums(checksumText, targetAsset string) string {
	for _, line := range strings.Split(strings.ReplaceAll(checksumText, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 2 {
			continue
		}
		hash := strings.ToLower(strings.TrimSpace(fields[0]))
		name := strings.TrimPrefix(strings.TrimSpace(fields[1]), "*")
		if strings.EqualFold(filepath.Base(name), targetAsset) && len(hash) == sha256.Size*2 {
			if _, err := hex.DecodeString(hash); err == nil {
				return hash
			}
		}
	}
	return ""
}

func fetchChecksumFileDigest(ctx context.Context, client *http.Client, checksumURL, targetAsset string) (string, error) {
	if !isAllowedAppReleaseAssetURL(checksumURL) {
		return "", fmt.Errorf("unexpected checksum asset URL")
	}
	sources := []string{checksumURL, "https://ghproxy.net/" + checksumURL}
	var lastErr error
	for _, src := range sources {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "OmniVideoRip-Updater/"+appVersion)
		req.Header.Set("Cache-Control", "no-cache, no-store, max-age=0")
		req.Header.Set("Pragma", "no-cache")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || readErr != nil {
			lastErr = fmt.Errorf("checksum HTTP %d", resp.StatusCode)
			continue
		}
		if hash := parseSHA256FromChecksums(string(data), targetAsset); hash != "" {
			return hash, nil
		}
		lastErr = fmt.Errorf("checksum entry for %s not found", targetAsset)
	}
	return "", lastErr
}

func parseReleaseTagFromRedirectLocation(location string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(location))
	if err != nil || u.Scheme != "https" || u.Host != "github.com" || u.User != nil {
		return "", fmt.Errorf("untrusted release redirect location")
	}
	prefix := "/" + appReleaseRepo + "/releases/tag/"
	if !strings.HasPrefix(u.Path, prefix) {
		return "", fmt.Errorf("unexpected release redirect path: %s", u.Path)
	}
	tag := strings.TrimSpace(strings.TrimPrefix(u.Path, prefix))
	if tag == "" || strings.ContainsAny(tag, "/\\?#") || strings.Contains(tag, "..") {
		return "", fmt.Errorf("invalid release tag in redirect: %q", tag)
	}
	return tag, nil
}

// fetchLatestAppReleaseViaWebRedirect resolves the latest official tag via github.com/releases/latest
// HTTP 302 redirect and fetches official SHA256SUMS.txt, avoiding api.github.com 60 req/hr IP rate limits.
func fetchLatestAppReleaseViaWebRedirect(ctx context.Context, client *http.Client, currentVersion string) (AppUpdateInfo, error) {
	noRedirect := *client
	noRedirect.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}

	latestWebURL := "https://github.com/" + appReleaseRepo + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestWebURL, nil)
	if err != nil {
		return AppUpdateInfo{}, err
	}
	req.Header.Set("User-Agent", "OmniVideoRip-Updater/"+currentVersion)
	req.Header.Set("Cache-Control", "no-cache, no-store, max-age=0")
	req.Header.Set("Pragma", "no-cache")

	resp, err := noRedirect.Do(req)
	if err != nil {
		return AppUpdateInfo{}, err
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	resp.Body.Close()

	if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusMovedPermanently && resp.StatusCode != http.StatusTemporaryRedirect && resp.StatusCode != http.StatusPermanentRedirect {
		return AppUpdateInfo{}, fmt.Errorf("GitHub release redirect returned HTTP %d", resp.StatusCode)
	}

	tag, err := parseReleaseTagFromRedirectLocation(resp.Header.Get("Location"))
	if err != nil {
		return AppUpdateInfo{}, err
	}
	latestVer := normalizeVersionTag(tag)
	if latestVer == "" {
		return AppUpdateInfo{}, fmt.Errorf("empty release version tag")
	}

	releaseURL := "https://github.com/" + appReleaseRepo + "/releases/tag/" + tag
	exeURL := "https://github.com/" + appReleaseRepo + "/releases/download/" + tag + "/" + appReleaseAssetName
	checksumURL := "https://github.com/" + appReleaseRepo + "/releases/download/" + tag + "/" + appChecksumAsset
	if !isAllowedAppReleaseAssetURL(exeURL) || !isAllowedAppReleaseAssetURL(checksumURL) {
		return AppUpdateInfo{}, fmt.Errorf("invalid derived release asset URL")
	}

	hasUpdate := compareSemver(latestVer, currentVersion) > 0
	var exeDigest string
	if hasUpdate {
		hash, hashErr := fetchChecksumFileDigest(ctx, client, checksumURL, appReleaseAssetName)
		if hashErr != nil {
			return AppUpdateInfo{}, fmt.Errorf("fetch official SHA256SUMS.txt failed: %w", hashErr)
		}
		exeDigest = hash
	}

	return AppUpdateInfo{
		CurrentVersion: normalizeVersionTag(currentVersion),
		LatestVersion:  latestVer,
		HasUpdate:      hasUpdate,
		ReleaseURL:     releaseURL,
		DownloadURL:    exeURL,
		AssetSize:      0,
		ExpectedSHA256: exeDigest,
	}, nil
}

func fetchLatestAppRelease(ctx context.Context, client *http.Client, currentVersion string) (AppUpdateInfo, error) {
	// Prefer official web redirect + SHA256SUMS.txt first: zero api.github.com rate-limit consumption
	// and no 60s REST API edge cache lag.
	if info, err := fetchLatestAppReleaseViaWebRedirect(ctx, client, currentVersion); err == nil {
		return info, nil
	} else {
		// Fall back to GitHub REST API if web redirect or SHA256SUMS.txt failed.
		if apiInfo, apiErr := fetchLatestAppReleaseViaAPI(ctx, client, currentVersion); apiErr == nil {
			return apiInfo, nil
		} else {
			return AppUpdateInfo{}, fmt.Errorf("检查更新失败 (%v; API: %v)", err, apiErr)
		}
	}
}

func fetchLatestAppReleaseViaAPI(ctx context.Context, client *http.Client, currentVersion string) (AppUpdateInfo, error) {
	guarded := *client
	guarded.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || req.URL.Scheme != "https" || req.URL.Host != "api.github.com" {
			return fmt.Errorf("untrusted release metadata redirect")
		}
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+appReleaseRepo+"/releases/latest", nil)
	if err != nil {
		return AppUpdateInfo{}, err
	}
	req.Header.Set("User-Agent", "OmniVideoRip-Updater/"+currentVersion)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Cache-Control", "no-cache, no-store, max-age=0")
	req.Header.Set("Pragma", "no-cache")

	resp, err := guarded.Do(req)
	if err != nil {
		return AppUpdateInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return AppUpdateInfo{}, fmt.Errorf("GitHub Release API returned HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, (4<<20)+1))
	if err != nil {
		return AppUpdateInfo{}, err
	}
	if len(data) > 4<<20 {
		return AppUpdateInfo{}, fmt.Errorf("release metadata too large")
	}

	var release struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
		Body    string `json:"body"`
		Assets  []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
			Size   int64  `json:"size"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(data, &release); err != nil {
		return AppUpdateInfo{}, fmt.Errorf("parse release metadata failed: %w", err)
	}

	latestVer := normalizeVersionTag(release.TagName)
	if latestVer == "" {
		return AppUpdateInfo{}, fmt.Errorf("empty release version tag")
	}

	var exeURL, exeDigest, checksumURL string
	var exeSize int64
	for _, asset := range release.Assets {
		if asset.Name == appReleaseAssetName {
			exeURL = asset.URL
			exeSize = asset.Size
			if strings.HasPrefix(asset.Digest, "sha256:") {
				candidate := strings.ToLower(strings.TrimPrefix(asset.Digest, "sha256:"))
				if len(candidate) == sha256.Size*2 {
					if _, decErr := hex.DecodeString(candidate); decErr == nil {
						exeDigest = candidate
					}
				}
			}
		} else if asset.Name == appChecksumAsset {
			checksumURL = asset.URL
		}
	}

	if exeURL == "" || !isAllowedAppReleaseAssetURL(exeURL) {
		return AppUpdateInfo{}, fmt.Errorf("official release has no valid %s asset", appReleaseAssetName)
	}
	if exeSize <= 0 || exeSize > maxAppUpdateBytes {
		return AppUpdateInfo{}, fmt.Errorf("invalid release asset size: %d", exeSize)
	}
	if exeDigest == "" && checksumURL != "" {
		if hash, err := fetchChecksumFileDigest(ctx, client, checksumURL, appReleaseAssetName); err == nil {
			exeDigest = hash
		}
	}

	releaseURL := release.HTMLURL
	if releaseURL == "" {
		releaseURL = "https://github.com/" + appReleaseRepo + "/releases/latest"
	}

	return AppUpdateInfo{
		CurrentVersion: normalizeVersionTag(currentVersion),
		LatestVersion:  latestVer,
		HasUpdate:      compareSemver(latestVer, currentVersion) > 0,
		ReleaseURL:     releaseURL,
		DownloadURL:    exeURL,
		AssetSize:      exeSize,
		ExpectedSHA256: exeDigest,
		ReleaseNotes:   strings.TrimSpace(release.Body),
	}, nil
}

func downloadVerifiedAppBinary(ctx context.Context, client *http.Client, info AppUpdateInfo, destDir string, progressCb func(percent int, msg string)) (string, error) {
	if info.ExpectedSHA256 == "" {
		return "", fmt.Errorf("官方发布缺少 SHA-256 校验值，已拒绝自动覆盖安装")
	}
	if !isAllowedAppReleaseAssetURL(info.DownloadURL) {
		return "", fmt.Errorf("非官方下载地址，已拒绝下载")
	}

	sources := []string{
		info.DownloadURL,
		"https://ghproxy.net/" + info.DownloadURL,
		"https://mirror.ghproxy.com/" + info.DownloadURL,
	}

	var lastErr error
	for idx, src := range sources {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if progressCb != nil {
			if idx == 0 {
				progressCb(10, fmt.Sprintf("正在从 GitHub 下载 v%s 主程序...", info.LatestVersion))
			} else {
				progressCb(10, fmt.Sprintf("直连受阻，正在通过镜像节点 %d 下载并校验 SHA-256...", idx))
			}
		}

		stagedPath, err := downloadSingleAppSource(ctx, client, src, info, destDir, progressCb)
		if err == nil {
			return stagedPath, nil
		}
		lastErr = err
	}
	return "", fmt.Errorf("下载新版主程序失败: %w", lastErr)
}

func downloadSingleAppSource(ctx context.Context, client *http.Client, srcURL string, info AppUpdateInfo, destDir string, progressCb func(percent int, msg string)) (path string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srcURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "OmniVideoRip-Updater/"+appVersion)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	tmpFile, err := os.CreateTemp(destDir, ".OmniVideoRip-*.updating")
	if err != nil {
		return "", fmt.Errorf("目标目录不可写（请检查文件夹权限）: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() {
		tmpFile.Close()
		if err != nil {
			_ = os.Remove(tmpPath)
		}
	}()

	h := sha256.New()
	buf := make([]byte, 64*1024)
	var written int64
	lastEmit := time.Now()
	total := info.AssetSize
	if total <= 0 && resp.ContentLength > 0 {
		total = resp.ContentLength
	}

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if written+int64(n) > maxAppUpdateBytes {
				return "", fmt.Errorf("安装包超出安全大小限制")
			}
			if _, wErr := tmpFile.Write(buf[:n]); wErr != nil {
				return "", wErr
			}
			_, _ = h.Write(buf[:n])
			written += int64(n)

			if progressCb != nil && time.Since(lastEmit) >= 250*time.Millisecond {
				lastEmit = time.Now()
				pct := 15
				if total > 0 {
					pct = 12 + int((float64(written)/float64(total))*78)
					if pct > 90 {
						pct = 90
					}
					progressCb(pct, fmt.Sprintf("正在下载 v%s (%.1f / %.1f MB)...", info.LatestVersion, float64(written)/(1024*1024), float64(total)/(1024*1024)))
				} else {
					progressCb(pct, fmt.Sprintf("正在下载 v%s (%.1f MB)...", info.LatestVersion, float64(written)/(1024*1024)))
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", readErr
		}
	}

	if err = tmpFile.Sync(); err != nil {
		return "", err
	}
	if _, err = tmpFile.Seek(0, 0); err != nil {
		return "", err
	}
	header := make([]byte, 2)
	if _, err = io.ReadFull(tmpFile, header); err != nil || string(header) != "MZ" {
		return "", fmt.Errorf("下载的文件不是有效的 Windows 可执行程序")
	}
	if err = tmpFile.Close(); err != nil {
		return "", err
	}

	if info.AssetSize > 0 && written != info.AssetSize {
		return "", fmt.Errorf("文件大小校验失败: 实际 %d 字节，预期 %d 字节", written, info.AssetSize)
	}
	actualHash := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(actualHash, info.ExpectedSHA256) {
		return "", fmt.Errorf("SHA-256 校验不匹配，已中止替换以保护安全")
	}

	return tmpPath, nil
}

// replaceRunningExecutable hot-swaps a running Windows binary by moving the old image to .old first.
func replaceRunningExecutable(currentExe, stagedExe string) (string, error) {
	backupPath := currentExe + ".old"
	if _, err := os.Stat(backupPath); err == nil {
		if rmErr := os.Remove(backupPath); rmErr != nil {
			backupPath = fmt.Sprintf("%s.%s.old", currentExe, time.Now().Format("20060102150405"))
		}
	}

	if err := os.Rename(currentExe, backupPath); err != nil {
		return "", fmt.Errorf("无法重命名当前程序文件（可能缺少目录写权限）: %w", err)
	}

	if err := os.Rename(stagedExe, currentExe); err != nil {
		// Roll back immediately so the application binary is never left missing.
		_ = os.Rename(backupPath, currentExe)
		return "", fmt.Errorf("写入新版主程序失败（已自动回滚）: %w", err)
	}

	// Best-effort removal; on Windows while running this stays locked until next restart cleanup.
	_ = os.Remove(backupPath)
	return backupPath, nil
}

func (a *App) GetAutoCheckUpdate() bool {
	a.cfgMu.RLock()
	defer a.cfgMu.RUnlock()
	return a.autoCheckUpdate
}

func (a *App) SetAutoCheckUpdate(enabled bool) bool {
	a.cfgMu.Lock()
	a.autoCheckUpdate = enabled
	a.cfgMu.Unlock()
	a.SaveConfig()
	return enabled
}

// CheckAppUpdate checks GitHub Releases for a newer version of OmniVideoRip.
func (a *App) CheckAppUpdate() (AppUpdateInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	client := newAppUpdaterHTTPClient(20 * time.Second)
	info, err := fetchLatestAppRelease(ctx, client, appVersion)
	if err != nil {
		return AppUpdateInfo{
			CurrentVersion:  appVersion,
			AutoCheckUpdate: a.GetAutoCheckUpdate(),
		}, err
	}
	info.AutoCheckUpdate = a.GetAutoCheckUpdate()
	return info, nil
}

// UpdateAppSelf downloads, verifies SHA-256, and hot-swaps the running OmniVideoRip.exe binary.
func (a *App) UpdateAppSelf() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application is not ready")
	}
	if !appSelfUpdateMu.TryLock() {
		return "", fmt.Errorf("主程序更新正在进行中，请稍候")
	}
	defer appSelfUpdateMu.Unlock()

	emitProgress := func(pct int, msg string) {
		runtime.EventsEmit(a.ctx, "app:update:progress", map[string]interface{}{
			"percent": pct,
			"message": msg,
		})
	}
	emitError := func(err error) error {
		runtime.EventsEmit(a.ctx, "app:update:error", map[string]interface{}{
			"error": err.Error(),
		})
		return err
	}

	emitProgress(5, "正在检查 GitHub 最新版本并校验签名摘要...")

	exePath, err := os.Executable()
	if err != nil {
		return "", emitError(fmt.Errorf("无法定位当前主程序路径: %w", err))
	}
	if resolved, evalErr := filepath.EvalSymlinks(exePath); evalErr == nil && resolved != "" {
		exePath = resolved
	}

	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Minute)
	defer cancel()

	client := newAppUpdaterHTTPClient(5 * time.Minute)
	info, err := fetchLatestAppRelease(ctx, client, appVersion)
	if err != nil {
		return "", emitError(err)
	}
	if !info.HasUpdate {
		msg := fmt.Sprintf("当前 v%s 已是最新版本", info.CurrentVersion)
		runtime.EventsEmit(a.ctx, "app:update:done", map[string]interface{}{
			"updated": false,
			"version": info.CurrentVersion,
			"message": msg,
		})
		return info.CurrentVersion, nil
	}

	exeDir := filepath.Dir(exePath)
	stagedPath, err := downloadVerifiedAppBinary(ctx, client, info, exeDir, emitProgress)
	if err != nil {
		return "", emitError(err)
	}

	emitProgress(94, "SHA-256 校验通过，正在安全热替换主程序...")
	if _, err := replaceRunningExecutable(exePath, stagedPath); err != nil {
		_ = os.Remove(stagedPath)
		return "", emitError(err)
	}
	a.cfgMu.Lock()
	a.updatedExePath = exePath
	a.cfgMu.Unlock()

	runtime.EventsEmit(a.ctx, "app:update:done", map[string]interface{}{
		"updated": true,
		"version": info.LatestVersion,
		"message": fmt.Sprintf("v%s 已就绪（SHA-256 校验通过），即将自动重启...", info.LatestVersion),
	})
	return info.LatestVersion, nil
}

// RestartApp launches the updated executable and exits the current process.
func (a *App) RestartApp() error {
	a.cfgMu.RLock()
	exePath := a.updatedExePath
	a.cfgMu.RUnlock()

	if exePath == "" {
		var err error
		exePath, err = os.Executable()
		if err != nil {
			return err
		}
		if resolved, evalErr := filepath.EvalSymlinks(exePath); evalErr == nil && resolved != "" {
			exePath = resolved
		}
	}

	cmd := exec.Command(exePath)
	cmd.Dir = filepath.Dir(exePath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动新版程序失败: %w", err)
	}

	if a.ctx != nil {
		go func() {
			time.Sleep(250 * time.Millisecond)
			runtime.Quit(a.ctx)
		}()
	}
	return nil
}

func (a *App) autoCheckAppUpdateOnStartup() {
	const checkInterval = 30 * time.Minute
	lastNotifiedVer := ""

	runOnce := func() {
		if a.ctx == nil || !a.GetAutoCheckUpdate() {
			return
		}
		info, err := a.CheckAppUpdate()
		if err != nil || !info.HasUpdate {
			return
		}
		if info.LatestVersion == lastNotifiedVer {
			return
		}
		lastNotifiedVer = info.LatestVersion
		runtime.EventsEmit(a.ctx, "app:update:available", info)
	}

	if a.ctx == nil {
		return
	}
	initialTimer := time.NewTimer(3 * time.Second)
	select {
	case <-a.ctx.Done():
		initialTimer.Stop()
		return
	case <-initialTimer.C:
		runOnce()
	}

	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	for {
		select {
		case <-a.ctx.Done():
			return
		case <-ticker.C:
			runOnce()
		}
	}
}
