package handlers

type Response struct {
	Data  any    `json:"data,omitempty"`
	Error *Error `json:"error,omitempty"`
}

type Error struct {
	Message string `json:"message,omitempty"`
}

type PageResponse[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *uint64 `json:"next_cursor"`
}

type OAuthErrorResponse struct {
	Error       string `json:"error"`
	Description string `json:"error_description"`
}
