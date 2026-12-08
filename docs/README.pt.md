<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Servidor de arquivos HTTP ultraleve com suporte a Windows/Mac/Linux (programa < 10 MB, memória ~10 MB), para compartilhamento de arquivos, transferência em LAN e depuração web, semelhante ao [HFS](https://github.com/rejetto/hfs).**

[Releases / Downloads](https://github.com/ok365/hfs-lite-ok365/releases) · [Site oficial](https://it365.janqi.com/hfs-mini/)

**Idiomas**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | Português | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## Recursos

- **Binário único, zero dependências**: Compilado em Go com recursos web embutidos (sem Node.js ou CDN, 100% offline).
- **Bandeja do sistema e inicialização automática**: Início silencioso (`--silent`), porta exibida no hover (suporta múltiplas instâncias) e troca ao vivo entre 20 idiomas.
- **Montagem fácil de pastas**: Seletor nativo de pastas ou colagem direta (aspas, `file:///`, `~/`, WSL); porta compartilhada ou dedicada.
- **Navegação rápida e transferência LAN**: Busca multi-palavras por espaço e por parâmetro de URL (`?name=xx`, preenchido automaticamente ao carregar), ordenação no navegador, paginação JS pura (>5.000 arquivos), **visualizador lightbox de imagens** integrado (navegação entre páginas, zoom, arraste e rotação 90°), **download ZIP em streaming**, download forçado (`?HFSminiDownload=1`) e **QR Code** no cliente (com suporte a texto livre).
- **Mídia e desenvolvimento**: HTTP `Range` (`206`), compressão `gzip` estilo Nginx, 3 modos de cache, CORS ativo por padrão, `SharedArrayBuffer` (COOP/COEP), regras MIME/Header personalizadas, log de acesso e limite de banda.
- **HTTPS integrado**: Criptografa transferências LAN/públicas e libera APIs de contexto seguro do navegador via IP LAN (`SharedArrayBuffer`, **WebRTC (câmera/microfone)**, Service Worker / PWA); autoassinado (`127.0.0.1` + IPs LAN, download `.crt`), certificado personalizado e Let's Encrypt (ACME).

---

## Licença

Licenciado sob a [GPL-3.0 License](../LICENSE). Uso comercial, modificação e distribuição permitidos, desde que mantidos o aviso de copyright e a atribuição original (`https://it365.janqi.com/hfs-mini/`).
