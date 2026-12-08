<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Server file HTTP super ringan dengan dukungan Windows/Mac/Linux (program < 10 MB, memori ~10 MB), untuk berbagi file, transfer file LAN, dan debugging web, mirip dengan [HFS](https://github.com/rejetto/hfs).**

[Releases / Unduhan](https://github.com/ok365/hfs-lite-ok365/releases) · [Situs Web](https://it365.janqi.com/hfs-mini/)

**Bahasa**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | Bahasa Indonesia | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## Fitur Utama

- **Satu File, Tanpa Dependensi**: Dibangun dengan Go dan aset web tertanam (tanpa Node.js atau CDN eksternal, 100% offline).
- **Baki Sistem & Mulai Otomatis**: Mulai senyap (`--silent`), tampilkan port saat diarahkan (mendukung multi-instans), ganti 20 bahasa secara langsung.
- **Pemasangan Folder Mudah**: Pemilih folder asli OS atau tempel jalur langsung (tanda kutip, `file:///`, `~/`, WSL); mode port bersama atau khusus.
- **Daftar Cepat & Transfer LAN**: Pencarian multi-kata dengan spasi dan melalui parameter URL (`?name=xx`, terisi otomatis saat halaman dibuka), pengurutan sisi klien, paginasi JS (>5.000 file), **penampil gambar lightbox** bawaan (navigasi antar halaman, zoom, geser, dan putar 90°), **unduhan ZIP streaming**, unduhan paksa (`?HFSminiDownload=1`), dan **Kode QR** sisi klien.
- **Media & Pengembang**: HTTP `Range` (`206`), kompresi `gzip` ala Nginx, 3 mode cache, CORS aktif bawaan, `SharedArrayBuffer` (COOP/COEP), aturan MIME/Header kustom, log akses, dan batas kecepatan.
- **HTTPS Bawaan**: Mengenkripsi transfer LAN/publik dan membuka API Secure Context browser saat debugging via IP LAN (`SharedArrayBuffer`, **WebRTC (kamera/mikrofon)**, Service Worker / PWA); self-signed (`127.0.0.1` + IP LAN, unduh `.crt`), sertifikat kustom, dan Let's Encrypt (ACME).

---

## Lisensi

Dirilis di bawah [GPL-3.0 License](../LICENSE). Bebas digunakan untuk komersial, dimodifikasi, dan didistribusikan dengan syarat mempertahankan pemberitahuan hak cipta dan atribusi asli (`https://it365.janqi.com/hfs-mini/`).
