package services

import (
	"fmt"
	"strings"

	"golang.design/x/clipboard"
)

const (
	addParamsForMtls = `--key "$(avito login personal-key-path)" \
--cert "$(avito login personal-cert-path)" \`
	cURLTemplate = `curl %s --location --request POST \
'https://%s.k.avito.ru/%s%s' \
--header 'X-Source: %s' \
--header 'Content-Type: application/json' \
--data-raw '%s'`
)

func (a *App) GenerateCurlToClipboard(env, serviceName, methodName, dataRaw string) string {
	isLegacy := strings.Contains(methodName, "/")
	path := methodName
	if !isLegacy {
		path = fmt.Sprintf("/%s/", methodName)
	}

	mtlsParams := ""
	if env == "prod" {
		mtlsParams = addParamsForMtls + "\n"
	}

	cURL := fmt.Sprintf(cURLTemplate, mtlsParams, env, serviceName, path, a.user.Login, dataRaw)

	clipboard.Write(clipboard.FmtText, []byte(cURL))

	return cURL
}
