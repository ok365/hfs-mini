<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Ультралёгкий HTTP файловый сервер с поддержкой Windows/Mac/Linux (программа < 10 МБ, память ~10 МБ) для обмена файлами, передачи по LAN и веб-отладки, похожий на [HFS](https://github.com/rejetto/hfs).**

[Releases / Скачать](https://github.com/ok365/hfs-lite-ok365/releases) · [Официальный сайт](https://it365.janqi.com/hfs-mini/)

**Языки**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | Русский | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## Возможности

- **Один файл, без зависимостей**: Скомпилирован на Go со встроенным веб-интерфейсом (без Node.js и внешних CDN, работает полностью офлайн).
- **Системный трей и автозапуск**: Тихий запуск (`--silent`), отображение порта при наведении (поддержка нескольких копий), переключение 20 языков без перезапуска.
- **Удобное добавление папок**: Системный выбор папки или вставка пути (кавычки, `file:///`, `~/`, WSL); общий или отдельный порт.
- **Быстрый список файлов и обмен по LAN**: Поиск по нескольким словам через пробел и через URL-параметр (`?name=xx`, с автозаполнением при открытии), клиентская сортировка, JS-пагинация (>5 000 файлов), встроенный **лайтбокс для просмотра изображений** (переключение по всем страницам, масштаб, перетаскивание и поворот на 90°), **потоковая загрузка ZIP**, принудительное скачивание (`?HFSminiDownload=1`) и клиентский **QR-код** (включая произвольный текст).
- **Мультимедиа и разработка**: HTTP `Range` (`206`), `gzip`-сжатие по белому списку Nginx, 3 режима кэша, CORS по умолчанию, `SharedArrayBuffer` (COOP/COEP), свои правила MIME/Header, журнал подключений и ограничение скорости.
- **Встроенный HTTPS**: Шифрует передачу по LAN/интернету и открывает доступ к API безопасного контекста браузера при отладке по LAN IP (`SharedArrayBuffer`, **WebRTC (камера/микрофон)**, Service Worker / PWA); самоподписанный (`127.0.0.1` + LAN IP, скачивание `.crt`), свой сертификат и Let's Encrypt (ACME).

---

## Лицензия

Распространяется под [GPL-3.0 License](../LICENSE). Разрешено коммерческое использование, изменение и распространение при условии сохранения исходного уведомления об авторских правах и ссылки на автора (`https://it365.janqi.com/hfs-mini/`).
