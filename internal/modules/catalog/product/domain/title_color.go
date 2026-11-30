package productdomain

import "strings"

// NormalizeTitleColor 规范化商品标题颜色，只接受 #RGB 或 #RRGGBB；空值表示使用主题默认色。
func NormalizeTitleColor(raw string) (string, bool) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", true
	}
	if (len(value) != 4 && len(value) != 7) || value[0] != '#' {
		return "", false
	}
	for _, char := range value[1:] {
		if !(char >= '0' && char <= '9' || char >= 'a' && char <= 'f' || char >= 'A' && char <= 'F') {
			return "", false
		}
	}
	return strings.ToUpper(value), true
}
