package main

import (
	"log"
	"os"
	"strconv"
	"strings"

	"todo_list/internal/handlers"
	"todo_list/internal/repository"
	"todo_list/internal/server"
)

func main() {
	const defaultPort = 7540
	const defaultDbFile = "./scheduler.db"

	logger := log.New(os.Stdout, "todoServer ", log.LstdFlags)
	logger.Println("Start the application...")

	dbFile := defaultDbFile
	envDbFile := os.Getenv("TODO_DBFILE")
	if len(envDbFile) > 0 {
		if !strings.HasSuffix(envDbFile, ".db") {
			logger.Fatalln("The env \"TODO_DBFILE\" must have the extension .db")
		}
		dbFile = envDbFile
	}

	repo, err := repository.New(dbFile, logger)
	if err != nil {
		logger.Fatalf("failed init database: %v", err)
	}
	defer repo.Close()
	logger.Println("Сonnected to the database:", dbFile)

	port := defaultPort
	envPort := os.Getenv("TODO_PORT")
	if len(envPort) > 0 {
		if eport, err := strconv.ParseInt(envPort, 10, 32); err == nil {
			port = int(eport)
		}
	}

	handlers := handlers.New(repo)
	srv := server.NewServer(logger, port, handlers)

	logger.Println("The server is running at:", srv.HTTPServer.Addr)

	if err := srv.HTTPServer.ListenAndServe(); err != nil {
		logger.Fatalf("Error starting server %v", err)
	}
}
