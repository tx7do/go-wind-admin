package service

import "strings"

// langName BCP-47 → 提示词里的语言名。
// 覆盖三端 UI 语言包的全部语言（zh-CN/zh-TW/en-US/ja-JP/ko-KR/es-ES/fr-FR）；
// 未识别或为空回落中文（历史口径，避免空 lang 让模型自由发挥）。
func langName(lang string) string {
	switch {
	case strings.HasPrefix(lang, "en"):
		return "English"
	case strings.HasPrefix(lang, "ja"):
		return "Japanese"
	case strings.HasPrefix(lang, "ko"):
		return "Korean"
	case strings.HasPrefix(lang, "es"):
		return "Spanish"
	case strings.HasPrefix(lang, "fr"):
		return "French"
	case isTraditionalChinese(lang):
		return "Traditional Chinese"
	default:
		return "中文"
	}
}

// isTraditionalChinese 繁体中文地区/文字体系标签（zh-TW / zh-HK / zh-MO / zh-Hant-*）。
func isTraditionalChinese(lang string) bool {
	lower := strings.ToLower(lang)
	return strings.HasPrefix(lower, "zh-tw") ||
		strings.HasPrefix(lower, "zh-hk") ||
		strings.HasPrefix(lower, "zh-mo") ||
		strings.HasPrefix(lower, "zh-hant")
}

// aiLangInstruction 返回「用什么语言回答」的提示语，拼在中文系统提示词末尾。
func aiLangInstruction(lang string) string {
	switch {
	case strings.HasPrefix(lang, "en"):
		return "Respond in English."
	case strings.HasPrefix(lang, "ja"):
		return "回答は日本語で記述してください。"
	case strings.HasPrefix(lang, "ko"):
		return "한국어로 답변하세요."
	case strings.HasPrefix(lang, "es"):
		return "Responde en español."
	case strings.HasPrefix(lang, "fr"):
		return "Répondez en français."
	case isTraditionalChinese(lang):
		return "請使用繁體中文回答。"
	default:
		return "用中文输出。"
	}
}
