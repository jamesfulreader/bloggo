package handler

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// ============================================================================
// SECTION 1: Mock Store & Interface
// ============================================================================

// UserStoreInterface defines what our handler needs from a database
// This lets us swap in a mock instead of a real database
type UserStoreInterface interface {
	GetUserByEmail(email string) (User, error)
	CreateUser(params CreateUserParams) (User, error)
	GetUserByID(id uuid.UUID) (User, error)
}

// User and CreateUserParams are simplified versions of sqlc types
// We define our own for the mock - easier to work with in tests
type User struct {
	ID           uuid.UUID
	Username     string
	Email        string
	PasswordHash string
	Role         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type CreateUserParams struct {
	Username     string
	Email        string
	PasswordHash string
	Role         string
}

// MockUserStore simulates a database with an in-memory map
// Key is email for fast lookups, plus a map for ID lookups
type MockUserStore struct {
	usersByEmail map[string]User
	usersByID    map[uuid.UUID]User
}

// NewMockUserStore creates a fresh mock store with empty maps
// Each test gets its own clean store - no data bleeding between tests
func NewMockUserStore() *MockUserStore {
	return &MockUserStore{
		usersByEmail: make(map[string]User),
		usersByID:    make(map[uuid.UUID]User),
	}
}

// GetUserByEmail searches the map by email string
// Returns sql.ErrNoRows if not found (matches real DB behavior)
func (m *MockUserStore) GetUserByEmail(email string) (User, error) {
	user, exists := m.usersByEmail[email]
	if !exists {
		return User{}, sql.ErrNoRows // Simulates DB "not found"
	}
	return user, nil
}

// CreateUser adds the user to both maps (by email and by ID)
// Returns the created user (simulates RETURNING clause)
func (m *MockUserStore) CreateUser(params CreateUserParams) (User, error) {
	user := User{
		ID:           uuid.New(), // Generate new ID like a real DB
		Username:     params.Username,
		Email:        params.Email,
		PasswordHash: params.PasswordHash,
		Role:         params.Role,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	m.usersByEmail[user.Email] = user
	m.usersByID[user.ID] = user
	return user, nil
}

// GetUserByID searches the map by UUID
func (m *MockUserStore) GetUserByID(id uuid.UUID) (User, error) {
	user, exists := m.usersByID[id]
	if !exists {
		return User{}, sql.ErrNoRows
	}
	return user, nil
}

// ============================================================================
// SECTION 2: Test Handler Wrapper
// ============================================================================

// testUserHandler embeds the real handler but uses our mock interface
// This lets us inject the mock instead of sqlc.Queries
type testUserHandler struct {
	store     UserStoreInterface
	jwtSecret []byte
}

// newTestUserHandler creates a handler for testing
func newTestUserHandler(store UserStoreInterface, jwtSecret string) *testUserHandler {
	return &testUserHandler{
		store:     store,
		jwtSecret: []byte(jwtSecret),
	}
}

// toTestUserRes converts our test User to UserResponse (avoids sqlc.User dependency)
func toTestUserRes(user User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}
}

// Register is the testable version - calls our mock store instead of sqlc
// Note: In the real handler you'd refactor to use an interface
func (h *testUserHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if email exists using mock
	existingUser, _ := h.store.GetUserByEmail(req.Email)
	if existingUser.Email != "" {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
		return
	}

	// For testing, we skip bcrypt and just hash simply
	// (In real tests you might hash "password123" literally)
	hashedPw := req.Password + "_hashed"

	user, err := h.store.CreateUser(CreateUserParams{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hashedPw,
		Role:         "user",
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, toTestUserRes(user))
}

// Login checks email exists and password matches (simple comparison for tests)
func (h *testUserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.store.GetUserByEmail(req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to find user"})
		return
	}

	// Simple password check (not bcrypt for test simplicity)
	if user.PasswordHash != req.Password+"_hashed" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Generate token using real JWT (our handler does this)
	token, _ := generateTestToken(user, string(h.jwtSecret))

	c.JSON(http.StatusOK, AuthResponse{
		User:  toTestUserRes(user),
		Token: token,
	})
}

// Helper: generate a real JWT for testing
func generateTestToken(user User, secret string) (string, error) {
	claims := jwt.MapClaims{
		"sub":  user.ID.String(),
		"role": user.Role,
		"exp":  time.Now().Add(time.Hour * 24 * 7).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// GetUserRole gets user from context (set by middleware) then fetches from mock
func (h *testUserHandler) GetUserRole(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "could not find userID"})
		return
	}

	uid := userID.(uuid.UUID)
	user, err := h.store.GetUserByID(uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "could not get user by ID"})
		return
	}

	c.JSON(http.StatusFound, toTestUserRes(user))
}

// ============================================================================
// SECTION 3: Helper Functions
// ============================================================================

// testContext holds both the Gin context and the response recorder
type testContext struct {
	context  *gin.Context
	recorder *httptest.ResponseRecorder
}

// setupTest creates a Gin test context with a response recorder
// gin.SetMode(gin.TestMode) disables log output during tests
func setupTest() testContext {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	return testContext{context: c, recorder: w}
}

// makeRequest creates a POST request with JSON body
// helper reduces boilerplate for each test
func makeRequest(body interface{}) *http.Request {
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	return req
}

// assertJSON checks the response body matches expected JSON
// useful for checking exact response structure
func assertJSON(t *testing.T, w httptest.ResponseRecorder, expectedStatus int, expectedJSON string) {
	if w.Code != expectedStatus {
		t.Errorf("Expected status %d, got %d. Body: %s", expectedStatus, w.Code, w.Body.String())
	}
	// Note: For full JSON comparison, you'd use a library like testify/assert
}

// ============================================================================
// SECTION 4: Test Cases - Register
// ============================================================================

func TestRegister_Success(t *testing.T) {
	store := NewMockUserStore()
	handler := newTestUserHandler(store, "testsecret")
	tc := setupTest()
	tc.context.Request = makeRequest(map[string]string{
		"username": "johndoe",
		"email":    "john@example.com",
		"password": "password123",
	})

	handler.Register(tc.context)

	if tc.recorder.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d. Body: %s", tc.recorder.Code, tc.recorder.Body.String())
	}
}

func TestRegister_InvalidEmail(t *testing.T) {
	store := NewMockUserStore()
	handler := newTestUserHandler(store, "testsecret")
	tc := setupTest()
	tc.context.Request = makeRequest(map[string]string{
		"username": "johndoe",
		"email":    "not-an-email", // Invalid!
		"password": "password123",
	})

	handler.Register(tc.context)

	if tc.recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", tc.recorder.Code)
	}
}

func TestRegister_EmailAlreadyExists(t *testing.T) {
	store := NewMockUserStore()
	// Pre-add a user
	store.usersByEmail["john@example.com"] = User{
		Email:    "john@example.com",
		Username: "existing",
	}

	handler := newTestUserHandler(store, "testsecret")
	tc := setupTest()
	tc.context.Request = makeRequest(map[string]string{
		"username": "newuser",
		"email":    "john@example.com", // Already exists
		"password": "password123",
	})

	handler.Register(tc.context)

	if tc.recorder.Code != http.StatusConflict {
		t.Errorf("Expected status 409, got %d", tc.recorder.Code)
	}
}

// ============================================================================
// SECTION 5: Test Cases - Login
// ============================================================================

func TestLogin_Success(t *testing.T) {
	store := NewMockUserStore()
	// Pre-add a user with hashed password
	store.usersByEmail["john@example.com"] = User{
		ID:           uuid.New(),
		Email:        "john@example.com",
		Username:     "johndoe",
		PasswordHash: "password123_hashed", // Pre-hashed
		Role:         "user",
	}

	handler := newTestUserHandler(store, "testsecret")
	tc := setupTest()
	tc.context.Request = makeRequest(map[string]string{
		"email":    "john@example.com",
		"password": "password123", // Plain text - gets "_hashed" appended
	})

	handler.Login(tc.context)

	if tc.recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", tc.recorder.Code, tc.recorder.Body.String())
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	store := NewMockUserStore()
	// Empty store - no users

	handler := newTestUserHandler(store, "testsecret")
	tc := setupTest()
	tc.context.Request = makeRequest(map[string]string{
		"email":    "nobody@example.com",
		"password": "password123",
	})

	handler.Login(tc.context)

	if tc.recorder.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", tc.recorder.Code)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	store := NewMockUserStore()
	store.usersByEmail["john@example.com"] = User{
		ID:           uuid.New(),
		Email:        "john@example.com",
		PasswordHash: "password123_hashed", // Hash of "password123"
	}

	handler := newTestUserHandler(store, "testsecret")
	tc := setupTest()
	tc.context.Request = makeRequest(map[string]string{
		"email":    "john@example.com",
		"password": "wrongpassword", // Different!
	})

	handler.Login(tc.context)

	if tc.recorder.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", tc.recorder.Code)
	}
}

// ============================================================================
// SECTION 6: Test Cases - GetUserRole
// ============================================================================

func TestGetUserRole_Success(t *testing.T) {
	store := NewMockUserStore()
	testUser := User{
		ID:       uuid.New(),
		Email:    "admin@example.com",
		Username: "admin",
		Role:     "admin",
	}
	store.usersByID[testUser.ID] = testUser
	store.usersByEmail[testUser.Email] = testUser

	handler := newTestUserHandler(store, "testsecret")
	tc := setupTest()
	// Simulate middleware setting userID in context
	tc.context.Set("userID", testUser.ID)

	handler.GetUserRole(tc.context)

	if tc.recorder.Code != http.StatusFound {
		t.Errorf("Expected status 302, got %d", tc.recorder.Code)
	}
}

func TestGetUserRole_UserNotFound(t *testing.T) {
	store := NewMockUserStore()
	// Empty store - no user with this ID

	handler := newTestUserHandler(store, "testsecret")
	tc := setupTest()
	tc.context.Set("userID", uuid.New()) // Random ID not in store

	handler.GetUserRole(tc.context)

	if tc.recorder.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", tc.recorder.Code)
	}
}

func TestGetUserRole_NoUserIDInContext(t *testing.T) {
	store := NewMockUserStore()
	handler := newTestUserHandler(store, "testsecret")
	tc := setupTest()
	// Don't set userID - simulates middleware not running

	handler.GetUserRole(tc.context)

	if tc.recorder.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", tc.recorder.Code)
	}
}
