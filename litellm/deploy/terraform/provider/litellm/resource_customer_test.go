package litellm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestProviderCustomerRegistration(t *testing.T) {
	p := Provider()
	if err := p.InternalValidate(); err != nil {
		t.Fatalf("provider internal validation failed: %v", err)
	}
	if _, ok := p.ResourcesMap["litellm_customer"]; !ok {
		t.Fatal("expected litellm_customer resource to be registered")
	}
	if _, ok := p.DataSourcesMap["litellm_customer"]; !ok {
		t.Fatal("expected litellm_customer data source to be registered")
	}
	if _, ok := p.DataSourcesMap["litellm_customers"]; !ok {
		t.Fatal("expected litellm_customers data source to be registered")
	}
}

func TestResourceLiteLLMCustomerCRUD(t *testing.T) {
	var createPayload map[string]interface{}
	var updatePayloads []map[string]interface{}
	var deletePayload map[string]interface{}
	var lastInfoQuery string

	state := map[string]interface{}{
		"user_id":              "customer+1@example.com",
		"alias":                "Adobe Team A",
		"blocked":              true,
		"spend":                12.5,
		"allowed_model_region": "us",
		"default_model":        "gpt-4o",
		"models":               []string{"gpt-4o", "claude-3-5-sonnet"},
		"budget_id":            "budget-generated-1",
		"object_permission_id": "op-123",
		"object_permission": map[string]interface{}{
			"object_permission_id": "op-123",
			"mcp_servers":          []string{"mcp-1"},
			"vector_stores":        []string{},
		},
		"litellm_budget_table": map[string]interface{}{
			"budget_id":             "budget-generated-1",
			"max_budget":            100.0,
			"soft_budget":           80.0,
			"max_parallel_requests": 5,
			"tpm_limit":             50000,
			"rpm_limit":             100,
			"tpd_limit":             500000,
			"budget_duration":       "30d",
			"model_max_budget":      map[string]interface{}{"gpt-4o": map[string]interface{}{"max_budget": 50.0}},
			"model_tpm_limit":       map[string]interface{}{"gpt-4o": 25000},
			"model_rpm_limit":       map[string]interface{}{"gpt-4o": 50},
			"budget_reset_at":       "2026-06-01T00:00:00Z",
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/customer/new":
			if err := json.NewDecoder(r.Body).Decode(&createPayload); err != nil {
				t.Fatalf("failed to decode create payload: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(state)
		case r.Method == http.MethodGet && r.URL.Path == "/customer/info":
			lastInfoQuery = r.URL.RawQuery
			if r.URL.Query().Get("end_user_id") != "customer+1@example.com" {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(state)
		case r.Method == http.MethodPost && r.URL.Path == "/customer/update":
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("failed to decode update payload: %v", err)
			}
			updatePayloads = append(updatePayloads, body)
			if v, ok := body["alias"]; ok {
				state["alias"] = v
			}
			if v, ok := body["blocked"]; ok {
				state["blocked"] = v
			}
			if v, ok := body["models"]; ok {
				state["models"] = v
			}
			if v, ok := body["max_budget"]; ok {
				state["litellm_budget_table"].(map[string]interface{})["max_budget"] = v
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(state)
		case r.Method == http.MethodPost && r.URL.Path == "/customer/delete":
			if err := json.NewDecoder(r.Body).Decode(&deletePayload); err != nil {
				t.Fatalf("failed to decode delete payload: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"message":"deleted","deleted_customers":["customer+1@example.com"]}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			http.Error(w, "unexpected", http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", false)
	res := resourceLiteLLMCustomer()

	rawCreate := map[string]interface{}{
		"user_id":               "customer+1@example.com",
		"alias":                 "Adobe Team A",
		"blocked":               true,
		"allowed_model_region":  "us",
		"default_model":         "gpt-4o",
		"models":                []interface{}{"gpt-4o", "claude-3-5-sonnet"},
		"max_budget":            100.0,
		"soft_budget":           80.0,
		"max_parallel_requests": 5,
		"tpm_limit":             50000,
		"rpm_limit":             100,
		"tpd_limit":             500000,
		"budget_duration":       "30d",
		"model_max_budget":      `{"gpt-4o":{"max_budget":50.0}}`,
		"model_tpm_limit":       `{"gpt-4o":25000}`,
		"model_rpm_limit":       `{"gpt-4o":50}`,
		"object_permission":     `{"mcp_servers":["mcp-1"]}`,
	}
	d := schema.TestResourceDataRaw(t, res.Schema, rawCreate)

	if err := resourceLiteLLMCustomerCreate(d, client); err != nil {
		t.Fatalf("create failed: %v", err)
	}

	if d.Id() != "customer+1@example.com" {
		t.Fatalf("expected id 'customer+1@example.com', got %q", d.Id())
	}
	if !strings.Contains(lastInfoQuery, "end_user_id=customer%2B1%40example.com") {
		t.Fatalf("expected URL-escaped end_user_id query, got %q", lastInfoQuery)
	}
	if createPayload["user_id"] != "customer+1@example.com" {
		t.Fatalf("expected user_id in create payload, got %v", createPayload["user_id"])
	}
	if createPayload["blocked"] != true {
		t.Fatalf("expected blocked=true in create payload, got %v", createPayload["blocked"])
	}
	if createPayload["max_budget"] != 100.0 {
		t.Fatalf("expected max_budget=100 in create payload, got %v", createPayload["max_budget"])
	}
	if _, ok := createPayload["object_permission"].(map[string]interface{}); !ok {
		t.Fatalf("expected parsed JSON object for object_permission, got %T", createPayload["object_permission"])
	}
	if d.Get("budget_id").(string) != "budget-generated-1" {
		t.Fatalf("expected computed budget_id 'budget-generated-1', got %q", d.Get("budget_id").(string))
	}
	if d.Get("spend").(float64) != 12.5 {
		t.Fatalf("expected spend 12.5, got %v", d.Get("spend"))
	}
	if d.Get("object_permission_id").(string) != "op-123" {
		t.Fatalf("expected object_permission_id 'op-123', got %q", d.Get("object_permission_id").(string))
	}
	if d.Get("object_permission").(string) != `{"mcp_servers":["mcp-1"]}` {
		t.Fatalf("expected configured object_permission preserved without server defaults, got %q", d.Get("object_permission").(string))
	}
	if d.Get("budget_reset_at").(string) != "2026-06-01T00:00:00Z" {
		t.Fatalf("expected budget_reset_at '2026-06-01T00:00:00Z', got %q", d.Get("budget_reset_at").(string))
	}

	// Update: unblock customer, clear models, update alias and max_budget.
	d.Set("blocked", false)
	d.Set("alias", "Adobe Team A Updated")
	d.Set("models", []interface{}{})
	d.Set("max_budget", 250.0)

	if err := resourceLiteLLMCustomerUpdate(d, client); err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if len(updatePayloads) != 1 {
		t.Fatalf("expected 1 update call, got %d", len(updatePayloads))
	}
	upd := updatePayloads[0]
	if upd["user_id"] != "customer+1@example.com" {
		t.Fatalf("expected user_id in update payload, got %v", upd["user_id"])
	}
	blockedVal, hasBlocked := upd["blocked"]
	if !hasBlocked || blockedVal != false {
		t.Fatalf("expected explicit blocked=false in update payload, got has=%v val=%v", hasBlocked, blockedVal)
	}
	if upd["alias"] != "Adobe Team A Updated" {
		t.Fatalf("expected updated alias in payload, got %v", upd["alias"])
	}
	for _, createOnly := range []string{"soft_budget", "tpm_limit", "rpm_limit", "tpd_limit", "budget_duration", "model_max_budget"} {
		if _, exists := upd[createOnly]; exists {
			t.Fatalf("update payload must not include create-only field %q", createOnly)
		}
	}

	if err := resourceLiteLLMCustomerDelete(d, client); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("expected empty id after delete, got %q", d.Id())
	}
	userIDs, ok := deletePayload["user_ids"].([]interface{})
	if !ok || len(userIDs) != 1 || userIDs[0] != "customer+1@example.com" {
		t.Fatalf("unexpected delete payload: %+v", deletePayload)
	}
}

func TestResourceLiteLLMCustomerExternalBudgetIDNoDrift(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"user_id":   "cust-ext-budget",
			"alias":     "External Budget Customer",
			"blocked":   false,
			"spend":     0.0,
			"budget_id": "shared-tier-pro",
			"litellm_budget_table": map[string]interface{}{
				"budget_id":             "shared-tier-pro",
				"max_budget":            500.0,
				"soft_budget":           400.0,
				"max_parallel_requests": 10,
				"tpm_limit":             100000,
				"rpm_limit":             500,
				"tpd_limit":             1000000,
				"budget_duration":       "30d",
				"budget_reset_at":       "2026-07-01T00:00:00Z",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", false)
	res := resourceLiteLLMCustomer()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"user_id":   "cust-ext-budget",
		"alias":     "External Budget Customer",
		"budget_id": "shared-tier-pro",
	})

	if err := resourceLiteLLMCustomerCreate(d, client); err != nil {
		t.Fatalf("create failed: %v", err)
	}

	if d.Get("budget_id").(string) != "shared-tier-pro" {
		t.Fatalf("expected budget_id 'shared-tier-pro', got %q", d.Get("budget_id").(string))
	}
	if d.Get("budget_reset_at").(string) != "2026-07-01T00:00:00Z" {
		t.Fatalf("expected computed budget_reset_at populated, got %q", d.Get("budget_reset_at").(string))
	}
	// Inline budget fields must remain unset so attaching an external litellm_budget causes zero drift.
	if v := d.Get("max_budget").(float64); v != 0 {
		t.Fatalf("expected max_budget unset (0) when using external budget_id, got %v", v)
	}
	if v := d.Get("tpm_limit").(int); v != 0 {
		t.Fatalf("expected tpm_limit unset (0) when using external budget_id, got %v", v)
	}
	if v := d.Get("budget_duration").(string); v != "" {
		t.Fatalf("expected budget_duration unset when using external budget_id, got %q", v)
	}
}

func TestResourceLiteLLMCustomerReadAndDeleteNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":{"message":"End User Id=missing does not exist in db"}}`, http.StatusNotFound)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", false)
	res := resourceLiteLLMCustomer()

	dRead := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"user_id": "missing"})
	dRead.SetId("missing")
	if err := resourceLiteLLMCustomerRead(dRead, client); err != nil {
		t.Fatalf("expected nil error on 404 read, got: %v", err)
	}
	if dRead.Id() != "" {
		t.Fatalf("expected state ID cleared on 404 read, got %q", dRead.Id())
	}

	dDel := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"user_id": "missing"})
	dDel.SetId("missing")
	if err := resourceLiteLLMCustomerDelete(dDel, client); err != nil {
		t.Fatalf("expected idempotent nil error on 404 delete, got: %v", err)
	}
	if dDel.Id() != "" {
		t.Fatalf("expected state ID cleared on 404 delete, got %q", dDel.Id())
	}
}

func TestResourceLiteLLMCustomerImportRead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"user_id":              "cust-import",
			"alias":                "Imported Customer",
			"blocked":              false,
			"spend":                4.25,
			"allowed_model_region": "eu",
			"default_model":        "gpt-4o-mini",
			"models":               []string{"gpt-4o-mini"},
			"budget_id":            "budget-imp",
			"object_permission_id": "op-imp",
			"object_permission": map[string]interface{}{
				"object_permission_id": "op-imp",
				"mcp_servers":          []string{"mcp-eu"},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", false)
	res := resourceLiteLLMCustomer()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
	d.SetId("cust-import")

	if err := resourceLiteLLMCustomerRead(d, client); err != nil {
		t.Fatalf("import read failed: %v", err)
	}
	if d.Get("user_id").(string) != "cust-import" {
		t.Fatalf("expected user_id 'cust-import', got %q", d.Get("user_id").(string))
	}
	if d.Get("allowed_model_region").(string) != "eu" {
		t.Fatalf("expected allowed_model_region 'eu', got %q", d.Get("allowed_model_region").(string))
	}
	if d.Get("object_permission_id").(string) != "op-imp" {
		t.Fatalf("expected object_permission_id 'op-imp', got %q", d.Get("object_permission_id").(string))
	}
	permStr := d.Get("object_permission").(string)
	if strings.Contains(permStr, "object_permission_id") {
		t.Fatalf("expected object_permission_id stripped from imported object_permission JSON, got %q", permStr)
	}
	if !strings.Contains(permStr, "mcp-eu") {
		t.Fatalf("expected mcp_servers preserved in imported object_permission JSON, got %q", permStr)
	}
}

func TestResourceLiteLLMCustomerInvalidJSONRejected(t *testing.T) {
	res := resourceLiteLLMCustomer()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"user_id":           "cust-bad-json",
		"object_permission": `["not-an-object"]`,
	})
	if _, err := buildCustomerCreateData(d); err == nil {
		t.Fatal("expected error for non-object object_permission JSON")
	}
}

func TestDataSourceLiteLLMCustomer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/customer/info" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("end_user_id") == "not-found" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		resp := map[string]interface{}{
			"user_id":              "cust-ds-1",
			"alias":                "Data Source Customer",
			"blocked":              true,
			"spend":                3.5,
			"allowed_model_region": "us",
			"default_model":        "gpt-4o",
			"models":               []string{"gpt-4o"},
			"budget_id":            "budget-ds-1",
			"litellm_budget_table": map[string]interface{}{
				"budget_id":             "budget-ds-1",
				"max_budget":            50.0,
				"soft_budget":           40.0,
				"max_parallel_requests": 3,
				"tpm_limit":             20000,
				"rpm_limit":             60,
				"tpd_limit":             200000,
				"budget_duration":       "7d",
				"budget_reset_at":       "2026-06-15T00:00:00Z",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", false)
	ds := dataSourceLiteLLMCustomer()

	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"user_id": "cust-ds-1"})
	if err := dataSourceLiteLLMCustomerRead(d, client); err != nil {
		t.Fatalf("customer data source read failed: %v", err)
	}
	if d.Id() != "cust-ds-1" {
		t.Fatalf("expected id 'cust-ds-1', got %q", d.Id())
	}
	if d.Get("alias").(string) != "Data Source Customer" {
		t.Fatalf("expected alias 'Data Source Customer', got %q", d.Get("alias").(string))
	}
	if d.Get("blocked").(bool) != true {
		t.Fatal("expected blocked=true")
	}
	if d.Get("max_budget").(float64) != 50.0 {
		t.Fatalf("expected max_budget=50.0, got %v", d.Get("max_budget"))
	}
	if d.Get("tpd_limit").(int) != 200000 {
		t.Fatalf("expected tpd_limit=200000, got %v", d.Get("tpd_limit"))
	}

	dMissing := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{"user_id": "not-found"})
	if err := dataSourceLiteLLMCustomerRead(dMissing, client); err == nil {
		t.Fatal("expected error when customer data source returns 404")
	}
}

func TestDataSourceLiteLLMCustomers(t *testing.T) {
	var seenQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/customer/list" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		seenQuery = r.URL.RawQuery
		resp := []map[string]interface{}{
			{
				"user_id": "adobe-1",
				"alias":   "Adobe One",
				"blocked": false,
				"spend":   1.0,
			},
			{
				"user_id": "adobe-2",
				"alias":   "Adobe Two",
				"blocked": true,
				"spend":   2.5,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", false)
	ds := dataSourceLiteLLMCustomers()

	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"page":      2,
		"page_size": 25,
		"search":    "adobe",
	})
	if err := dataSourceLiteLLMCustomersRead(d, client); err != nil {
		t.Fatalf("customers data source read failed: %v", err)
	}
	if seenQuery != "page=2&page_size=25&search=adobe" {
		t.Fatalf("unexpected list query: %q", seenQuery)
	}
	ids := d.Get("ids").([]interface{})
	if len(ids) != 2 || ids[0] != "adobe-1" || ids[1] != "adobe-2" {
		t.Fatalf("unexpected ids: %+v", ids)
	}
	customers := d.Get("customers").([]interface{})
	if len(customers) != 2 {
		t.Fatalf("expected 2 customers, got %d", len(customers))
	}
	first := customers[0].(map[string]interface{})
	if first["alias"] != "Adobe One" || first["blocked"] != false {
		t.Fatalf("unexpected first customer: %+v", first)
	}
}

func TestResourceLiteLLMCustomerUpdateDiffAndZeroDrift(t *testing.T) {
	var updatePayloads []map[string]interface{}
	current := map[string]interface{}{
		"user_id":              "cust-diff-1",
		"alias":                "Initial Alias",
		"blocked":              true,
		"spend":                0.0,
		"allowed_model_region": "us",
		"default_model":        "gpt-4o",
		"models":               []interface{}{"gpt-4o", "claude-3-5-sonnet"},
		"budget_id":            "budget-diff-1",
		"object_permission_id": "op-diff-1",
		"object_permission": map[string]interface{}{
			"object_permission_id": "op-diff-1",
			"mcp_servers":          []interface{}{"mcp-a"},
		},
		"litellm_budget_table": map[string]interface{}{
			"budget_id":  "budget-diff-1",
			"max_budget": 100.0,
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/customer/new":
			json.NewEncoder(w).Encode(current)
		case r.Method == http.MethodGet && r.URL.Path == "/customer/info":
			json.NewEncoder(w).Encode(current)
		case r.Method == http.MethodPost && r.URL.Path == "/customer/update":
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("failed to decode update: %v", err)
			}
			updatePayloads = append(updatePayloads, body)
			if v, ok := body["alias"]; ok {
				current["alias"] = v
			}
			if v, ok := body["blocked"]; ok {
				current["blocked"] = v
			}
			if v, ok := body["models"]; ok {
				current["models"] = v
			}
			if v, ok := body["max_budget"]; ok {
				current["litellm_budget_table"].(map[string]interface{})["max_budget"] = v
			}
			if v, ok := body["object_permission"]; ok {
				current["object_permission"] = v
			}
			json.NewEncoder(w).Encode(current)
		default:
			http.Error(w, "unexpected", http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key", false)
	res := resourceLiteLLMCustomer()

	initialCfg := terraform.NewResourceConfigRaw(map[string]interface{}{
		"user_id":              "cust-diff-1",
		"alias":                "Initial Alias",
		"blocked":              true,
		"allowed_model_region": "us",
		"default_model":        "gpt-4o",
		"models":               []interface{}{"gpt-4o", "claude-3-5-sonnet"},
		"max_budget":           100.0,
		"object_permission":    `{"mcp_servers":["mcp-a"]}`,
	})

	ctx := context.Background()
	createDiff, err := res.Diff(ctx, nil, initialCfg, client)
	if err != nil {
		t.Fatalf("create diff failed: %v", err)
	}
	state, diags := res.Apply(ctx, nil, createDiff, client)
	if diags.HasError() {
		t.Fatalf("create apply failed: %v", diags)
	}

	// Re-diffing the identical config must produce an empty diff (zero drift).
	noOpDiff, err := res.Diff(ctx, state, initialCfg, client)
	if err != nil {
		t.Fatalf("no-op diff failed: %v", err)
	}
	if !noOpDiff.Empty() {
		t.Fatalf("expected empty diff after create, got: %+v", noOpDiff.Attributes)
	}

	// Update config: unblock, clear models to [], raise max_budget, change alias and object_permission.
	updatedCfg := terraform.NewResourceConfigRaw(map[string]interface{}{
		"user_id":              "cust-diff-1",
		"alias":                "Updated Alias",
		"blocked":              false,
		"allowed_model_region": "us",
		"default_model":        "gpt-4o",
		"models":               []interface{}{},
		"max_budget":           250.0,
		"object_permission":    `{"mcp_servers":["mcp-b"]}`,
	})

	updateDiff, err := res.Diff(ctx, state, updatedCfg, client)
	if err != nil {
		t.Fatalf("update diff failed: %v", err)
	}
	if updateDiff.RequiresNew() {
		t.Fatalf("expected in-place update without ForceNew, got diff: %+v", updateDiff.Attributes)
	}
	state, diags = res.Apply(ctx, state, updateDiff, client)
	if diags.HasError() {
		t.Fatalf("update apply failed: %v", diags)
	}

	if len(updatePayloads) != 1 {
		t.Fatalf("expected 1 update call, got %d", len(updatePayloads))
	}
	upd := updatePayloads[0]
	if upd["blocked"] != false {
		t.Fatalf("expected blocked=false in update payload, got %v", upd["blocked"])
	}
	if upd["max_budget"] != 250.0 {
		t.Fatalf("expected max_budget=250 in update payload, got %v", upd["max_budget"])
	}
	modelsVal, hasModels := upd["models"]
	if !hasModels {
		t.Fatal("expected models key present in update payload when cleared to []")
	}
	if slice, ok := modelsVal.([]interface{}); !ok || len(slice) != 0 {
		t.Fatalf("expected empty models slice in update payload, got %#v", modelsVal)
	}
	opVal, hasOP := upd["object_permission"].(map[string]interface{})
	if !hasOP {
		t.Fatalf("expected object_permission object in update payload, got %#v", upd["object_permission"])
	}
	if servers, ok := opVal["mcp_servers"].([]interface{}); !ok || len(servers) != 1 || servers[0] != "mcp-b" {
		t.Fatalf("unexpected updated object_permission: %#v", opVal)
	}

	// Re-diffing updated config must also produce zero drift.
	postUpdateDiff, err := res.Diff(ctx, state, updatedCfg, client)
	if err != nil {
		t.Fatalf("post-update diff failed: %v", err)
	}
	if !postUpdateDiff.Empty() {
		t.Fatalf("expected empty diff after update, got: %+v", postUpdateDiff.Attributes)
	}
}
