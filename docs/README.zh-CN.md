<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**超轻量的 Http 文件服务器，支持 Windows/Mac/Linux，程序 < 10 MB，内存约 10 MB，用于文件分享、局域网文件传输、Web 调试，类似 [HFS](https://github.com/rejetto/hfs)。**

[Releases / 下载](https://github.com/ok365/hfs-lite-ok365/releases) · [官方网站](https://it365.janqi.com/hfs-mini/)

**语言**：
[English](../README.md) |
简体中文 |
[繁體中文](README.zh-TW.md) |
[日本語](README.ja.md) |
[한국어](README.ko.md) |
[Español](README.es.md) |
[Français](README.fr.md) |
[Deutsch](README.de.md) |
[Português](README.pt.md) |
[Русский](README.ru.md) |
[Italiano](README.it.md) |
[Nederlands](README.nl.md) |
[Polski](README.pl.md) |
[Türkçe](README.tr.md) |
[Tiếng Việt](README.vi.md) |
[ไทย](README.th.md) |
[Bahasa Indonesia](README.id.md) |
[العربية](README.ar.md) |
[हिन्दी](README.hi.md) |
[Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-mini-zh.png" alt="HFS Mini" width="820">
</p>

---

## 核心功能

- **单文件、零依赖**：基于 Go 编译单二进制，所有前端资源内嵌（无需 Node.js、零外部 CDN，纯内网离线可用）。
- **系统托盘与开机自启**：
  - 支持开机静默驻留托盘（`--silent`），托盘菜单可一键勾选/取消开机启动。
  - 鼠标悬停托盘显示当前工作端口（支持多目录多实例同时运行）。
  - 左键点击打开管理界面；右键支持复制管理链接、开机自启与 20 国语言实时热切换。
- **极简路径挂载与权限控制**：
  - 支持点击「选择文件夹」调起系统原生目录框（Windows / macOS / Linux），或直接粘贴路径（兼容引号、`file:///`、`~/`、WSL `/mnt/c/`，文件路径自动取父级目录）。
  - 支持单端口聚合多目录（`/dist/`、`/dist-2/`）及独立端口模式（冲突自动 `+1`）。
  - 支持按目录独立开关：**允许上传**、**允许删除**、**允许重命名**、**启用 `index.html` 首页**（可通过 `?HFSminiView=list` 强制切回文件列表）以及**隐藏点文件**（`.git`、`.env` 等）。
- **局域网双向传输与在线文件管理**：
  - **分片上传 & 拖拽上传**：支持 2 MB 分片上传与全屏拖拽上传，内置队列面板支持**暂停 / 继续 / 取消**，传完自动刷新列表。
  - **在线管理**：支持一键复制文件名/访问链接、文件与文件夹**重命名**、单选删除及多选**批量删除**。
  - 支持空格分词多关键词实时搜索（如 `abc 123`）与 URL 参数搜索（`?name=xx`，打开链接自动填入搜索框并过滤）、前端升降序排序与顶部「根 /」面包屑导航。
  - 超过 5,000 个文件自动内联 JS 纯前端分页，无额外接口请求。
  - 支持多选**流式打包下载 ZIP**（零磁盘临时文件）与 `?HFSminiDownload=1` 强制下载（解决 `.txt`/图片变预览问题）。
  - 内置**图片灯箱预览**，支持跨分页上下张切换、滚轮/按钮缩放、`1:1 / 适应`、拖拽平移与 90° 旋转。
  - 内置纯客户端 JS **二维码工具**，支持切换局域网 IP 及输入任意文本实时生成二维码。
- **媒体与开发者调试支持**：
  - 支持 HTTP `Range`（`206 Partial Content`）视频拖动播放与断点续传。
  - 参考 Nginx 白名单机制的 `gzip` 压缩（`sync.Pool` 池化复用内存）。
  - 支持 3 种 HTTP 缓存模式（无缓存 / 协商 304 / 强缓存）、默认 CORS、可选 `SharedArrayBuffer`（COOP/COEP）、内置 60+ MIME 表 + UTF-8 检测及自定义 MIME / Header 规则弹窗。
  - 支持连接日志开关（`it365.janqi.com--hfs-mini.log`）与下行带宽限速（`KB/s`）。
- **内置 HTTPS（HTTP/HTTPS 双协议共存）**：
  - **加密传输与安全上下文调试**：保护局域网/公网传输安全；通过局域网 IP 调试前端时，可解锁 `SharedArrayBuffer`（多线程 Wasm）、**WebRTC（摄像头/麦克风）**、Service Worker / PWA 等浏览器安全上下文 API。
  - **一键自签名**：自动包含 `127.0.0.1`、`localhost` 与本机全部局域网 IP（`192.168.x.x`），支持一键下载 `.crt` 证书。
  - **自定义证书**：支持指定本地 `.crt`/`.pem` 与 `.key` 文件。
  - **Let's Encrypt (ACME)**：支持公网域名自动签发与续期。
- **20 国语言与深/浅色主题**：自动跟随浏览器/系统语言，本地持久化。

---

## 下载

前往 [Releases](https://github.com/ok365/hfs-lite-ok365/releases) 下载对应平台压缩包：**Windows (x64 / x86 / ARM64)**、**macOS (Apple Silicon / Intel)**、**Linux (x64 / ARM64)**。

---

## 快速开始

1. 下载并解压对应系统的压缩包。
2. 运行 `hfs-mini`（macOS 运行 `HFS Mini.app`）。
3. 点击系统托盘图标进入管理界面（`/admin*/`，默认仅限本机访问）。
4. 点击「选择文件夹」或粘贴路径即可开始分享。

### 命令行（CLI）用法

```bash
# 直接挂载一个或多个目录（追加合并并自动去重；默认共享端口，可指定 ::dedicated 或 ::端口）
hfs-mini D:\docs D:\media::8081

# 指定端口（占用自动自增）、静默托盘启动、局域网模式、限速（KB/s）与访问日志
hfs-mini -p 8080 -s --lan --rate-limit 2048 --log D:\share

# 指定自定义配置文件启动与优雅退出（同时支持 Ctrl+C 退出）
hfs-mini -c work.json --port 9000 D:\work
hfs-mini stop -c work.json

# 查看帮助与版本
hfs-mini --help
hfs-mini --version
```

---

## 开源协议

本项目基于 [GPL-3.0 License](../LICENSE) 开源。允许商用、修改与分发，但所有副本及修改版本**必须保留原始版权声明与署名（`https://it365.janqi.com/hfs-mini/`）**。
