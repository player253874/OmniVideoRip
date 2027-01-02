<div align="center">

<img src="website/assets/logo.png" alt="OmniVideoRip Logo" width="96" height="96" />

# OmniVideoRip

**Zero Paywalls. Zero F12 Hunting. 16-Thread Native HLS Speed for Windows.**

[English](README.md) · [日本語](README.ja.md)

[![Version](https://img.shields.io/badge/version-v2.3.2-ff3e32?style=flat-square)](CHANGELOG.md)
[![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20(x64)-0078d4?style=flat-square)](https://github.com/player253874/OmniVideoRip/releases/latest)
[![Stack](https://img.shields.io/badge/stack-Go%201.22%20%2B%20Wails-00add8?style=flat-square)](go.mod)
[![License](https://img.shields.io/badge/license-MIT-2ea44f?style=flat-square)](LICENSE)
[![Website](https://img.shields.io/badge/website-video.25387400.xyz-0c0e17?style=flat-square)](https://video.25387400.xyz/)

**[Download Latest Release](https://github.com/player253874/OmniVideoRip/releases/latest)** · [Official Website](https://video.25387400.xyz/) · [日本語サイト](https://video.25387400.xyz/?lang=ja) · [Changelog](CHANGELOG.md) · [Report a Bug](.github/ISSUE_TEMPLATE/bug_report.md)

</div>

---

## Why OmniVideoRip?

Saving online video on Windows shouldn't force you to choose between **$30/year paywalls**, **ad-ridden web converters that time out**, or **manually hunting `.m3u8` URLs in Chrome DevTools (`F12`)**.

**OmniVideoRip** is a lightweight (~13 MB), 100% local, MIT-licensed desktop video downloader built with **Go + Wails (WebView2)**. Paste a link, pick your quality, and let a custom **16-thread Go HLS engine** plus a **Zero-F12 CDP stream sniffer** do the heavy lifting.

| What Matters | **OmniVideoRip** | Paid Downloaders | Online Web Converters | Raw CLI (`yt-dlp`) |
| :--- | :---: | :---: | :---: | :---: |
| **Price & Resolution Cap** | **Free forever (MIT) · 4K/8K HDR unlocked** | $15–$45/yr · 720p free cap | Ads, popups & throttling | Free |
| **Protected / Embedded HLS Streams** | **Zero-F12 Auto-Sniff** (nested iframes + MIME) | Often fails | Fails on `Referer`/tokens | Manual F12 + `cURL` headers |
| **HLS Speed & Stability** | **16-thread Go engine + persistent resume** | Standard | Server queue & timeouts | Single/limited fragments |
| **Mixed-Resolution CDN Glitch Fix** | **Auto-detects 720p/480p jumps + GPU normalize** | No | No | No |
| **Privacy & Maintenance** | **100% local · Zero P2P · In-app SHA-256 updates** | Closed-source | Tracking & server uploads | Manual CLI maintenance |

---

## Core Capabilities

### 1. Zero-F12 Automatic Stream Sniffer (`Auto-Sniff`)
Stop opening DevTools (`F12`), filtering `m3u8`, and copying `Referer` / `Origin` headers by hand.
- **Native Go CDP Observer**: Automatically captures live HLS manifests—including streams buried inside **multi-layer cross-origin `<iframe>` players** and disguised extensions (e.g., `master.txt` served as `application/vnd.apple.mpegurl`).
- **Zero-Interference Verification Window**: When a site requires manual human verification (such as Cloudflare Turnstile), OmniVideoRip opens a clean isolated window with zero CDP Runtime interference; once you verify, it captures the stream headers automatically and closes the window.
- **Safe Auto-Scroll & Muted Playback**: On player pages that wait for interaction, it automatically scrolls to the player and triggers standard player APIs once the real content page loads—strictly skipping verification and ad frames. *(Manual `.m3u8` and `Copy as cURL` paste are still supported as a fallback.)*

### 2. 16-Thread Native Go HLS Engine + Mixed-Resolution Auto-Fix
- **Blazing Concurrent Downloads**: 16 parallel Go workers with native **AES-128 decryption**, adaptive retry backoff, and seamless `.ts` → `.mp4` merging.
- **Industry-First Mixed-Resolution Protection**: Some CDNs silently substitute missing `720p` segments with `480p` segments, causing playback to jump and rescale constantly. OmniVideoRip scans MPEG-TS H.264 SPS headers in milliseconds to warn you—or optionally **re-encodes to a single crisp resolution using GPU hardware acceleration (`NVENC` / `QSV` / `AMF`, with `libx264` fallback)**.

### 3. 1,200+ Supported Sites & Unified Download Hub
- **Built-in 1,227-Site Directory**: Searchable platform index covering YouTube (4K/8K HDR + guided `cookies.txt` import), Bilibili, X/Twitter, TikTok, Twitch, Vimeo, Niconico, MissAV, SupJav, and more.
- **Single & Batch Queue Workflows**: Fast resolution picker for single links, multi-URL batch queuing, persistent pause/resume across restarts, accurate fragment progress bars, and safe queue cleanup that **never kills active downloads**.

### 4. Zero-Config Networking & In-App Self-Updates
- **Automatic Proxy & DNS Fallback**: Inherits Windows system proxy, Clash, v2ray, and SOCKS5 automatically, with parallel fallback to encrypted/public DNS (`DoH`, `8.8.8.8`, `1.1.1.1`).
- **SHA-256 Verified One-Click Updates**: Update the **OmniVideoRip app itself**, `yt-dlp`, and `FFmpeg` directly inside the app—with full SHA-256 verification, rollback safety, and no repeat SmartScreen prompts.
- **4-Language Native UI**: English, Simplified Chinese (`zh-CN`), Traditional Chinese (`zh-TW`), and Japanese (`ja`) with instant switching.

---

## Download & Installation

Get the latest Windows x64 build from **[GitHub Releases](https://github.com/player253874/OmniVideoRip/releases/latest)** or **[video.25387400.xyz](https://video.25387400.xyz/)**:

| Package | Best For | Size |
| :--- | :--- | :--- |
| **Full Offline Bundle (`.zip`)** *(Recommended)* | Extract and run immediately — includes `OmniVideoRip.exe` plus pre-bundled `bin/` (`yt-dlp` & `FFmpeg`). | ~49 MB |
| **Standalone Portable (`.exe`)** | Minimal single executable — downloads verified runtime components on demand inside the app. | ~13 MB |

> **Requirements:** Windows 10 / 11 (64-bit) with Microsoft Edge WebView2 Runtime (pre-installed on modern Windows).
>
> **SmartScreen Notice:** Because OmniVideoRip is a free, community-driven open-source app without a commercial EV code-signing certificate, Windows SmartScreen may prompt on first launch. Verify the release SHA-256 checksum, click **More info → Run anyway**, and use the built-in **Check Update** button for future releases.

---

## Quick Start

1. **Paste & Download**: Drop any video URL into the bar, click **Analyze**, pick your format/resolution, and hit **Start Download**.
2. **Tough / Embedded Players**: Click **Auto-Sniff** (or let OmniVideoRip suggest it automatically). Complete any site check in the popup window if asked—OmniVideoRip grabs the stream and starts downloading automatically.
3. **Batch Queue**: Switch to **Batch Mode**, paste multiple links (one per line), and queue them all with persistent pause/resume.

---

## Build from Source

### Prerequisites
- **Go** `1.22+`
- **Node.js & npm** (for bundling `frontend/`)
- **Windows x64** with WebView2 Runtime

### Build & Verify

```powershell
# Resolve/verify bin/ components, build frontend, embed version info, and compile OmniVideoRip.exe
powershell -ExecutionPolicy Bypass -File .\build.ps1

# Run backend & frontend tests
go test -short ./... -count=1
go vet ./...
node --test frontend/task-snapshots.test.cjs
```

---

## Repository Structure

```text
OmniVideoRip/
├── app.go                      # Wails backend bindings, settings, in-app updater & sniffer bridge
├── main.go                     # Desktop entry point and window configuration
├── build.ps1                   # Windows release build & SHA-256 binary verification pipeline
├── frontend/                   # WebView2 desktop UI (HTML/CSS/JS, 4-language i18n, contract tests)
├── internal/
│   ├── executor/               # Concurrent task runner, pause/resume & safe queue lifecycle
│   ├── extractors/             # Universal router, 16-thread HLS engine, SPS normalizer & CDP sniffer
│   ├── netutil/                # System/local proxy auto-detection & parallel DNS fallback
│   ├── sidecars/               # SHA-256 verified yt-dlp & FFmpeg component updater
│   └── tasks/                  # Persistent JSON task queue & progress snapshots
└── website/                    # Official multi-language landing site & guides (Cloudflare Pages)
```

---

## Disclaimer & License

- **Legal Notice:** OmniVideoRip is designed strictly for personal archiving, offline study, and fair-use workflows involving content you have permission to save. It does not circumvent DRM or paid access controls. Users are solely responsible for complying with applicable copyright laws and website Terms of Service.
- **License:** Open-sourced under the [MIT License](LICENSE).
