<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Máy chủ tệp HTTP siêu nhẹ hỗ trợ Windows/Mac/Linux (chương trình < 10 MB, bộ nhớ ~10 MB), dùng để chia sẻ tệp, truyền tệp LAN và gỡ lỗi web, tương tự [HFS](https://github.com/rejetto/hfs).**

[Releases / Tải xuống](https://github.com/ok365/hfs-lite-ok365/releases) · [Trang chủ](https://it365.janqi.com/hfs-mini/)

**Ngôn ngữ**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | Tiếng Việt | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## Tính năng

- **Một tệp duy nhất, không phụ thuộc**: Biên dịch bằng Go với tài nguyên web nhúng sẵn (không cần Node.js hay CDN, chạy offline 100%).
- **Khay hệ thống & tự khởi động**: Khởi động ẩn (`--silent`), hiện cổng khi rê chuột (chạy nhiều bản song song), chuyển trực tiếp 20 ngôn ngữ.
- **Gắn thư mục dễ dàng**: Chọn thư mục gốc hệ thống hoặc dán đường dẫn (ngoặc kép, `file:///`, `~/`, WSL); cổng dùng chung hoặc riêng.
- **Duyệt nhanh & truyền qua LAN**: Tìm kiếm nhiều từ khóa bằng dấu cách và qua tham số URL (`?name=xx`, tự điền khi mở trang), sắp xếp phía client, phân trang JS (>5.000 tệp), **trình xem ảnh lightbox** tích hợp (chuyển ảnh xuyên trang, phóng to/thu nhỏ, kéo và xoay 90°), **tải ZIP dạng stream**, ép tải xuống (`?HFSminiDownload=1`) và **mã QR** phía client.
- **Đa phương tiện & lập trình**: HTTP `Range` (`206`), nén `gzip` chuẩn Nginx, 3 chế độ cache, bật CORS mặc định, `SharedArrayBuffer` (COOP/COEP), tùy chỉnh MIME/Header, nhật ký truy cập và giới hạn băng thông.
- **Tích hợp HTTPS**: Mã hóa truyền tải LAN/công khai và mở khóa các API ngữ cảnh bảo mật của trình duyệt khi gỡ lỗi qua IP LAN (`SharedArrayBuffer`, **WebRTC (camera/micro)**, Service Worker / PWA); tự ký (`127.0.0.1` + IP LAN, tải `.crt`), chứng chỉ tùy chỉnh và Let's Encrypt (ACME).

---

## Giấy phép

Phát hành theo [GPL-3.0 License](../LICENSE). Được phép sử dụng thương mại, chỉnh sửa và phân phối với điều kiện giữ nguyên thông báo bản quyền gốc (`https://it365.janqi.com/hfs-mini/`).
