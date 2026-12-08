<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Serveur de fichiers HTTP ultraléger compatible Windows/Mac/Linux (binaire < 10 Mo, mémoire ~10 Mo), conçu pour le partage de fichiers, le transfert LAN et le débogage web, similaire à [HFS](https://github.com/rejetto/hfs).**

[Releases / Téléchargements](https://github.com/ok365/hfs-lite-ok365/releases) · [Site officiel](https://it365.janqi.com/hfs-mini/)

**Langues**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | Français | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | [हिन्दी](README.hi.md) | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## Fonctionnalités

- **Binaire unique, zéro dépendance** : Compilé en Go avec interface intégrée (sans Node.js ni CDN externe, 100 % hors ligne).
- **Barre d'état système** : Démarrage silencieux (`--silent`), affichage du port au survol (multi-instances), changement instantané parmi 20 langues.
- **Montage rapide** : Sélecteur de dossier natif ou collage direct (guillemets, `file:///`, `~/`, WSL) ; port partagé ou dédié.
- **Exploration rapide & transfert LAN** : Recherche multi-mots séparés par espace et par paramètre URL (`?name=xx`, pré-rempli au chargement), tri côté client, pagination JS pure (>5 000 fichiers), **visionneuse lightbox d'images** intégrée (navigation inter-pages, zoom, déplacement et rotation 90°), **téléchargement ZIP en streaming**, téléchargement forcé (`?HFSminiDownload=1`) et **QR Code** côté client (texte libre inclus).
- **Média & développement** : HTTP `Range` (`206`), compression `gzip` type Nginx, 3 modes de cache, CORS par défaut, `SharedArrayBuffer` (COOP/COEP), règles MIME/Header personnalisées, journal d'accès et limite de bande passante.
- **HTTPS intégré** : Chiffre les transferts LAN/publics et débloque les API de contexte sécurisé du navigateur via IP LAN (`SharedArrayBuffer`, **WebRTC (caméra/microphone)**, Service Worker / PWA) ; auto-signé (`127.0.0.1` + IP LAN, téléchargement `.crt`), certificat personnalisé et Let's Encrypt (ACME).

---

## Licence

Sous licence [GPL-3.0 License](../LICENSE). Utilisation commerciale, modification et redistribution autorisées sous réserve de conserver la mention de copyright et d'attribution (`https://it365.janqi.com/hfs-mini/`).
