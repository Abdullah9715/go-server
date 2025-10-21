package services

import (
	"errors"
	"go-server/models"
	"go-server/utils"
	"sync"
	"time"
)

type UserService struct {
	users      map[string]*models.User // ID -> User
	emailIndex map[string]string       // Email -> ID
	mu         sync.RWMutex
}

var userService *UserService
var once sync.Once

// GetUserService returns singleton instance of UserService
func GetUserService() *UserService {
	once.Do(func() {
		userService = &UserService{
			users:      make(map[string]*models.User),
			emailIndex: make(map[string]string),
		}
		// Initialize with dummy users
		userService.initDummyData()
	})
	return userService
}

// initDummyData initializes the service with dummy user records
func (s *UserService) initDummyData() {
	hashedPassword, _ := utils.HashPassword("password123")
	
	dummyUsers := []*models.User{
		{
			ID:        "1",
			Name:      "Super Admin",
			Email:     "superadmin@example.com",
			Password:  hashedPassword,
			Age:       35,
			Role:      models.RoleSuperAdmin,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "2",
			Name:      "Admin User",
			Email:     "admin@example.com",
			Password:  hashedPassword,
			Age:       30,
			Role:      models.RoleAdmin,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "3",
			Name:      "Viewer User",
			Email:     "viewer@example.com",
			Password:  hashedPassword,
			Age:       28,
			Role:      models.RoleViewer,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "4",
			Name:      "John Doe",
			Email:     "john.doe@example.com",
			Password:  hashedPassword,
			Age:       32,
			Role:      models.RoleViewer,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "5",
			Name:      "Jane Smith",
			Email:     "jane.smith@example.com",
			Password:  hashedPassword,
			Age:       26,
			Role:      models.RoleViewer,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	for _, user := range dummyUsers {
		s.users[user.ID] = user
		s.emailIndex[user.Email] = user.ID
	}
}

// CreateUser creates a new user (public API - no password)
func (s *UserService) CreateUser(user models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[user.ID]; exists {
		return errors.New("user already exists")
	}

	if _, exists := s.emailIndex[user.Email]; exists {
		return errors.New("email already exists")
	}

	s.users[user.ID] = &user
	s.emailIndex[user.Email] = user.ID
	return nil
}

// CreateUserAuth creates a new user with authentication (internal use)
func (s *UserService) CreateUserAuth(user models.User) error {
	if _, exists := s.users[user.ID]; exists {
		return errors.New("user already exists")
	}

	if _, exists := s.emailIndex[user.Email]; exists {
		return errors.New("email already exists")
	}

	s.users[user.ID] = &user
	s.emailIndex[user.Email] = user.ID
	return nil
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(id string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}

	return user, nil
}

// GetUserByEmail retrieves a user by email
func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userID, exists := s.emailIndex[email]
	if !exists {
		return nil, errors.New("user not found")
	}

	user, exists := s.users[userID]
	if !exists {
		return nil, errors.New("user not found")
	}

	return user, nil
}

// EmailExists checks if an email already exists
func (s *UserService) EmailExists(email string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, exists := s.emailIndex[email]
	return exists
}

// GetAllUsers retrieves all users
func (s *UserService) GetAllUsers() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]models.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, *user)
	}

	return users
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(id string, user models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existingUser, exists := s.users[id]
	if !exists {
		return errors.New("user not found")
	}

	// Check if email is being changed to an existing email
	if user.Email != existingUser.Email {
		if _, emailExists := s.emailIndex[user.Email]; emailExists {
			return errors.New("email already exists")
		}
		// Update email index
		delete(s.emailIndex, existingUser.Email)
		s.emailIndex[user.Email] = id
	}

	user.ID = id // Ensure ID stays the same
	user.Password = existingUser.Password // Preserve password
	user.UpdatedAt = time.Now()
	s.users[id] = &user
	return nil
}

// UpdateUserPassword updates a user's password
func (s *UserService) UpdateUserPassword(id string, hashedPassword string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[id]
	if !exists {
		return errors.New("user not found")
	}

	user.Password = hashedPassword
	user.UpdatedAt = time.Now()
	return nil
}

// DeleteUser deletes a user by ID
func (s *UserService) DeleteUser(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[id]
	if !exists {
		return errors.New("user not found")
	}

	delete(s.emailIndex, user.Email)
	delete(s.users, id)
	return nil
}
