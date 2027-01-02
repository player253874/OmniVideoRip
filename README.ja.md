<div align="center">

<img src="website/assets/logo.png" alt="OmniVideoRip Logo" width="96" height="96" />

# OmniVideoRip

**課金なし・F12開発者ツール不要。リンクを貼るだけで、16スレッドHLS爆速保存。**

[English](README.md) · **日本語**

[![Version](https://img.shields.io/badge/version-v2.3.2-22d3ee?style=flat-square)](CHANGELOG.md)
[![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20(x64)-0078d4?style=flat-square)](https://github.com/player253874/OmniVideoRip/releases/latest)
[![Stack](https://img.shields.io/badge/stack-Go%201.22%20%2B%20Wails-00add8?style=flat-square)](go.mod)
[![License](https://img.shields.io/badge/license-MIT-2ea44f?style=flat-square)](LICENSE)
[![Website](https://img.shields.io/badge/website-video.25387400.xyz-0c0e17?style=flat-square)](https://video.25387400.xyz/?lang=ja)

**[最新版をダウンロード (Releases)](https://github.com/player253874/OmniVideoRip/releases/latest)** · [公式サイト](https://video.25387400.xyz/?lang=ja) · [日本語ガイド・比較ブログ](https://video.25387400.xyz/blog/) · [更新履歴](CHANGELOG.md) · [不具合を報告](https://github.com/player253874/OmniVideoRip/issues)

</div>

---

## なぜ OmniVideoRip なのか？

Windows で動画をオフライン保存するだけなのに、**高額なサブスク課金・720p画質制限**、**広告だらけで途中で止まるオンライン変換サイト**、あるいは**毎回 F12 で `.m3u8` やヘッダーを手作業コピーする手間**に悩まされる必要はありません。

**OmniVideoRip** は、**Go + Wails (WebView2)** で作られた軽量（約13MB）・完全ローカル動作・MITライセンスの無料デスクトップ動画ダウンローダーです。独自の **16スレッド Go製 HLS エンジン** と **F12不要の自動ストリーム検出エンジン** を組み合わせ、貼るだけで速く・確実に標準 MP4 へ保存できます。

| 比較ポイント | **OmniVideoRip** | 有料ダウンローダー | オンライン保存サイト | CLI単体 (`yt-dlp`) |
| :--- | :---: | :---: | :---: | :---: |
| **料金・画質制限** | **完全無料 (MIT)・4K/8K HDR 解放** | 年額課金・無料版720p制限 | 広告・ポップアップ・速度制限 | 無料 |
| **埋め込み / 保護HLS取得** | **F12不要の自動検出**（多層iframe・MIME対応） | 失敗が多い | `Referer`/トークンで失敗 | 手動F12＋`cURL`必須 |
| **HLS速度・安定性** | **16スレッド並行＋中断レジューム** | 標準 | サーバー待ち・タイムアウト | 低並列・設定が必要 |
| **解像度混在の自動修復** | **720p/480p跳ね検出＋GPU統一再エンコード** | 非対応 | 非対応 | 非対応 |
| **安全性・メンテナンス** | **完全ローカル・P2Pなし・アプリ内SHA-256更新** | クローズドソース | 追跡・サーバー経由 | 手動コマンド更新 |

---

## 選ばれる4つのコア機能

### 1. F12不要の自動ストリーム検出（Auto-Sniff）
Chrome/Edge の開発者ツール（`F12`）を開いて `m3u8` を探したり、`Referer` / `Origin` を手動コピーしたりする作業はもう不要です。
- **ネイティブ Go CDP 監視**：**多層クロスドメイン `<iframe>`** の奥にあるプレイヤーや、拡張子を偽装した HLS（`master.txt` / `application/vnd.apple.mpegurl` 等）も自動で検出します。
- **認証を邪魔しない専用ウィンドウ**：Cloudflare Turnstile 等の人間認証が必要なページでは、CDP の実行干渉をゼロにした独立ウィンドウを起動。手動でチェックを通過すると、ストリーム URL と必要ヘッダーを自動で取得してウィンドウを閉じます。
- **プレイヤー自動スクロール＆ミュート再生**：再生ボタンを押さないと読み込みが始まらないサイトでも、本編ページ遷移後に自動でプレイヤーを検出して安全に読み込みを開始します（認証・広告フレームには一切触れません）。※従来の `.m3u8` / `Copy as cURL` 直接貼り付けにも対応。

### 2. 16スレッド Go製 HLS エンジン ＆ 解像度混在の自動修復
- **高速・高安定な分割取得**：16並列ワーカー、ネイティブ **AES-128 復号**、指数バックオフによる自動リトライ、FFmpeg によるシームレスな `.ts` → `.mp4` 結合を搭載。
- **再生中の画面サイズ跳ねを根本解決**：一部 CDN で欠損した `720p` セグメントが `480p` に差し替わり、再生中に画面がガタつく問題を MPEG-TS の H.264 SPS ヘッダー解析でミリ秒検出。警告表示に加え、オプションで **GPU ハードウェア支援（NVENC / QSV / AMF、非対応時は `libx264` 自動フォールバック）による均一解像度リエンコード** に対応しています。

### 3. 1,200+ サイト対応 ＆ 統一ダウンロードハブ
- **1,227サイト検索名簿を内蔵**：YouTube（4K/8K HDR・`cookies.txt` インポートガイド付き）、Bilibili、X (Twitter)、TikTok、Twitch、Vimeo、ニコニコ動画、MissAV、SupJav など幅広いプラットフォームをカバー。
- **単発＆一括キュー管理**：単リンクの画質選択、複数URLの一括キュー登録、アプリ再起動をまたぐ一時停止・再開、正確なフラグメント進捗表示、そして**ダウンロード中タスクを絶対に巻き込まない安全なキュー整理**を備えています。

### 4. 設定不要のネットワーク最適化 ＆ アプリ内ワンクリック更新
- **プロキシ継承＆DNSフォールバック**：Windows システムプロキシや Clash / v2ray / SOCKS5 を自動検出。名前解決に失敗しても暗号化DNS（DoH）や `8.8.8.8` / `1.1.1.1` へ並列フォールバックします。
- **SHA-256 検証付きアプリ内更新**：**アプリ本体**、`yt-dlp`、`FFmpeg` をすべてアプリ内からワンクリック更新（SHA-256 チェックサム検証＆ロールバック対応）。毎回の再ダウンロードによる SmartScreen 警告の手間も省けます。
- **P2P通信なし・4言語ネイティブUI**：HTTP/HTTPS 直接通信のみで P2P（BitTorrent 等）のようにIP公開や自動アップロードが発生しません。日本語・英語・簡体字・繁体字中国語をワンクリック切替可能。

---

## ダウンロードと導入

**[GitHub Releases](https://github.com/player253874/OmniVideoRip/releases/latest)** または **[公式サイト](https://video.25387400.xyz/?lang=ja)** から最新版を入手できます。

| パッケージ | おすすめ用途 | サイズ |
| :--- | :--- | :--- |
| **完全オフライン版 (`.zip`)** *(推奨)* | 解凍してすぐ起動可能。`OmniVideoRip.exe` と `bin/`（`yt-dlp`・`FFmpeg`）をすべて同梱。 | 約49 MB |
| **軽量ポータブル版 (`.exe`)** | 単一の実行ファイル。不足コンポーネントは起動後にアプリ内から自動取得。 | 約13 MB |

> **動作環境**：Windows 10 / 11（64ビット）、Microsoft Edge WebView2 ランタイム（標準搭載）。
>
> **Windows SmartScreen について**：商用コード署名証明書を使用していないオープンソースソフトのため、初回起動時のみ警告が表示されることがあります。Releases の SHA-256 ハッシュを確認のうえ「詳細情報」→「実行」で起動してください。2回目以降の更新はアプリ内アップデータから安全に行えます。

---

## 3ステップでかんたん保存

1. **URLを貼って解析**：動画ページのURLを貼り付けて **解析** をクリックし、画質を選んで **ダウンロード開始**。
2. **埋め込み・認証付きサイト**：**自動検出（Auto-Sniff）** をクリック（解析失敗時は自動案内）。必要に応じてポップアップ上で認証を済ませるだけで、ストリームを自動回収して保存を開始します。
3. **複数動画の一括保存**：**一括ダウンロード** タブに複数URLを貼り付ければ、順番に安定取得できます。

詳しい日本語マニュアル・比較記事は公式ブログをご覧ください：
- [OmniVideoRip の使い方完全ガイド（導入〜保存）](https://video.25387400.xyz/blog/omnivideorip-kaikata/)
- [4K Video Downloader との違い（料金・対応サイト数・並列性能）](https://video.25387400.xyz/blog/4k-video-downloader-hikaku/)
- [Windows で .m3u8（HLS）をMP4に保存する手順](https://video.25387400.xyz/blog/m3u8-hls-windows-download/)
- [オンライン保存サイトが不安定な理由とPCソフトの比較](https://video.25387400.xyz/blog/online-video-downloader-risk/)
- [BitTorrent の警告状リスクと HTTP 直下の違い](https://video.25387400.xyz/blog/bittorrent-vs-http-download-risk/)

---

## ソースコードからビルドする

### 必要な環境
- **Go** `1.22` 以上 / **Node.js & npm** / **Windows x64**（WebView2 ランタイム搭載）

```powershell
# 依存バイナリの検証・フロントエンドビルド・本番実行ファイル生成を一括実行
powershell -ExecutionPolicy Bypass -File .\build.ps1

# テストと静的解析
go test -short ./... -count=1
go vet ./...
node --test frontend/task-snapshots.test.cjs
```

---

## ライセンスと免責事項

- **ライセンス**：[MIT License](LICENSE) のもとで公開されています。ソースコードは誰でも監査・ビルド可能です。
- **法的注意事項**：OmniVideoRip は、個人的なバックアップや自身の権利・許諾を有するコンテンツの保存など正当な目的のために設計されており、DRM 等の技術的保護手段の回避機能は搭載していません。対象サイトの利用規約および各国の著作権法の遵守は利用者ご自身の責任となります。
