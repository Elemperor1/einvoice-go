package einvoice

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebhooksRequireOrg(t *testing.T) {
	c, _ := New(Config{APIKey: "sk_test_x"})
	_, err := c.Webhooks.List(context.Background())
	var cfgErr *ConfigError
	if !errors.As(err, &cfgErr) {
		t.Fatalf("expected *ConfigError, got %T (%v)", err, err)
	}
}

func TestWebhooksScopedPath(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":[]}`))
	}))
	defer srv.Close()

	c, err := New(Config{APIKey: "sk_test_x", BaseURL: srv.URL, OrganizationID: "org_9", MaxRetries: -1})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := c.Webhooks.List(context.Background()); err != nil {
		t.Fatalf("List: %v", err)
	}
	if gotPath != "/a/v1/organizations/org_9/webhooks" {
		t.Errorf("path = %q, want /a/v1/organizations/org_9/webhooks", gotPath)
	}
}

func TestWebhooksCreate(t *testing.T) {
	var gotMethod, gotPath string
	var body map[string]any
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"id":"wh_1","url":"https://example.com/hook","status":"active","secret":"whsec_abc"}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	endpoint, err := scoped.Webhooks.Create(context.Background(), &CreateWebhookEndpointParams{
		URL:    "https://example.com/hook",
		Events: []string{"invoice.approved", "invoice.rejected"},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if endpoint.ID != "wh_1" || endpoint.URL != "https://example.com/hook" {
		t.Errorf("unexpected endpoint: %+v", endpoint)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/a/v1/organizations/org_1/webhooks" {
		t.Errorf("path = %q", gotPath)
	}
	if body["url"] != "https://example.com/hook" {
		t.Errorf("body url = %v", body["url"])
	}
}

func TestWebhooksGet(t *testing.T) {
	var gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"id":"wh_1","url":"https://example.com/hook","status":"active"}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	endpoint, err := scoped.Webhooks.Get(context.Background(), "wh_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if endpoint.ID != "wh_1" || endpoint.Status != "active" {
		t.Errorf("unexpected endpoint: %+v", endpoint)
	}
	if gotPath != "/a/v1/organizations/org_1/webhooks/wh_1" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestWebhooksList(t *testing.T) {
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/a/v1/organizations/org_1/webhooks" || r.Method != http.MethodGet {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":[{"id":"wh_1","url":"https://a.com"},{"id":"wh_2","url":"https://b.com"}]}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	endpoints, err := scoped.Webhooks.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(endpoints) != 2 {
		t.Fatalf("len = %d, want 2", len(endpoints))
	}
	if endpoints[0].ID != "wh_1" || endpoints[1].ID != "wh_2" {
		t.Errorf("unexpected endpoints: %+v", endpoints)
	}
}

func TestWebhooksUpdate(t *testing.T) {
	var gotMethod, gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"id":"wh_1","url":"https://new.com/hook","status":"disabled"}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	newURL := "https://new.com/hook"
	newStatus := "disabled"
	endpoint, err := scoped.Webhooks.Update(context.Background(), "wh_1", &UpdateWebhookEndpointParams{URL: &newURL, Status: &newStatus})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if endpoint.URL != "https://new.com/hook" {
		t.Errorf("url = %q", endpoint.URL)
	}
	if gotMethod != http.MethodPatch {
		t.Errorf("method = %q, want PATCH", gotMethod)
	}
	if gotPath != "/a/v1/organizations/org_1/webhooks/wh_1" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestWebhooksDelete(t *testing.T) {
	var gotMethod, gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	if err := scoped.Webhooks.Delete(context.Background(), "wh_1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/a/v1/organizations/org_1/webhooks/wh_1" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestWebhooksTest(t *testing.T) {
	var gotMethod, gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"success":true,"statusCode":200}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	result, err := scoped.Webhooks.Test(context.Background(), "wh_1")
	if err != nil {
		t.Fatalf("Test: %v", err)
	}
	if !result.Success || result.StatusCode != 200 {
		t.Errorf("unexpected result: %+v", result)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/a/v1/organizations/org_1/webhooks/wh_1/test" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestWebhooksListDeliveries(t *testing.T) {
	var gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":[{"id":"del_1","endpointId":"wh_1","status":"success","statusCode":200},{"id":"del_2","endpointId":"wh_1","status":"failed","statusCode":500}]}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	deliveries, err := scoped.Webhooks.ListDeliveries(context.Background(), "wh_1")
	if err != nil {
		t.Fatalf("ListDeliveries: %v", err)
	}
	if len(deliveries) != 2 {
		t.Fatalf("len = %d, want 2", len(deliveries))
	}
	if deliveries[0].ID != "del_1" || deliveries[0].Status != "success" {
		t.Errorf("unexpected delivery[0]: %+v", deliveries[0])
	}
	if gotPath != "/a/v1/organizations/org_1/webhooks/wh_1/deliveries" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestWebhooksRetryDelivery(t *testing.T) {
	var gotMethod, gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"id":"del_1","endpointId":"wh_1","status":"success","statusCode":200,"attempts":2}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	delivery, err := scoped.Webhooks.RetryDelivery(context.Background(), "wh_1", "del_1")
	if err != nil {
		t.Fatalf("RetryDelivery: %v", err)
	}
	if delivery.Status != "success" || delivery.Attempts != 2 {
		t.Errorf("unexpected delivery: %+v", delivery)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/a/v1/organizations/org_1/webhooks/wh_1/deliveries/del_1/retry" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestForOrganizationEnablesWebhooks(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":[]}`))
	}))
	defer srv.Close()

	c, _ := New(Config{APIKey: "sk_test_x", BaseURL: srv.URL, MaxRetries: -1})
	scoped := c.ForOrganization("org_42")
	if _, err := scoped.Webhooks.List(context.Background()); err != nil {
		t.Fatalf("List: %v", err)
	}
	if gotPath != "/a/v1/organizations/org_42/webhooks" {
		t.Errorf("path = %q, want org_42 scope", gotPath)
	}
}