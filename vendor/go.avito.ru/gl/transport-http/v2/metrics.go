package transport

import (
	"bytes"
)

func slug(s string) string {
	b := []byte(s)
	for i, v := range b {
		if (v >= 'a' && v <= 'z') ||
			(v >= 'A' && v <= 'Z') ||
			(v >= '0' && v <= '9') ||
			v == '-' {
			continue
		}
		b[i] = '_'
	}

	return string(bytes.Trim(b, "_"))
}
