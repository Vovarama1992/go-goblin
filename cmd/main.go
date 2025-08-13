package main

import (
	"log"
	"net/http"
	"os"
	"time"

	authhttp "github.com/Vovarama1992/go-goblin/internal/auth/delivery"
	authdomain "github.com/Vovarama1992/go-goblin/internal/auth/domain"
	"github.com/Vovarama1992/go-goblin/internal/infra/postgres"
	userhttp "github.com/Vovarama1992/go-goblin/internal/user/delivery"
	userdomain "github.com/Vovarama1992/go-goblin/internal/user/domain"
	userinfra "github.com/Vovarama1992/go-goblin/internal/user/infra"
	walletdomain "github.com/Vovarama1992/go-goblin/internal/wallet/domain"
	walletinfra "github.com/Vovarama1992/go-goblin/internal/wallet/infra"

	"github.com/Vovarama1992/go-utils/logger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"

	_ "github.com/Vovarama1992/go-goblin/docs" // swagger docs
)

// @title Goblin API
// @version 1.0
// @description Crypto exchange backend
// @BasePath /
func main() {
	// 1) Logger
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

	// 2) Config
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is not set")
	}
	tokenTTL := time.Hour

	port := os.Getenv("GOBLIN_SERVICE_PORT")
	if port == "" {
		log.Fatal("GOBLIN_SERVICE_PORT is not set")
	}
	addr := ":" + port

	// 3) DB + breaker
	db := postgres.NewPgConn()
	defer db.Close()
	breaker := postgres.NewPgBreaker()

	// 4) Infra
	walletRepo := walletinfra.NewRepo(db, breaker)
	tronClient := walletinfra.NewTronWebLikeClient()
	crypto := walletinfra.NewCrypto()
	userRepo := userinfra.NewRepo(db, breaker)

	// 5) Domain services
	walletService := walletdomain.NewService(walletRepo, tronClient, crypto, l)
	userService := userdomain.NewService(userRepo, walletService)
	authService := authdomain.NewService(userService, walletService, jwtSecret, tokenTTL, l)

	// 6) Delivery (handlers)
	userHandler := userhttp.NewHandler(userService, l)
	authHandler := authhttp.NewHandler(authService, l)

	// 7) Router + middlewares
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// 8) Routes
	userhttp.RegisterRoutes(r, userHandler, authService)
	authhttp.RegisterRoutes(r, authHandler)

	// 9) Ping
	r.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("pong"))
	})

	// 10) Swagger
	r.Handle("/swagger/*", httpSwagger.WrapHandler)

	// 11) Run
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
