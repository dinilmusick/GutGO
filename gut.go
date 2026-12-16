package gutgo

import (
	"encoding/json"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
)

func IsBlank(s string) bool { return strings.TrimSpace(s) == "" }

func IsEmail(s string) bool {
	if IsBlank(s) {
		return false
	}
	_, err := mail.ParseAddress(strings.TrimSpace(s))
	return err == nil && strings.Contains(s, "@")
}

func CamelCase(s string) string {
	parts := regexp.MustCompile(`[^a-zA-Z0-9]+`).Split(strings.TrimSpace(s), -1)
	out := ""
	for _, p := range parts {
		if p == "" {
			continue
		}
		if out == "" {
			out += strings.ToLower(p)
		} else {
			out += strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		}
	}
	return out
}

func NormalizeStoragePath(p string) string {
	parts := []string{}
	for _, seg := range strings.Split(strings.ReplaceAll(p, "\\", "/"), "/") {
		seg = strings.TrimSpace(seg)
		if seg != "" && seg != "." && seg != ".." {
			parts = append(parts, seg)
		}
	}
	return strings.Join(parts, "/")
}

func IsURL(s string) bool {
	u, err := url.ParseRequestURI(strings.TrimSpace(s))
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func TryParseJSON(raw string) (any, bool) {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, false
	}
	return v, true
}

func Clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func UniqueStrings(items []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, x := range items {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}
