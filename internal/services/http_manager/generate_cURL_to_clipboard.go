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
	cURLTemplate = `curl --key "$(avito login personal-key-path)" \
--cert "$(avito login personal-cert-path)" \
--location --request %s \
'%s' \
%s
--data-raw '%s'`
)

func (s *Service) GenerateCurlToClipboard(dataRaw, url, httpMethod string, headers []models.Header) (string, error) {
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

	cURL := fmt.Sprintf(cURLTemplate, httpMethod, url, headersStr, cleanJSON)

	clipboard.Write(clipboard.FmtText, []byte(cURL))

	return cURL, nil
}
