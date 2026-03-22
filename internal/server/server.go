package server

import (
	"github.com/gin-gonic/gin"

	"github.com/selamet/vocabkit-api/internal/config"
	"github.com/selamet/vocabkit-api/internal/handler"
	"github.com/selamet/vocabkit-api/internal/health"
	"github.com/selamet/vocabkit-api/internal/middleware"
	"github.com/selamet/vocabkit-api/internal/service"
)

type Server struct {
	router *gin.Engine
	cfg    *config.Config
}

type Deps struct {
	UserSvc    *service.UserService
	ProfileSvc *service.ProfileService
}

func New(cfg *config.Config, deps Deps) *Server {
	router := gin.Default()

	if err := router.SetTrustedProxies(nil); err != nil {
		panic("failed to set trusted proxies: " + err.Error())
	}

	s := &Server{router: router, cfg: cfg}
	s.registerRoutes(deps)
	return s
}

func (s *Server) registerRoutes(deps Deps) {
	s.router.GET("/health", health.Handler)

	userH := handler.NewUserHandler(deps.UserSvc, deps.ProfileSvc)

	api := s.router.Group("/api")
	api.Use(middleware.Auth())
	{
		users := api.Group("/users")
		users.GET("/me", userH.GetMe)
		users.PATCH("/me", userH.UpdateMe)
		users.GET("/me/profile", userH.GetProfile)
	}
}

func (s *Server) Run() error {
	return s.router.Run(":" + s.cfg.Port)
}
