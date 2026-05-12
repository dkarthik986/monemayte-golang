package app

import (
	"fmt"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"

	"github.com/karthik986/moneymate-go/internal/config"
	"github.com/karthik986/moneymate-go/internal/httpapi"
	"github.com/karthik986/moneymate-go/internal/middleware"
	"github.com/karthik986/moneymate-go/internal/scheduler"
	"github.com/karthik986/moneymate-go/internal/store"
)

type Server struct {
	cfg    config.Config
	router *gin.Engine
}

func NewServer() (*Server, error) {
	decimal.MarshalJSONWithoutQuotes = true
	cfg := config.Load()

	db, err := store.Open(cfg)
	if err != nil {
		return nil, err
	}

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		AllowCredentials: true,
	}))

	repos := store.NewRepositories(db)
	services := store.NewServices(cfg, repos)
	authMiddleware := middleware.NewAuthMiddleware(cfg, repos)
	httpapi.RegisterRoutes(router, services, authMiddleware)
	scheduler.Start(cfg, services)

	return &Server{
		cfg:    cfg,
		router: router,
	}, nil
}

func (s *Server) Run() error {
	return s.router.Run(fmt.Sprintf(":%s", s.cfg.Port))
}
