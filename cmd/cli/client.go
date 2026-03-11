package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// APIClient communicates with the Kontrol server REST API.
type APIClient struct {
	baseURL    string
	accessKey  string
	secretKey  string
	httpClient *http.Client
}

// NewAPIClient creates a new API client with basic auth credentials.
func NewAPIClient(url, accessKey, secretKey string) *APIClient {
	return &APIClient{
		baseURL:   url,
		accessKey: accessKey,
		secretKey: secretKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// newClientFromFlags creates an API client from the global CLI flags.
func newClientFromFlags() *APIClient {
	return NewAPIClient(flagURL, flagAccessKey, flagSecretKey)
}

// Do executes an HTTP request against the Kontrol API.
// body is JSON-encoded if non-nil. result is JSON-decoded from the response if non-nil.
func (c *APIClient) Do(method, path string, body interface{}, result interface{}) error {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshaling request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	url := c.baseURL + path
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	if c.accessKey != "" && c.secretKey != "" {
		req.SetBasicAuth(c.accessKey, c.secretKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var errResp struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(respBody, &errResp) == nil && errResp.Error != "" {
			return fmt.Errorf("API error (%d): %s", resp.StatusCode, errResp.Error)
		}
		return fmt.Errorf("API error (%d): %s", resp.StatusCode, string(respBody))
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("decoding response: %w", err)
		}
	}

	return nil
}

// DeployStack sends a stack deployment request.
func (c *APIClient) DeployStack(envID, stackName string, dockerCompose, kontrolCompose []byte, upgrade bool) error {
	payload := map[string]interface{}{
		"name":             stackName,
		"docker_compose":   string(dockerCompose),
		"kontrol_compose":  string(kontrolCompose),
		"upgrade":          upgrade,
	}
	return c.Do(http.MethodPost, fmt.Sprintf("/v1/environments/%s/stacks", envID), payload, nil)
}

// ScaleService changes the desired scale for a service.
func (c *APIClient) ScaleService(serviceID string, scale int) error {
	return c.Do(http.MethodPost, fmt.Sprintf("/v1/services/%s/scale?count=%d", serviceID, scale), nil, nil)
}

// StopStack stops all services in a stack.
func (c *APIClient) StopStack(envID, stackID string) error {
	return c.Do(http.MethodPost, fmt.Sprintf("/v1/environments/%s/stacks/%s/stop", envID, stackID), nil, nil)
}

// RemoveStack removes a stack and all its services.
func (c *APIClient) RemoveStack(envID, stackID string) error {
	return c.Do(http.MethodDelete, fmt.Sprintf("/v1/environments/%s/stacks/%s", envID, stackID), nil, nil)
}

// ListStacks lists all stacks in an environment.
func (c *APIClient) ListStacks(envID string) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	err := c.Do(http.MethodGet, fmt.Sprintf("/v1/environments/%s/stacks", envID), nil, &result)
	return result, err
}

// ListServicesByStack lists all services in a stack.
func (c *APIClient) ListServicesByStack(stackID string) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	err := c.Do(http.MethodGet, fmt.Sprintf("/v1/stacks/%s/services", stackID), nil, &result)
	return result, err
}

// ListContainersByService lists all containers in a service.
func (c *APIClient) ListContainersByService(serviceID string) ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	err := c.Do(http.MethodGet, fmt.Sprintf("/v1/services/%s/containers", serviceID), nil, &result)
	return result, err
}

// ListEnvironments lists all environments.
func (c *APIClient) ListEnvironments() ([]map[string]interface{}, error) {
	var result []map[string]interface{}
	err := c.Do(http.MethodGet, "/v1/environments", nil, &result)
	return result, err
}

// ConfirmUpgrade confirms a running upgrade for a service.
func (c *APIClient) ConfirmUpgrade(serviceID string) error {
	return c.Do(http.MethodPost, fmt.Sprintf("/v1/services/%s/finishupgrade", serviceID), nil, nil)
}

// RollbackService rolls back a service to its previous image.
func (c *APIClient) RollbackService(serviceID string) error {
	return c.Do(http.MethodPost, fmt.Sprintf("/v1/services/%s/rollback", serviceID), nil, nil)
}
