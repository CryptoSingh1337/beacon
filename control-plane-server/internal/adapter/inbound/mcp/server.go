package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/labstack/echo/v5"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	Path       = "/mcp"
	apiVersion = "1.0"
)

type toolCallKey struct{}

func InToolCall(ctx context.Context) bool {
	inToolCall, _ := ctx.Value(toolCallKey{}).(bool)
	return inToolCall
}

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
		if id := w.Header().Get(echo.HeaderXRequestID); id != "" {
			r.Header.Set(echo.HeaderXRequestID, id)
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

func (r routes) call(ctx context.Context, req *sdk.CallToolRequest, method, path string, query url.Values, body any) (*sdk.CallToolResult, any, error) {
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
	innerCtx, cancel := context.WithCancel(context.WithValue(context.Background(), toolCallKey{}, true))
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	if ctx.Err() != nil {
		cancel()
	}
	inner, err := http.NewRequestWithContext(innerCtx, method, path, reader)
	if err != nil {
		return nil, nil, err
	}
	inner.RequestURI = path
	inner.Header.Set(r.versionHeader, apiVersion)
	if body != nil {
		inner.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}
	if extra := req.GetExtra(); extra != nil {
		for _, name := range []string{echo.HeaderAuthorization, echo.HeaderXRequestID} {
			if value := extra.Header.Get(name); value != "" {
				inner.Header.Set(name, value)
			}
		}
	}

	recorder := httptest.NewRecorder()
	r.api.ServeHTTP(recorder, inner)

	var response routeResponse
	_ = json.Unmarshal(recorder.Body.Bytes(), &response)
	if recorder.Code < 200 || recorder.Code > 299 {
		message := http.StatusText(recorder.Code)
		if response.Error != nil && response.Error.Message != "" {
			message = response.Error.Message
		}
		return nil, nil, fmt.Errorf("%d %s", recorder.Code, message)
	}
	text := "Done."
	if len(response.Data) > 0 {
		text = string(response.Data)
	}
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: text}}}, nil, nil
}
