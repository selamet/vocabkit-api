package server

import (
	"github.com/gin-gonic/gin"
	"github.com/selamet/vocabkit-api/internal/config"
	"github.com/selamet/vocabkit-api/internal/health"
)

type Server struct {
	router *gin.Engine
	cfg    *config.Config
}

func New(cfg *config.Config) *Server {
	router := gin.Default()

	if err := router.SetTrustedProxies(nil); err != nil {
		panic("failed to set trusted proxies: " + err.Error())
	}

	s := &Server{router: router, cfg: cfg}
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	s.router.GET("/health", health.Handler)
}

func (s *Server) Run() error {
	return s.router.Run(":" + s.cfg.Port)
}
