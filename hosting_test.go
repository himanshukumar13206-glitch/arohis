package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLocalOnly(t *testing.T) {
	h := localOnly(func(w http.ResponseWriter, r *http.Request) {})
	for _, c := range []struct {
		addr, forwarded string
		want            int
	}{
		{"127.0.0.1:5000", "", 200},
		{"10.0.0.7:5000", "", 404},
		{"127.0.0.1:5000", "203.0.113.9", 404},
	} {
		r := httptest.NewRequest("POST", "/playapi-events", nil)
		r.RemoteAddr = c.addr
		if c.forwarded != "" {
			r.Header.Set("X-Forwarded-For", c.forwarded)
		}
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != c.want {
			t.Errorf("%s %q: got %d want %d", c.addr, c.forwarded, w.Code, c.want)
		}
	}
}

func TestPublicWebhookURL(t *testing.T) {
	t.Setenv("WEBHOOK_URL", "")
	t.Setenv("RENDER_EXTERNAL_URL", "https://arohi.onrender.com/")
	if got := publicWebhookURL(); got != "https://arohi.onrender.com/webhook" {
		t.Fatal(got)
	}
}
