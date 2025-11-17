package router

import (
	"database/sql"
	"net/http"

	"github.com/TechBowl-japan/go-stations/handler"
	"github.com/TechBowl-japan/go-stations/handler/middleware"
	"github.com/TechBowl-japan/go-stations/service"
)

func NewRouter(todoDB *sql.DB) *http.ServeMux {
	// register routes
	mux := http.NewServeMux()

	// Register health check endpoint
	mux.Handle("/healthz", &handler.HealthzHandler{})

	// Register TODO endpoints
	todoService := service.NewTODOService(todoDB)
	todoHandler := handler.NewTODOHandler(todoService)
	mux.Handle("/todos", todoHandler)

	// Register panic endpoint with recovery middleware
	panicHandler := &handler.PanicHandler{}
	mux.Handle("/do-panic", middleware.Recovery(panicHandler))

	return mux
}
