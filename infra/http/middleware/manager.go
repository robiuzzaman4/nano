package middleware

import "net/http"

type Middleware func(http.Handler) http.Handler

type Manager struct {
	middlewares []Middleware
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) Use(middlewares ...Middleware) {
	m.middlewares = append(m.middlewares, middlewares...)
}

func (m *Manager) WrapMux(mux *http.ServeMux) http.Handler {
	var root http.Handler = mux

	for i := len(m.middlewares) - 1; i >= 0; i-- {
		root = m.middlewares[i](root)
	}

	return root
}
