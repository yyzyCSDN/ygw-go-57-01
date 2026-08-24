package main

import "net/http"

// newMux 组装 HTTP 路由。
func newMux(app *App) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", app.handleHealth)
	mux.HandleFunc("GET /browse", app.handleBrowse)
	mux.HandleFunc("GET /api/status", app.handleStatus)
	mux.HandleFunc("POST /api/schemas", app.handleRegister)
	mux.HandleFunc("POST /api/schemas/{name}/rollback", app.handleRollback)
	mux.HandleFunc("GET /api/compat", app.handleCompat)
	mux.HandleFunc("GET /api/compat/all", app.handleCompatAll)
	mux.HandleFunc("POST /api/validate", app.handleValidate)
	return mux
}
