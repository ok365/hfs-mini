<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Ультралегкий HTTP файловий сервер з підтримкою Windows/Mac/Linux (програма < 10 МБ, пам'ять ~10 МБ) для обміну файлами, передачі по LAN та вебналагодження, схожий на [HFS](https://github.com/rejetto/hfs).**

[Releases / Завантаження](https://github.com/ok365/hfs-lite-ok365/releases) · [Офіційний сайт](https://it365.janqi.com/hfs-mini/)

**Мови**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | Українська

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## Можливості

- **Один файл, без залежностей**: Скомпільовано на Go з вбудованим вебінтерфейсом (без Node.js і зовнішніх CDN, 100% офлайн).
- **Системний трей та автозапуск**: Тихий запуск (`--silent`), відображення порту при наведенні (підтримка кількох копій), миттєве перемикання 20 мов.
- **Зручне підключення папок**: Системний вибір папки або вставлення шляху (лапки, `file:///`, `~/`, WSL); спільний або окремий порт.
- **Швидкий список і передача по LAN**: Пошук за кількома словами через пробіл та за URL-параметром (`?name=xx`, автоматично заповнюється при відкритті), клієнтське сортування, JS-пагінація (>5 000 файлів), вбудований **лайтбокс для перегляду зображень** (перемикання між сторінками, масштабування, перетягування та поворот на 90°), **потокове завантаження ZIP**, примусове завантаження (`?HFSminiDownload=1`) і клієнтський **QR-код**.
- **Мультимедіа та розробка**: HTTP `Range` (`206`), `gzip`-стиснення за білим списком Nginx, 3 режими кешу, CORS за замовчуванням, `SharedArrayBuffer`, власні правила MIME/Header, журнал підключень та обмеження швидкості.
- **Вбудований HTTPS**: Шифрує передачу по LAN/інтернету та відкриває API безпечного контексту браузера під час налагодження за LAN IP (`SharedArrayBuffer`, **WebRTC (камера/мікрофон)**, Service Worker / PWA); самопідписаний (`127.0.0.1` + LAN IP, завантаження `.crt`), власний сертифікат і Let's Encrypt (ACME).

---

## Ліцензія

Поширюється за ліцензією [GPL-3.0 License](../LICENSE). Дозволено комерційне використання, зміну та розповсюдження за умови збереження початкового повідомлення про авторські права (`https://it365.janqi.com/hfs-mini/`).
