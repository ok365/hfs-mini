<div align="center">

<img src="../src/web/assets/icon.svg" width="96" height="96" alt="HFS Mini">

# HFS Mini: HTTP File Server

**Windows/Mac/Linux समर्थित अत्यंत हल्का HTTP फ़ाइल सर्वर (प्रोग्राम < 10 MB, मेमोरी ~10 MB), फ़ाइल शेयरिंग, LAN फ़ाइल ट्रांसफ़र और वेब डिबगिंग के लिए, [HFS](https://github.com/rejetto/hfs) के समान।**

[Releases / डाउनलोड](https://github.com/ok365/hfs-lite-ok365/releases) · [आधिकारिक वेबसाइट](https://it365.janqi.com/hfs-mini/)

**भाषाएँ**：
[English](../README.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Português](README.pt.md) | [Русский](README.ru.md) | [Italiano](README.it.md) | [Nederlands](README.nl.md) | [Polski](README.pl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Bahasa Indonesia](README.id.md) | [العربية](README.ar.md) | हिन्दी | [Українська](README.uk.md)

</div>

<p align="center">
  <img src="hfs-en-file-list-en.png" alt="HFS Mini File List" width="820">
  <img src="hfs-en-en.png" alt="HFS Mini" width="820">
</p>

---

## मुख्य विशेषताएँ

- **एकल फ़ाइल, शून्य निर्भरता**: Go में निर्मित और एम्बेडेड वेब संसाधन (कोई Node.js या बाहरी CDN नहीं, 100% ऑफ़लाइन)।
- **सिस्टम ट्रे और ऑटोस्टार्ट**: साइलेंट स्टार्ट (`--silent`), होवर पर पोर्ट प्रदर्शन (मल्टी-इंस्टेंस समर्थन), और 20 भाषाओं में तुरंत बदलाव।
- **आसान फ़ोल्डर माउंटिंग**: मूल फ़ोल्डर चयनकर्ता या सीधा पथ पेस्ट करें (उद्धरण, `file:///`, `~/`, WSL समर्थित); साझा या समर्पित पोर्ट मोड।
- **तेज़ सूची और LAN ट्रांसफ़र**: स्पेस-आधारित मल्टी-कीवर्ड खोज और URL पैरामीटर खोज (`?name=xx`, खुलने पर सर्च बॉक्स में स्वतः भर जाता है), क्लाइंट सॉर्टिंग, >5,000 फ़ाइलों के लिए JS पेजिनेशन, इनबिल्ट **इमेज लाइटबॉक्स व्यूअर** (सभी पेजों में अगला/पिछला, ज़ूम, ड्रैग और 90° रोटेशन), **स्ट्रीमिंग ZIP डाउनलोड**, फ़ोर्स डाउनलोड (`?HFSminiDownload=1`), और क्लाइंट-साइड **QR कोड**।
- **मीडिया और डेवलपर टूल**: HTTP `Range` (`206`), Nginx-शैली `gzip`, 3 कैश मोड, डिफ़ॉल्ट CORS, `SharedArrayBuffer`, कस्टम MIME/Header नियम, एक्सेस लॉग और बैंडविड्थ सीमा।
- **अंतर्निहित HTTPS**: LAN/सार्वजनिक ट्रांसफ़र को एन्क्रिप्ट करता है और LAN IP पर डिबगिंग करते समय ब्राउज़र के Secure Context API (`SharedArrayBuffer`, **WebRTC (कैमरा/माइक्रोफ़ोन)**, Service Worker / PWA) अनलॉक करता है; स्व-हस्ताक्षरित (`127.0.0.1` + LAN IP, `.crt` डाउनलोड), कस्टम प्रमाणपत्र, और Let's Encrypt (ACME)।

---

## लाइसेंस

[GPL-3.0 License](../LICENSE) के अंतर्गत लाइसेंस प्राप्त। मूल कॉपीराइट सूचना और श्रेय (`https://it365.janqi.com/hfs-mini/`) बनाए रखते हुए व्यावसायिक उपयोग, संशोधन और वितरण की अनुमति है।
