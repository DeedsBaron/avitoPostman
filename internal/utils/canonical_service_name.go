package utils

import (
	"strings"
)

// -- This services hardcoded for resolving incorrect params --
var prefixedServices = map[string]struct{}{
	"service-events":           {},
	"service-releases":         {},
	"service-schema":           {},
	"service-slackbot-kickman": {},
}

func ExtractServiceName(serviceName string) string {
	if isCanonicalServiceName(serviceName) {
		return strings.TrimPrefix(serviceName, "service-")
	} else {
		return serviceName
	}
}

func AddServicePrefix(serviceName string) string {
	if !isCanonicalServiceName(serviceName) {
		return "service-" + serviceName
	}
	return serviceName
}

func isCanonicalServiceName(serviceName string) bool {
	if strings.HasPrefix(serviceName, "mapi-") {
		return true
	}

	if _, ok := prefixedServices[serviceName]; ok {
		return false // this services should be prefixed
	}

	return strings.HasPrefix(serviceName, "service-")
}
