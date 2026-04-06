package httpapi

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/config"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/httpapi/handlers"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/httpapi/middleware"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/service"
)

func NewRouter(cfg config.Config, svc *service.Service) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.CORSAllowedOrigin},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	handler := handlers.New(svc)
	api := router.Group("/api")
	api.Use(middleware.OptionalAuth(svc))
	{
		api.POST("/users", handler.Register)
		api.POST("/users/login", handler.Login)
		api.GET("/profiles/:username", handler.GetProfile)
		api.GET("/articles", handler.ListArticles)
		api.GET("/articles/:slug", handler.GetArticle)
		api.GET("/articles/:slug/comments", handler.ListComments)
		api.GET("/tags", handler.ListTags)
	}

	authorized := api.Group("")
	authorized.Use(middleware.RequireAuth(svc))
	{
		authorized.GET("/user", handler.GetCurrentUser)
		authorized.PUT("/user", handler.UpdateUser)
		authorized.POST("/profiles/:username/follow", handler.Follow)
		authorized.DELETE("/profiles/:username/follow", handler.Unfollow)
		authorized.GET("/articles/feed", handler.FeedArticles)
		authorized.POST("/articles", handler.CreateArticle)
		authorized.PUT("/articles/:slug", handler.UpdateArticle)
		authorized.DELETE("/articles/:slug", handler.DeleteArticle)
		authorized.POST("/articles/:slug/comments", handler.AddComment)
		authorized.DELETE("/articles/:slug/comments/:id", handler.DeleteComment)
		authorized.POST("/articles/:slug/favorite", handler.FavoriteArticle)
		authorized.DELETE("/articles/:slug/favorite", handler.UnfavoriteArticle)
	}

	return router
}
