package msgly

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

// TemplateService handles communication with the template related methods of the Msgly API.
type TemplateService struct {
	client *Client
}

// List retrieves a list of templates.
func (s *TemplateService) List(ctx context.Context, params TemplateListParams) (*TemplateListResponse, error) {
	reqURL, err := url.Parse(s.client.baseURL + "/api/v1/templates")
	if err != nil {
		return nil, fmt.Errorf("failed to parse url: %w", err)
	}

	q := reqURL.Query()
	if params.Search != "" {
		q.Set("search", params.Search)
	}
	if params.Page > 0 {
		q.Set("page", strconv.Itoa(params.Page))
	}
	if params.PerPage > 0 {
		q.Set("per_page", strconv.Itoa(params.PerPage))
	}
	reqURL.RawQuery = q.Encode()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	token, err := s.client.tokenManager.GetToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to obtain token: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.client.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	var listResp TemplateListResponse
	if err := json.NewDecoder(resp.Body).Decode(&listResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &listResp, nil
}

// GetByID retrieves a template by its ID.
func (s *TemplateService) GetByID(ctx context.Context, id string) (*TemplateResponse, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, s.client.baseURL+"/api/v1/templates/"+id, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	token, err := s.client.tokenManager.GetToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to obtain token: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.client.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	var tmplResp TemplateResponse
	if err := json.NewDecoder(resp.Body).Decode(&tmplResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &tmplResp, nil
}
