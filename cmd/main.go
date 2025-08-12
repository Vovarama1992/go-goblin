package main

import (
	"log"
	"net/http"
	"os"

	httpSwagger "github.com/swaggo/http-swagger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"go.uber.org/zap"

	"github.com/Vovarama1992/go-utils/logger"
)

func main() {
	// logger
	zapBase, err := zap.NewDevelopment()
	if err != nil {
		log.Fatalf("cannot init zap: %v", err)
	}
	defer zapBase.Sync()
	l := logger.NewZapLogger(zapBase.Sugar())
	l.Log(logger.LogEntry{
		Level:   "info",
		Message: "goblin service starting",
		Service: "goblin",
		Method:  "main",
	})

	// router
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// ping
	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("pong"))
	})

	// swagger
	r.Handle("/swagger/*", httpSwagger.WrapHandler)

	// run
	addr := ":" + os.Getenv("GOBLIN_SERVICE_PORT")
	if addr == ":" {
		addr = ":8080"
	}
	l.Log(logger.LogEntry{
		Level:   "info",
		Message: "http listening at " + addr,
		Service: "goblin",
		Method:  "main",
	})
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
