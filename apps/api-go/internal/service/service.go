package service

import (
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/domain"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/repository"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/support"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo      *repository.Store
	jwtSecret string
}

type Claims struct {
	UserID uint `json:"id"`
	jwt.RegisteredClaims
}

type RegisterInput struct {
	Username string   `json:"username"`
	Email    string   `json:"email"`
	Password string   `json:"password"`
	Bio      *string  `json:"bio"`
	Image    *string  `json:"image"`
	TagList  []string `json:"tagList"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UpdateUserInput struct {
	Email    *string `json:"email"`
	Username *string `json:"username"`
	Password *string `json:"password"`
	Bio      *string `json:"bio"`
	Image    *string `json:"image"`
}

type CreateArticleInput struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Body        string   `json:"body"`
	TagList     []string `json:"tagList"`
}

type UpdateArticleInput struct {
	Title       *string   `json:"title"`
	Description *string   `json:"description"`
	Body        *string   `json:"body"`
	TagList     *[]string `json:"tagList"`
}

type CreateCommentInput struct {
	Body string `json:"body"`
}

func New(repo *repository.Store, jwtSecret string) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret}
}

func (s *Service) Register(input RegisterInput) (*domain.UserEnvelope, error) {
	username := strings.TrimSpace(input.Username)
	email := strings.TrimSpace(input.Email)
	password := strings.TrimSpace(input.Password)

	if username == "" {
		return nil, support.NewValidationError("username", "can't be blank")
	}
	if email == "" {
		return nil, support.NewValidationError("email", "can't be blank")
	}
	if password == "" {
		return nil, support.NewValidationError("password", "can't be blank")
	}

	if exists, err := s.repo.UserExistsByUsername(username, 0); err != nil {
		return nil, err
	} else if exists {
		return nil, support.NewValidationError("username", "has already been taken")
	}

	if exists, err := s.repo.UserExistsByEmail(email, 0); err != nil {
		return nil, err
	} else if exists {
		return nil, support.NewValidationError("email", "has already been taken")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		Image:        domain.DefaultUserImage,
	}
	if input.Bio != nil {
		user.Bio = *input.Bio
	}
	if input.Image != nil && strings.TrimSpace(*input.Image) != "" {
		user.Image = *input.Image
	}

	if err := s.repo.CreateUser(user); err != nil {
		return nil, err
	}

	dto, err := s.userDTO(user)
	if err != nil {
		return nil, err
	}
	return &domain.UserEnvelope{User: dto}, nil
}

func (s *Service) Login(input LoginInput) (*domain.UserEnvelope, error) {
	email := strings.TrimSpace(input.Email)
	password := strings.TrimSpace(input.Password)

	if email == "" {
		return nil, support.NewValidationError("email", "can't be blank")
	}
	if password == "" {
		return nil, support.NewValidationError("password", "can't be blank")
	}

	user, err := s.repo.GetUserByEmail(email)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, support.NewErrors(403, map[string][]string{"email or password": {"is invalid"}})
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, support.NewErrors(403, map[string][]string{"email or password": {"is invalid"}})
	}

	dto, err := s.userDTO(user)
	if err != nil {
		return nil, err
	}
	return &domain.UserEnvelope{User: dto}, nil
}

func (s *Service) GetCurrentUser(id uint) (*domain.UserEnvelope, error) {
	user, err := s.repo.GetUserByID(id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, support.NewBodyError(404, "user not found")
		}
		return nil, err
	}

	dto, err := s.userDTO(user)
	if err != nil {
		return nil, err
	}
	return &domain.UserEnvelope{User: dto}, nil
}

func (s *Service) UpdateUser(id uint, input UpdateUserInput) (*domain.UserEnvelope, error) {
	user, err := s.repo.GetUserByID(id)
	if err != nil {
		return nil, err
	}

	if input.Email != nil {
		email := strings.TrimSpace(*input.Email)
		if email == "" {
			return nil, support.NewValidationError("email", "can't be blank")
		}
		if exists, err := s.repo.UserExistsByEmail(email, user.ID); err != nil {
			return nil, err
		} else if exists {
			return nil, support.NewValidationError("email", "has already been taken")
		}
		user.Email = email
	}

	if input.Username != nil {
		username := strings.TrimSpace(*input.Username)
		if username == "" {
			return nil, support.NewValidationError("username", "can't be blank")
		}
		if exists, err := s.repo.UserExistsByUsername(username, user.ID); err != nil {
			return nil, err
		} else if exists {
			return nil, support.NewValidationError("username", "has already been taken")
		}
		user.Username = username
	}

	if input.Password != nil {
		password := strings.TrimSpace(*input.Password)
		if password == "" {
			return nil, support.NewValidationError("password", "can't be blank")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = string(hash)
	}

	if input.Bio != nil {
		user.Bio = *input.Bio
	}
	if input.Image != nil {
		if strings.TrimSpace(*input.Image) == "" {
			user.Image = ""
		} else {
			user.Image = *input.Image
		}
	}

	if err := s.repo.UpdateUser(user); err != nil {
		return nil, err
	}

	dto, err := s.userDTO(user)
	if err != nil {
		return nil, err
	}
	return &domain.UserEnvelope{User: dto}, nil
}

func (s *Service) GetProfile(currentUID uint, username string) (*domain.ProfileEnvelope, error) {
	user, err := s.repo.GetUserByUsername(username)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, support.NewBodyError(404, "profile not found")
		}
		return nil, err
	}
	profile, err := s.profileDTO(user, currentUID)
	if err != nil {
		return nil, err
	}
	return &domain.ProfileEnvelope{Profile: profile}, nil
}

func (s *Service) Follow(currentUID uint, username string) (*domain.ProfileEnvelope, error) {
	user, err := s.repo.GetUserByUsername(username)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, support.NewBodyError(404, "profile not found")
		}
		return nil, err
	}
	if err := s.repo.Follow(currentUID, user.ID); err != nil {
		return nil, err
	}
	profile, err := s.profileDTO(user, currentUID)
	if err != nil {
		return nil, err
	}
	return &domain.ProfileEnvelope{Profile: profile}, nil
}

func (s *Service) Unfollow(currentUID uint, username string) (*domain.ProfileEnvelope, error) {
	user, err := s.repo.GetUserByUsername(username)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, support.NewBodyError(404, "profile not found")
		}
		return nil, err
	}
	if err := s.repo.Unfollow(currentUID, user.ID); err != nil {
		return nil, err
	}
	profile, err := s.profileDTO(user, currentUID)
	if err != nil {
		return nil, err
	}
	return &domain.ProfileEnvelope{Profile: profile}, nil
}

func (s *Service) ListArticles(filter domain.ArticleFilter) (*domain.ArticlesEnvelope, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	articles, count, err := s.repo.FindArticlePreviews(filter)
	if err != nil {
		return nil, err
	}

	items := make([]domain.ArticleDTO, 0, len(articles))
	for _, article := range articles {
		dto, err := s.articleDTO(&article, filter.CurrentUID, false)
		if err != nil {
			return nil, err
		}
		items = append(items, dto)
	}

	return &domain.ArticlesEnvelope{
		Articles:      items,
		ArticlesCount: count,
	}, nil
}

func (s *Service) FeedArticles(currentUID uint, limit, offset int) (*domain.ArticlesEnvelope, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	articles, count, err := s.repo.FindFeedArticles(currentUID, limit, offset)
	if err != nil {
		return nil, err
	}

	items := make([]domain.ArticleDTO, 0, len(articles))
	for _, article := range articles {
		dto, err := s.articleDTO(&article, currentUID, false)
		if err != nil {
			return nil, err
		}
		items = append(items, dto)
	}

	return &domain.ArticlesEnvelope{
		Articles:      items,
		ArticlesCount: count,
	}, nil
}

func (s *Service) GetArticle(currentUID uint, slug string) (*domain.ArticleEnvelope, error) {
	article, err := s.repo.GetArticleBySlug(slug)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, support.NewBodyError(404, "article not found")
		}
		return nil, err
	}

	dto, err := s.articleDTO(article, currentUID, true)
	if err != nil {
		return nil, err
	}

	return &domain.ArticleEnvelope{Article: dto}, nil
}

func (s *Service) CreateArticle(currentUID uint, input CreateArticleInput) (*domain.ArticleEnvelope, error) {
	title := strings.TrimSpace(input.Title)
	description := strings.TrimSpace(input.Description)
	body := strings.TrimSpace(input.Body)

	if title == "" {
		return nil, support.NewValidationError("title", "can't be blank")
	}
	if description == "" {
		return nil, support.NewValidationError("description", "can't be blank")
	}
	if body == "" {
		return nil, support.NewValidationError("body", "can't be blank")
	}

	slug, err := s.uniqueSlug(title, 0)
	if err != nil {
		return nil, err
	}

	article := &domain.Article{
		Slug:        slug,
		Title:       title,
		Description: description,
		Body:        body,
		AuthorID:    currentUID,
	}
	if err := s.repo.CreateArticle(article, input.TagList); err != nil {
		return nil, err
	}

	created, err := s.repo.GetArticleBySlug(article.Slug)
	if err != nil {
		return nil, err
	}

	dto, err := s.articleDTO(created, currentUID, true)
	if err != nil {
		return nil, err
	}
	return &domain.ArticleEnvelope{Article: dto}, nil
}

func (s *Service) UpdateArticle(currentUID uint, slug string, input UpdateArticleInput) (*domain.ArticleEnvelope, error) {
	article, err := s.repo.GetArticleBySlug(slug)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, support.NewBodyError(404, "article not found")
		}
		return nil, err
	}
	if article.AuthorID != currentUID {
		return nil, support.NewBodyError(403, "you are not allowed to edit this article")
	}

	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if title == "" {
			return nil, support.NewValidationError("title", "can't be blank")
		}
		article.Title = title
		newSlug, err := s.uniqueSlug(title, article.ID)
		if err != nil {
			return nil, err
		}
		article.Slug = newSlug
	}
	if input.Description != nil {
		description := strings.TrimSpace(*input.Description)
		if description == "" {
			return nil, support.NewValidationError("description", "can't be blank")
		}
		article.Description = description
	}
	if input.Body != nil {
		body := strings.TrimSpace(*input.Body)
		if body == "" {
			return nil, support.NewValidationError("body", "can't be blank")
		}
		article.Body = body
	}

	tagList := []string(nil)
	replaceTags := false
	if input.TagList != nil {
		tagList = *input.TagList
		replaceTags = true
	}

	if err := s.repo.UpdateArticle(article, tagList, replaceTags); err != nil {
		return nil, err
	}

	updated, err := s.repo.GetArticleBySlug(article.Slug)
	if err != nil {
		return nil, err
	}
	dto, err := s.articleDTO(updated, currentUID, true)
	if err != nil {
		return nil, err
	}
	return &domain.ArticleEnvelope{Article: dto}, nil
}

func (s *Service) DeleteArticle(currentUID uint, slug string) error {
	article, err := s.repo.GetArticleBySlug(slug)
	if err != nil {
		if repository.IsNotFound(err) {
			return support.NewBodyError(404, "article not found")
		}
		return err
	}
	if article.AuthorID != currentUID {
		return support.NewBodyError(403, "you are not allowed to delete this article")
	}
	return s.repo.DeleteArticle(article.ID)
}

func (s *Service) FavoriteArticle(currentUID uint, slug string) (*domain.ArticleEnvelope, error) {
	article, err := s.repo.GetArticleBySlug(slug)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, support.NewBodyError(404, "article not found")
		}
		return nil, err
	}
	if err := s.repo.FavoriteArticle(currentUID, article.ID); err != nil {
		return nil, err
	}
	refreshed, err := s.repo.GetArticleBySlug(slug)
	if err != nil {
		return nil, err
	}
	dto, err := s.articleDTO(refreshed, currentUID, true)
	if err != nil {
		return nil, err
	}
	return &domain.ArticleEnvelope{Article: dto}, nil
}

func (s *Service) UnfavoriteArticle(currentUID uint, slug string) (*domain.ArticleEnvelope, error) {
	article, err := s.repo.GetArticleBySlug(slug)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, support.NewBodyError(404, "article not found")
		}
		return nil, err
	}
	if err := s.repo.UnfavoriteArticle(currentUID, article.ID); err != nil {
		return nil, err
	}
	refreshed, err := s.repo.GetArticleBySlug(slug)
	if err != nil {
		return nil, err
	}
	dto, err := s.articleDTO(refreshed, currentUID, true)
	if err != nil {
		return nil, err
	}
	return &domain.ArticleEnvelope{Article: dto}, nil
}

func (s *Service) CreateComment(currentUID uint, slug string, input CreateCommentInput) (*domain.CommentEnvelope, error) {
	body := strings.TrimSpace(input.Body)
	if body == "" {
		return nil, support.NewValidationError("body", "can't be blank")
	}

	article, err := s.repo.GetArticleBySlug(slug)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, support.NewBodyError(404, "article not found")
		}
		return nil, err
	}

	comment := &domain.Comment{
		Body:      body,
		ArticleID: article.ID,
		AuthorID:  currentUID,
	}
	if err := s.repo.CreateComment(comment); err != nil {
		return nil, err
	}

	created, err := s.repo.GetCommentByID(comment.ID)
	if err != nil {
		return nil, err
	}
	dto, err := s.commentDTO(created, currentUID)
	if err != nil {
		return nil, err
	}
	return &domain.CommentEnvelope{Comment: dto}, nil
}

func (s *Service) ListComments(currentUID uint, slug string) (*domain.CommentsEnvelope, error) {
	article, err := s.repo.GetArticleBySlug(slug)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, support.NewBodyError(404, "article not found")
		}
		return nil, err
	}
	comments, err := s.repo.GetCommentsByArticle(article.ID)
	if err != nil {
		return nil, err
	}
	items := make([]domain.CommentDTO, 0, len(comments))
	for _, comment := range comments {
		dto, err := s.commentDTO(&comment, currentUID)
		if err != nil {
			return nil, err
		}
		items = append(items, dto)
	}
	return &domain.CommentsEnvelope{Comments: items}, nil
}

func (s *Service) DeleteComment(currentUID uint, slug string, commentID uint) error {
	article, err := s.repo.GetArticleBySlug(slug)
	if err != nil {
		if repository.IsNotFound(err) {
			return support.NewBodyError(404, "article not found")
		}
		return err
	}
	comment, err := s.repo.GetCommentByID(commentID)
	if err != nil {
		if repository.IsNotFound(err) {
			return support.NewBodyError(404, "comment not found")
		}
		return err
	}
	if comment.ArticleID != article.ID {
		return support.NewBodyError(404, "comment not found")
	}
	if comment.AuthorID != currentUID {
		return support.NewBodyError(403, "you are not allowed to delete this comment")
	}
	return s.repo.DeleteComment(commentID)
}

func (s *Service) ListTags() (*domain.TagsEnvelope, error) {
	tags, err := s.repo.GetTags()
	if err != nil {
		return nil, err
	}
	items := make([]string, 0, len(tags))
	for _, tag := range tags {
		items = append(items, tag.Name)
	}
	return &domain.TagsEnvelope{Tags: items}, nil
}

func (s *Service) ParseToken(tokenString string) (uint, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		return []byte(s.jwtSecret), nil
	})
	if err != nil {
		return 0, err
	}
	if !token.Valid {
		return 0, errors.New("invalid token")
	}
	return claims.UserID, nil
}

func (s *Service) userDTO(user *domain.User) (domain.UserDTO, error) {
	token, err := s.tokenForUser(user.ID)
	if err != nil {
		return domain.UserDTO{}, err
	}
	return domain.UserDTO{
		Email:    user.Email,
		Token:    token,
		Username: user.Username,
		Bio:      user.Bio,
		Image:    nullableString(user.Image),
	}, nil
}

func (s *Service) profileDTO(user *domain.User, currentUID uint) (domain.ProfileDTO, error) {
	following, err := s.repo.IsFollowing(currentUID, user.ID)
	if err != nil {
		return domain.ProfileDTO{}, err
	}
	return domain.ProfileDTO{
		Username:  user.Username,
		Bio:       user.Bio,
		Image:     nullableString(user.Image),
		Following: following,
	}, nil
}

func (s *Service) articleDTO(article *domain.Article, currentUID uint, includeBody bool) (domain.ArticleDTO, error) {
	favorited, err := s.repo.IsFavorited(currentUID, article.ID)
	if err != nil {
		return domain.ArticleDTO{}, err
	}
	favoritesCount, err := s.repo.FavoritesCount(article.ID)
	if err != nil {
		return domain.ArticleDTO{}, err
	}
	profile, err := s.profileDTO(&article.Author, currentUID)
	if err != nil {
		return domain.ArticleDTO{}, err
	}
	tagList := make([]string, 0, len(article.Tags))
	for _, tag := range article.Tags {
		tagList = append(tagList, tag.Name)
	}
	dto := domain.ArticleDTO{
		Slug:           article.Slug,
		Title:          article.Title,
		Description:    article.Description,
		TagList:        tagList,
		CreatedAt:      article.CreatedAt,
		UpdatedAt:      article.UpdatedAt,
		Favorited:      favorited,
		FavoritesCount: favoritesCount,
		Author:         profile,
	}
	if includeBody {
		body := article.Body
		dto.Body = &body
	}
	return dto, nil
}

func (s *Service) commentDTO(comment *domain.Comment, currentUID uint) (domain.CommentDTO, error) {
	profile, err := s.profileDTO(&comment.Author, currentUID)
	if err != nil {
		return domain.CommentDTO{}, err
	}
	return domain.CommentDTO{
		ID:        comment.ID,
		CreatedAt: comment.CreatedAt,
		UpdatedAt: comment.UpdatedAt,
		Body:      comment.Body,
		Author:    profile,
	}, nil
}

func (s *Service) uniqueSlug(title string, exceptID uint) (string, error) {
	base := support.Slugify(title)
	slug := base
	for suffix := 0; ; suffix++ {
		if suffix > 0 {
			slug = support.WithSlugSuffix(base, suffix)
		}
		exists, err := s.repo.SlugExists(slug, exceptID)
		if err != nil {
			return "", err
		}
		if !exists {
			return slug, nil
		}
	}
}

func (s *Service) tokenForUser(userID uint) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UserID: userID})
	return token.SignedString([]byte(s.jwtSecret))
}

func nullableString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}
