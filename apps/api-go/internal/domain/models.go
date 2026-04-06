package domain

import "time"

const DefaultUserImage = "https://api.realworld.io/images/smiley-cyrus.jpeg"

type User struct {
	ID           uint      `gorm:"primaryKey"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	Email        string    `gorm:"uniqueIndex;not null"`
	Username     string    `gorm:"uniqueIndex;not null"`
	PasswordHash string    `gorm:"column:password;not null"`
	Bio          string
	Image        string
}

func (User) TableName() string {
	return "users"
}

type Article struct {
	ID          uint      `gorm:"primaryKey"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Slug        string    `gorm:"uniqueIndex;not null"`
	Title       string    `gorm:"not null"`
	Description string    `gorm:"not null"`
	Body        string    `gorm:"not null"`
	AuthorID    uint      `gorm:"index;not null"`
	Author      User      `gorm:"foreignKey:AuthorID"`
	Tags        []Tag     `gorm:"many2many:article_tags;"`
}

func (Article) TableName() string {
	return "articles"
}

type Tag struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"uniqueIndex;not null"`
}

func (Tag) TableName() string {
	return "tags"
}

type Comment struct {
	ID        uint      `gorm:"primaryKey"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Body      string    `gorm:"not null"`
	ArticleID uint      `gorm:"index;not null"`
	Article   Article   `gorm:"foreignKey:ArticleID"`
	AuthorID  uint      `gorm:"index;not null"`
	Author    User      `gorm:"foreignKey:AuthorID"`
}

func (Comment) TableName() string {
	return "comments"
}

type Follow struct {
	FollowerID uint `gorm:"primaryKey"`
	FollowedID uint `gorm:"primaryKey"`
}

func (Follow) TableName() string {
	return "follows"
}

type Favorite struct {
	UserID    uint `gorm:"primaryKey"`
	ArticleID uint `gorm:"primaryKey"`
}

func (Favorite) TableName() string {
	return "favorites"
}

type ArticleTag struct {
	ArticleID uint `gorm:"primaryKey"`
	TagID     uint `gorm:"primaryKey"`
}

func (ArticleTag) TableName() string {
	return "article_tags"
}

type ArticleFilter struct {
	Tag        string
	Author     string
	Favorited  string
	Limit      int
	Offset     int
	CurrentUID uint
}

type ProfileDTO struct {
	Username  string  `json:"username"`
	Bio       string  `json:"bio"`
	Image     *string `json:"image"`
	Following bool    `json:"following"`
}

type UserDTO struct {
	Email    string  `json:"email"`
	Token    string  `json:"token"`
	Username string  `json:"username"`
	Bio      string  `json:"bio"`
	Image    *string `json:"image"`
}

type ArticleDTO struct {
	Slug           string     `json:"slug"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Body           *string    `json:"body,omitempty"`
	TagList        []string   `json:"tagList"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	Favorited      bool       `json:"favorited"`
	FavoritesCount int64      `json:"favoritesCount"`
	Author         ProfileDTO `json:"author"`
}

type CommentDTO struct {
	ID        uint       `json:"id"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	Body      string     `json:"body"`
	Author    ProfileDTO `json:"author"`
}

type UserEnvelope struct {
	User UserDTO `json:"user"`
}

type ProfileEnvelope struct {
	Profile ProfileDTO `json:"profile"`
}

type ArticleEnvelope struct {
	Article ArticleDTO `json:"article"`
}

type ArticlesEnvelope struct {
	Articles      []ArticleDTO `json:"articles"`
	ArticlesCount int64        `json:"articlesCount"`
}

type CommentEnvelope struct {
	Comment CommentDTO `json:"comment"`
}

type CommentsEnvelope struct {
	Comments []CommentDTO `json:"comments"`
}

type TagsEnvelope struct {
	Tags []string `json:"tags"`
}

type ErrorsEnvelope struct {
	Errors map[string][]string `json:"errors"`
}
