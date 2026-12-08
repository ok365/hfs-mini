<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Server di file HTTP ultraleggero per Windows/Mac/Linux (programma < 10 MB, memoria ~10 MB), per condivisione file, trasferimento LAN e debug web, simile a [HFS](https://github.com/rejetto/hfs).**

[Releases / Download](https://github.com/ok365/hfs-lite-ok365/releases) · [Sito ufficiale](https://it365.janqi.com/hfs-mini/)

**Lingue**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | Italiano | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## Funzionalità

- **Binario singolo, zero dipendenze**: Compilato in Go con risorse web integrate (senza Node.js o CDN esterni, 100% offline).
- **Tray di sistema e avvio automatico**: Avvio silenzioso (`--silent`), porta visibile al passaggio del mouse (multi-istanza), cambio istantaneo tra 20 lingue.
- **Montaggio rapido**: Finestra di dialogo nativa per cartelle o incolla diretto (virgolette, `file:///`, `~/`, WSL); porta condivisa o dedicata.
- **Elenco veloce e trasferimento LAN**: Ricerca multi-parola separata da spazio e tramite parametro URL (`?name=xx`, precompilato all'apertura), ordinamento client-side, paginazione JS (>5.000 file), **visore lightbox immagini** integrato (scorrimento tra pagine, zoom, trascinamento e rotazione 90°), **download ZIP in streaming**, download forzato (`?HFSminiDownload=1`) e **QR Code** lato client (anche testo libero).
- **Media e sviluppo**: HTTP `Range` (`206`), compressione `gzip` stile Nginx, 3 modalità cache, CORS attivo di default, `SharedArrayBuffer` (COOP/COEP), regole MIME/Header personalizzate, log accessi e limite banda.
- **HTTPS integrato**: Cifra i trasferimenti LAN/pubblici e sblocca le API di contesto sicuro del browser su IP LAN (`SharedArrayBuffer`, **WebRTC (fotocamera/microfono)**, Service Worker / PWA); autofirmato (`127.0.0.1` + IP LAN, download `.crt`), certificato personalizzato e Let's Encrypt (ACME).

---

## Licenza

Rilasciato sotto [GPL-3.0 License](../LICENSE). È consentito l'uso commerciale, la modifica e la distribuzione mantenendo l'avviso di copyright e l'attribuzione originale (`https://it365.janqi.com/hfs-mini/`).
