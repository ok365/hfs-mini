<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**超輕量的 Http 檔案伺服器，支援 Windows/Mac/Linux，程式 < 10 MB，記憶體約 10 MB，用於檔案分享、區域網路檔案傳輸、Web 除錯，類似 [HFS](https://github.com/rejetto/hfs)。**

[Releases / 下載](https://github.com/ok365/hfs-lite-ok365/releases) · [官方網站](https://it365.janqi.com/hfs-mini/)

**語言**：
[English](../README.md) |
[简体中文](README.zh-CN.md) |
繁體中文 |
[日本語](README.ja.md) |
[한국어](README.ko.md) |
[Español](README.es.md) |
[Français](README.fr.md) |
[Deutsch](README.de.md) |
[Português](README.pt.md) |
[Русский](README.ru.md) |
[Italiano](README.it.md) |
[Nederlands](README.nl.md) |
[Polski](README.pl.md) |
[Türkçe](README.tr.md) |
[Tiếng Việt](README.vi.md) |
[ไทย](README.th.md) |
[Bahasa Indonesia](README.id.md) |
[العربية](README.ar.md) |
[हिन्दी](README.hi.md) |
[Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-mini-zh.png" alt="HFS Mini" width="820">
</p>

---

## 核心功能

- **單一執行檔、零依賴**：使用 Go 編譯並內嵌所有前端資源（無需 Node.js、零外部 CDN，純內網離線可用）。
- **系統匣與開機啟動**：支援開機靜默駐留（`--silent`）、滑鼠懸停顯示連接埠（支援多開）、右鍵快速複製管理連結、開機啟動與 20 國語言即時切換。
- **極簡路徑掛載與權限控制**：支援系統原生「選擇資料夾」對話框，或直接貼上路徑（支援引號、`file:///`、`~/`、WSL 路徑，檔案路徑自動取父目錄）；支援單連接埠聚合與獨立連接埠模式，並可依目錄獨立開關**允許上傳 / 刪除 / 重新命名**、**啟用 `index.html` 首頁**（`?HFSminiView=list` 強制切換清單）與**隱藏點檔案**（`.git` / `.env`）。
- **雙向傳輸與線上檔案管理**：支援 **2 MB 分片上傳與拖曳上傳**（佇列支援暫停/繼續/取消）、複製檔名與存取連結、線上**重新命名**、單筆刪除與多選**批次刪除**；支援空格多關鍵字即時搜尋與 URL 參數搜尋（`?name=xx`，開啟連結自動填入並篩選）、純前端排序、大目錄（> 5,000 檔）純前端分頁、內建**圖片燈箱預覽**（跨分頁切換、縮放、平移、90° 旋轉）、多選**串流打包下載 ZIP**、`?HFSminiDownload=1` 強制下載，以及純用戶端 **QR Code** 工具（支援切換區域網路 IP 與任意文字轉碼）。
- **媒體與開發者功能**：支援 HTTP `Range`（`206`）影片拖曳播放、Nginx 白名單級 `gzip` 壓縮、3 種 HTTP 快取模式、預設 CORS、可選 `SharedArrayBuffer`（COOP/COEP）、自訂 MIME/Header 規則彈窗、連線日誌開關與頻寬限速。
- **內建 HTTPS**：保護區域網路/公網傳輸安全，並解鎖區域網路 IP 除錯時的瀏覽器安全上下文 API（`SharedArrayBuffer`、**WebRTC（攝影機/麥克風）**、Service Worker / PWA）；支援一鍵自簽名（含 `127` 與所有區域網路 IP，可下載 `.crt`）、自訂憑證路徑及 Let's Encrypt (ACME) 網域自動簽發。

---

## 授權條款

採用 [GPL-3.0 License](../LICENSE) 授權。可自由商用、修改與散佈，但必須在所有副本及修改版本中**保留原始版權聲明與署名（`https://it365.janqi.com/hfs-mini/`）**。
