package server

import (
	"log"
	"net/http"
	"time"

	"finalSixSprint/internal/handlers"
)

// Server объединяет логгер и экземпляр Http сервера
type Server struct {
	Logger *log.Logger
	Server *http.Server
}

// NewServer создаёт и настраивает сервер
func NewServer(logger *log.Logger) *Server {
	mux := http.NewServeMux()                         // новый роутер
	mux.HandleFunc("/", handlers.HomeHandler)         // регистрация обработчика
	mux.HandleFunc("/upload", handlers.UploadHandler) // принимает файл

	srv := &http.Server{
		Addr:         ":8080",          // порт 8080
		Handler:      mux,              // роутер
		ErrorLog:     logger,           // логгер ошибок
		ReadTimeout:  5 * time.Second,  // таймаут чтения запроса
		WriteTimeout: 10 * time.Second, // таймаут записи ответа
		IdleTimeout:  15 * time.Second, // таймаут бездействия соединения
	}

	// возвращает готовую структуру для запуска
	return &Server{
		Logger: logger,
		Server: srv,
	}
}
