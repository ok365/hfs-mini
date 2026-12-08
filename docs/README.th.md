<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**เซิร์ฟเวอร์ไฟล์ HTTP น้ำหนักเบาเป็นพิเศษ รองรับ Windows/Mac/Linux (โปรแกรม < 10 MB, หน่วยความจำ ~10 MB) สำหรับแชร์ไฟล์ ส่งไฟล์ผ่าน LAN และดีบักเว็บ คล้าย [HFS](https://github.com/rejetto/hfs)**

[Releases / ดาวน์โหลด](https://github.com/ok365/hfs-lite-ok365/releases) · [เว็บไซต์](https://it365.janqi.com/hfs-mini/)

**ภาษา**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | ไทย | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## ความสามารถหลัก

- **ไฟล์เดียว ไม่ต้องติดตั้งเสริม**: คอมไพล์ด้วย Go พร้อมเว็บในตัว (ไม่ใช้ Node.js หรือ CDN ใช้งานออฟไลน์ 100%)
- **ถาดระบบและเปิดอัตโนมัติ**: เปิดแบบเงียบ (`--silent`) แสดงพอร์ตเมื่อชี้เมาส์ (เปิดพร้อมกันหลายตัวได้) สลับได้ 20 ภาษาทันที
- **เชื่อมต่อโฟลเดอร์ง่าย**: ปุ่มเลือกโฟลเดอร์ระบบหรือวางพาธโดยตรง (รองรับเครื่องหมายคำพูด, `file:///`, `~/`, WSL) ทั้งพอร์ตรวมและพอร์ตแยก
- **ค้นหาไวและส่งไฟล์ LAN**: ค้นหาหลายคำคั่นด้วยเว้นวรรคและค้นหาผ่านพารามิเตอร์ URL (`?name=xx` เติมคำค้นหาให้อัตโนมัติเมื่อเปิดลิงก์) เรียงลำดับฝั่งเบราว์เซอร์ แบ่งหน้า JS (>5,000 ไฟล์) **ตัวดูรูปภาพ Lightbox** ในตัว (เลื่อนดูข้ามหน้า ซูม ลาก และหมุน 90°) **ดาวน์โหลด ZIP แบบสตรีม** บังคับดาวน์โหลด (`?HFSminiDownload=1`) และสร้าง **QR Code** ฝั่งไคลเอนต์
- **มีเดียและนักพัฒนา**: HTTP `Range` (`206`), บีบอัด `gzip` แบบ Nginx, แคช 3 โหมด, เปิด CORS อัตโนมัติ, `SharedArrayBuffer`, กฎ MIME/Header กำหนดเอง, บันทึกการเชื่อมต่อ และจำกัดความเร็ว
- **HTTPS ในตัว**: เข้ารหัสการส่งผ่าน LAN/สาธารณะ และปลดล็อก Secure Context API ของเบราว์เซอร์เมื่อดีบักผ่าน LAN IP (`SharedArrayBuffer`, **WebRTC (กล้อง/ไมโครโฟน)**, Service Worker / PWA); ลงนามเอง (`127.0.0.1` + LAN IP พร้อมโหลด `.crt`), ใบรับรองกำหนดเอง และ Let's Encrypt (ACME)

---

## สัญญาอนุญาต

เผยแพร่ภายใต้ [GPL-3.0 License](../LICENSE) อนุญาตให้ใช้เชิงพาณิชย์ แก้ไข และแจกจ่ายได้ โดยต้องคงข้อความลิขสิทธิ์และการอ้างอิงเดิม (`https://it365.janqi.com/hfs-mini/`) ไว้เสมอ
