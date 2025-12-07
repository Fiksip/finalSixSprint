package main

import (
	"log"
	"os"

	"finalSixSprint/internal/server"
)

func main() {
	logger := log.New(os.Stderr, "SERVER:", log.LstdFlags|log.Lshortfile)

	srv := server.NewServer(logger)
	logger.Println("server started")
	if err := srv.Server.ListenAndServe(); err != nil {
		logger.Fatal("server start error:", err)
	}
}
