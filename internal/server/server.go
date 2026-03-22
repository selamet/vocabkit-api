package server

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/selamet/vocabkit-api/internal/config"
	"github.com/selamet/vocabkit-api/internal/handler"
	"github.com/selamet/vocabkit-api/internal/health"
	"github.com/selamet/vocabkit-api/internal/middleware"
	"github.com/selamet/vocabkit-api/internal/service"
)

type Server struct {
	http *http.Server
}

type Deps struct {
	UserSvc    *service.UserService
	ProfileSvc *service.ProfileService
	DeckSvc    *service.DeckService
	CardSvc    *service.CardService
	SessionSvc *service.SessionService
	AchieveSvc *service.AchievementService
}

func New(cfg *config.Config, deps Deps) *Server {
	router := gin.New()
	router.Use(middleware.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS(cfg.AllowedOrigins))

	if err := router.SetTrustedProxies(nil); err != nil {
		panic("failed to set trusted proxies: " + err.Error())
	}

	registerRoutes(router, deps)

	return &Server{
		http: &http.Server{
			Addr:         ":" + cfg.Port,
			Handler:      router,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}
}

func registerRoutes(r *gin.Engine, deps Deps) {
	r.GET("/health", health.Handler)

	userH    := handler.NewUserHandler(deps.UserSvc, deps.ProfileSvc)
	deckH    := handler.NewDeckHandler(deps.DeckSvc)
	cardH    := handler.NewCardHandler(deps.CardSvc)
	sessionH := handler.NewSessionHandler(deps.SessionSvc)
	achieveH := handler.NewAchievementHandler(deps.AchieveSvc)

	api := r.Group("/api")

	// Public deck routes — optional auth populates is_owned / is_favorited
	decksPublic := api.Group("/decks")
	decksPublic.Use(middleware.IPRateLimit(), middleware.OptionalAuth())
	{
		decksPublic.GET("", deckH.GetAll)
		decksPublic.GET("/:id", deckH.GetByID)
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.Auth(), middleware.UserRateLimit())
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

		// card routes nested under deck
		deckCards := protected.Group("/decks/:deckId/cards")
		deckCards.GET("", cardH.GetByDeckID)
		deckCards.POST("", cardH.Create)
		deckCards.PUT("", cardH.BulkUpsert)

		// card routes by card id
		cards := protected.Group("/cards")
		cards.PATCH("/:id", cardH.Update)
		cards.DELETE("/:id", cardH.Delete)
		cards.POST("/:id/review", cardH.Review)

		// session routes
		sessions := protected.Group("/sessions")
		sessions.POST("", sessionH.Complete)
		sessions.GET("", sessionH.GetByUserID)
		sessions.GET("/recent", sessionH.GetRecent)

		// achievement routes
		protected.GET("/achievements", achieveH.GetAll)
	}
}

func (s *Server) Run() error {
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}
