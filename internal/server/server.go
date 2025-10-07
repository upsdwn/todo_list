package server

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"todo_list/internal/handlers"
)

type Server struct {
	Logger     *log.Logger
	HTTPServer *http.Server
}

// NewServer создаёт HTTP сервер
func NewServer(logger *log.Logger, port int, h *handlers.Handler) *Server {
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("./web")))
	mux.HandleFunc("/api/nextdate", h.NextDayHandler)
	mux.HandleFunc("/api/task", h.TaskHandler)
	mux.HandleFunc("/api/tasks", h.TasksHandler)
	mux.HandleFunc("/api/task/done", h.DoneTaskHandler)

	// TODO if there is time left before the end of the sprint
	// mux.HandleFunc("/api/signin", h.SigninHandler)

	httpServer := &http.Server{
		Addr:         fmt.Sprintf("localhost:%d", port),
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		Logger:     logger,
		HTTPServer: httpServer,
	}
}
