package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jamesfulreader/bloggo/internal/db/sqlc"
	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	m.Run()
}

type MockQueries struct {
	ListPostsFunc         func(ctx context.Context) ([]sqlc.Post, error)
	GetPostFunc           func(ctx context.Context, id int32) (sqlc.Post, error)
	CreatePostFunc        func(ctx context.Context, params sqlc.CreatePostParams) (sqlc.Post, error)
	UpdatePostFunc        func(ctx context.Context, params sqlc.UpdatePostParams) (sqlc.Post, error)
	UpdatePostPartialFunc func(ctx context.Context, params sqlc.UpdatePostPartialParams) (sqlc.Post, error)
	DeletePostFunc        func(ctx context.Context, id int32) error
}

func (m *MockQueries) ListPosts(ctx context.Context) ([]sqlc.Post, error) {
	return m.ListPostsFunc(ctx)
}

func (m *MockQueries) GetPost(ctx context.Context, id int32) (sqlc.Post, error) {
	return m.GetPostFunc(ctx, id)
}

func (m *MockQueries) CreatePost(ctx context.Context, params sqlc.CreatePostParams) (sqlc.Post, error) {
	return m.CreatePostFunc(ctx, params)
}

func (m *MockQueries) UpdatePost(ctx context.Context, params sqlc.UpdatePostParams) (sqlc.Post, error) {
	return m.UpdatePostFunc(ctx, params)
}

func (m *MockQueries) UpdatePostPartial(ctx context.Context, params sqlc.UpdatePostPartialParams) (sqlc.Post, error) {
	return m.UpdatePostPartialFunc(ctx, params)
}

func (m *MockQueries) DeletePost(ctx context.Context, id int32) error {
	return m.DeletePostFunc(ctx, id)
}

func setupTestRouter(mock *MockQueries) *gin.Engine {
	router := gin.New()
	handler := NewPostHandler(mock)
	router.GET("/posts", handler.ListPosts)
	router.GET("/posts/:id", handler.GetPost)
	router.POST("/posts", handler.CreatePost)
	router.PUT("/posts/:id", handler.UpdatePost)
	router.PATCH("/posts/:id", handler.UpdatePostPartial)
	router.DELETE("/posts/:id", handler.DeletePost)
	return router
}

func TestListPosts(t *testing.T) {
	mock := &MockQueries{
		ListPostsFunc: func(ctx context.Context) ([]sqlc.Post, error) {
			return []sqlc.Post{
				{ID: 1, Title: "Title 1", Content: "Content 1", CreatedAt: time.Now(), UpdatedAt: time.Now()},
				{ID: 2, Title: "Title 2", Content: "Content 2", CreatedAt: time.Now(), UpdatedAt: time.Now()},
			}, nil
		},
	}

	router := setupTestRouter(mock)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/posts", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var posts []sqlc.Post
	err := json.Unmarshal(w.Body.Bytes(), &posts)
	assert.NoError(t, err)
	assert.Len(t, posts, 2)
}

func TestListPosts_Error(t *testing.T) {
	mock := &MockQueries{
		ListPostsFunc: func(ctx context.Context) ([]sqlc.Post, error) {
			return nil, sql.ErrConnDone
		},
	}

	router := setupTestRouter(mock)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/posts", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "handler list posts")
}

func TestGetPost(t *testing.T) {
	mock := &MockQueries{
		GetPostFunc: func(ctx context.Context, id int32) (sqlc.Post, error) {
			return sqlc.Post{ID: 1, Title: "Title", Content: "Content", CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
		},
	}

	router := setupTestRouter(mock)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/posts/1", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetPost_InvalidID(t *testing.T) {
	mock := &MockQueries{}

	router := setupTestRouter(mock)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/posts/abc", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "handler get post")
}

func TestGetPost_NotFound(t *testing.T) {
	mock := &MockQueries{
		GetPostFunc: func(ctx context.Context, id int32) (sqlc.Post, error) {
			return sqlc.Post{}, sql.ErrNoRows
		},
	}

	router := setupTestRouter(mock)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/posts/999", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestCreatePost(t *testing.T) {
	mock := &MockQueries{
		CreatePostFunc: func(ctx context.Context, params sqlc.CreatePostParams) (sqlc.Post, error) {
			return sqlc.Post{ID: 1, Title: params.Title, Content: params.Content, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
		},
	}

	router := setupTestRouter(mock)
	body := `{"title":"New Post","content":"New Content"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/posts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "New Post")
}

func TestCreatePost_InvalidBody(t *testing.T) {
	mock := &MockQueries{}

	router := setupTestRouter(mock)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/posts", strings.NewReader("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreatePost_MissingFields(t *testing.T) {
	mock := &MockQueries{}

	router := setupTestRouter(mock)
	body := `{"title":"Missing Content"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/posts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdatePost(t *testing.T) {
	mock := &MockQueries{
		UpdatePostFunc: func(ctx context.Context, params sqlc.UpdatePostParams) (sqlc.Post, error) {
			return sqlc.Post{ID: params.ID, Title: params.Title, Content: params.Content, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
		},
	}

	router := setupTestRouter(mock)
	body := `{"title":"Updated Title","content":"Updated Content"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/posts/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Updated Title")
}

func TestUpdatePost_InvalidID(t *testing.T) {
	mock := &MockQueries{}

	router := setupTestRouter(mock)
	body := `{"title":"Updated","content":"Content"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/posts/abc", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdatePost_NotFound(t *testing.T) {
	mock := &MockQueries{
		UpdatePostFunc: func(ctx context.Context, params sqlc.UpdatePostParams) (sqlc.Post, error) {
			return sqlc.Post{}, sql.ErrNoRows
		},
	}

	router := setupTestRouter(mock)
	body := `{"title":"Updated","content":"Content"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/posts/999", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdatePostPartial(t *testing.T) {
	mock := &MockQueries{
		UpdatePostPartialFunc: func(ctx context.Context, params sqlc.UpdatePostPartialParams) (sqlc.Post, error) {
			return sqlc.Post{ID: params.ID, Title: params.Title, Content: params.Content, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
		},
	}

	router := setupTestRouter(mock)
	body := `{"title":"Partial Update"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PATCH", "/posts/1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Partial Update")
}

func TestUpdatePostPartial_InvalidID(t *testing.T) {
	mock := &MockQueries{}

	router := setupTestRouter(mock)
	body := `{"title":"Test"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PATCH", "/posts/abc", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdatePostPartial_NotFound(t *testing.T) {
	mock := &MockQueries{
		UpdatePostPartialFunc: func(ctx context.Context, params sqlc.UpdatePostPartialParams) (sqlc.Post, error) {
			return sqlc.Post{}, sql.ErrNoRows
		},
	}

	router := setupTestRouter(mock)
	body := `{"title":"Test"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PATCH", "/posts/999", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestDeletePost(t *testing.T) {
	mock := &MockQueries{
		DeletePostFunc: func(ctx context.Context, id int32) error {
			return nil
		},
	}

	router := setupTestRouter(mock)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/posts/1", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestDeletePost_InvalidID(t *testing.T) {
	mock := &MockQueries{}

	router := setupTestRouter(mock)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/posts/abc", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDeletePost_Error(t *testing.T) {
	mock := &MockQueries{
		DeletePostFunc: func(ctx context.Context, id int32) error {
			return sql.ErrConnDone
		},
	}

	router := setupTestRouter(mock)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/posts/1", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
