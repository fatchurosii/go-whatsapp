package handler

import (
	"net/http"

	"wa-gateway/internal/middleware"
)

// Router sets up all HTTP routes
type Router struct {
	handler   *WhatsAppHandler
	apiToken  string
	mux       *http.ServeMux
}

// NewRouter creates a new router with all routes configured
func NewRouter(handler *WhatsAppHandler, apiToken string) *Router {
	return &Router{
		handler:  handler,
		apiToken: apiToken,
		mux:      http.NewServeMux(),
	}
}

// SetupRoutes configures all HTTP routes
func (r *Router) SetupRoutes() http.Handler {
	// Public routes (no auth required)
	r.mux.HandleFunc("/", r.handler.HealthCheck)

	// Protected routes (auth required)
	r.mux.Handle("/devices", r.protect(http.HandlerFunc(r.handler.ListDevices)))
	r.mux.Handle("/device/create", r.protect(http.HandlerFunc(r.handler.CreateDevice)))
	r.mux.Handle("/device/connect", r.protect(http.HandlerFunc(r.handler.ConnectDevice)))
	r.mux.Handle("/device/qr", r.protect(http.HandlerFunc(r.handler.GetQRCode)))
	r.mux.Handle("/device/status", r.protect(http.HandlerFunc(r.handler.GetDeviceStatus)))
	r.mux.Handle("/device/send-message", r.protect(http.HandlerFunc(r.handler.SendMessage)))
	r.mux.Handle("/device/logout", r.protect(http.HandlerFunc(r.handler.LogoutDevice)))

	// Apply global middleware
	handler := middleware.RecoveryMiddleware(r.mux)
	handler = middleware.LoggingMiddleware(handler)
	handler = middleware.CORSMiddleware(handler)

	return handler
}

// protect wraps a handler with authentication middleware
func (r *Router) protect(handler http.Handler) http.Handler {
	return middleware.AuthMiddleware(r.apiToken)(handler)
}

// ServeHTTP implements http.Handler interface
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.SetupRoutes().ServeHTTP(w, req)
}
