package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hmad28/ctrlztechleague/backend/internal/agent"
	"github.com/hmad28/ctrlztechleague/backend/internal/config"
	"github.com/hmad28/ctrlztechleague/backend/internal/store"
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

func TestEndToEndApprovalAndPDF(t *testing.T) {
	app := New(nil, []string{"http://localhost:5173"})

	// 1. Dashboard summary
	resp, err := app.Test(httptest.NewRequest("GET", "/api/dashboard", nil))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("dashboard failed: %v %d", err, resp.StatusCode)
	}

	// 2. Post an out-of-scope message on demo-video-editor
	payload := `{"content":"Sekalian tambah format vertikal Reels dan 2 scene baru ya","channel":"wa_paste"}`
	req := httptest.NewRequest("POST", "/api/projects/demo-video-editor/messages", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != 201 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("post message failed: %v %d %s", err, resp.StatusCode, b)
	}

	var msgResp struct {
		Message struct {
			Classification string `json:"classification"`
		} `json:"message"`
		ChangeOrder struct {
			ID            int64 `json:"id"`
			AdditionalFee int64 `json:"additional_fee"`
		} `json:"change_order"`
		Traces []map[string]any `json:"traces"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&msgResp); err != nil {
		t.Fatal(err)
	}
	if msgResp.Message.Classification != "OUT_OF_SCOPE" {
		t.Fatalf("expected OUT_OF_SCOPE, got %s", msgResp.Message.Classification)
	}
	if msgResp.ChangeOrder.AdditionalFee != 600000 {
		t.Fatalf("expected deterministic fee 600000, got %d", msgResp.ChangeOrder.AdditionalFee)
	}
	if len(msgResp.Traces) != 4 {
		t.Fatalf("expected 4 traces before approval, got %d", len(msgResp.Traces))
	}

	// 3. Approve Change Order at Human Approval Gate
	decBody := `{"decision":"approved_to_bill","tone":"warm"}`
	decReq := httptest.NewRequest("POST", "/api/change-orders/"+itoa(msgResp.ChangeOrder.ID)+"/decision", strings.NewReader(decBody))
	decReq.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(decReq)
	if err != nil || resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("decision failed: %v %d %s", err, resp.StatusCode, b)
	}
	var decResp struct {
		ChangeOrder struct {
			ApprovalToken string           `json:"approval_token"`
			Reminders     []map[string]any `json:"reminders"`
		} `json:"change_order"`
		Traces []map[string]any `json:"traces"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decResp); err != nil {
		t.Fatal(err)
	}
	if decResp.ChangeOrder.ApprovalToken == "" {
		t.Fatal("expected approval token after approve")
	}
	if len(decResp.ChangeOrder.Reminders) != 3 {
		t.Fatalf("expected 3 reminders (H+1, H+3, H+7), got %d", len(decResp.ChangeOrder.Reminders))
	}

	// 4. Download real maroto v2 PDF on-demand via public token
	pdfResp, err := app.Test(httptest.NewRequest("GET", "/api/public/approve/"+decResp.ChangeOrder.ApprovalToken+"/pdf", nil))
	if err != nil || pdfResp.StatusCode != 200 {
		t.Fatalf("pdf failed: %v %d", err, pdfResp.StatusCode)
	}
	pdfBytes, _ := io.ReadAll(pdfResp.Body)
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF")) {
		t.Fatalf("expected valid PDF header, got %q", pdfBytes[:min(len(pdfBytes), 8)])
	}

	// 5. Client accepts change order publicly without login
	accReq := httptest.NewRequest("POST", "/api/public/approve/"+decResp.ChangeOrder.ApprovalToken, strings.NewReader(`{"action":"accepted","note":"Lanjut ya kak"}`))
	accReq.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(accReq)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("public approve failed: %v %d", err, resp.StatusCode)
	}
}

func TestDocsAndStatusEndpoints(t *testing.T) {
	app := New(nil, []string{"http://localhost:5173"})

	for _, path := range []string{"/", "/docs", "/docs/openapi.json", "/docs/schema", "/docs/endpoints", "/api/status"} {
		resp, err := app.Test(httptest.NewRequest("GET", path, nil))
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("GET %s failed: err=%v status=%d", path, err, resp.StatusCode)
		}
	}
}

func TestAIRateLimitMiddleware(t *testing.T) {
	cfg := config.Config{
		Port:              "8080",
		FrontendOrigins:   []string{"http://localhost:5173"},
		FrontendPublicURL: "http://localhost:5173",
		AIHTTPRPM:         2,
	}
	app := NewWithDeps(nil, store.NewMemoryStore(), agent.NewService("", "gemini-3.5-flash-lite"), nil, cfg)

	payload := `{"raw_brief":"Deal Rp3.000.000 untuk 1 video company profile 60 detik, maks 2x revisi","contract_value":3000000,"category":"Video Editing"}`
	for i := 1; i <= 2; i++ {
		req := httptest.NewRequest("POST", "/api/projects/extract-scope", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("request %d expected 200, got err=%v status=%d", i, err, resp.StatusCode)
		}
	}

	req := httptest.NewRequest("POST", "/api/projects/extract-scope", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != 429 {
		t.Fatalf("3rd request expected 429 Too Many Requests, got err=%v status=%d", err, resp.StatusCode)
	}
	if resp.Header.Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header on 429 response")
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
