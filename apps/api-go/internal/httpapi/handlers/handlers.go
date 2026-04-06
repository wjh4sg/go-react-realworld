package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/domain"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/httpapi/middleware"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/service"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/support"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(c *gin.Context) {
	var req struct {
		User service.RegisterInput `json:"user"`
	}
	if !bindJSON(c, &req) {
		return
	}
	result, err := h.service.Register(req.User)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *Handler) Login(c *gin.Context) {
	var req struct {
		User service.LoginInput `json:"user"`
	}
	if !bindJSON(c, &req) {
		return
	}
	result, err := h.service.Login(req.User)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) GetCurrentUser(c *gin.Context) {
	userID, _ := middleware.CurrentUserID(c)
	result, err := h.service.GetCurrentUser(userID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) UpdateUser(c *gin.Context) {
	var req struct {
		User service.UpdateUserInput `json:"user"`
	}
	if !bindJSON(c, &req) {
		return
	}
	userID, _ := middleware.CurrentUserID(c)
	result, err := h.service.UpdateUser(userID, req.User)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) GetProfile(c *gin.Context) {
	currentUID, _ := middleware.CurrentUserID(c)
	result, err := h.service.GetProfile(currentUID, c.Param("username"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) Follow(c *gin.Context) {
	currentUID, _ := middleware.CurrentUserID(c)
	result, err := h.service.Follow(currentUID, c.Param("username"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) Unfollow(c *gin.Context) {
	currentUID, _ := middleware.CurrentUserID(c)
	result, err := h.service.Unfollow(currentUID, c.Param("username"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) ListArticles(c *gin.Context) {
	currentUID, _ := middleware.CurrentUserID(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	result, err := h.service.ListArticles(domain.ArticleFilter{
		Tag:        c.Query("tag"),
		Author:     c.Query("author"),
		Favorited:  c.Query("favorited"),
		Limit:      limit,
		Offset:     offset,
		CurrentUID: currentUID,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) FeedArticles(c *gin.Context) {
	currentUID, _ := middleware.CurrentUserID(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	result, err := h.service.FeedArticles(currentUID, limit, offset)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) GetArticle(c *gin.Context) {
	currentUID, _ := middleware.CurrentUserID(c)
	result, err := h.service.GetArticle(currentUID, c.Param("slug"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) CreateArticle(c *gin.Context) {
	var req struct {
		Article service.CreateArticleInput `json:"article"`
	}
	if !bindJSON(c, &req) {
		return
	}
	currentUID, _ := middleware.CurrentUserID(c)
	result, err := h.service.CreateArticle(currentUID, req.Article)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *Handler) UpdateArticle(c *gin.Context) {
	var req struct {
		Article service.UpdateArticleInput `json:"article"`
	}
	if !bindJSON(c, &req) {
		return
	}
	currentUID, _ := middleware.CurrentUserID(c)
	result, err := h.service.UpdateArticle(currentUID, c.Param("slug"), req.Article)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) DeleteArticle(c *gin.Context) {
	currentUID, _ := middleware.CurrentUserID(c)
	if err := h.service.DeleteArticle(currentUID, c.Param("slug")); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) AddComment(c *gin.Context) {
	var req struct {
		Comment service.CreateCommentInput `json:"comment"`
	}
	if !bindJSON(c, &req) {
		return
	}
	currentUID, _ := middleware.CurrentUserID(c)
	result, err := h.service.CreateComment(currentUID, c.Param("slug"), req.Comment)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *Handler) ListComments(c *gin.Context) {
	currentUID, _ := middleware.CurrentUserID(c)
	result, err := h.service.ListComments(currentUID, c.Param("slug"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) DeleteComment(c *gin.Context) {
	currentUID, _ := middleware.CurrentUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, support.NewBodyError(404, "comment not found"))
		return
	}
	if err := h.service.DeleteComment(currentUID, c.Param("slug"), uint(id)); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) FavoriteArticle(c *gin.Context) {
	currentUID, _ := middleware.CurrentUserID(c)
	result, err := h.service.FavoriteArticle(currentUID, c.Param("slug"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) UnfavoriteArticle(c *gin.Context) {
	currentUID, _ := middleware.CurrentUserID(c)
	result, err := h.service.UnfavoriteArticle(currentUID, c.Param("slug"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) ListTags(c *gin.Context) {
	result, err := h.service.ListTags()
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func bindJSON(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		respondError(c, support.NewBodyError(http.StatusUnprocessableEntity, "invalid request body"))
		return false
	}
	return true
}

func respondError(c *gin.Context, err error) {
	var appErr *support.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Status, appErr.Body)
		return
	}

	c.JSON(http.StatusInternalServerError, domain.ErrorsEnvelope{
		Errors: map[string][]string{
			"body": {"internal server error"},
		},
	})
}
