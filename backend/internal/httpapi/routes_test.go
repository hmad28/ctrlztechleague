package httpapi

import (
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
