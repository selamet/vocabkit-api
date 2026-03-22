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
	DeckSvc    *service.DeckService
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
	deckH := handler.NewDeckHandler(deps.DeckSvc)

	api := s.router.Group("/api")

	// Public deck routes (optional auth to populate is_owned/is_favorited)
	decksPublic := api.Group("/decks")
	decksPublic.Use(middleware.OptionalAuth())
	{
		decksPublic.GET("", deckH.GetAll)
		decksPublic.GET("/:id", deckH.GetByID)
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.Auth())
	{
		users := protected.Group("/users")
		users.GET("/me", userH.GetMe)
		users.PATCH("/me", userH.UpdateMe)
		users.GET("/me/profile", userH.GetProfile)

		decks := protected.Group("/decks")
		decks.GET("/my", deckH.GetMyDecks)
		decks.POST("", deckH.Create)
		decks.PATCH("/:id", deckH.Update)
		decks.DELETE("/:id", deckH.Delete)
		decks.POST("/:id/favorite", deckH.ToggleFavorite)
	}
}

func (s *Server) Run() error {
	return s.router.Run(":" + s.cfg.Port)
}
