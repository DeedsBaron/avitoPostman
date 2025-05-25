package http_manager

import (
	"fmt"
	"io"
	"strings"

	"github.com/DisposaBoy/JsonConfigReader"
	"golang.design/x/clipboard"

	"cURLito/internal/models"
	"cURLito/internal/utils"
)

const (
	addParamsForMtls = `--key "$(avito login personal-key-path)" \
--cert "$(avito login personal-cert-path)" \`
	cURLTemplate = `curl %s --location --request POST \
'https://%s.k.avito.ru/%s%s' \
%s
--data-raw '%s'`
)

func (s *Service) GenerateCurlToClipboard(env, serviceName, methodName, dataRaw string, headers []models.Header, isApico bool) (string, error) {
	isLegacy := strings.Contains(methodName, "/")
	path := methodName
	if !isLegacy {
		path = fmt.Sprintf("/%s/", methodName)
	}

	if isApico {
		path = "/" + methodName
	}

	mtlsParams := ""
	if env == "prod" {
		mtlsParams = addParamsForMtls + "\n"
	}

	prefixedServiceName := utils.AddServicePrefix(serviceName)

	if serviceName == resourceManagerServiceName {
		env = resourceManagerServiceName
		prefixedServiceName = ""
	}

	reader := JsonConfigReader.New(strings.NewReader(dataRaw))
	cleanJSON, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("removing comments from json: %v", err)
	}

	var headersStr string
	for i, header := range headers {
		headersStr += fmt.Sprintf("--header '%s: %s' \\", header.Name, header.Value)
		if i != len(headers)-1 {
			headersStr += "\n"
		}
	}

	cURL := fmt.Sprintf(cURLTemplate, mtlsParams, env, prefixedServiceName, path, headersStr, cleanJSON)

	clipboard.Write(clipboard.FmtText, []byte(cURL))

	return cURL, nil
}
