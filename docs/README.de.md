<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Ultraleichter HTTP-Dateiserver für Windows/Mac/Linux (Programm < 10 MB, Speicher ca. 10 MB) für Dateifreigabe, LAN-Dateiübertragung und Web-Debugging, ähnlich wie [HFS](https://github.com/rejetto/hfs).**

[Releases / Downloads](https://github.com/ok365/hfs-lite-ok365/releases) · [Webseite](https://it365.janqi.com/hfs-mini/)

**Sprachen**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | Deutsch | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## Funktionen

- **Einzelne Datei, keine Abhängigkeiten**: In Go kompiliert mit eingebetteten Web-Assets (kein Node.js, kein CDN, 100 % offline).
- **System-Tray & Autostart**: Stiller Start (`--silent`), Port-Anzeige im Tooltip (Multi-Instanz-fähig), Live-Wechsel aus 20 Sprachen.
- **Einfaches Einbinden**: Nativer Ordner-Dialog oder direktes Einfügen von Pfaden (Anführungszeichen, `file:///`, `~/`, WSL); gemeinsamer oder eigener Port.
- **Schnelle Dateiliste & LAN-Transfer**: Leerzeichen-getrennte Mehrfachsuche und URL-Parametersuche (`?name=xx`, beim Laden vorausgefüllt), Client-Sortierung, reine JS-Paginierung (>5.000 Dateien), integrierte **Bild-Lightbox** (seitenübergreifend blättern, Zoom, Verschieben & 90°-Drehung), **Streaming-ZIP-Download**, erzwungener Download (`?HFSminiDownload=1`) und Client-seitiger **QR-Code** (inkl. Freitext).
- **Medien & Entwickler-Tools**: HTTP `Range` (`206`), Nginx-ähnliche `gzip`-Whitelist, 3 Cache-Modi, CORS standardmäßig aktiv, `SharedArrayBuffer` (COOP/COEP), eigene MIME-/Header-Regeln, Zugriffslog und Bandbreitenlimit.
- **Integriertes HTTPS**: Verschlüsselt LAN-/öffentliche Übertragungen und schaltet beim Debuggen über LAN-IP Browser-Secure-Context-APIs frei (`SharedArrayBuffer`, **WebRTC (Kamera/Mikrofon)**, Service Worker / PWA); selbstsigniert (`127.0.0.1` + LAN-IPs, `.crt`-Download), eigenes Zertifikat und Let's Encrypt (ACME).

---

## Lizenz

Veröffentlicht unter der [GPL-3.0 License](../LICENSE). Kommerzielle Nutzung, Änderung und Weitergabe sind erlaubt, sofern der ursprüngliche Copyright-Hinweis und die Namensnennung (`https://it365.janqi.com/hfs-mini/`) erhalten bleiben.
