package proxy

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const (
	Timeout      = 15 * time.Second
	MaxBodySize  = 1 * 1024 * 1024
	MaxRedirects = 3
)

type ProxyRequest struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    string
}

type ProxyResponse struct {
	Ok              bool
	Error           string
	Status          int
	StatusText      string
	DurationMs      int64
	ResponseHeaders map[string][]string
	ContentType     string
	BodyText        string
	BodyBase64      string
	IsBinary        bool
	IsJSON          bool
}

var hopByHopHeaders = map[string]bool{
	"Connection":          true,
	"Keep-Alive":          true,
	"Proxy-Authenticate":  true,
	"Proxy-Authorization": true,
	"Te":                  true,
	"Trailers":            true,
	"Transfer-Encoding":   true,
	"Upgrade":             true,
}

func Execute(req ProxyRequest) ProxyResponse {
	start := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()

	var bodyReader io.Reader
	if req.Body != "" {
		bodyReader = strings.NewReader(req.Body)
	}

	httpReq, err := http.NewRequestWithContext(ctx, req.Method, req.URL, bodyReader)
	if err != nil {
		slog.Error("Failed to create request", "error", err, "url", req.URL)
		return ProxyResponse{Ok: false, Error: "Failed to create request: " + err.Error()}
	}

	for key, value := range req.Headers {
		if !hopByHopHeaders[key] {
			httpReq.Header.Set(key, value)
		}
	}

	client := &http.Client{
		Timeout: Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= MaxRedirects {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}

	httpResp, err := client.Do(httpReq)
	if err != nil {
		slog.Error("Request failed", "error", err, "url", req.URL)
		return ProxyResponse{Ok: false, Error: "Request failed: " + err.Error()}
	}
	defer httpResp.Body.Close()

	duration := time.Since(start)

	limitedReader := io.LimitReader(httpResp.Body, MaxBodySize+1)
	bodyBytes, err := io.ReadAll(limitedReader)
	if err != nil {
		slog.Error("Failed to read response body", "error", err, "url", req.URL)
		return ProxyResponse{Ok: false, Error: "Failed to read response body: " + err.Error()}
	}

	if len(bodyBytes) > MaxBodySize {
		slog.Warn("Response body exceeds limit", "url", req.URL, "size", len(bodyBytes))
		return ProxyResponse{Ok: false, Error: "Response body exceeds 1MB limit"}
	}

	contentType := httpResp.Header.Get("Content-Type")
	isBinary := isBinaryContent(contentType, bodyBytes)
	isJSON := isJSONContent(contentType, bodyBytes)

	var bodyText, bodyBase64 string
	if isBinary {
		bodyBase64 = base64.StdEncoding.EncodeToString(bodyBytes)
	} else {
		bodyText = string(bodyBytes)
	}

	cleanHeaders := make(map[string][]string)
	for key, values := range httpResp.Header {
		if !hopByHopHeaders[key] {
			cleanHeaders[key] = values
		}
	}

	return ProxyResponse{
		Ok:              true,
		Status:          httpResp.StatusCode,
		StatusText:      httpResp.Status,
		DurationMs:      duration.Milliseconds(),
		ResponseHeaders: cleanHeaders,
		ContentType:     contentType,
		BodyText:        bodyText,
		BodyBase64:      bodyBase64,
		IsBinary:        isBinary,
		IsJSON:          isJSON,
	}
}

func isBinaryContent(contentType string, body []byte) bool {
	if strings.HasPrefix(contentType, "text/") {
		return false
	}
	if strings.Contains(contentType, "application/json") {
		return false
	}
	if strings.Contains(contentType, "application/xml") ||
		strings.Contains(contentType, "application/javascript") {
		return false
	}

	if len(body) == 0 {
		return false
	}

	for _, b := range body {
		if b == 0 {
			return true
		}
	}

	return false
}

func isJSONContent(contentType string, body []byte) bool {
	if strings.Contains(contentType, "application/json") {
		return true
	}

	var js interface{}
	return json.Unmarshal(body, &js) == nil
}
