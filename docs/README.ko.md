<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**초경량 HTTP 파일 서버. Windows/Mac/Linux 지원, 프로그램 < 10 MB, 메모리 약 10 MB. 파일 공유, LAN 파일 전송, 웹 디버깅에 적합하며 [HFS](https://github.com/rejetto/hfs)와 유사합니다.**

[Releases / 다운로드](https://github.com/ok365/hfs-lite-ok365/releases) · [공식 홈페이지](https://it365.janqi.com/hfs-mini/)

**언어**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | 한국어 | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## 주요 기능

- **단일 실행 파일, 무의존성**：Go 기반 단일 바이너리로 모든 웹 리소스 내장(외부 CDN 없음, 오프라인 완벽 지원).
- **시스템 트레이 및 자동 실행**：무음 시작(`--silent`), 마우스 오버 시 포트 표시(다중 실행 지원), 20개 언어 실시간 전환.
- **간편한 경로 마운트**：OS 기본 폴더 선택 창 및 따옴표·`file:///`·`~/`·WSL 경로 붙여넣기 지원, 공유/전용 포트 모드 제공.
- **고속 디렉터리 탐색 및 LAN 전송**：공백 다중 키워드 검색 및 URL 파라미터 검색(`?name=xx`, 접속 시 검색창 자동 입력), 클라이언트 정렬, 5,000개 이상 파일 순수 프론트엔드 페이지네이션, 내장 **이미지 라이트박스 뷰어**(페이지 간 이전/다음 전환, 확대/축소, 드래그 이동, 90° 회전), 다중 선택 **스트리밍 ZIP 다운로드**, `?HFSminiDownload=1` 강제 다운로드, 클라이언트 QR 코드(임의 텍스트 변환 포함).
- **개발자 및 미디어 지원**：HTTP `Range`(`206`), Nginx 방식 `gzip` 화이트리스트 압축, 3가지 캐시 모드, 기본 CORS, `SharedArrayBuffer`(COOP/COEP), 사용자 지정 MIME/Header 규칙, 접속 로그 및 대역폭 제한.
- **내장 HTTPS**：LAN/외부 전송을 암호화하고 LAN IP 디버깅 시 브라우저 보안 컨텍스트 API(`SharedArrayBuffer`, **WebRTC(카메라/마이크)**, Service Worker / PWA)를 활성화합니다. 자체 서명(`127` 및 모든 LAN IP 지원, `.crt` 다운로드), 사용자 인증서, Let's Encrypt(ACME) 자동 발급 지원.

---

## 라이선스

[GPL-3.0 License](../LICENSE)를 따릅니다. 상업적 이용, 수정 및 재배포가 가능하며, 모든 사본과 수정본에 **원저작권자 표시(`https://it365.janqi.com/hfs-mini/`)를 반드시 유지해야 합니다**.
