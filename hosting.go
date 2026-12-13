package main

import (
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// publicWebhookURL returns WEBHOOK_URL, or on Render builds it from the public
// address Render puts in RENDER_EXTERNAL_URL.
func publicWebhookURL() string {
	if v := os.Getenv("WEBHOOK_URL"); v != "" {
		return v
	}
	if base := os.Getenv("RENDER_EXTERNAL_URL"); base != "" {
		return strings.TrimRight(base, "/") + "/webhook"
	}
	return ""
}

// localOnly rejects requests that did not come straight from this machine.
// Anything relayed by a hosting proxy carries X-Forwarded-For.
func localOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(host)
		if err != nil || ip == nil || !ip.IsLoopback() || r.Header.Get("X-Forwarded-For") != "" {
			http.NotFound(w, r)
			return
		}
		next(w, r)
	}
}

// keepAlive requests this service's own public /health page every few minutes
// when KEEP_ALIVE=true. Render's free web services sleep after 15 minutes
// without inbound traffic, which would cut a song off mid-play.
func keepAlive(log *slog.Logger) {
	base := os.Getenv("RENDER_EXTERNAL_URL")
	if os.Getenv("KEEP_ALIVE") != "true" || base == "" {
		return
	}
	url := strings.TrimRight(base, "/") + "/health"
	client := &http.Client{Timeout: 30 * time.Second}
	go func() {
		for range time.Tick(10 * time.Minute) {
			resp, err := client.Get(url)
			if err != nil {
				log.Warn("keep-alive request failed", "err", err)
				continue
			}
			_ = resp.Body.Close()
		}
	}()
}
