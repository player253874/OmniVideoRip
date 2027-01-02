# Changelog

All notable changes to **OmniVideoRip** are documented in this file.

---

## v2.3.2 (2027-01-02)

### Fixed
- **Zero-Interference Cloudflare Turnstile Handling in Zero-F12 CDP Sniffer (`internal/extractors/cdp_sniffer.go`)**:
  - Replaced root-level `Target.setAutoAttach` with passive `Target.setDiscoverTargets` (`page` + `iframe` filter) and selective `Target.attachToTarget`, ensuring Cloudflare Turnstile / CAPTCHA cross-origin iframes (`challenges.cloudflare.com`, `/cdn-cgi/challenge-platform/`) are never attached or sent CDP commands.
  - Removed unconditional `Runtime.evaluate` calls during Cloudflare challenge interstitials and before a verified real content page title is observed, eliminating the DevTools/Runtime detection signal that caused MissAV Turnstile verification to loop endlessly while preserving selective multi-layer player iframe capture and auto-play for sites like SupJav.

---

## v2.3.1 (2026-12-31)

### Fixed
- **Fragmented `yt-dlp` Download Progress Calculation (`internal/extractors/router.go`, `direct_m3u8.go`, `internal/executor/executor.go`)**: Parsed `(frag X/Y)` fragment counts as the primary progress metric for HLS/DASH streams instead of volatile `~ size` byte estimates, removed the bogus `50%` jump on non-percentage `[download]` status lines, reset progress cleanly when falling back from native HLS to `yt-dlp`, and stopped locking the progress bar permanently at transient high percentages.

---

## v2.3.0 (2026-12-31)

### Added
- **Safe Automatic Scroll-to-Player & Muted Auto-Play for CDP Sniffing (`internal/extractors/cdp_sniffer.go`, `frontend/src/i18n.js`)**: After the video page or embedded player iframe loads (strictly aborting without interaction whenever any anti-bot/CAPTCHA/Turnstile challenge or ad frame is detected), OmniVideoRip automatically scrolls lazy-loaded players into view, triggers standard player APIs (`jwplayer().play(true)`, `window.player.play()`, muted `<video>.play()`) with `userGesture: true` to avoid ad overlays, clicks standard open-source play buttons if needed, and selects an HLS-friendly `.btn-server` line on SupJav when no player iframe has loaded yet.

---

## v2.2.3 (2026-12-31)

### Fixed
- **Missing `.badge` & `.badge-status` Typography & Pill Styles (`frontend/src/styles.css`, `frontend/task-snapshots.test.cjs`)**: Added the missing `.badge` and `.badge-status` CSS definitions and aligned `.queue-action-btn` height, pill radius, and font size (`11.5px`) so queue status tags (`已暂停`, `排队中`, `已完成`, `失败`) and section count badges match neighboring controls seamlessly; added contract-test coverage for `.badge` and `.badge-status`.

---

## v2.2.2 (2026-12-31)

### Fixed
- **Auto-Sniff & Cookie Guide Modal Shell Polish (`frontend/src/index.html`, `frontend/src/styles.css`)**: Added missing rounded corners (`16px`), flex header/body/footer layout, proper symmetric inner padding (`18px 24px`), a fixed bottom action footer detached from the scrolling content, and a sleek dark thin scrollbar (replacing the bright native Windows scrollbar) so footer buttons never collide with modal borders.

---

## v2.2.1 (2026-12-31)

### Fixed
- **SupJav Multi-Layer Cross-Origin `<iframe>` & Non-`.m3u8` HLS Auto-Sniffing (`internal/extractors/cdp_sniffer.go`, `direct_m3u8.go`, `frontend/src/`)**:
  - Switched CDP attachment to the browser-level WebSocket endpoint (`/json/version`) with `Target.getTargets` bootstrap and recursive `Target.setAutoAttach` across every attached iframe/tab session, fixing missed stream requests inside 2nd/3rd-level embedded players (such as SupJav → relay iframe → FastStream / StreamWish / TVLogy).
  - Added `Network.responseReceived` HLS MIME-type detection (`application/vnd.apple.mpegurl`, `application/x-mpegurl`) with `#omni_hls=1` hint support so disguised playlists (e.g., `master.txt` or extensionless HLS URLs) are captured and routed directly to the 16-thread HLS downloader.
  - Tracked live page titles via `Target.targetInfoChanged` and updated the capture prompt to remind users to scroll down to the player and click Play on pages with large top banners.

---

## v2.2.0 (2026-12-31)

### Changed
- **Unified Main Workspace Layout Redesign (`frontend/src/index.html`, `styles.css`, `app.js`, `i18n.js`)**:
  - Replaced three stacked full-width settings rows (Download Path, Cookies, Mixed-Resolution HLS) with a single compact, wrap-friendly **Workspace Toolbar** right beneath the URL input, freeing ~130px of vertical focus.
  - Moved the **Auto-Sniff** button out of the crowded URL input into the unified toolbar with restrained styling, keeping the URL input focused on link entry and "Analyze Quality".
  - Streamlined the **Resolution Selector** into a compact embedded drawer with the "Start Download" CTA and close button aligned in the header and a crisp 4-column selectable quality grid.
  - Merged **Active Downloads** and **Current Queue** into one cohesive **Downloads Hub** panel with consistent typography, unified cards, subtle dividers, and human-readable titles decoded from `omni_title` / filenames instead of raw encoded stream URLs.

### Fixed
- **Localized Cloudflare Interstitial Title Filtering (`internal/extractors/cdp_sniffer.go`)**: Filtered Chinese/Japanese interstitial titles (`请稍候`, `請稍候`, `しばらくお待ちください`, `one moment`) so auto-sniffed videos fall back cleanly to their video ID/title instead of displaying `请稍候...`.
- **Platform Badge Sync on Language Change (`frontend/src/app.js`)**: Kept the URL platform indicator synced with the current input across locale changes and toggled the input clear button reliably.

---

## v2.1.0 (2026-12-31)

### Added
- **Universal Site-Wide Auto-Sniff Fallback & Quick Trigger (`internal/extractors/router.go`, `frontend/src/`)**: Extended silent headless CDP `.m3u8` fallback and automatic interactive sniffer prompting (`AUTO_SNIFF_RECOMMENDED`) from MissAV-only to SupJav, GGJav, RouVideo, HuangGuo, and any generic video website where standard extraction fails (excluding YouTube/Bilibili/TikTok/X/Instagram, network errors, and private/deleted videos).
- **One-Click Auto-Sniff Shortcut for Any Webpage (`frontend/src/app.js`, `index.html`, `i18n.js`)**: Upgraded the URL input bar badge into a `🎯 Auto-Sniff` shortcut available for any non-direct HTTP(S) webpage (except YouTube/Bilibili) and added tailored 4-locale copy for generic sites vs. Cloudflare-gated sites.

---

## v2.0.0 (2026-12-31)

### Added
- **Zero-F12 CDP Automatic `.m3u8` Stream Sniffer (`internal/extractors/cdp_sniffer.go`, `app.go`, `frontend/src/`)**: Built a zero-dependency pure-Go Chrome DevTools Protocol (CDP) network observer using the local Edge/Chrome browser. Supports both **Silent Background Capture** (attempts headless `.m3u8` sniffing and stops immediately if human verification is detected) and **Interactive Window Auto-Capture** (opens a dedicated window where passing verification or clicking Play automatically captures the `.m3u8` URL, `Referer`, `Origin`, and title, closes the window, and fills the app without manual F12 / Network filtering / Copy-Paste).
- **Safe Queue Clearing with Confirmation (`app.go`, `internal/executor/executor.go`, `frontend/src/`)**: Scoped the "Clear Queue & Cache" button strictly to non-running queue items (`ClearQueueTasks`) so active downloads and their caches are never interrupted. When queued or paused (in-progress) tasks exist, a confirmation modal lets users choose between clearing only completed/failed items or clearing all non-running queue items and caches.

### Fixed
- **MissAV `c.surrit.com` Primary Host & `missav123.com` Mirror Support (`internal/extractors/missav.go`, `hls.go`, `router.go`, `internal/tasks/store.go`)**: Prioritized `c.surrit.com` over `surrit.com` (whose legacy origin returns HTTP 403 for variant playlists), added `missav123.com` mirror support, and ensured resolution confirmation submits the resolved stream URL (`state.currentMetaData.url`).

---

## v1.9.0 (2026-12-28)

### Added
- **Mixed-Resolution HLS Segment Detection & Optional Auto Re-Encode (`internal/extractors/hls_resolution.go`, `hls.go`, `app.go`, `frontend/src/`)**: Added a fast pure-Go MPEG-TS H.264 SPS resolution scanner during HLS merging to detect playlists where CDN fallback injects lower-resolution segments (e.g., `854x480` mixed into `1280x720`). By default, merges remain instant lossless `-c copy` and display a clear warning notice on the completed task card; users can toggle **Auto-unify resolution** (persisted in `config.json`) to automatically re-encode only mixed-resolution streams to a constant max resolution with GPU hardware encoder preference (`h264_nvenc` / `h264_qsv` / `h264_amf`, automatic `libx264` fallback) and live progress updates.

---

## v1.8.9 (2026-12-28)

### Fixed
- **RouVideo (`rou.video`) TanStack Router & PNG `roUd` HLS Extractor Update (`internal/extractors/rouvideo.go`, `internal/extractors/rouvideo_live_test.go`)**: Adapted metadata & `ev` stream extraction to `rou.video`'s new TanStack Router (`$_TSR.router`) + Schema.org `VideoObject` JSON-LD format (preserving legacy `__NEXT_DATA__` compatibility), and added PNG `roUd` ancillary-chunk zlib unwrapping for both HLS manifests (`index.png`) and segments.

---

## v1.8.8 (2026-12-28)

### Fixed
- **Unified Modal Footer & Button Design (`frontend/src/styles.css`, `frontend/task-snapshots.test.cjs`)**: Added missing `.button-primary` and `.button-cookie-help` CSS definitions, set consistent default `.button` padding/sizing, aligned modal footer action buttons (`启动独立小窗口打开` / `我知道了，返回主界面`) with the rest of the modal design system (including right-aligned single-action footers), and added an automated CSS button-class check to the frontend contract test suite.

---

## v1.8.7 (2026-12-28)

### Fixed
- **Direct `.m3u8` `yt-dlp` Fallback Filename Collision & Header Retry (`internal/extractors/direct_m3u8.go`, `internal/extractors/router.go`)**: Preserved `omni_title` (and path-hashed fallback titles for generic `video.m3u8` paths) when falling back to `yt-dlp` so multiple `.m3u8` tasks never collide on `video [video].mp4`, and retried distinct `Origin` candidates on HTTP 403.
- **cURL Stream Title Injection & Analyze Re-Entrancy Guard (`frontend/src/app.js`)**: Appended `omni_title` even when `Copy as cURL` already populated `omni_referer`/`omni_origin`, removed duplicate click+submit bindings on the Analyze button, and guarded `analyzeSingleVideo()` against concurrent re-entry.
- **Direct `.m3u8` Resume Cache Cleanup Alignment (`internal/extractors/hls.go`, `internal/extractors/supjav.go`)**: Unified HLS task resume directories with `CleanupTaskResumeCache` so deleting `.m3u8` or mirror tasks removes all temporary segment folders cleanly.
- **Sidecar Updaters (`yt-dlp` / `ffmpeg`) Proxy & API 403 Fallback (`internal/sidecars/`, `app_updater.go`)**: Enabled Windows registry proxy detection for component updates, added official GitHub 302 + `SHA2-256SUMS` / `checksums.sha256` fallback when `api.github.com` returns 403/429, switched app redirect probing from `HEAD` to `GET` (`ErrUseLastResponse`) for proxy compatibility, and added permanent frontend-backend contract tests (`frontend/task-snapshots.test.cjs`).

---

## v1.8.6 (2026-12-28)

### Fixed
- **In-App Updater GitHub API HTTP 403 Rate-Limit Fix (`app_updater.go`, `app_updater_test.go`)**: Switched release version discovery to resolve the official `https://github.com/player253874/OmniVideoRip/releases/latest` HTTP 302 redirect and official `SHA256SUMS.txt` first (falling back to `api.github.com` only if needed), completely avoiding shared proxy IP 60 req/hr unauthenticated API 403 rate limits and 60s REST API cache lag while keeping strict SHA-256 verification.

---

## v1.8.5 (2026-12-28)

### Fixed
- **Direct `.m3u8` / MissAV `403 Forbidden` Fix (`internal/extractors/direct_m3u8.go`, `internal/extractors/supjav.go`, `internal/extractors/hls.go`, `internal/extractors/missav.go`, `internal/extractors/router.go`)**: Switched HLS playlist & segment requests to proper browser CORS headers (`Accept: */*`, `Sec-Fetch-Mode: cors`, `Sec-Fetch-Dest: empty`, matching `Origin`), added automatic Referer/Origin probing (origin-only, full page, MissAV mirror origins, empty fallback), forwarded `--add-header Origin:...` on `yt-dlp` fallback, and added `Copy as cURL (cmd)` + `Origin` header extraction.

---

## v1.8.4 (2026-12-28)

### Fixed
- **Pause & Resume Stuck in Queue (`internal/extractors/router_sys.go`, `internal/extractors/router.go`, `internal/extractors/hls.go`, `internal/executor/executor.go`)**: Configured Windows subprocess cancellation to terminate the entire child process tree (`taskkill /F /T /PID` with `WaitDelay` and stdout/stderr pipe-close safety net) so PyInstaller `yt-dlp.exe` / `ffmpeg.exe` child processes no longer hold pipes open after clicking Pause and block `Executor` from restarting resumed tasks.

---

## v1.8.3 (2026-12-28)

### Fixed
- **In-App Update Cache Busting & Periodic Background Recheck (`app_updater.go`, `frontend/src/app.js`)**: Added `Cache-Control: no-cache, no-store, max-age=0` and `Pragma: no-cache` headers to GitHub Release checks so manual checks do not hit stale 60s CDN/proxy cache right after a release; upgraded background auto-check to re-poll every 30 minutes while the app stays open; preserved the pre-swap executable path for `RestartApp()`; and cleared overlapping progress-card hide timers on repeated clicks.

---

## v1.8.2 (2026-12-28)

### Fixed
- **Cloudflare F12 Modal ReferenceError Hotfix (`frontend/src/app.js`)**: Fixed a typo (`PLATFORM_META` -> `PLATFORM_MAP`) in `getCloudflareModalSiteName` introduced in `v1.8.1` that prevented the anti-bot F12 modal from opening for MissAV and other non-SupJav sites, and added a frontend regression test covering MissAV/SupJav modal adaptation and stream hint decoration (`frontend/task-snapshots.test.cjs`).

---

## v1.8.1 (2026-12-28)

### Fixed
- **Cross-Site Anti-Bot / Cloudflare F12 Modal Adaptation (`frontend/src/app.js`, `frontend/src/index.html`, `frontend/src/i18n.js`)**: Stopped mislabeling MissAV and other Cloudflare-protected sites as "SupJav" when opening the F12 `.m3u8` / cURL extraction guide; dynamically displays the detected platform/domain name across all 4 locales (`zh-CN`, `en`, `ja`, `zh-TW`), prioritizes YouTube bot-check modal routing, and injects `omni_referer` and `omni_title` hints for non-SupJav sites as well.
- **YouTube Cookie-Less Analysis Fallback (`internal/extractors/router.go`)**: Aligned `Analyze()` with the download pipeline so cookie-less YouTube metadata requests automatically try `web_embedded` → `android` → default client before surfacing a bot-check prompt, and broadened cookie-less YouTube download fallback beyond HTTP 403.

---

## v1.8.0 (2026-12-18)

### Added
- **In-App Manual & Auto Self-Updater (`app_updater.go`, `frontend/src/app.js`)**: Added startup automatic update checks (configurable via `AutoCheckUpdate` toggle persisted in `config.json`), a one-click manual update button in the version bar, and an update banner with live download progress, strict GitHub SHA-256 + PE header verification, Windows `.old` hot-swap replacement with automatic rollback on error, and automatic app restart (avoiding SmartScreen MOTW warnings on subsequent upgrades).

---

## v1.7.0 (2026-12-18)

### Added
- **HuangGuo (`huangguo.com`) Native Extractor (`internal/extractors/huangguo.go`)**: Added metadata analysis and multi-threaded HLS downloading (with standard RFC 8216 AES-128-CBC segment decryption, MP4 merge, MP3 audio extraction, dynamic API base discovery, and `?episode=N` selection) for `huangguo.com`, `huangguo.me`, `huangguo25.com`, and `huangguo27.com`.

---

## v1.6.7 (2026-12-08)

### Improved
- **Desktop Bottom Banner Unified to `728x90` (`frontend/src/index.html`, `frontend/src/styles.css`)**: Updated the bottom desktop banner slot to match the top full-width `728x90` frame (`ad-728`) with unified `98px` card minimum height.
- **Website Top / Middle / Bottom Responsive Banners (`website/index.html`)**: Upgraded the landing page to render 3 isolated responsive ad slots (`728x90` on desktop viewports, automatically switching to `320x50` on mobile viewports) with empty-slot auto-collapse.
- **Faster CI Archive Downloads (`build.ps1`)**: Disabled PowerShell download progress UI (`$ProgressPreference = "SilentlyContinue"`) to avoid slow `Invoke-WebRequest` transfers during release builds.

---

## v1.6.6 (2026-12-08)

### Improved
- **Desktop Ad Delivery via Public Web Frames (`frontend/src/index.html`)**: Switched desktop top (`728x90`) and bottom (`320x50`) banner frames to load via dedicated public endpoints (`ad-728.html` / `ad-320.html` on `video.25387400.xyz`) so ad requests always carry a valid HTTPS origin and can be updated server-side without rebuilding binaries.
- **Website Migration, SEO & Auto-Collapse Banners (`website/`)**: Migrated the official site to Cloudflare Pages (`https://video.25387400.xyz/`), enhanced structured data (`WebSite`, `SoftwareApplication`, `FAQPage`), Open Graph, Twitter cards, and multi-language `sitemap.xml`, and added automatic collapsing for blocked/empty ad containers.
- **Automated Windows Release Workflow (`.github/workflows/release.yml`)**: Added tag-triggered CI builds producing `OmniVideoRip.exe`, `OmniVideoRip-<tag>-full.zip`, and `SHA256SUMS.txt`.

---

## v1.6.5 (2026-11-14)

### Improved
- **Locked Binary Hot-Swap on Windows (`build.ps1`)**: Stages builds to `OmniVideoRip.exe.new` and, when `OmniVideoRip.exe` is locked by a running instance, renames the running binary to `OmniVideoRip.exe.old` (or a timestamped `.old` fallback) so the fresh `OmniVideoRip.exe` lands immediately without interrupting active downloads.
- **Automatic `.old` Backup Cleanup (`app.go`)**: Cleans unlocked `OmniVideoRip.exe*.old` backups automatically on startup and added `appVersion` unification across single/batch task metadata (`ClientVersion`).

---

## v1.6.4 (2026-11-14)

### Changed
- **Unified Supported Site Count to `1,200+`**: Updated all desktop UI labels, i18n translations (`zh-CN`, `en`, `ja`, `zh-TW`), metadata, and platform list descriptions in `frontend/src/` from `1,800+` / `1,850+` to `1,200+` to match the website and actual dataset (`1,227` platforms).

---

## v1.6.3 (2026-11-14)

### Fixed
- **Protected `cookies.txt` Against `yt-dlp` Overwrite (`prepareTempCookieCopy`)**: Cloned imported `cookies.txt` files to an isolated temporary file per extraction/download call so `yt-dlp`'s cookie-jar write-back never corrupts or invalidates the user's original exported cookie file during retries or concurrent batch runs.
- **Updated Cookie Export Guide for Session Longevity**: Added clear instructions in `#youtube-cookie-modal` recommending Incognito/InPrivate export (and closing the incognito window directly) to avoid rapid YouTube cookie rotation.

---

## v1.6.2 (2026-11-14)

### Fixed
- **Clean Download Output Folder (Relocated Resume Cache)**: Moved `.omnivideorip-resume-*` temporary task directories from the user's download folder (`outDir`) into the OS application cache directory (`os.UserCacheDir()/OmniVideoRip/resume`) while keeping cross-volume file moves working seamlessly (`moveFile`) and cleaning completed/empty temp cache folders automatically.

---

## v1.6.1 (2026-11-14)

### Added & Fixed
- **Simplified `cookies.txt` Import & Interactive Step-by-Step Guide Modal**: Removed unreliable Windows direct browser DB reading (`Chrome`/`Edge` lock & App-Bound Encryption issues) in favor of a clear `cookies.txt` workflow, complete with a guided 3-step modal (`Get cookies.txt LOCALLY` extension store link, export instructions, and one-click file import).
- **Batch Quality Selector**: Added a shared quality selector (`Best`, `1080P`, `720P`, `480P`, `Audio MP3`) to the batch download action bar (`SubmitBatchDownloadsWithQuality`).
- **Fixed Queue List Jumping & Header Version Sync**: Fixed `Store.List()` random Go map ordering and JS string-subtraction `NaN` sorting in `renderQueuePanel` so failed/queued tasks stay in deterministic order; synced `.version-badge` and native window title (`OmniVideoRip v1.6.1`).

---

## v1.6.0 (2026-11-14)

### Added & Fixed
- **Account Cookies Authentication (`Browser` & `cookies.txt`)**: Added a compact cookie source selector (`Edge`, `Chrome`, `Firefox`, `Brave`, or local Netscape `cookies.txt`) persisted in `config.json` and applied across both metadata analysis (`Analyze`) and queued downloads.
- **Clear YouTube Bot Check & Error Diagnostics**: Fixed `ExtractorRouter.Analyze` discarding `yt-dlp` stderr behind a generic network error message. Surfaced structured diagnostics (`YOUTUBE_BOT_CHECK`, `COOKIE_DB_LOCKED`, DNS/network errors, and raw upstream `ERROR:` lines) with 4-language remediation guidance.
- **Improved Windows JS Runtime Discovery & Cookie-Compatible Client Routing**: Added standard Windows `node.exe` / `deno.exe` path fallbacks for GUI launches and avoided forcing `web_embedded` when account cookies are configured.

---

## v1.5.3 (2026-11-13)

### Added & Improved
- **F12 & cURL Stream Extraction Guidance (`SupJav`)**: Replaced automated browser-based cookie probing with a clear, reliable `F12` DevTools `.m3u8` / `Copy as cURL` workflow guide across all 4 desktop UI languages (`zh-CN`, `zh-TW`, `en`, `ja`).
- **Website Overhaul (`website/`)**: Rebuilt the official landing site with a dark architectural palette matched to the app icon, independent product positioning, `1,200+` (`1,227` indexed) unified site metrics, OS compatibility metadata (`Windows 10/11 x64`), and multi-language parity.

---

## v1.5.2 (2026-08-26)

### Added
- **In-App Component Update System**: Added one-click component updates in **Settings -> Components** with upstream release manifest verification, SHA-256 checksum validation, and Windows atomic binary replacement (`internal/sidecars`).
- **Task Deletion Cache Cleanup**: Deleting a task in **Queue** or **History** now prompts whether to also purge residual `.tmp` and segment cache files on disk (`DeleteTaskWithOption`).
- **Direct HTTP/cURL Stream Engine**: Added direct downloader routing for pasted `.mp4` / `.m3u8` stream links and `Copy as cURL` commands, preserving `Cookie`, `Referer`, and `User-Agent` headers automatically.
- **SupJav Cloudflare Bypass Guidance**: Detects Turnstile/JS challenges cleanly and guides users to copy the target embed source or direct stream URL.

### Fixed & Improved
- **Unified Site Count Copy**: Removed inconsistent marketing figures and synchronized platform statistics around the actual `1,227`-entry directory.
- **Download Speed & Resume Reliability**: Tuned 16-thread Go HLS downloader concurrency, added automatic retry backoff, and fixed filename sanitization edge cases.
- **Persistent Queue Recovery**: Unfinished tasks are restored automatically in a paused state across restarts instead of disappearing.

---

## v1.5.1 (2026-08-24)

### Changed
- **Refactored Architecture**: Split `app.go` and `frontend/src/main.js` into focused domain packages (`internal/netutil`, `internal/extractors`, `internal/downloader`, `internal/tasks`, and modular frontend scripts).
- **Task State Snapshots**: Switched task sync updates to structured state snapshots, eliminating brittle progress parsing and duplicated status text.
- **Consistent 4-Language I18n**: Normalized all UI labels and status badges across `zh-CN`, `zh-TW`, `en`, and `ja` (`frontend/src/i18n.js`).

### Fixed
- **SupJav Embed Extraction**: Handled multi-mirror `data-link` extraction and fallback retry behavior across embed providers.
- **X (Twitter) Direct CDN Downloads**: Improved direct CDN stream selection, resolution labeling, and file write buffering.

---

## v1.5.0 (2026-08-20)

### Added
- **1,200+ Supported Sites Directory Modal**: Added an interactive, searchable modal indexing `1,227` supported sites (`frontend/src/platforms-data.js`) with category filtering.
- **Multi-Language Platform Notes**: Added localized usage notes for popular platforms.

---

## v1.4.1 (2026-08-18)

### Fixed
- **Proxy Inheritance for Subprocesses**: Fixed proxy environment variables (`HTTP_PROXY` / `HTTPS_PROXY`) not always propagating to spawned media workers.
- **UTF-8 Windows Path Handling**: Fixed occasional path encoding glitches when saving downloads into folders containing non-ASCII characters.

---

## v1.4.0 (2026-08-15)

### Added
- **X (Twitter) Native Go Extractor**: Built a dedicated Go extractor (`internal/extractors/twitter.go`) resolving tweet media metadata and direct CDN MP4 streams with zero external latency.
- **Parallel DNS Fallback**: Added custom Go `net.Dialer` fallback resolving via encrypted DoH (`dns.google` / `cloudflare-dns.com`) and public UDP DNS (`8.8.8.8`, `1.1.1.1`) when local system DNS fails.

---

## v1.3.9 (2026-08-12)

### Fixed
- **Dark Theme Contrast & Scrollbars**: Improved contrast for secondary labels and custom scrollbars on Windows 10/11 WebView2.
- **Audio/Video Merge Progress**: Fixed progress bar stalling around `90%` during final container muxing.

---

## v1.3.8 (2026-08-10)

### Added
- **Multi-Language Support (i18n)**: Introduced full UI localization for Simplified Chinese, Traditional Chinese, English, and Japanese with persisted preferences.

---

## v1.3.7 (2026-08-09)

### Fixed
- **Windows Console Window Flash**: Applied `CREATE_NO_WINDOW` (`HideWindow: true`) across all spawned background tools so command windows never flash on screen.

---

## v1.3.5 (2026-08-08)

### Added
- **SupJav Native HLS Extractor**: Implemented native Go scraping + concurrent `.ts` segment downloader with AES-128 key decryption (`internal/extractors/supjav.go`).

---

## v1.3.4 (2026-08-06)

### Fixed
- **Bilibili High-Bitrate Audio+Video Merging**: Fixed cases where 1080P+ DASH audio and video tracks remained separated instead of muxing cleanly into `.mp4`.

---

## v1.3.3 (2026-08-05)

### Added
- **Smart Local Proxy Detection**: Automatically inspects Windows Registry Internet Settings plus common local proxy ports (`Clash` 7890, `v2ray` 10808/10809, `SOCKS5` 1080).

---

## v1.3.2 (2026-08-04)

### Fixed
- **Duplicate Task Guard**: Prevented queueing the same URL multiple times simultaneously.

---

## v1.3.1 (2026-08-03)

### Improved
- **Format Picker Sorting**: Sorted extracted streams cleanly from highest to lowest resolution with codec and estimated file size labels.

---

## v1.3.0 (2026-08-01)

### Added
- **Download Queue & Task History Views**: Added dedicated sidebar views for active transfers, paused items, and completed downloads (`Show in Folder` shortcut included).

---

## v1.2.2 (2026-07-28)

### Fixed
- **Filename Sanitization**: Stripped reserved Windows filename characters (`< > : " / \ | ? *`) cleanly before writing output files.

---

## v1.2.1 (2026-07-25)

### Improved
- **Custom Output Directory**: Added native Windows folder picker dialog and persistent download path saving.

---

## v1.2.0 (2026-07-20)

### Added
- **Real-Time Speed & ETA Telemetry**: Added live throughput (`MB/s`), percentage progress bars, and remaining-time telemetry in the UI.

---

## v1.1.2 (2026-07-15)

### Fixed
- **WebView2 Initialization Stability**: Resolved occasional blank-window startup races on slower Windows hosts.

---

## v1.0.0 (2026-07-10)

### Added
- **Initial Release**: Launched **OmniVideoRip** Windows desktop client built on Go + Wails (`v2`) with universal media parsing, thumbnail/duration preview, and one-click MP4 saving.
