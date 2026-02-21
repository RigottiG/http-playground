package api

type ProxyRequest struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

type ProxyResponse struct {
	Ok              bool                `json:"ok"`
	Error           string              `json:"error,omitempty"`
	Status          int                 `json:"status"`
	StatusText      string              `json:"statusText"`
	DurationMs      int64               `json:"durationMs"`
	ResponseHeaders map[string][]string `json:"responseHeaders"`
	ContentType     string              `json:"contentType"`
	BodyText        string              `json:"bodyText,omitempty"`
	BodyBase64      string              `json:"bodyBase64,omitempty"`
	IsBinary        bool                `json:"isBinary"`
	IsJSON          bool                `json:"isJson"`
}
