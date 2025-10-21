package services

import (
	"errors"
	"go-server/models"
	"go-server/utils"
	"sync"
	"time"
)

type AuthService struct {
	userService  *UserService
	tokens       map[string]*models.User // token -> user mapping
	resetTokens  map[string]*models.ResetToken
	mu           sync.RWMutex
}

var authService *AuthService
var authOnce sync.Once

// GetAuthService returns singleton instance of AuthService
func GetAuthService() *AuthService {
	authOnce.Do(func() {
		authService = &AuthService{
			userService: GetUserService(),
			tokens:      make(map[string]*models.User),
			resetTokens: make(map[string]*models.ResetToken),
		}
	})
	return authService
}

// Register creates a new user account
func (s *AuthService) Register(req models.RegisterRequest) (*models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Validate input
	if req.Name == "" || req.Email == "" || req.Password == "" {
		return nil, errors.New("name, email, and password are required")
	}

	if !utils.ValidateEmail(req.Email) {
		return nil, errors.New("invalid email format")
	}

	if len(req.Password) < 6 {
		return nil, errors.New("password must be at least 6 characters long")
	}

	// Check if user already exists
	if s.userService.EmailExists(req.Email) {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Set default role if not provided
	role := req.Role
	if role == "" {
		role = models.RoleViewer
	}

	// Validate role
	if role != models.RoleViewer && role != models.RoleAdmin && role != models.RoleSuperAdmin {
		return nil, errors.New("invalid role")
	}

	// Create user
	user := models.User{
		ID:        utils.GenerateID(),
		Name:      req.Name,
		Email:     req.Email,
		Password:  hashedPassword,
		Age:       req.Age,
		Role:      role,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.userService.CreateUserAuth(user); err != nil {
		return nil, err
	}

	return &user, nil
}

// Login authenticates a user and returns a token
func (s *AuthService) Login(req models.LoginRequest) (*models.LoginResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if req.Email == "" || req.Password == "" {
		return nil, errors.New("email and password are required")
	}

	// Find user by email
	user, err := s.userService.GetUserByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Check password
	if !utils.CheckPasswordHash(req.Password, user.Password) {
		return nil, errors.New("invalid email or password")
	}

	// Generate token
	token, err := utils.GenerateUserToken(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	// Store token
	s.tokens[token] = user

	return &models.LoginResponse{
		Token: token,
		User:  *user,
	}, nil
}

// ValidateToken validates a token and returns the associated user
func (s *AuthService) ValidateToken(token string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.tokens[token]
	if !exists {
		return nil, errors.New("invalid token")
	}

	return user, nil
}

// Logout removes a token
func (s *AuthService) Logout(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.tokens, token)
	return nil
}

// UpdatePassword updates a user's password
func (s *AuthService) UpdatePassword(userID string, req models.UpdatePasswordRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if req.OldPassword == "" || req.NewPassword == "" {
		return errors.New("old password and new password are required")
	}

	if len(req.NewPassword) < 6 {
		return errors.New("new password must be at least 6 characters long")
	}

	// Get user
	user, err := s.userService.GetUser(userID)
	if err != nil {
		return err
	}

	// Verify old password
	if !utils.CheckPasswordHash(req.OldPassword, user.Password) {
		return errors.New("old password is incorrect")
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	// Update password
	return s.userService.UpdateUserPassword(userID, hashedPassword)
}

// ForgotPassword generates a reset token
func (s *AuthService) ForgotPassword(req models.ForgotPasswordRequest) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if req.Email == "" {
		return "", errors.New("email is required")
	}

	// Check if user exists
	user, err := s.userService.GetUserByEmail(req.Email)
	if err != nil {
		// Don't reveal if user exists or not for security
		return "", errors.New("if the email exists, a reset token will be sent")
	}

	// Generate reset token
	token, err := utils.GenerateToken(32)
	if err != nil {
		return "", err
	}

	// Store reset token (expires in 1 hour)
	resetToken := &models.ResetToken{
		Email:     user.Email,
		Token:     token,
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}
	s.resetTokens[token] = resetToken

	return token, nil
}

// ResetPassword resets a user's password using reset token
func (s *AuthService) ResetPassword(req models.ResetPasswordRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if req.Email == "" || req.ResetToken == "" || req.NewPassword == "" {
		return errors.New("email, reset token, and new password are required")
	}

	if len(req.NewPassword) < 6 {
		return errors.New("new password must be at least 6 characters long")
	}

	// Validate reset token
	resetToken, exists := s.resetTokens[req.ResetToken]
	if !exists {
		return errors.New("invalid or expired reset token")
	}

	if resetToken.Email != req.Email {
		return errors.New("invalid reset token")
	}

	if time.Now().After(resetToken.ExpiresAt) {
		delete(s.resetTokens, req.ResetToken)
		return errors.New("reset token has expired")
	}

	// Get user
	user, err := s.userService.GetUserByEmail(req.Email)
	if err != nil {
		return errors.New("user not found")
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	// Update password
	if err := s.userService.UpdateUserPassword(user.ID, hashedPassword); err != nil {
		return err
	}

	// Delete used reset token
	delete(s.resetTokens, req.ResetToken)

	return nil
}
