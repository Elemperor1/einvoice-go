package einvoice

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ---------------------------------------------------------------------------
// USER SERVICE TESTS
// ---------------------------------------------------------------------------

func TestUsersRequireOrg(t *testing.T) {
	c, _ := New(Config{APIKey: "sk_test_x"}) // no organization ID
	_, err := c.Users.List(context.Background())
	var cfgErr *ConfigError
	if !errors.As(err, &cfgErr) {
		t.Fatalf("expected *ConfigError, got %T (%v)", err, err)
	}
}

func TestUsersScopedPath(t *testing.T) {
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
	if _, err := c.Users.List(context.Background()); err != nil {
		t.Fatalf("List: %v", err)
	}
	if gotPath != "/a/v1/organizations/org_9/users" {
		t.Errorf("path = %q, want /a/v1/organizations/org_9/users", gotPath)
	}
}

func TestUsersGet(t *testing.T) {
	var gotMethod, gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"id":"usr_1","email":"alice@example.com","name":"Alice","roleId":"role_admin","status":"active"}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	user, err := scoped.Users.Get(context.Background(), "usr_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if user.ID != "usr_1" {
		t.Errorf("id = %q, want usr_1", user.ID)
	}
	if user.Email != "alice@example.com" {
		t.Errorf("email = %q", user.Email)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/a/v1/organizations/org_1/users/usr_1" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestUsersList(t *testing.T) {
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/a/v1/organizations/org_1/users" || r.Method != http.MethodGet {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":[{"id":"usr_1","email":"a@b.com"},{"id":"usr_2","email":"c@d.com"}]}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	users, err := scoped.Users.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("len = %d, want 2", len(users))
	}
	if users[0].ID != "usr_1" || users[1].ID != "usr_2" {
		t.Errorf("unexpected users: %+v", users)
	}
}

func TestUsersUpdate(t *testing.T) {
	var gotMethod, gotPath string
	var body map[string]any
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"id":"usr_1","name":"Updated"}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	newName := "Updated"
	user, err := scoped.Users.Update(context.Background(), "usr_1", &UpdateUserParams{Name: &newName})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if user.ID != "usr_1" {
		t.Errorf("id = %q", user.ID)
	}
	if gotMethod != http.MethodPatch {
		t.Errorf("method = %q, want PATCH", gotMethod)
	}
	if gotPath != "/a/v1/organizations/org_1/users/usr_1" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestUsersUpdateRole(t *testing.T) {
	var gotPath string
	var body map[string]any
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"id":"usr_1","roleId":"role_new"}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	user, err := scoped.Users.UpdateRole(context.Background(), "usr_1", "role_new")
	if err != nil {
		t.Fatalf("UpdateRole: %v", err)
	}
	if user.RoleID != "role_new" {
		t.Errorf("roleId = %q, want role_new", user.RoleID)
	}
	if gotPath != "/a/v1/organizations/org_1/users/usr_1/role" {
		t.Errorf("path = %q", gotPath)
	}
	if body["roleId"] != "role_new" {
		t.Errorf("body roleId = %v", body["roleId"])
	}
}

func TestUsersUpdateStatus(t *testing.T) {
	var gotPath string
	var body map[string]any
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"id":"usr_1","status":"suspended"}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	user, err := scoped.Users.UpdateStatus(context.Background(), "usr_1", "suspended")
	if err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}
	if user.Status != "suspended" {
		t.Errorf("status = %q, want suspended", user.Status)
	}
	if gotPath != "/a/v1/organizations/org_1/users/usr_1/status" {
		t.Errorf("path = %q", gotPath)
	}
	if body["status"] != "suspended" {
		t.Errorf("body status = %v", body["status"])
	}
}

func TestUsersRemove(t *testing.T) {
	var gotMethod, gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	if err := scoped.Users.Remove(context.Background(), "usr_1"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/a/v1/organizations/org_1/users/usr_1" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestForOrganizationEnablesUsers(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":[]}`))
	}))
	defer srv.Close()

	c, _ := New(Config{APIKey: "sk_test_x", BaseURL: srv.URL, MaxRetries: -1})
	scoped := c.ForOrganization("org_42")
	if _, err := scoped.Users.List(context.Background()); err != nil {
		t.Fatalf("List: %v", err)
	}
	if gotPath != "/a/v1/organizations/org_42/users" {
		t.Errorf("path = %q, want org_42 scope", gotPath)
	}
}

// ---------------------------------------------------------------------------
// ROLE SERVICE TESTS
// ---------------------------------------------------------------------------

func TestRolesRequireOrg(t *testing.T) {
	c, _ := New(Config{APIKey: "sk_test_x"}) // no organization ID
	_, err := c.Roles.List(context.Background())
	var cfgErr *ConfigError
	if !errors.As(err, &cfgErr) {
		t.Fatalf("expected *ConfigError, got %T (%v)", err, err)
	}
}

func TestRolesScopedPath(t *testing.T) {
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
	if _, err := c.Roles.List(context.Background()); err != nil {
		t.Fatalf("List: %v", err)
	}
	if gotPath != "/a/v1/organizations/org_9/roles" {
		t.Errorf("path = %q, want /a/v1/organizations/org_9/roles", gotPath)
	}
}

func TestRolesCreate(t *testing.T) {
	var gotMethod, gotPath string
	var body map[string]any
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"id":"role_1","name":"Editor","permissions":["invoices:read","invoices:write"]}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	role, err := scoped.Roles.Create(context.Background(), &CreateRoleParams{
		Name:        "Editor",
		Permissions: []string{"invoices:read", "invoices:write"},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if role.ID != "role_1" || role.Name != "Editor" {
		t.Errorf("unexpected role: %+v", role)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/a/v1/organizations/org_1/roles" {
		t.Errorf("path = %q", gotPath)
	}
	if body["name"] != "Editor" {
		t.Errorf("body name = %v", body["name"])
	}
}

func TestRolesGet(t *testing.T) {
	var gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"id":"role_1","name":"Admin","isSystem":true}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	role, err := scoped.Roles.Get(context.Background(), "role_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if role.ID != "role_1" || role.Name != "Admin" {
		t.Errorf("unexpected role: %+v", role)
	}
	if !role.IsSystem {
		t.Errorf("isSystem = false, want true")
	}
	if gotPath != "/a/v1/organizations/org_1/roles/role_1" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestRolesList(t *testing.T) {
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/a/v1/organizations/org_1/roles" || r.Method != http.MethodGet {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":[{"id":"role_1","name":"Admin"},{"id":"role_2","name":"Editor"}]}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	roles, err := scoped.Roles.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(roles) != 2 {
		t.Fatalf("len = %d, want 2", len(roles))
	}
	if roles[0].Name != "Admin" || roles[1].Name != "Editor" {
		t.Errorf("unexpected roles: %+v", roles)
	}
}

func TestRolesUpdate(t *testing.T) {
	var gotMethod, gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":{"id":"role_1","name":"Senior Editor"}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	newName := "Senior Editor"
	role, err := scoped.Roles.Update(context.Background(), "role_1", &UpdateRoleParams{Name: &newName})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if role.Name != "Senior Editor" {
		t.Errorf("name = %q", role.Name)
	}
	if gotMethod != http.MethodPatch {
		t.Errorf("method = %q, want PATCH", gotMethod)
	}
	if gotPath != "/a/v1/organizations/org_1/roles/role_1" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestRolesDelete(t *testing.T) {
	var gotMethod, gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true}}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	if err := scoped.Roles.Delete(context.Background(), "role_1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/a/v1/organizations/org_1/roles/role_1" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestRolesAvailablePermissions(t *testing.T) {
	var gotPath string
	c, srv := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":[{"key":"invoices","label":"Invoices","permissions":["invoices:read","invoices:write"]},{"key":"org","label":"Organization","permissions":["org:read","org:write"]}]}`))
	})
	defer srv.Close()

	scoped := c.ForOrganization("org_1")
	groups, err := scoped.Roles.AvailablePermissions(context.Background())
	if err != nil {
		t.Fatalf("AvailablePermissions: %v", err)
	}
	if len(groups) != 2 {
		t.Fatalf("len = %d, want 2", len(groups))
	}
	if groups[0].Key != "invoices" || len(groups[0].Permissions) != 2 {
		t.Errorf("unexpected group[0]: %+v", groups[0])
	}
	if gotPath != "/a/v1/organizations/org_1/roles/permissions" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestForOrganizationEnablesRoles(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"meta":{"success":true},"data":[]}`))
	}))
	defer srv.Close()

	c, _ := New(Config{APIKey: "sk_test_x", BaseURL: srv.URL, MaxRetries: -1})
	scoped := c.ForOrganization("org_42")
	if _, err := scoped.Roles.List(context.Background()); err != nil {
		t.Fatalf("List: %v", err)
	}
	if gotPath != "/a/v1/organizations/org_42/roles" {
		t.Errorf("path = %q, want org_42 scope", gotPath)
	}
}