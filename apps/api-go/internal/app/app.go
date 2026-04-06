package app

import (
	"net/http"

	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/config"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/database"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/httpapi"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/repository"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/service"
)

func New(cfg config.Config) (http.Handler, error) {
	db, err := database.Connect(cfg)
	if err != nil {
		return nil, err
	}
	store := repository.New(db)
	svc := service.New(store, cfg.JWTSecret)
	return httpapi.NewRouter(cfg, svc), nil
}
