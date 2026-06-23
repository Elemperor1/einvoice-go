package einvoice

import (
	"context"
	"net/http"
	"net/url"
)

// ---------------------------------------------------------------------------
// WEBHOOK ENDPOINT TYPES
// ---------------------------------------------------------------------------

// WebhookEndpoint represents a registered webhook endpoint for an organization.
type WebhookEndpoint struct {
	ID          string   `json:"id"`
	URL         string   `json:"url"`
	Events      []string `json:"events,omitempty"`
	Secret      string   `json:"secret,omitempty"`
	Status      string   `json:"status,omitempty"` // "active", "disabled"
	Description string   `json:"description,omitempty"`
	CreatedAt   string   `json:"createdAt,omitempty"`
	UpdatedAt   string   `json:"updatedAt,omitempty"`
}

// WebhookDelivery represents a delivery attempt for a webhook endpoint.
type WebhookDelivery struct {
	ID           string `json:"id"`
	EndpointID   string `json:"endpointId,omitempty"`
	EventID      string `json:"eventId,omitempty"`
	EventType    string `json:"eventType,omitempty"`
	Status       string `json:"status,omitempty"` // "success", "failed", "pending"
	StatusCode   int    `json:"statusCode,omitempty"`
	Duration     int    `json:"duration,omitempty"` // milliseconds
	Attempts     int    `json:"attempts,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
	CreatedAt    string `json:"createdAt,omitempty"`
}

// CreateWebhookEndpointParams is the payload for WebhookService.Create.
type CreateWebhookEndpointParams struct {
	URL         string   `json:"url"`
	Events      []string `json:"events,omitempty"`
	Description string   `json:"description,omitempty"`
}

// UpdateWebhookEndpointParams is the payload for WebhookService.Update.
type UpdateWebhookEndpointParams struct {
	URL         *string  `json:"url,omitempty"`
	Events      []string `json:"events,omitempty"`
	Description *string  `json:"description,omitempty"`
	Status      *string  `json:"status,omitempty"`
}

// WebhookTestResult is the response from sending a test event to an endpoint.
type WebhookTestResult struct {
	Success      bool   `json:"success"`
	StatusCode   int    `json:"statusCode,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
}

// ---------------------------------------------------------------------------
// WEBHOOK SERVICE
// ---------------------------------------------------------------------------

// WebhookService manages webhook endpoints and their deliveries under
// /a/v1/organizations/:orgId/webhooks. It is org-scoped: it returns a
// *ConfigError if the client has no organization ID configured.
//
// This is distinct from the package-level VerifyWebhook, which verifies
// incoming webhook signatures. WebhookService manages the endpoints themselves.
type WebhookService struct {
	http  *httpClient
	orgID func() (string, error)
}

func (s *WebhookService) base() (string, error) {
	orgID, err := s.orgID()
	if err != nil {
		return "", err
	}
	return "/a/v1/organizations/" + url.PathEscape(orgID) + "/webhooks", nil
}

// Create registers a new webhook endpoint for the configured organization.
func (s *WebhookService) Create(ctx context.Context, params *CreateWebhookEndpointParams, opts ...RequestOption) (*WebhookEndpoint, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out WebhookEndpoint
	_, err = s.http.do(ctx, internalRequest{method: http.MethodPost, path: base, body: params, opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns the organization's webhook endpoints.
func (s *WebhookService) List(ctx context.Context, opts ...RequestOption) ([]WebhookEndpoint, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out []WebhookEndpoint
	_, err = s.http.do(ctx, internalRequest{method: http.MethodGet, path: base, opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Get retrieves a single webhook endpoint by ID.
func (s *WebhookService) Get(ctx context.Context, id string, opts ...RequestOption) (*WebhookEndpoint, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out WebhookEndpoint
	_, err = s.http.do(ctx, internalRequest{method: http.MethodGet, path: base + "/" + url.PathEscape(id), opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Update modifies a webhook endpoint's configuration.
func (s *WebhookService) Update(ctx context.Context, id string, params *UpdateWebhookEndpointParams, opts ...RequestOption) (*WebhookEndpoint, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out WebhookEndpoint
	_, err = s.http.do(ctx, internalRequest{method: http.MethodPatch, path: base + "/" + url.PathEscape(id), body: params, opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete permanently removes a webhook endpoint.
func (s *WebhookService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	base, err := s.base()
	if err != nil {
		return err
	}
	_, err = s.http.do(ctx, internalRequest{method: http.MethodDelete, path: base + "/" + url.PathEscape(id), opts: applyOptions(opts)}, nil)
	return err
}

// Test sends a test event to the webhook endpoint and returns the result.
func (s *WebhookService) Test(ctx context.Context, id string, opts ...RequestOption) (*WebhookTestResult, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out WebhookTestResult
	_, err = s.http.do(ctx, internalRequest{method: http.MethodPost, path: base + "/" + url.PathEscape(id) + "/test", opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListDeliveries returns delivery attempts for a webhook endpoint.
func (s *WebhookService) ListDeliveries(ctx context.Context, id string, opts ...RequestOption) ([]WebhookDelivery, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out []WebhookDelivery
	_, err = s.http.do(ctx, internalRequest{method: http.MethodGet, path: base + "/" + url.PathEscape(id) + "/deliveries", opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// RetryDelivery retries a failed delivery for a webhook endpoint.
func (s *WebhookService) RetryDelivery(ctx context.Context, endpointID, deliveryID string, opts ...RequestOption) (*WebhookDelivery, error) {
	base, err := s.base()
	if err != nil {
		return nil, err
	}
	var out WebhookDelivery
	_, err = s.http.do(ctx, internalRequest{method: http.MethodPost, path: base + "/" + url.PathEscape(endpointID) + "/deliveries/" + url.PathEscape(deliveryID) + "/retry", opts: applyOptions(opts)}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}