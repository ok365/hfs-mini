<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**خادم ملفات HTTP فائق الخفة يدعم Windows/Mac/Linux (حجم البرنامج < 10 MB، الذاكرة ~10 MB) لمشاركة الملفات ونقلها عبر LAN وتصحيح أخطاء الويب، مشابه لـ [HFS](https://github.com/rejetto/hfs).**

[Releases / التنزيلات](https://github.com/ok365/hfs-lite-ok365/releases) · [الموقع الرسمي](https://it365.janqi.com/hfs-mini/)

**اللغات**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | العربية | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## المميزات

- **ملف واحد بدون اعتمادات**: مبني بلغة Go مع واجهة ويب مدمجة (بدون Node.js أو CDN خارجي، يعمل بدون إنترنت 100%).
- **شريط المهام والتشغيل التلقائي**: تشغيل صامت (`--silent`)، عرض المنفذ عند التمرير (يدعم تشغيل عدة نسخ)، وتبديل فوري بين 20 لغة.
- **إضافة المسارات بسهولة**: نافذة اختيار مجلد أصلية أو لصق المسار مباشرة (يدعم علامات الاقتباس، `file:///`، `~/`، WSL) مع منفذ مشترك أو مخصص.
- **تصفح سريع ونقل محلي**: بحث متعدد الكلمات بالمسافات وعبر معامل الرابط (`?name=xx`، يُعبّأ تلقائياً عند الفتح)، فرز في المتصفح، ترقيم صفحات JS (>5,000 ملف)، **عارض صور Lightbox** مدمج (التنقل عبر الصفحات، التكبير، السحب والتدوير 90°)، **تنزيل ZIP متدفق**، تنزيل إجباري (`?HFSminiDownload=1`)، و**رمز QR** محلي.
- **الوسائط والمطورين**: HTTP `Range` (`206`)، ضغط `gzip` بمعيار Nginx، 3 أوضاع تخزين مؤقت، CORS مفعل افتراضياً، `SharedArrayBuffer`، قواعد MIME/Header مخصصة، سجل اتصال وحد سرعة.
- **HTTPS مدمج**: يشفر النقل عبر LAN/الإنترنت ويفتح واجهات السياق الآمن في المتصفح عند التصحيح عبر IP المحلي (`SharedArrayBuffer`، **WebRTC (الكاميرا/الميكروفون)**، Service Worker / PWA)؛ توقيع ذاتي (`127.0.0.1` + عناوين LAN مع تنزيل `.crt`)، شهادة مخصصة، وLet's Encrypt (ACME).

---

## الترخيص

مرخص بموجب [GPL-3.0 License](../LICENSE). يُسمح بالاستخدام التجاري والتعديل والتوزيع بشرط الاحتفاظ بإشعار حقوق النشر والإشارة للمؤلف (`https://it365.janqi.com/hfs-mini/`).
