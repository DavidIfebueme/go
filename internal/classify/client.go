package classify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type GenderizeClient interface {
	Predict(ctx context.Context, name string) (genderizeResponse, *AppError)
}

type HTTPGenderizeClient struct {
	baseURL string
	http    *http.Client
}

func NewHTTPGenderizeClient(baseURL string, httpClient *http.Client) *HTTPGenderizeClient {
	return &HTTPGenderizeClient{baseURL: baseURL, http: httpClient}
}

func (c *HTTPGenderizeClient) Predict(ctx context.Context, name string) (genderizeResponse, *AppError) {
	u := fmt.Sprintf("%s?name=%s", c.baseURL, url.QueryEscape(name))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return genderizeResponse{}, &AppError{Code: http.StatusInternalServerError, Message: "internal server error"}
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return genderizeResponse{}, &AppError{Code: http.StatusBadGateway, Message: "upstream API request failed"}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return genderizeResponse{}, &AppError{Code: http.StatusBadGateway, Message: "upstream API request failed"}
	}

	var payload genderizeResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return genderizeResponse{}, &AppError{Code: http.StatusBadGateway, Message: "invalid response from upstream API"}
	}

	return payload, nil
}
