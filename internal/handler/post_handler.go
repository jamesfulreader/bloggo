package handler

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jamesfulreader/bloggo/internal/db/sqlc"
	"github.com/jamesfulreader/bloggo/internal/templates/pages"
)

// CreatePostRequest defines the expected JSON body for creating a post
type CreatePostRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

// UpdatePostPartial define JSON that allows for nil values
type UpdatePostPartial struct {
	Title   *string `json:"title"`
	Content *string `json:"content"`
}

// PostHandler handles HTTP requests for blog posts.
// It holds a reference to the database queries.
type PostHandler struct {
	queries Querier
}

// Querier defines the interface for database operations needed by PostHandler
type Querier interface {
	ListPosts(ctx context.Context) ([]sqlc.Post, error)
	GetPost(ctx context.Context, id int32) (sqlc.Post, error)
	CreatePost(ctx context.Context, params sqlc.CreatePostParams) (sqlc.Post, error)
	UpdatePost(ctx context.Context, params sqlc.UpdatePostParams) (sqlc.Post, error)
	UpdatePostPartial(ctx context.Context, params sqlc.UpdatePostPartialParams) (sqlc.Post, error)
	DeletePost(ctx context.Context, id int32) error
}

// NewPostHandler creates a new PostHandler with the provided database queries.
func NewPostHandler(queries Querier) *PostHandler {
	return &PostHandler{queries: queries}
}

// ListPosts returns a list of all blog posts
func (h *PostHandler) ListPosts(c *gin.Context) {
	ctx := c.Request.Context()
	posts, err := h.queries.ListPosts(ctx)
	if err != nil {
		// Wrapping the error provides more context for debugging
		err = fmt.Errorf("handler list posts: %w", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, posts)
}

// GetPost return one post based on ID
func (h *PostHandler) GetPost(c *gin.Context) {
	idStr := c.Param("id")
	ctx := c.Request.Context()

	// When UUID is implemented this will be removed
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		err = fmt.Errorf("handler get post (invalid id): %w", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	post, err := h.queries.GetPost(ctx, int32(id))
	if err != nil {
		err = fmt.Errorf("handler get post (not found): %w", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}
	c.JSON(http.StatusOK, post)
}

// CreatePost handles the creation of a new blog post
func (h *PostHandler) CreatePost(c *gin.Context) {
	var req CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err = fmt.Errorf("handler create post (binding): %w", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	post, err := h.queries.CreatePost(ctx, sqlc.CreatePostParams{
		Title:   req.Title,
		Content: req.Content,
	})
	if err != nil {
		err = fmt.Errorf("handler create post (db): %w", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create post"})
		return
	}

	c.JSON(http.StatusCreated, post)
}

// UpdatePost handles the updating of an existing blog post
func (h *PostHandler) UpdatePost(c *gin.Context) {
	idStr := c.Param("id")
	ctx := c.Request.Context()
	var req CreatePostRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		err = fmt.Errorf("handler update post (binding): %w", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		err = fmt.Errorf("handler update post (invalid id): %w", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post, err := h.queries.UpdatePost(ctx, sqlc.UpdatePostParams{
		ID:      int32(id),
		Title:   req.Title,
		Content: req.Content,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = fmt.Errorf("handler update post (not found): %w", err)
			c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
			return
		}
		err = fmt.Errorf("handler update post (db): %w", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update post"})
		return
	}
	c.JSON(http.StatusOK, post)
}

// UpdatePostPartial patch an existing post
func (h *PostHandler) UpdatePostPartial(c *gin.Context) {
	idStr := c.Param("id")
	ctx := c.Request.Context()
	var req UpdatePostPartial

	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		err = fmt.Errorf("handler update post (invalid id): %w", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		err = fmt.Errorf("handler partial update (binding): %w", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// We need to provide values to SQLC.
	// If the request didn't provide a title/content, we pass empty strings.
	// Note: For COALESCE to work properly with empty values vs NULLs,
	// usually we'd use sql.NullString, but let's keep it simple for now.
	titleVal := ""
	if req.Title != nil {
		titleVal = *req.Title
	}

	contentVal := ""
	if req.Content != nil {
		contentVal = *req.Content
	}

	post, err := h.queries.UpdatePostPartial(ctx, sqlc.UpdatePostPartialParams{
		ID:      int32(id),
		Title:   titleVal,
		Content: contentVal,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = fmt.Errorf("handler partial update (not found): %w", err)
			c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
			return
		}
		err = fmt.Errorf("handler partial update (db): %w", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update post"})
		return
	}

	c.JSON(http.StatusOK, post)
}

// DeletePost handles the deletion of a blog post by ID
func (h *PostHandler) DeletePost(c *gin.Context) {
	idStr := c.Param("id")
	ctx := c.Request.Context()

	// When UUID is implemented this will be removed
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		err = fmt.Errorf("handler delete post (invalid id): %w", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// When UUID is used don't convert to int32
	if err := h.queries.DeletePost(ctx, int32(id)); err != nil {
		err = fmt.Errorf("handler delete post (db): %w", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete post"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// convertPostsToPostItems converts DB Post models to Templ PostItem models
func convertPostsToPostItems(posts []sqlc.Post) []pages.PostItem {
	result := make([]pages.PostItem, len(posts))
	for i, post := range posts {
		result[i] = pages.PostItem{
			ID:        int64(post.ID),
			Title:     post.Title,
			Author:    "Anonymous", // TODO: add SQL query to fetch author username
			CreatedAt: post.CreatedAt,
			Content:   post.Content,
		}
	}
	return result
}

func convertPostToPostDetail(post sqlc.Post) pages.PostDetailData {
	return pages.PostDetailData{
		ID:        int64(post.ID),
		Title:     post.Title,
		Author:    "Anonymous", // TODO: add SQL query to fetch author username
		CreatedAt: post.CreatedAt,
		Content:   post.Content,
	}
}

func (h *PostHandler) ListPostsHTML(c *gin.Context) {
	ctx := c.Request.Context()
	posts, err := h.queries.ListPosts(ctx)
	if err != nil {
		// Wrapping the error provides more context for debugging
		err = fmt.Errorf("handler list posts HTML: %w", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	data := pages.PostListData{
		Posts: convertPostsToPostItems(posts),
	}

	var buf bytes.Buffer
	err = pages.PostListPage(data).Render(ctx, &buf)
	if err != nil {
		err = fmt.Errorf("handler list posts HTML render: %w", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	html := buf.String()

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

func (h *PostHandler) GetPostHTML(c *gin.Context) {
	idStr := c.Param("id")
	ctx := c.Request.Context()

	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		err = fmt.Errorf("handler get post HTML (invalid id): %w", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post, err := h.queries.GetPost(ctx, int32(id))
	if err != nil {
		err = fmt.Errorf("handler get post HTML (not found): %w", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	data := convertPostToPostDetail(post)

	var buf bytes.Buffer
	err = pages.PostDetailPage(data).Render(ctx, &buf)
	if err != nil {
		err = fmt.Errorf("handler get post HTML render: %w", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", buf.Bytes())
}
