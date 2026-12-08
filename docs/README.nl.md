<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Ultralichte HTTP-bestandsserver voor Windows/Mac/Linux (programma < 10 MB, geheugen ~10 MB), voor bestandsdeling, LAN-bestandsoverdracht en webdebugging, vergelijkbaar met [HFS](https://github.com/rejetto/hfs).**

[Releases / Downloads](https://github.com/ok365/hfs-lite-ok365/releases) · [Website](https://it365.janqi.com/hfs-mini/)

**Talen**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | Nederlands | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## Functies

- **Eén bestand, geen afhankelijkheden**: Gebouwd in Go met ingebedde webassets (geen Node.js of externe CDN, 100% offline).
- **Systeemvak & autostart**: Stil opstarten (`--silent`), poort zichtbaar bij zweven (multi-instantie), live wisselen tussen 20 talen.
- **Snel mappen koppelen**: Systeemeigen mapkiezer of pad plakken (aanhalingstekens, `file:///`, `~/`, WSL); gedeelde of eigen poort.
- **Snelle lijst & LAN-overdracht**: Zoeken op meerdere woorden met spaties en via URL-parameter (`?name=xx`, vooraf ingevuld bij laden), sorteren in browser, JS-paginering (>5.000 bestanden), ingebouwde **afbeelding-lightbox** (bladeren over alle pagina's, zoomen, slepen en 90° draaien), **streaming ZIP-download**, geforceerde download (`?HFSminiDownload=1`) en client-side **QR-code** (ook vrije tekst).
- **Media & ontwikkeling**: HTTP `Range` (`206`), Nginx-stijl `gzip`, 3 cachemodi, standaard CORS, `SharedArrayBuffer` (COOP/COEP), aangepaste MIME/Header-regels, toegangslog en snelheidslimiet.
- **Ingebouwde HTTPS**: Versleutelt LAN-/publieke overdrachten en ontgrendelt Secure Context-API's bij debuggen via LAN-IP (`SharedArrayBuffer`, **WebRTC (camera/microfoon)**, Service Worker / PWA); zelfondertekend (`127.0.0.1` + LAN-IP's, `.crt`-download), eigen certificaat en Let's Encrypt (ACME).

---

## Licentie

Gelicenseerd onder de [GPL-3.0 License](../LICENSE). Commercieel gebruik, aanpassing en distributie zijn toegestaan mits de oorspronkelijke copyrightvermelding (`https://it365.janqi.com/hfs-mini/`) behouden blijft.
