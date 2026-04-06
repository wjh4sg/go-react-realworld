package repository

import (
	"errors"
	"strings"

	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) DB() *gorm.DB {
	return s.db
}

func (s *Store) CreateUser(user *domain.User) error {
	return s.db.Create(user).Error
}

func (s *Store) UpdateUser(user *domain.User) error {
	return s.db.Save(user).Error
}

func (s *Store) GetUserByEmail(email string) (*domain.User, error) {
	var user domain.User
	err := s.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *Store) GetUserByUsername(username string) (*domain.User, error) {
	var user domain.User
	err := s.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *Store) GetUserByID(id uint) (*domain.User, error) {
	var user domain.User
	err := s.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *Store) UserExistsByEmail(email string, exceptID uint) (bool, error) {
	query := s.db.Model(&domain.User{}).Where("email = ?", email)
	if exceptID != 0 {
		query = query.Where("id <> ?", exceptID)
	}
	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

func (s *Store) UserExistsByUsername(username string, exceptID uint) (bool, error) {
	query := s.db.Model(&domain.User{}).Where("username = ?", username)
	if exceptID != 0 {
		query = query.Where("id <> ?", exceptID)
	}
	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

func (s *Store) IsFollowing(followerID, followedID uint) (bool, error) {
	if followerID == 0 {
		return false, nil
	}
	var count int64
	err := s.db.Model(&domain.Follow{}).
		Where("follower_id = ? AND followed_id = ?", followerID, followedID).
		Count(&count).Error
	return count > 0, err
}

func (s *Store) Follow(followerID, followedID uint) error {
	if followerID == followedID {
		return nil
	}
	return s.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&domain.Follow{
		FollowerID: followerID,
		FollowedID: followedID,
	}).Error
}

func (s *Store) Unfollow(followerID, followedID uint) error {
	return s.db.Where("follower_id = ? AND followed_id = ?", followerID, followedID).
		Delete(&domain.Follow{}).Error
}

func (s *Store) CreateArticle(article *domain.Article, tagNames []string) error {
	article.Tags = nil
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(article).Error; err != nil {
			return err
		}
		return s.replaceTags(tx, article, tagNames)
	})
}

func (s *Store) UpdateArticle(article *domain.Article, tagNames []string, replaceTags bool) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(article).Error; err != nil {
			return err
		}
		if replaceTags {
			return s.replaceTags(tx, article, tagNames)
		}
		return nil
	})
}

func (s *Store) DeleteArticle(articleID uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("article_id = ?", articleID).Delete(&domain.ArticleTag{}).Error; err != nil {
			return err
		}
		if err := tx.Where("article_id = ?", articleID).Delete(&domain.Favorite{}).Error; err != nil {
			return err
		}
		if err := tx.Where("article_id = ?", articleID).Delete(&domain.Comment{}).Error; err != nil {
			return err
		}
		return tx.Delete(&domain.Article{}, articleID).Error
	})
}

func (s *Store) GetArticleBySlug(slug string) (*domain.Article, error) {
	var article domain.Article
	err := s.db.Preload("Author").Preload("Tags", orderedTags).
		Where("slug = ?", slug).
		First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (s *Store) FindArticlePreviews(filter domain.ArticleFilter) ([]domain.Article, int64, error) {
	var (
		articles []domain.Article
		count    int64
	)

	query := s.db.Model(&domain.Article{}).
		Joins("JOIN users authors ON authors.id = articles.author_id")

	if filter.Tag != "" {
		query = query.Joins("JOIN article_tags ON article_tags.article_id = articles.id").
			Joins("JOIN tags ON tags.id = article_tags.tag_id").
			Where("tags.name = ?", filter.Tag)
	}

	if filter.Author != "" {
		query = query.Where("authors.username = ?", filter.Author)
	}

	if filter.Favorited != "" {
		query = query.Joins("JOIN favorites ON favorites.article_id = articles.id").
			Joins("JOIN users favoriters ON favoriters.id = favorites.user_id").
			Where("favoriters.username = ?", filter.Favorited)
	}

	if err := query.Distinct("articles.id").Count(&count).Error; err != nil {
		return nil, 0, err
	}

	err := s.db.Model(&domain.Article{}).
		Preload("Author").
		Preload("Tags", orderedTags).
		Scopes(applyArticleFilters(filter)).
		Distinct("articles.*").
		Order("articles.created_at DESC").
		Limit(filter.Limit).Offset(filter.Offset).
		Find(&articles).Error
	if err != nil {
		return nil, 0, err
	}

	return articles, count, nil
}

func (s *Store) FindFeedArticles(userID uint, limit, offset int) ([]domain.Article, int64, error) {
	var (
		articles []domain.Article
		count    int64
	)

	base := s.db.Model(&domain.Article{}).
		Joins("JOIN follows ON follows.followed_id = articles.author_id").
		Where("follows.follower_id = ?", userID)

	if err := base.Distinct("articles.id").Count(&count).Error; err != nil {
		return nil, 0, err
	}

	err := s.db.Model(&domain.Article{}).
		Preload("Author").
		Preload("Tags", orderedTags).
		Joins("JOIN follows ON follows.followed_id = articles.author_id").
		Where("follows.follower_id = ?", userID).
		Order("articles.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&articles).Error
	if err != nil {
		return nil, 0, err
	}

	return articles, count, nil
}

func applyArticleFilters(filter domain.ArticleFilter) func(*gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		if filter.Tag != "" {
			tx = tx.Joins("JOIN article_tags ON article_tags.article_id = articles.id").
				Joins("JOIN tags ON tags.id = article_tags.tag_id").
				Where("tags.name = ?", filter.Tag)
		}
		if filter.Author != "" {
			tx = tx.Joins("JOIN users authors ON authors.id = articles.author_id").
				Where("authors.username = ?", filter.Author)
		}
		if filter.Favorited != "" {
			tx = tx.Joins("JOIN favorites ON favorites.article_id = articles.id").
				Joins("JOIN users favoriters ON favoriters.id = favorites.user_id").
				Where("favoriters.username = ?", filter.Favorited)
		}
		return tx
	}
}

func (s *Store) FavoriteArticle(userID, articleID uint) error {
	return s.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&domain.Favorite{
		UserID:    userID,
		ArticleID: articleID,
	}).Error
}

func (s *Store) UnfavoriteArticle(userID, articleID uint) error {
	return s.db.Where("user_id = ? AND article_id = ?", userID, articleID).
		Delete(&domain.Favorite{}).Error
}

func (s *Store) IsFavorited(userID, articleID uint) (bool, error) {
	if userID == 0 {
		return false, nil
	}
	var count int64
	err := s.db.Model(&domain.Favorite{}).
		Where("user_id = ? AND article_id = ?", userID, articleID).
		Count(&count).Error
	return count > 0, err
}

func (s *Store) FavoritesCount(articleID uint) (int64, error) {
	var count int64
	err := s.db.Model(&domain.Favorite{}).
		Where("article_id = ?", articleID).
		Count(&count).Error
	return count, err
}

func (s *Store) CreateComment(comment *domain.Comment) error {
	return s.db.Create(comment).Error
}

func (s *Store) GetCommentByID(id uint) (*domain.Comment, error) {
	var comment domain.Comment
	err := s.db.Preload("Author").First(&comment, id).Error
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

func (s *Store) GetCommentsByArticle(articleID uint) ([]domain.Comment, error) {
	var comments []domain.Comment
	err := s.db.Preload("Author").
		Where("article_id = ?", articleID).
		Order("created_at ASC").
		Find(&comments).Error
	return comments, err
}

func (s *Store) DeleteComment(id uint) error {
	return s.db.Delete(&domain.Comment{}, id).Error
}

func (s *Store) GetTags() ([]domain.Tag, error) {
	var tags []domain.Tag
	err := s.db.Order("name ASC").Find(&tags).Error
	return tags, err
}

func (s *Store) SlugExists(slug string, exceptID uint) (bool, error) {
	query := s.db.Model(&domain.Article{}).Where("slug = ?", slug)
	if exceptID != 0 {
		query = query.Where("id <> ?", exceptID)
	}
	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

func (s *Store) replaceTags(tx *gorm.DB, article *domain.Article, tagNames []string) error {
	normalized := make([]string, 0, len(tagNames))
	seen := map[string]struct{}{}
	for _, tag := range tagNames {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		if _, ok := seen[tag]; ok {
			continue
		}
		seen[tag] = struct{}{}
		normalized = append(normalized, tag)
	}

	if err := tx.Where("article_id = ?", article.ID).Delete(&domain.ArticleTag{}).Error; err != nil {
		return err
	}

	for _, name := range normalized {
		tag := domain.Tag{Name: name}
		if err := tx.Where(domain.Tag{Name: name}).FirstOrCreate(&tag).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&domain.ArticleTag{
			ArticleID: article.ID,
			TagID:     tag.ID,
		}).Error; err != nil {
			return err
		}
	}

	var refreshed domain.Article
	if err := tx.Preload("Tags", orderedTags).First(&refreshed, article.ID).Error; err != nil {
		return err
	}
	article.Tags = refreshed.Tags
	return nil
}

func orderedTags(tx *gorm.DB) *gorm.DB {
	return tx.Order("tags.name ASC")
}

func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
