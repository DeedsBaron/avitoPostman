package protocol

import (
	"path"
	"strings"
)

func ProduceEndpoint(url string) string {
	start := strings.Index(url, "://")
	var scheme string
	if start != -1 {
		scheme = url[:start]
		url = url[start+3:]
	}

	switch scheme {
	case "https", "wss":
		scheme = "wss"
	default:
		scheme = "ws"
	}

	return scheme + "://" + path.Join(url, "produce") + "/"
}

func ConsumeEndpoint(url string) string {
	start := strings.Index(url, "://")
	var scheme string
	if start != -1 {
		scheme = url[:start]
		url = url[start+3:]
	}

	switch scheme {
	case "http":
		scheme = "ws"
	case "https", "wss":
		scheme = "wss"
	default:
		scheme = "ws"
	}

	return scheme + "://" + path.Join(url, "consume") + "/"
}

func ReadEndpoint(url string) string {
	start := strings.Index(url, "://")
	if start != -1 {
		url = url[start+3:]
	}

	return "ws://" + path.Join(url, "read") + "/"
}
