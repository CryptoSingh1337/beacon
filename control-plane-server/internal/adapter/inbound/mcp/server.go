package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	authorizationHeader = "Authorization"
	requestIdHeader     = "X-Request-Id"
	apiVersion          = "1.0"
)

func NewHandler(api http.Handler, versionHeader string) http.Handler {
	server := sdk.NewServer(
		&sdk.Implementation{Name: "beacon", Title: "Beacon", Version: apiVersion},
		&sdk.ServerOptions{Instructions: instructions},
	)
	addTools(server, routes{api: api, versionHeader: versionHeader})
	streamable := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return server }, &sdk.StreamableHTTPOptions{
		Stateless:                  true,
		JSONResponse:               true,
		DisableLocalhostProtection: true,
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id := w.Header().Get(requestIdHeader); id != "" {
			r.Header.Set(requestIdHeader, id)
		}
		streamable.ServeHTTP(w, r)
	})
}

type routes struct {
	api           http.Handler
	versionHeader string
}

type routeResponse struct {
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (r routes) call(req *sdk.CallToolRequest, method, path string, query url.Values, body any) (*sdk.CallToolResult, any, error) {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	var reader io.Reader = http.NoBody
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
		reader = bytes.NewReader(encoded)
	}
	inner, err := http.NewRequestWithContext(context.Background(), method, path, reader)
	if err != nil {
		return nil, nil, err
	}
	inner.RequestURI = path
	inner.Header.Set(r.versionHeader, apiVersion)
	if body != nil {
		inner.Header.Set("Content-Type", "application/json")
	}
	if extra := req.GetExtra(); extra != nil {
		for _, name := range []string{authorizationHeader, requestIdHeader} {
			if value := extra.Header.Get(name); value != "" {
				inner.Header.Set(name, value)
			}
		}
	}

	recorder := &responseRecorder{header: http.Header{}, status: http.StatusOK}
	r.api.ServeHTTP(recorder, inner)

	var response routeResponse
	_ = json.Unmarshal(recorder.body.Bytes(), &response)
	if recorder.status < 200 || recorder.status > 299 {
		message := http.StatusText(recorder.status)
		if response.Error != nil && response.Error.Message != "" {
			message = response.Error.Message
		}
		return nil, nil, fmt.Errorf("%d %s", recorder.status, message)
	}
	text := "Done."
	if len(response.Data) > 0 {
		text = string(response.Data)
	}
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: text}}}, nil, nil
}

type responseRecorder struct {
	header      http.Header
	status      int
	wroteHeader bool
	body        bytes.Buffer
}

func (r *responseRecorder) Header() http.Header {
	return r.header
}

func (r *responseRecorder) WriteHeader(status int) {
	if r.wroteHeader {
		return
	}
	r.status = status
	r.wroteHeader = true
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	r.wroteHeader = true
	return r.body.Write(b)
}
