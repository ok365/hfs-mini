<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Ultralekki serwer plików HTTP dla Windows/Mac/Linux (program < 10 MB, pamięć ~10 MB) do udostępniania plików, transferu LAN i debugowania WWW, podobny do [HFS](https://github.com/rejetto/hfs).**

[Releases / Pobieranie](https://github.com/ok365/hfs-lite-ok365/releases) · [Strona główna](https://it365.janqi.com/hfs-mini/)

**Języki**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | Polski | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## Funkcje

- **Jeden plik, zero zależności**: Zbudowany w Go z wbudowanymi zasobami web (bez Node.js i zewnętrznych CDN, 100% offline).
- **Zasobnik systemowy i autostart**: Cichy start (`--silent`), podgląd portu po najechaniu (wiele instancji naraz), przełączanie 20 języków na żywo.
- **Łatwe montowanie ścieżek**: Natywny wybór folderu lub wklejenie ścieżki (cudzysłowy, `file:///`, `~/`, WSL); wspólny lub dedykowany port.
- **Szybka lista i transfer LAN**: Wyszukiwanie wielowyrazowe po spacji i przez parametr URL (`?name=xx`, wstępnie wypełnione po otwarciu), sortowanie w przeglądarce, paginacja JS (>5000 plików), wbudowany **lightbox do podglądu zdjęć** (przełączanie między stronami, powiększanie, przesuwanie i obrót o 90°), **strumieniowe pobieranie ZIP**, wymuszone pobieranie (`?HFSminiDownload=1`) i **kod QR** po stronie klienta.
- **Media i programowanie**: HTTP `Range` (`206`), kompresja `gzip` jak w Nginx, 3 tryby pamięci podręcznej, domyślny CORS, `SharedArrayBuffer` (COOP/COEP), własne reguły MIME/Header, dziennik połączeń i limit pasma.
- **Wbudowany HTTPS**: Szyfruje transfery LAN/publiczne i odblokowuje API bezpiecznego kontekstu przeglądarki przy debugowaniu po IP LAN (`SharedArrayBuffer`, **WebRTC (kamera/mikrofon)**, Service Worker / PWA); samopodpisany (`127.0.0.1` + IP LAN, pobieranie `.crt`), własny certyfikat oraz Let's Encrypt (ACME).

---

## Licencja

Udostępniono na licencji [GPL-3.0 License](../LICENSE). Dozwolone jest użytkowanie komercyjne, modyfikacja i rozpowszechnianie pod warunkiem zachowania oryginalnej informacji o prawach autorskich (`https://it365.janqi.com/hfs-mini/`).
