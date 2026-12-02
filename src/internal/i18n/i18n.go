package i18n

import (
	"encoding/json"
	"strings"

	"hfs-mini/web"
)

// LangMeta 描述支持的语言信息
type LangMeta struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Supported 为全球主要 20 种语言
var Supported = []LangMeta{
	{Code: "zh-CN", Name: "简体中文"},
	{Code: "zh-TW", Name: "繁體中文"},
	{Code: "en", Name: "English"},
	{Code: "ja", Name: "日本語"},
	{Code: "ko", Name: "한국어"},
	{Code: "es", Name: "Español"},
	{Code: "fr", Name: "Français"},
	{Code: "de", Name: "Deutsch"},
	{Code: "pt", Name: "Português"},
	{Code: "ru", Name: "Русский"},
	{Code: "it", Name: "Italiano"},
	{Code: "nl", Name: "Nederlands"},
	{Code: "pl", Name: "Polski"},
	{Code: "tr", Name: "Türkçe"},
	{Code: "vi", Name: "Tiếng Việt"},
	{Code: "th", Name: "ไทย"},
	{Code: "id", Name: "Bahasa Indonesia"},
	{Code: "ar", Name: "العربية"},
	{Code: "hi", Name: "हिन्दी"},
	{Code: "uk", Name: "Українська"},
}

var bundles = map[string]map[string]string{}

func init() {
	for _, l := range Supported {
		raw, err := web.FS.ReadFile("locales/" + l.Code + ".json")
		if err != nil {
			continue
		}
		var m map[string]string
		if err := json.Unmarshal(raw, &m); err == nil {
			bundles[l.Code] = m
		}
	}
}

// Match 将浏览器/系统语言标签匹配到受支持语言，未识别回退到 en
func Match(tag string) string {
	t := strings.ToLower(strings.TrimSpace(tag))
	if t == "" {
		return "en"
	}
	// 去除权重和编码后缀，如 "zh-CN,zh;q=0.9" 或 "en_US.UTF-8"
	if idx := strings.IndexAny(t, ",;"); idx != -1 {
		t = t[:idx]
	}
	if idx := strings.Index(t, "."); idx != -1 {
		t = t[:idx]
	}
	t = strings.ReplaceAll(strings.TrimSpace(t), "_", "-")

	if strings.HasPrefix(t, "zh") {
		if strings.Contains(t, "tw") || strings.Contains(t, "hk") || strings.Contains(t, "mo") || strings.Contains(t, "hant") {
			return "zh-TW"
		}
		return "zh-CN"
	}

	prefixes := []string{"en", "ja", "ko", "es", "fr", "de", "pt", "ru", "it", "nl", "pl", "tr", "vi", "th", "id", "ar", "hi", "uk"}
	for _, p := range prefixes {
		if t == p || strings.HasPrefix(t, p+"-") {
			return p
		}
	}
	return "en"
}

// MatchAcceptLanguage 解析 HTTP Accept-Language 头并返回最佳匹配语言
func MatchAcceptLanguage(header string) string {
	if header == "" {
		return "en"
	}
	parts := strings.Split(header, ",")
	for _, part := range parts {
		lang := Match(part)
		if lang != "en" || strings.HasPrefix(strings.ToLower(strings.TrimSpace(part)), "en") {
			return lang
		}
	}
	return "en"
}

// Bundle 返回指定语言的翻译字典（不足键回退 en）
func Bundle(code string) map[string]string {
	c := Match(code)
	if m, ok := bundles[c]; ok {
		return m
	}
	return bundles["en"]
}

// AllBundles 返回所有语言包字典
func AllBundles() map[string]map[string]string {
	return bundles
}
