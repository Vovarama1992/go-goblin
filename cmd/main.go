package main

import (
	"log"
	"net/http"
	"os"
	"time"

	authhttp "github.com/Vovarama1992/go-goblin/internal/auth/delivery"
	authdomain "github.com/Vovarama1992/go-goblin/internal/auth/domain"
	"github.com/Vovarama1992/go-goblin/internal/infra/postgres"

	// === P2P: offer ===
	offerhttp "github.com/Vovarama1992/go-goblin/internal/p2p/offer/delivery"
	offerdomain "github.com/Vovarama1992/go-goblin/internal/p2p/offer/domain"
	offerinfra "github.com/Vovarama1992/go-goblin/internal/p2p/offer/infra"

	// === P2P: deal ===
	dealhttp "github.com/Vovarama1992/go-goblin/internal/p2p/deal/delivery"
	dealdomain "github.com/Vovarama1992/go-goblin/internal/p2p/deal/domain"
	dealinfra "github.com/Vovarama1992/go-goblin/internal/p2p/deal/infra"

	txhttp "github.com/Vovarama1992/go-goblin/internal/transaction/delivery"
	txdomain "github.com/Vovarama1992/go-goblin/internal/transaction/domain"
	txinfra "github.com/Vovarama1992/go-goblin/internal/transaction/infra"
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
	l.Log(logger.LogEntry{Level: "info", Message: "goblin service starting", Service: "goblin", Method: "main"})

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

	// transactions infra
	txRepo := txinfra.NewTransactionRepo(db)
	txTronClient := txinfra.NewTronClient()
	apiURL := os.Getenv("RATES_API_URL")
	if apiURL == "" {
		apiURL = "https://api.coingecko.com/api/v3/simple/price?ids=tron&vs_currencies=usdt"
	}
	rates := txinfra.NewRateProvider(apiURL)

	// 5) Domain services
	walletService := walletdomain.NewService(walletRepo, tronClient, crypto, l)
	userService := userdomain.NewService(userRepo, walletService)
	authService := authdomain.NewService(userService, walletService, jwtSecret, tokenTTL, l)

	txCfg := txdomain.Config{ExternalAmountLimit: 5}
	txService, err := txdomain.NewService(authService, walletService, txTronClient, txRepo, rates, txCfg)
	if err != nil {
		log.Fatalf("init transaction service: %v", err)
	}

	// === P2P: offer ===
	offerRepo := offerinfra.NewOfferRepo(db)
	offerService := offerdomain.NewOfferService(offerRepo, authService, walletService)
	offerHandler := offerhttp.NewHandler(offerService, l)

	// === P2P: deal ===
	dealRepo := dealinfra.NewDealRepo(db)
	dealService := dealdomain.NewDealService(dealRepo, offerService, authService, txService)
	dealHandler := dealhttp.NewHandler(dealService, l)

	// 6) Delivery (handlers)
	userHandler := userhttp.NewHandler(userService, l)
	authHandler := authhttp.NewHandler(authService, l)
	txHandler := txhttp.NewHandler(txService, l)

	// 7) Router + middlewares
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// 8) Routes
	userhttp.RegisterRoutes(r, userHandler, authService)
	authhttp.RegisterRoutes(r, authHandler)
	txhttp.RegisterRoutes(r, txHandler, authService)

	// P2P routes
	offerhttp.RegisterRoutes(r, offerHandler, authService)
	dealhttp.RegisterRoutes(r, dealHandler, authService)

	// 9) Ping
	r.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("pong"))
	})

	// 10) Swagger
	r.Handle("/swagger/*", httpSwagger.WrapHandler)

	// 11) Run
	l.Log(logger.LogEntry{Level: "info", Message: "http listening at " + addr, Service: "goblin", Method: "main"})
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
