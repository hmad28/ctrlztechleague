package httpapi

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"
)

func TestHealthWithoutDB(t *testing.T) {
	app := New(nil, []string{"http://localhost:5173"})

	req := httptest.NewRequest("GET", "/api/health", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 || string(body) != `{"db":"disabled","status":"ok"}` {
		t.Fatalf("got %d %s", resp.StatusCode, body)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("CORS header = %q", got)
	}
}

func TestExtractScopePreviewWithoutDB(t *testing.T) {
	app := New(nil, []string{"http://localhost:5173"})

	payload := `{"raw_brief":"Deal Rp3.000.000 untuk 1 video 60 detik, maksimal 2x revisi minor.","hourly_rate":150000}`
	req := httptest.NewRequest("POST", "/api/projects/extract-scope", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 200, got %d: %s", resp.StatusCode, body)
	}

	var parsed struct {
		Scope struct {
			RevisionQuota int   `json:"revision_quota"`
			ContractValue int64 `json:"contract_value"`
		} `json:"scope"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Scope.RevisionQuota != 2 || parsed.Scope.ContractValue != 3000000 {
		t.Fatalf("unexpected extracted scope: %+v", parsed.Scope)
	}
}

func TestDBRequiredEndpointsReturn503WithoutDB(t *testing.T) {
	app := New(nil, []string{"*"})
	req := httptest.NewRequest("GET", "/api/projects", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 503 {
		t.Fatalf("expected 503 without DB, got %d", resp.StatusCode)
	}
}

func TestWhatsAppWebhookVerifyAndSignature(t *testing.T) {
	app := NewWithOptions(Options{
		AllowOrigins:        []string{"*"},
		WhatsAppVerifyToken: "verify-123",
		WhatsAppAppSecret:   "secret-abc",
	})

	req := httptest.NewRequest("GET", "/api/webhooks/whatsapp?hub.mode=subscribe&hub.verify_token=verify-123&hub.challenge=998877", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || string(body) != "998877" {
		t.Fatalf("webhook verify got %d %s", resp.StatusCode, body)
	}

	raw := []byte(`{"entry":[]}`)
	mac := hmac.New(sha256.New, []byte("secret-abc"))
	mac.Write(raw)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if !verifyHubSignature("secret-abc", raw, sig) {
		t.Fatalf("expected valid HMAC signature")
	}
	if verifyHubSignature("secret-abc", raw, "sha256=deadbeef") {
		t.Fatalf("expected invalid HMAC signature to fail")
	}
}

func TestRootIndexAndDocsRoutes(t *testing.T) {
	app := NewWithOptions(Options{
		AllowOrigins: []string{"*"},
		AppBaseURL:   "https://takarin.reycannavaro.dev",
	})

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", "takarin-api.reycannavaro.dev")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("GET / status = %d", resp.StatusCode)
	}
	var idx map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&idx); err != nil {
		t.Fatal(err)
	}
	if idx["Application"] != "TAKARIN_BACKEND_API" {
		t.Fatalf("unexpected Application = %v", idx["Application"])
	}
	if idx["Documentation"] != "https://takarin-api.reycannavaro.dev/docs" {
		t.Fatalf("unexpected Documentation URL = %v", idx["Documentation"])
	}

	for _, path := range []string{"/docs", "/docs/openapi.json", "/docs/endpoints", "/docs/schema"} {
		r, err := app.Test(httptest.NewRequest("GET", path, nil))
		if err != nil {
			t.Fatal(err)
		}
		if r.StatusCode != 200 {
			t.Fatalf("GET %s status = %d", path, r.StatusCode)
		}
	}
}
