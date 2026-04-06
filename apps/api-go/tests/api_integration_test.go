package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"testing"

	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/app"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/config"
	"github.com/stretchr/testify/require"
)

var iso8601WithFractionalSeconds = regexp.MustCompile(`^\d{4,}-[01]\d-[0-3]\dT[0-2]\d:[0-5]\d:[0-5]\d.\d+(?:[+-][0-2]\d:[0-5]\d|Z)$`)

func TestUserRegistrationLoginAndCurrentUser(t *testing.T) {
	server := newTestServer(t)

	registerBody := map[string]any{
		"user": map[string]any{
			"username": "alice",
			"email":    "alice@example.com",
			"password": "secret123",
		},
	}
	registerResp := server.request(t, http.MethodPost, "/api/users", registerBody, "")
	require.Equal(t, http.StatusCreated, registerResp.Code)

	var registered struct {
		User map[string]any `json:"user"`
	}
	decodeJSON(t, registerResp.Body, &registered)
	require.Equal(t, "alice@example.com", registered.User["email"])
	require.NotEmpty(t, registered.User["token"])

	loginResp := server.request(t, http.MethodPost, "/api/users/login", map[string]any{
		"user": map[string]any{
			"email":    "alice@example.com",
			"password": "secret123",
		},
	}, "")
	require.Equal(t, http.StatusOK, loginResp.Code)

	var loggedIn struct {
		User struct {
			Token    string `json:"token"`
			Username string `json:"username"`
		} `json:"user"`
	}
	decodeJSON(t, loginResp.Body, &loggedIn)
	require.Equal(t, "alice", loggedIn.User.Username)

	currentUserResp := server.request(t, http.MethodGet, "/api/user", nil, loggedIn.User.Token)
	require.Equal(t, http.StatusOK, currentUserResp.Code)

	var currentUser struct {
		User struct {
			Email    string `json:"email"`
			Username string `json:"username"`
		} `json:"user"`
	}
	decodeJSON(t, currentUserResp.Body, &currentUser)
	require.Equal(t, "alice@example.com", currentUser.User.Email)
}

func TestArticlesProfilesCommentsAndTagsFlow(t *testing.T) {
	server := newTestServer(t)

	aliceToken := registerUser(t, server, "alice", "alice@example.com", "secret123")
	bobToken := registerUser(t, server, "bob", "bob@example.com", "secret123")

	createArticleResp := server.request(t, http.MethodPost, "/api/articles", map[string]any{
		"article": map[string]any{
			"title":       "How to train your dragon",
			"description": "Ever wonder how?",
			"body":        "Very carefully.",
			"tagList":     []string{"dragons", "training"},
		},
	}, aliceToken)
	require.Equal(t, http.StatusCreated, createArticleResp.Code)

	var createdArticle struct {
		Article struct {
			Slug string `json:"slug"`
			Body string `json:"body"`
		} `json:"article"`
	}
	decodeJSON(t, createArticleResp.Body, &createdArticle)
	require.Equal(t, "Very carefully.", createdArticle.Article.Body)
	require.NotEmpty(t, createdArticle.Article.Slug)

	listResp := server.request(t, http.MethodGet, "/api/articles", nil, "")
	require.Equal(t, http.StatusOK, listResp.Code)

	var listPayload struct {
		Articles []map[string]any `json:"articles"`
	}
	decodeJSON(t, listResp.Body, &listPayload)
	require.Len(t, listPayload.Articles, 1)
	_, hasBody := listPayload.Articles[0]["body"]
	require.False(t, hasBody, "article previews should not include body")

	getArticleResp := server.request(t, http.MethodGet, "/api/articles/"+createdArticle.Article.Slug, nil, "")
	require.Equal(t, http.StatusOK, getArticleResp.Code)

	profileResp := server.request(t, http.MethodPost, "/api/profiles/alice/follow", nil, bobToken)
	require.Equal(t, http.StatusOK, profileResp.Code)

	feedResp := server.request(t, http.MethodGet, "/api/articles/feed", nil, bobToken)
	require.Equal(t, http.StatusOK, feedResp.Code)

	commentResp := server.request(t, http.MethodPost, "/api/articles/"+createdArticle.Article.Slug+"/comments", map[string]any{
		"comment": map[string]any{
			"body": "Nice article",
		},
	}, bobToken)
	require.Equal(t, http.StatusCreated, commentResp.Code)

	var commentPayload struct {
		Comment struct {
			ID int `json:"id"`
		} `json:"comment"`
	}
	decodeJSON(t, commentResp.Body, &commentPayload)
	require.NotZero(t, commentPayload.Comment.ID)

	favoriteResp := server.request(t, http.MethodPost, "/api/articles/"+createdArticle.Article.Slug+"/favorite", nil, bobToken)
	require.Equal(t, http.StatusOK, favoriteResp.Code)

	tagsResp := server.request(t, http.MethodGet, "/api/tags", nil, "")
	require.Equal(t, http.StatusOK, tagsResp.Code)

	var tagsPayload struct {
		Tags []string `json:"tags"`
	}
	decodeJSON(t, tagsResp.Body, &tagsPayload)
	require.ElementsMatch(t, []string{"dragons", "training"}, tagsPayload.Tags)

	deleteCommentResp := server.request(t, http.MethodDelete, "/api/articles/"+createdArticle.Article.Slug+"/comments/1", nil, bobToken)
	require.Equal(t, http.StatusNoContent, deleteCommentResp.Code)

	unfavoriteResp := server.request(t, http.MethodDelete, "/api/articles/"+createdArticle.Article.Slug+"/favorite", nil, bobToken)
	require.Equal(t, http.StatusOK, unfavoriteResp.Code)

	updateArticleResp := server.request(t, http.MethodPut, "/api/articles/"+createdArticle.Article.Slug, map[string]any{
		"article": map[string]any{
			"title": "How to train your dragon again",
		},
	}, aliceToken)
	require.Equal(t, http.StatusOK, updateArticleResp.Code)

	var updatedArticle struct {
		Article struct {
			Slug string `json:"slug"`
		} `json:"article"`
	}
	decodeJSON(t, updateArticleResp.Body, &updatedArticle)

	deleteArticleResp := server.request(t, http.MethodDelete, "/api/articles/"+updatedArticle.Article.Slug, nil, aliceToken)
	require.Equal(t, http.StatusNoContent, deleteArticleResp.Code)
}

func TestValidationAndAuthorizationErrors(t *testing.T) {
	server := newTestServer(t)

	unauthorizedResp := server.request(t, http.MethodGet, "/api/user", nil, "")
	require.Equal(t, http.StatusUnauthorized, unauthorizedResp.Code)

	invalidRegistration := server.request(t, http.MethodPost, "/api/users", map[string]any{
		"user": map[string]any{
			"username": "",
			"email":    "",
			"password": "",
		},
	}, "")
	require.Equal(t, http.StatusUnprocessableEntity, invalidRegistration.Code)

	token := registerUser(t, server, "alice", "alice@example.com", "secret123")
	createArticleResp := server.request(t, http.MethodPost, "/api/articles", map[string]any{
		"article": map[string]any{
			"title":       "Forbidden Article",
			"description": "Demo",
			"body":        "Demo Body",
		},
	}, token)
	require.Equal(t, http.StatusCreated, createArticleResp.Code)

	otherToken := registerUser(t, server, "bob", "bob@example.com", "secret123")
	forbiddenDelete := server.request(t, http.MethodDelete, "/api/articles/forbidden-article", nil, otherToken)
	require.Equal(t, http.StatusForbidden, forbiddenDelete.Code)

	notFound := server.request(t, http.MethodGet, "/api/articles/does-not-exist", nil, "")
	require.Equal(t, http.StatusNotFound, notFound.Code)
}

func TestArticleListReturnsCompletePreviewData(t *testing.T) {
	server := newTestServer(t)

	token := registerUser(t, server, "alice", "alice@example.com", "secret123")
	createArticleResp := server.request(t, http.MethodPost, "/api/articles", map[string]any{
		"article": map[string]any{
			"title":       "How to train your dragon",
			"description": "Ever wonder how?",
			"body":        "Very carefully.",
			"tagList":     []string{"training", "dragons"},
		},
	}, token)
	require.Equal(t, http.StatusCreated, createArticleResp.Code)

	listResp := server.request(t, http.MethodGet, "/api/articles", nil, "")
	require.Equal(t, http.StatusOK, listResp.Code)

	var payload struct {
		Articles []struct {
			Slug        string   `json:"slug"`
			Title       string   `json:"title"`
			Description string   `json:"description"`
			CreatedAt   string   `json:"createdAt"`
			UpdatedAt   string   `json:"updatedAt"`
			TagList     []string `json:"tagList"`
			Author      struct {
				Username string `json:"username"`
			} `json:"author"`
		} `json:"articles"`
	}
	decodeJSON(t, listResp.Body, &payload)
	require.Len(t, payload.Articles, 1)
	require.Equal(t, "how-to-train-your-dragon", payload.Articles[0].Slug)
	require.Equal(t, "How to train your dragon", payload.Articles[0].Title)
	require.Equal(t, "Ever wonder how?", payload.Articles[0].Description)
	require.Equal(t, "alice", payload.Articles[0].Author.Username)
	require.Regexp(t, iso8601WithFractionalSeconds, payload.Articles[0].CreatedAt)
	require.Regexp(t, iso8601WithFractionalSeconds, payload.Articles[0].UpdatedAt)
}

func TestTagFilteredArticlesReturnAlphabetizedTagLists(t *testing.T) {
	server := newTestServer(t)

	token := registerUser(t, server, "alice", "alice@example.com", "secret123")
	createArticleResp := server.request(t, http.MethodPost, "/api/articles", map[string]any{
		"article": map[string]any{
			"title":       "How to train your dragon",
			"description": "Ever wonder how?",
			"body":        "Very carefully.",
			"tagList":     []string{"training", "dragons"},
		},
	}, token)
	require.Equal(t, http.StatusCreated, createArticleResp.Code)

	listResp := server.request(t, http.MethodGet, "/api/articles?tag=dragons", nil, "")
	require.Equal(t, http.StatusOK, listResp.Code)

	var payload struct {
		Articles []struct {
			TagList []string `json:"tagList"`
		} `json:"articles"`
	}
	decodeJSON(t, listResp.Body, &payload)
	require.Len(t, payload.Articles, 1)
	require.Equal(t, []string{"dragons", "training"}, payload.Articles[0].TagList)
}

type testServer struct {
	router http.Handler
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()

	cfg := config.Config{
		AppEnv:            "test",
		DatabaseURL:       "file:" + url.QueryEscape(t.Name()) + "?mode=memory&cache=shared",
		JWTSecret:         "test-secret",
		CORSAllowedOrigin: "http://localhost:5173",
		UseSQLite:         true,
	}

	router, err := app.New(cfg)
	require.NoError(t, err)

	return &testServer{router: router}
}

func (s *testServer) request(t *testing.T, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewBuffer(payload)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Token "+token)
	}

	recorder := httptest.NewRecorder()
	s.router.ServeHTTP(recorder, req)
	return recorder
}

func registerUser(t *testing.T, server *testServer, username, email, password string) string {
	t.Helper()

	resp := server.request(t, http.MethodPost, "/api/users", map[string]any{
		"user": map[string]any{
			"username": username,
			"email":    email,
			"password": password,
		},
	}, "")
	require.Equal(t, http.StatusCreated, resp.Code)

	var payload struct {
		User struct {
			Token string `json:"token"`
		} `json:"user"`
	}
	decodeJSON(t, resp.Body, &payload)
	return payload.User.Token
}

func decodeJSON(t *testing.T, body *bytes.Buffer, target any) {
	t.Helper()

	err := json.NewDecoder(body).Decode(target)
	require.NoError(t, err)
}
