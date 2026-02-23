package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

const defaultTimeout = 60 * time.Second

// APIClient handles all HTTP communication with the Open Notebook API.
type APIClient struct {
	BaseURL    string
	AuthToken  string
	HTTPClient *http.Client
}

// NewAPIClient creates a client from environment variables.
func NewAPIClient() *APIClient {
	baseURL := envOr("OPEN_NOTEBOOK_URL", "http://localhost:5055")
	return &APIClient{
		BaseURL:   baseURL,
		AuthToken: os.Getenv("OPEN_NOTEBOOK_PASSWORD"),
		HTTPClient: &http.Client{
			Timeout: defaultTimeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
	}
}

// RequestOption allows callers to customise a request fluently.
type RequestOption func(o *requestOptions)

type requestOptions struct {
	params  url.Values
	body    any
	timeout time.Duration
}

// WithParams adds query parameters.
func WithParams(params map[string]string) RequestOption {
	return func(o *requestOptions) {
		for k, v := range params {
			o.params.Set(k, v)
		}
	}
}

// WithBody sets the JSON request body.
func WithBody(body any) RequestOption {
	return func(o *requestOptions) {
		o.body = body
	}
}

// Do executes an HTTP request and returns the parsed JSON response.
func (c *APIClient) Do(method, endpoint string, opts ...RequestOption) (map[string]any, error) {
	o := &requestOptions{params: url.Values{}}
	for _, fn := range opts {
		fn(o)
	}

	// Build URL
	u, err := url.Parse(c.BaseURL + endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if len(o.params) > 0 {
		u.RawQuery = o.params.Encode()
	}

	// Build body
	var bodyReader io.Reader
	if o.body != nil {
		raw, err := json.Marshal(o.body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, u.String(), bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.AuthToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.AuthToken)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		// Try to extract detail from JSON error
		var errResp map[string]any
		if json.Unmarshal(respBody, &errResp) == nil {
			if detail, ok := errResp["detail"]; ok {
				return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, cleanAPIErrorBody(fmt.Sprintf("%v", detail)))
			}
		}
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, cleanAPIErrorBody(string(respBody)))
	}

	if len(respBody) == 0 {
		return map[string]any{"message": "Success"}, nil
	}

	var result map[string]any
	if err := json.Unmarshal(respBody, &result); err != nil {
		// Could be a JSON array at top level
		var arr []any
		if err2 := json.Unmarshal(respBody, &arr); err2 == nil {
			return map[string]any{"items": arr}, nil
		}
		return map[string]any{"message": "Success", "content": string(respBody)}, nil
	}
	return result, nil
}

// DoRaw executes an HTTP request and returns the raw response body.
// It handles authentication, URL construction, and error responses,
// but does not unmarshal the body — callers can decode into typed structs.
func (c *APIClient) DoRaw(method, endpoint string, opts ...RequestOption) ([]byte, error) {
	o := &requestOptions{params: url.Values{}}
	for _, fn := range opts {
		fn(o)
	}

	u, err := url.Parse(c.BaseURL + endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if len(o.params) > 0 {
		u.RawQuery = o.params.Encode()
	}

	var bodyReader io.Reader
	if o.body != nil {
		raw, err := json.Marshal(o.body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, u.String(), bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.AuthToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.AuthToken)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var errResp map[string]any
		if json.Unmarshal(respBody, &errResp) == nil {
			if detail, ok := errResp["detail"]; ok {
				return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, cleanAPIErrorBody(fmt.Sprintf("%v", detail)))
			}
		}
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, cleanAPIErrorBody(string(respBody)))
	}

	return respBody, nil
}

// Convenience methods (untyped — kept for backward compat) ------------------

func (c *APIClient) Get(endpoint string, opts ...RequestOption) (map[string]any, error) {
	return c.Do(http.MethodGet, endpoint, opts...)
}

func (c *APIClient) Post(endpoint string, opts ...RequestOption) (map[string]any, error) {
	return c.Do(http.MethodPost, endpoint, opts...)
}

func (c *APIClient) Put(endpoint string, opts ...RequestOption) (map[string]any, error) {
	return c.Do(http.MethodPut, endpoint, opts...)
}

func (c *APIClient) Delete(endpoint string, opts ...RequestOption) (map[string]any, error) {
	return c.Do(http.MethodDelete, endpoint, opts...)
}

// ---------------------------------------------------------------------------
// Generic typed helpers
// ---------------------------------------------------------------------------

// doTyped executes a request and unmarshals the response into T.
func doTyped[T any](c *APIClient, method, endpoint string, opts ...RequestOption) (T, error) {
	var zero T
	raw, err := c.DoRaw(method, endpoint, opts...)
	if err != nil {
		return zero, err
	}
	if len(raw) == 0 {
		return zero, nil
	}
	var result T
	if err := json.Unmarshal(raw, &result); err != nil {
		return zero, fmt.Errorf("decode response: %w", err)
	}
	return result, nil
}

// doTypedList executes a request and unmarshals the response into []T.
func doTypedList[T any](c *APIClient, method, endpoint string, opts ...RequestOption) ([]T, error) {
	raw, err := c.DoRaw(method, endpoint, opts...)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, nil
	}
	var result []T
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return result, nil
}

// Typed convenience functions -----------------------------------------------

func getTyped[T any](c *APIClient, endpoint string, opts ...RequestOption) (T, error) {
	return doTyped[T](c, http.MethodGet, endpoint, opts...)
}

func postTyped[T any](c *APIClient, endpoint string, opts ...RequestOption) (T, error) {
	return doTyped[T](c, http.MethodPost, endpoint, opts...)
}

func putTyped[T any](c *APIClient, endpoint string, opts ...RequestOption) (T, error) {
	return doTyped[T](c, http.MethodPut, endpoint, opts...)
}

func deleteTyped[T any](c *APIClient, endpoint string, opts ...RequestOption) (T, error) {
	return doTyped[T](c, http.MethodDelete, endpoint, opts...)
}

func getList[T any](c *APIClient, endpoint string, opts ...RequestOption) ([]T, error) {
	return doTypedList[T](c, http.MethodGet, endpoint, opts...)
}

