package main

import (
	"context"
	"github.com/theluxuryasia/api-backend-lap-go/internal/adapters/repository/gormrepo"
	"github.com/theluxuryasia/api-backend-lap-go/internal/adapters/transport/httpapi"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/catalog"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/crud"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/identity"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/roles"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/entity"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/config"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/database"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/mail"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/observability"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/security"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	cfg, e := config.Load()
	if e != nil {
		log.Fatal(e)
	}
	db, e := database.OpenWithPool(cfg.DSN, cfg.DBMaxOpenConns, cfg.DBMaxIdleConns)
	if e != nil {
		log.Fatal(e)
	}
	repo := gormrepo.NewRecords(db)
	definitions := map[string]crud.Definition{}
	for table, cols := range entity.AllowedColumns() {
		readonly := map[string]bool{"created_at": true, "updated_at": true}
		if table != "product" && table != "projects" {
			readonly["id"] = true
		}
		definitions[table] = crud.Definition{Table: table, Fields: cols, Readonly: readonly}
	}
	idrepo := gormrepo.Identity{DB: db}
	aux := gormrepo.Auxiliary{DB: db}
	idservice := identity.Service{Repo: idrepo, Tokens: security.Manager{Secret: []byte(cfg.JWTSecret), Issuer: cfg.AppURL, TTL: time.Duration(cfg.JWTMinutes) * time.Minute}}
	reset := identity.ResetService{Repo: aux, Mailer: mail.Sender{}, ResetURL: os.Getenv("FRONTEND_RESET_URL")}
	ttl := time.Duration(cfg.CacheTTLSeconds) * time.Second
	h := httpapi.New(&crud.Service{Repo: repo, Definitions: definitions}, catalog.Service{Repository: gormrepo.Catalog{DB: db}}, idservice, reset, aux, roles.Service{Repo: idrepo}, cfg, ttl)
	h.Checkout = gormrepo.Checkouts{DB: db}
	h.Payments = repo
	h.Lifecycle = repo
	h.Regions = gormrepo.Regions{DB: db}
	h.Addresses = repo

	// Wrap the API handler with observability: per-IP rate limiter, then access log.
	api := http.Handler(h)
	rl := observability.NewRateLimiter(cfg.RateLimitPerMin, cfg.RateLimitBurst)
	api = &observability.RateLimit{Next: api, RL: rl}
	api = &observability.RequestLogger{Next: api}

	// Health mux sits in front so LB probes never hit the limiter / access log.
	apiMux := http.NewServeMux()
	apiMux.HandleFunc("/healthz", observability.Healthz)
	apiMux.HandleFunc("/health", observability.Healthz)
	apiMux.Handle("/", api)

	server := &http.Server{Addr: cfg.Addr, Handler: apiMux, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 80 * time.Second, WriteTimeout: 85 * time.Second, IdleTimeout: 60 * time.Second}
	go expirePendingOrders(repo)
	log.Printf("API listening on %s, %d routes, pool open/idle=%d/%d, cache ttl=%s, rate=%d/min burst=%d", cfg.Addr, len(h.Routes), cfg.DBMaxOpenConns, cfg.DBMaxIdleConns, ttl, cfg.RateLimitPerMin, cfg.RateLimitBurst)
	log.Fatal(server.ListenAndServe())
}

func expirePendingOrders(repo gormrepo.Records) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		err := repo.ExpirePendingOrders(ctx)
		cancel()
		if err != nil {
			log.Printf("expire pending orders: %v", err)
		}
		<-ticker.C
	}
}
