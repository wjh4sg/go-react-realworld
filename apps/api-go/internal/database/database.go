package database

import (
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/config"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/domain"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Connect(cfg config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	if cfg.UseSQLite {
		dialector = sqlite.Open(cfg.DatabaseURL)
	} else {
		dialector = postgres.Open(cfg.DatabaseURL)
	}

	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&domain.User{},
		&domain.Article{},
		&domain.Tag{},
		&domain.Comment{},
		&domain.Follow{},
		&domain.Favorite{},
		&domain.ArticleTag{},
	); err != nil {
		return nil, err
	}

	return db, nil
}
