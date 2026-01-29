package fingerprint

import "strings"

func ExtractVersion(template string, groups []string) string {
	if template == "" || len(groups) == 0 {
		return ""
	}
	result := template
	for i := 1; i < len(groups) && i <= 9; i++ {
		placeholder := string([]byte{'\\', byte('0' + i)})
		result = strings.ReplaceAll(result, placeholder, groups[i])
	}
	result = evaluateTernary(result, groups)
	return strings.TrimSpace(result)
}

func evaluateTernary(expression string, groups []string) string {
	qIdx := strings.Index(expression, "?")
	if qIdx == -1 {
		return expression
	}
	condPart := expression[:qIdx]
	remainder := expression[qIdx+1:]
	colonIdx := strings.Index(remainder, ":")
	if colonIdx == -1 {
		return expression
	}
	truePart := remainder[:colonIdx]
	falsePart := remainder[colonIdx+1:]
	conditionMet := false
	if len(condPart) == 2 && condPart[0] == '\\' && condPart[1] >= '1' && condPart[1] <= '9' {
		groupIdx := int(condPart[1] - '0')
		if groupIdx < len(groups) && groups[groupIdx] != "" {
			conditionMet = true
		}
	} else {
		conditionMet = condPart != ""
	}
	if conditionMet {
		return truePart
	}
	return falsePart
}

func FormatAppVersion(app, version string) string {
	if version == "" {
		return app
	}
	return app + ":" + version
}

func ParseAppVersion(s string) (app, version string) {
	idx := strings.LastIndex(s, ":")
	if idx == -1 {
		return s, ""
	}
	return s[:idx], s[idx+1:]
}

func NormalizeVersion(version string) string {
	version = strings.TrimSpace(version)
	version = strings.TrimPrefix(version, "v")
	version = strings.TrimPrefix(version, "V")
	return version
}
