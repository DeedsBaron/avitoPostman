package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/DisposaBoy/JsonConfigReader"

	"cURLito/internal/models"
)

func (a *App) SendRequest(request models.HttpRequest) (models.HttpResponse, error) {
	// Create HTTP request
	req, err := http.NewRequest(request.MethodType, request.Url, JsonConfigReader.New(strings.NewReader(request.RequestBody)))
	if err != nil {
		return models.HttpResponse{}, fmt.Errorf("newRequest: %w", err)
	}

	// Set headers
	for _, header := range request.Headers {
		req.Header.Set(header.Name, header.Value)
	}

	start := time.Now()
	// Send the request
	resp, err := a.httpExecutor.Do(req)
	if err != nil {
		return models.HttpResponse{}, fmt.Errorf("client Do: %w", err)
	}

	responseDuration := time.Since(start)

	defer resp.Body.Close()

	// Read and print response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return models.HttpResponse{}, fmt.Errorf("client Do: %w", err)
	}

	var prettyJSON bytes.Buffer

	response := models.HttpResponse{
		JsonSchema:   string(body),
		StatusCode:   resp.StatusCode,
		ResponseTime: responseDuration.Milliseconds(),
	}

	err = json.Indent(&prettyJSON, body, "", "  ")
	if err != nil {
		log.Printf("json.Indent: %v", err)

		err = a.repo.CreateHistory(a.ctx, request, response)
		if err != nil {
			log.Printf("repo.CreateHistoryBatch: %v", err)
			return response, nil
		}

		return response, nil
	}

	response.JsonSchema = prettyJSON.String()

	err = a.repo.CreateHistory(a.ctx, request, response)
	if err != nil {
		log.Printf("repo.CreateHistoryBatch: %v", err)
		return response, nil
	}

	return response, nil
}
