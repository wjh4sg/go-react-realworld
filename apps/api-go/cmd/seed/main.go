package main

import (
	"log"

	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/config"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/database"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/repository"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/service"
)

func main() {
	cfg := config.Load()
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}

	store := repository.New(db)
	svc := service.New(store, cfg.JWTSecret)

	aliceID, err := ensureUser(svc, store, "alice", "alice@example.com")
	if err != nil {
		log.Fatal(err)
	}

	_, err = ensureUser(svc, store, "bob", "bob@example.com")
	if err != nil {
		log.Fatal(err)
	}

	if _, err := store.GetArticleBySlug("how-to-train-your-dragon"); err == nil {
		log.Println("seed article already exists")
		return
	}

	_, err = svc.CreateArticle(aliceID, service.CreateArticleInput{
		Title:       "How to train your dragon",
		Description: "Ever wonder how?",
		Body:        "Very carefully.",
		TagList:     []string{"training", "dragons"},
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Println("seed data ready")
}

func ensureUser(svc *service.Service, store *repository.Store, username, email string) (uint, error) {
	user, err := store.GetUserByEmail(email)
	if err == nil {
		return user.ID, nil
	}
	if !repository.IsNotFound(err) {
		return 0, err
	}

	_, err = svc.Register(service.RegisterInput{
		Username: username,
		Email:    email,
		Password: "secret123",
	})
	if err != nil {
		return 0, err
	}

	user, err = store.GetUserByEmail(email)
	if err != nil {
		return 0, err
	}
	return user.ID, nil
}
