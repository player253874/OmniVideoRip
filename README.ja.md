<div align="center">

<img src="website/assets/logo.png" alt="OmniVideoRip Logo" width="96" height="96" />

# OmniVideoRip

**完全無料・MITオープンソース｜Windows向け 高速動画ダウンローダー＆16スレッド HLS 抽出ツール**

[English](README.md) · **日本語**

[![Version](https://img.shields.io/badge/version-v1.8.0-22d3ee?style=flat-square)](CHANGELOG.md)
[![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20(x64)-0078d4?style=flat-square)](https://github.com/player253874/OmniVideoRip/releases/latest)
[![Stack](https://img.shields.io/badge/stack-Go%201.22%20%2B%20Wails-00add8?style=flat-square)](go.mod)
[![License](https://img.shields.io/badge/license-MIT-2ea44f?style=flat-square)](LICENSE)
[![Website](https://video.25387400.xyz/assets/og-cover.png)](https://video.25387400.xyz/?lang=ja)

[公式サイト](https://video.25387400.xyz/?lang=ja) · [最新版ダウンロード (Releases)](https://github.com/player253874/OmniVideoRip/releases/latest) · [日本語ブログ・比較ガイド](https://video.25387400.xyz/blog/) · [更新履歴](CHANGELOG.md) · [問題報告](https://github.com/player253874/OmniVideoRip/issues)

</div>

---

## OmniVideoRip とは？

**OmniVideoRip** は、Go + Wails (WebView2) で開発された軽量な Windows デスクトップ専用動画ダウンローダーです。高級なサブスクリプション課金、無料版の720p画質ロック、1日のダウンロード回数制限は一切ありません。

汎用スマート解析エコシステムが対応する **1,200以上の動画・配信プラットフォーム（対応サイト名簿インデックス：1,227サイト）** に対応し、独自の **Go製16スレッド並行HLSダウンロードエンジン** によって、分割ストリーミング（`.m3u8`）を高速・安定して標準MP4ファイルへ保存できます。

### 有料ダウンローダーやオンライン変換サイトとの違い

- **完全無料・課金なし（MITオープンソース）**：4K Video Downloader 等の有料製品で年額料金やプラン別の同時ダウンロード上限がある中、OmniVideoRip は全機能を無料で開放しています。
- **対応サイトの広さ**：公式対応リストが大手サイト中心に限られる製品が多い中、1,200以上のサイト解析エコシステムと独自抽出エンジンを内蔵。YouTube（4K/8K HDR）、Bilibili、X (Twitter)、TikTok（透かしなし）、Twitch、Vimeo、ニコニコ動画、MissAV、SupJav など幅広くカバーします。最新の対応一覧は[公式サイトの対応サイト検索](https://video.25387400.xyz/?lang=ja#platforms)またはソフト内の「1,200+ Sites」ボタンから確認できます。
- **オンライン保存サイトの不安定さから解放**：ブラウザ上でのサーバー変換待ち・大量のポップアップ広告・長尺動画のタイムアウト・タブを閉じると消える進捗などを排除。解析・結合までローカルPCで完結します。
- **P2P（BitTorrent等）のスウォームに参加しない**：サーバーとの直接 HTTP/HTTPS 通信で取得するため、P2P通信特有の「不特定多数のピアへIPアドレスが公開される」「ダウンロードと同時に他人へアップロードする」という構造が発生しません（著作権法と各サイトの利用規約を守ってご利用ください）。

---

## 主な機能

- **1,200+ サイト対応（名簿 1,227サイト収録）**：検索・カテゴリ絞り込み機能付きの対応プラットフォーム一覧を内蔵。YouTube、Bilibili、X/Twitter、TikTok、Twitch、Vimeo、ニコニコ動画などに加え、特殊なサイト向けの独自抽出エンジンも搭載。
- **自研 Go 16スレッド並行 HLS エンジン**：ネイティブ AES-128 復号、指数バックオフによる自動リトライ、FFmpeg による高速な `.ts` セグメント結合（標準 `.mp4` 出力）。長時間の動画や分割配信でも安定して動作します。
- **F12 `.m3u8` ＆ `Copy as cURL` アシスタント**：Cloudflare の認証ページや動的トークンが必要なサイトでも、Chrome / Edge の開発者ツール（F12）→ Network からコピーした `.m3u8` URL や cURL コマンドを貼り付けるだけで、`Cookie`・`Referer`・`User-Agent` を自動引き継いで取得できます。
- **設定不要のプロキシ継承＆DNSフォールバック**：Windows のシステムプロキシや Clash・v2ray・SOCKS5 を自動検出。ローカルDNS解決に失敗した場合も暗号化DNS（DoH）や `8.8.8.8` / `1.1.1.1` へ並列フォールバックします。
- **永続タスクキューと確実なレジューム**：アプリ終了やネット切断後もタスクとダウンロード済みセグメントを保持。一時停止・再開が可能で、タスク削除時には一時ファイルも安全に掃除できます。
- **SHA-256 検証付きのワンクリック更新**：解析コア（yt-dlp）と FFmpeg のホットアップデートに加え、v1.8.0 からはアプリ本体の自動・手動更新（マニフェストの SHA-256 検証とエラー時のロールバック対応）も搭載。
- **日本語を含む4言語UI**：日本語（`ja`）、簡体字・繁体字中国語、英語を標準搭載。OS設定の自動判定と手動切り替えに対応しています。

---

## ダウンロードとインストール

[公式サイト](https://video.25387400.xyz/?lang=ja) または **[GitHub Releases](https://github.com/player253874/OmniVideoRip/releases/latest)** から最新版を取得してください。

| パッケージ | 説明 |
| :--- | :--- |
| **完全オフライン版 (`.zip`)** | `OmniVideoRip.exe` と `bin/` の解析・結合コンポーネントがすべて同梱。解凍してすぐ起動できるおすすめパッケージ（約49MB）。 |
| **軽量ポータブル版 (`.exe`)** | 単一の軽量実行ファイル（約13MB）。不足している実行コンポーネントは初回起動後にアプリ内の「設定 → コンポーネント」から自動で導入可能。 |

> **動作環境**：Windows 10 または Windows 11（64ビット）、Microsoft Edge WebView2 ランタイム（最新の Windows には標準搭載済み）。

> **Windows SmartScreen について**：商用コード署名証明書を使用していないオープンソースソフトウェアのため、初回起動時に SmartScreen の警告が出る場合があります。Releases ページの SHA-256 チェックサムを照合のうえ、「詳細情報」→「実行」を選択してください。

---

## 使い方（クイックガイド）

1. **通常のURL解析**
   - 対応サイトの動画URLを貼り付けて **解析（Parse）** をクリック。希望の解像度や形式（MP4 / MP3など）を選び、**ダウンロード** を押します。
2. **保護されたページのストリーム取得（F12 / cURL）**
   - Chrome / Edge で `F12` → **Network（ネットワーク）** を開き、`m3u8` でフィルタリング。対象リクエストを右クリックして **Copy → Copy as cURL (bash)**（またはリンクアドレスのコピー）を実行し、そのまま OmniVideoRip に貼り付けます。
3. **対応サイト名簿の確認**
   - 画面上部の **1,200+ Sites** ボタンから、1,227サイトの名簿を検索・絞り込みしたり、サイトごとの抽出ガイドを確認したりできます。

さらに詳しい日本語マニュアル・比較記事は公式ブログをご覧ください：
- [OmniVideoRip の使い方完全ガイド（導入〜保存）](https://video.25387400.xyz/blog/omnivideorip-kaikata/)
- [4K Video Downloader との違い（料金・対応サイト数・並列性能）](https://video.25387400.xyz/blog/4k-video-downloader-hikaku/)
- [オンライン保存サイトが不安定な理由とPCソフトの比較](https://video.25387400.xyz/blog/online-video-downloader-risk/)
- [Windows で .m3u8（HLS）をMP4に保存する手順](https://video.25387400.xyz/blog/m3u8-hls-windows-download/)
- [BitTorrent の警告状リスクと HTTP 直下の違い](https://video.25387400.xyz/blog/bittorrent-vs-http-download-risk/)

---

## ソースコードからビルドする

### 必要な環境
- **Go** `1.22` 以上
- **Node.js** および **npm**（`frontend/build.js` で使用）
- **Windows x64**（WebView2 ランタイム搭載）

### ビルド手順

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1
```

`build.ps1` は `bin/yt-dlp.exe` と `bin/ffmpeg.exe` の存在確認・SHA-256検証（なければ公式から自動取得）を行い、フロントエンドのビルド、`goversioninfo` によるリソース生成、および `desktop,production` タグでの本番実行ファイル生成を一括で実行します。

### テスト

```powershell
go test ./... -count=1
go vet ./...
```

---

## ライセンスと免責事項

- **ライセンス**：[MIT License](LICENSE) のもとで公開されています。ソースコードを自由に閲覧・監査・ビルドできます。
- **法的な注意事項**：OmniVideoRip は、個人的なバックアップ、自身の権利を持つ素材の保管、公共ドメインまたは権利者から許諾を得たコンテンツの保存などの正当な利用のために設計されています。不正にアップロードされた著作権保護コンテンツのダウンロードや、DRM 等の技術的保護手段を回避する目的での使用は禁じられています。対象サイトの利用規約および各国の著作権法の遵守は利用者ご自身の責任となります。対応サイトの追加リクエストや権利者からのフィードバックは [GitHub Issues](https://github.com/player253874/OmniVideoRip/issues) までお寄せください。
