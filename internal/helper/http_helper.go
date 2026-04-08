package helper

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
)

func SendRequest(ctx context.Context, method, url string, body []byte) ([]byte, int, error) {
	var payload io.Reader
	if body != nil {
		payload = bytes.NewBuffer(body)
	}

	request, err := http.NewRequestWithContext(ctx, method, url, payload)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create request, error: %w", err)
	}

	var httpClient http.Client
	response, err := httpClient.Do(request)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to send request, error: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, response.StatusCode, fmt.Errorf("received non-OK status code: %d", response.StatusCode)
	}

	message, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, response.StatusCode, fmt.Errorf("failed to read response: %w", err)
	}

	return message, response.StatusCode, nil
}
