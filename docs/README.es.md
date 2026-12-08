<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Servidor de archivos HTTP ultraligero compatible con Windows/Mac/Linux (binario < 10 MB, memoria ~10 MB), ideal para compartir archivos, transferencia LAN y depuración web, similar a [HFS](https://github.com/rejetto/hfs).**

[Releases / Descargas](https://github.com/ok365/hfs-lite-ok365/releases) · [Sitio web](https://it365.janqi.com/hfs-mini/)

**Idiomas**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | Español | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## Características principales

- **Binario único, cero dependencias**: Compilado en Go con recursos web integrados (sin Node.js ni CDN externos, 100% offline).
- **Bandeja del sistema y autoinicio**: Inicio silencioso (`--silent`), puerto visible al pasar el ratón (soporta múltiples instancias) y cambio en vivo entre 20 idiomas.
- **Montaje sencillo de rutas**: Selector de carpetas nativo o pegado directo (comillas, `file:///`, `~/`, WSL); modo puerto compartido o dedicado.
- **Listado rápido y transferencia LAN**: Búsqueda multi-palabra por espacios y por parámetro URL (`?name=xx`, pre-rellenado al cargar), ordenación en cliente, paginación JS pura para >5,000 archivos, **visor lightbox de imágenes** integrado (navegación entre páginas, zoom, arrastre y rotación 90°), **descarga ZIP en streaming**, descarga forzada (`?HFSminiDownload=1`) y **código QR** en cliente (incluye texto arbitrario).
- **Multimedia y desarrollo**: HTTP `Range` (`206`), compresión `gzip` estilo Nginx, 3 modos de caché, CORS por defecto, `SharedArrayBuffer` (COOP/COEP), reglas MIME/Header personalizadas, registro de acceso y límite de ancho de banda.
- **HTTPS integrado**: Cifra transferencias LAN/públicas y habilita APIs de contexto seguro en navegador al depurar por IP LAN (`SharedArrayBuffer`, **WebRTC (cámara/micrófono)**, Service Worker / PWA); incluye certificado autofirmado (`127.0.0.1` e IPs LAN con descarga `.crt`), certificado personalizado y Let's Encrypt (ACME).

---

## Licencia

Distribuido bajo la [Licencia GPL-3.0](../LICENSE). Se permite uso comercial, modificación y distribución, siempre que se mantenga el aviso de copyright original y la atribución (`https://it365.janqi.com/hfs-mini/`).
