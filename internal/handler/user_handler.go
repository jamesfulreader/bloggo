package handler

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jamesfulreader/bloggo/internal/db/sqlc"
	"github.com/jamesfulreader/bloggo/internal/middleware"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	Username string `json:"username" binding:"required, min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type AuthResponse struct {
	User  UserResponse `json:"user"`
	Token string       `json:"token"`
}

type UserHandler struct {
	queries   *sqlc.Queries
	jwtSecret []byte
}

func NewUserHandler(queries *sqlc.Queries, jwtSecret string) *UserHandler {
	return &UserHandler{
		queries:   queries,
		jwtSecret: []byte(jwtSecret),
	}
}

func toUserRes(user sqlc.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err = fmt.Errorf("handler register (binding): %w", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	existingUser, err := h.queries.GetUserByEmail(ctx, req.Email)
	if err != nil && existingUser.Email != "" {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
		return
	}

	hashedPw, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		err = fmt.Errorf("handler register (bcrypt): %w", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	user, err := h.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPw),
		Role:         "user",
	})
	if err != nil {
		err = fmt.Errorf("handler register (db): %w", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, toUserRes(user))
}

func (h *UserHandler) generateToken(user sqlc.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":  user.ID.String(),
		"role": user.Role,
		"exp":  time.Now().Add(time.Hour * 24 * 7).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(h.jwtSecret)
}

func (h *UserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err = fmt.Errorf("handler login (binding): %w", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	user, err := h.queries.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		err = fmt.Errorf("handler login (db): %w", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to find user"})
		return
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.Password),
	); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	token, err := h.generateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, AuthResponse{
		User:  toUserRes(user),
		Token: token,
	})
}

func (h *UserHandler) GetUserRole(c *gin.Context) {
	ctx := c.Request.Context()
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "could not find userID"})
		return
	}

	uid := userID.(uuid.UUID)
	user, err := h.queries.GetUserByID(ctx, uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "could not get user by ID"})
		return
	}

	c.JSON(http.StatusFound, toUserRes(user))
}
