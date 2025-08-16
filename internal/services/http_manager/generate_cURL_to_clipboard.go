package http_manager

import (
	"fmt"
	"io"
	"strings"

	"github.com/DisposaBoy/JsonConfigReader"
	"golang.design/x/clipboard"

	"cURLito/internal/models"
)

const (
	addParamsForMtls = `--key "$(avito login personal-key-path)" \
--cert "$(avito login personal-cert-path)" \`
	cURLTemplate = `curl %s --location --request %s \
'%s' \
%s
--data-raw '%s'`
)

func (s *Service) GenerateCurlToClipboard(env, dataRaw, url, httpMethod string, headers []models.Header) (string, error) {
	mtlsParams := ""
	if env == "prod" {
		mtlsParams = addParamsForMtls + "\n"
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

	cURL := fmt.Sprintf(cURLTemplate, mtlsParams, httpMethod, url, headersStr, cleanJSON)

	clipboard.Write(clipboard.FmtText, []byte(cURL))

	return cURL, nil
}
