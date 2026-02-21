package api

import (
	"encoding/json"
	"http-playground/internal/proxy"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

var allowedMethods = map[string]bool{
	"GET":    true,
	"POST":   true,
	"PUT":    true,
	"PATCH":  true,
	"DELETE": true,
}

func HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func HandleRequest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req ProxyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ProxyResponse{
			Ok:    false,
			Error: "Invalid JSON body: " + err.Error(),
		})
		return
	}

	if !allowedMethods[req.Method] {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ProxyResponse{
			Ok:    false,
			Error: "Invalid HTTP method. Allowed: GET, POST, PUT, PATCH, DELETE",
		})
		return
	}

	parsedURL, err := url.Parse(req.URL)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ProxyResponse{
			Ok:    false,
			Error: "Invalid URL: " + err.Error(),
		})
		return
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ProxyResponse{
			Ok:    false,
			Error: "URL must use http or https scheme",
		})
		return
	}

	slog.Info("Proxying request", "method", req.Method, "url", req.URL)

	proxyResp := proxy.Execute(proxy.ProxyRequest{
		Method:  req.Method,
		URL:     req.URL,
		Headers: normalizeHeaders(req.Headers),
		Body:    req.Body,
	})

	if !proxyResp.Ok {
		w.WriteHeader(http.StatusBadGateway)
		slog.Error("Proxy request failed", "error", proxyResp.Error, "url", req.URL)
	} else {
		w.WriteHeader(http.StatusOK)
		slog.Info("Proxy request completed", "status", proxyResp.Status, "duration_ms", proxyResp.DurationMs)
	}

	json.NewEncoder(w).Encode(ProxyResponse{
		Ok:              proxyResp.Ok,
		Error:           proxyResp.Error,
		Status:          proxyResp.Status,
		StatusText:      proxyResp.StatusText,
		DurationMs:      proxyResp.DurationMs,
		ResponseHeaders: proxyResp.ResponseHeaders,
		ContentType:     proxyResp.ContentType,
		BodyText:        proxyResp.BodyText,
		BodyBase64:      proxyResp.BodyBase64,
		IsBinary:        proxyResp.IsBinary,
		IsJSON:          proxyResp.IsJSON,
	})
}

func normalizeHeaders(headers map[string]string) map[string]string {
	normalized := make(map[string]string)
	for key, value := range headers {
		trimmedKey := strings.TrimSpace(key)
		if trimmedKey != "" {
			normalized[trimmedKey] = value
		}
	}
	return normalized
}
