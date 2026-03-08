package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/neutral-news/server/internal/cache"
	"github.com/neutral-news/server/internal/config"
	"github.com/neutral-news/server/internal/handler"
	"github.com/neutral-news/server/internal/middleware"
	"github.com/neutral-news/server/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	c := cache.New()

	var ai service.AIService
	if cfg.AIProvider == "anthropic" && cfg.AnthropicAPIKey != "" {
		ai = &service.AnthropicService{APIKey: cfg.AnthropicAPIKey}
	} else if cfg.OpenAIAPIKey != "" {
		ai = &service.OpenAIService{APIKey: cfg.OpenAIAPIKey}
	} else {
		ai = &service.FallbackAIService{}
	}

	newsSvc := service.NewNewsService(cfg.NewsAPIKey, cfg.GNewsAPIKey, ai, c)
	trendingSvc := service.NewTrendingService(newsSvc, c)

	newsHandler := handler.NewNewsHandler(newsSvc, trendingSvc)

	r := chi.NewRouter()
	r.Use(middleware.Recovery)
	r.Use(middleware.Logger)
	r.Use(middleware.CORS())

	r.Mount("/api/news", newsHandler.Routes())
	r.Get("/api/trending", newsHandler.GetTrending)

	addr := ":" + cfg.Port
	log.Printf("server starting on %s", addr)
	return http.ListenAndServe(addr, r)
}
