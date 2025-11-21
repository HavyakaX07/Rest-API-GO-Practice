package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/HavyakaX07/rest-site-go/internal/config"
	"github.com/HavyakaX07/rest-site-go/internal/http/handler/student"
)

func main() {
	// Load configuration
	config := config.MustLoadConfig()
	//Data base setup

	//Setup routers
	routers := http.NewServeMux()

	// Home page route
	routers.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		// Handle the request
		w.Write([]byte("Welcome to the Home Page!"))
	})

	// Student routes
	routers.HandleFunc("GET /students", student.CreateStudentHandler())
	// Start the server
	server := http.Server{
		Addr:    config.Server.Host + ":" + config.Server.Port,
		Handler: routers,
	}

	done := make(chan os.Signal)

	signal.Notify(done, os.Interrupt, syscall.SIGINT)

	go func() {
		slog.Info("Starting the server....")
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal(err)
		}
	}()

	<-done

	slog.Info("Shutting down the server...")

	cxt, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(cxt); err != nil {
		log.Fatal("Error while shutting down the server")
	}

}
