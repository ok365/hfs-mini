<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Windows/Mac/Linux destekli ultra hafif HTTP dosya sunucusu (program < 10 MB, bellek ~10 MB); dosya paylaşımı, LAN dosya aktarımı ve web hata ayıklama için, [HFS](https://github.com/rejetto/hfs) benzeri.**

[Releases / İndir](https://github.com/ok365/hfs-lite-ok365/releases) · [Web Sitesi](https://it365.janqi.com/hfs-mini/)

**Diller**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | Türkçe | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## Özellikler

- **Tek Dosya, Sıfır Bağımlılık**: Go ile derlenir ve tüm web arayüzünü içerir (Node.js veya harici CDN yok, %100 çevrimdışı).
- **Sistem Tepsisi ve Otomatik Başlatma**: Sessiz başlatma (`--silent`), tepsi üzerinde port gösterimi (çoklu örnek desteği) ve 20 dil arasında canlı geçiş.
- **Kolay Dizin Bağlama**: Yerel klasör seçici veya doğrudan yol yapıştırma (tırnak, `file:///`, `~/`, WSL); paylaşımlı veya özel port modu.
- **Hızlı Listeleme ve LAN Aktarımı**: Boşlukla çoklu kelime arama ve URL parametresiyle arama (`?name=xx`, yüklemede otomatik doldurulur), istemci sıralaması, >5.000 dosya için saf JS sayfalama, dahili **görsel lightbox görüntüleyici** (sayfalar arası geçiş, yakınlaştırma, sürükleme ve 90° döndürme), **akışlı ZIP indirme**, zorunlu indirme (`?HFSminiDownload=1`) ve istemci **QR Kod** aracı.
- **Medya ve Geliştirici Araçları**: HTTP `Range` (`206`), Nginx tarzı `gzip`, 3 önbellek modu, varsayılan CORS, `SharedArrayBuffer` (COOP/COEP), özel MIME/Header kuralları, erişim günlüğü ve hız sınırı.
- **Dahili HTTPS**: LAN/genel aktarımları şifreler ve LAN IP üzerinden hata ayıklarken tarayıcı Güvenli Bağlam API'lerini açar (`SharedArrayBuffer`, **WebRTC (kamera/mikrofon)**, Service Worker / PWA); kendinden imzalı (`127.0.0.1` + LAN IP'leri, `.crt` indirme), özel sertifika ve Let's Encrypt (ACME).

---

## Lisans

[GPL-3.0 License](../LICENSE) ile lisanslanmıştır. Orijinal telif hakkı ve atıf (`https://it365.janqi.com/hfs-mini/`) korunduğu sürece ticari kullanım, değiştirme ve dağıtım serbesttir.
