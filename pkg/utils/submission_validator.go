package utils

import (
	"net/url"
	"strings"
	"unicode/utf8"
)

func ValSub(t, d, g, f, o string) string {
	t = strings.TrimSpace(t)
	if t == "" {
		return "title is required"
	}
	if utf8.RuneCountInString(t) > 100 {
		return "title too long"
	}

	d = strings.TrimSpace(d)
	if d == "" {
		return "description is required"
	}
	if utf8.RuneCountInString(d) > 1000 {
		return "description too long"
	}

	chk := func(v string) bool {
		u, err := url.ParseRequestURI(v)
		return err == nil && (u.Scheme == "http" || u.Scheme == "https")
	}

	if strings.TrimSpace(g) != "" && !chk(g) {
		return "invalid github url"
	}
	if strings.TrimSpace(f) != "" && !chk(f) {
		return "invalid figma url"
	}
	if strings.TrimSpace(o) != "" && !chk(o) {
		return "invalid url"
	}

	return ""
}
