// Package httpapi содержит HTTP-слой сервиса.
package httpapi

import (
	"context"
	"net/http"
)

// Server реализует контракт из OpenAPI (StrictServerInterface).
type Server struct{}

var _ StrictServerInterface = (*Server)(nil)

// New создаёт сервер.
func New() *Server {
	return &Server{}
}

// GetHealth сообщает, что сервис запущен.
func (s *Server) GetHealth(_ context.Context, _ GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200JSONResponse{Status: Ok}, nil
}

// NewHandler собирает http.Handler по сгенерированным маршрутам.
func NewHandler() http.Handler {
	return Handler(NewStrictHandler(New(), nil))
}
