<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**超軽量な HTTP ファイルサーバー。Windows/Mac/Linux 対応、アプリ < 10 MB・メモリ約 10 MB。ファイル共有、LAN ファイル転送、Web デバッグ向けで、[HFS](https://github.com/rejetto/hfs) に似ています。**

[Releases / ダウンロード](https://github.com/ok365/hfs-lite-ok365/releases) · [公式サイト](https://it365.janqi.com/hfs-mini/)

**言語**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | 日本語 | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## 主な機能

- **シングルバイナリ・依存ゼロ**：Go 製単一実行ファイルで Web リソースを内蔵（外部 CDN 不使用、完全オフライン動作）。
- **システムトレイ常駐**：サイレント自動起動（`--silent`）、ホバーでポート番号表示（複数インスタンス同時起動対応）、20言語の即時切替。
- **柔軟なパス登録**：ネイティブフォルダ選択ダイアログ、または引用符・`file:///`・`~/`・WSL パスの貼り付けに対応。共有ポートと専用ポートの両モードをサポート。
- **高速ディレクトリ一覧・LAN転送**：スペース区切りマルチキーワード検索と URL パラメータ検索（`?name=xx`、アクセス時に検索欄へ自動入力）、クライアント側ソート、5,000件超の純JSページネーション、内蔵**画像ライトボックス**（全ページ横断の前後切替・拡大縮小・ドラッグ移動・90°回転）、複数選択の**ストリーミング ZIP ダウンロード**、`?download=1` 強制保存、任意テキスト対応のクライアント側 QR コード生成。
- **開発・メディア向け機能**：動画シーク用 HTTP `Range`（`206`）、Nginx 風 `gzip` ホワイトリスト圧縮、3種のキャッシュモード、CORS（既定ON）、`SharedArrayBuffer`（COOP/COEP）、カスタム MIME/Header ルール、アクセスログ・帯域制限。
- **内蔵 HTTPS**：LAN/公開転送を暗号化し、LAN IP でのフロントエンド検証時にセキュアコンテキスト API（`SharedArrayBuffer`・**WebRTC（カメラ/マイク）**・Service Worker / PWA）を利用可能にします。自己署名証明書（`127.0.0.1` + 全 LAN IP 対応、`.crt` ダウンロード可）、カスタム証明書、Let's Encrypt (ACME) 自動発行に対応。

---

## ライセンス

[GPL-3.0 License](../LICENSE) の下で公開されています。商用利用・改変・再配布が可能ですが、すべての複製および改変版において**元の著作権表示とクレジット（`https://it365.janqi.com/hfs-mini/`）を保持する必要があります**。
