package api

// ValidSourceScheme reports whether a plugin may own the supplied source scheme.
func ValidSourceScheme(scheme string) bool {
	if len(scheme) == 0 || len(scheme) > 32 {
		return false
	}
	switch scheme {
	case "file", "attachment", "http", "https", "data", "javascript", "blob":
		return false
	}
	for i, ch := range scheme {
		if ch >= 'a' && ch <= 'z' {
			continue
		}
		if i > 0 && ((ch >= '0' && ch <= '9') || ch == '-') {
			continue
		}
		return false
	}
	return true
}
