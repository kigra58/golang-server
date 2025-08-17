package services

import (
	"basicapp/models"
	"basicapp/repositories"
	"basicapp/utils"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo *repositories.UserRepository
}

func NewUserService() *UserService {
	return &UserService{
		userRepo: repositories.NewUserRepository(),
	}
}

func (s *UserService) CreateUser(user *models.User) (*models.UserResponse, error) {
	// Check if email already exists
	exists, err := s.userRepo.EmailExists(user.Email)
	if err != nil {
		return nil, fmt.Errorf("error checking email existence: %v", err)
	}
	if exists {
		return nil, fmt.Errorf("email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("error hashing password: %v", err)
	}
	user.Password = string(hashedPassword)

	// Create user
	err = s.userRepo.Create(user)
	if err != nil {
		return nil, fmt.Errorf("error creating user: %v", err)
	}

	// Get created user to return with timestamps
	createdUser, err := s.userRepo.GetByID(user.ID)
	if err != nil {
		return nil, fmt.Errorf("error retrieving created user: %v", err)
	}

	response := createdUser.ToResponse()
	return &response, nil
}

func (s *UserService) GetUserByID(id int) (*models.UserResponse, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	response := user.ToResponse()
	return &response, nil
}

func (s *UserService) GetAllUsers() ([]models.UserResponse, error) {
	users, err := s.userRepo.GetAll()
	if err != nil {
		return nil, err
	}

	var responses []models.UserResponse
	for _, user := range users {
		responses = append(responses, user.ToResponse())
	}

	return responses, nil
}

func (s *UserService) UpdateUser(id int, updateReq *models.UpdateUserRequest) (*models.UserResponse, error) {
	// Check if user exists
	_, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Prepare updates map
	updates := make(map[string]interface{})
	
	if updateReq.Name != "" {
		updates["name"] = strings.TrimSpace(updateReq.Name)
	}
	
	if updateReq.Email != "" {
		email := strings.TrimSpace(updateReq.Email)
		// Check if new email already exists (for different user)
		existingUser, err := s.userRepo.GetByEmail(email)
		if err == nil && existingUser.ID != id {
			return nil, fmt.Errorf("email already exists")
		}
		updates["email"] = email
	}

	if len(updates) == 0 {
		return nil, fmt.Errorf("no valid fields to update")
	}

	// Update user
	err = s.userRepo.Update(id, updates)
	if err != nil {
		return nil, fmt.Errorf("error updating user: %v", err)
	}

	// Get updated user
	updatedUser, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("error retrieving updated user: %v", err)
	}

	response := updatedUser.ToResponse()
	return &response, nil
}

func (s *UserService) DeleteUser(id int) error {
	return s.userRepo.Delete(id)
}

func (s *UserService) LoginUser(loginReq *models.LoginRequest) (*models.LoginResponse, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(loginReq.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginReq.Password))
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Generate JWT token
	token, err := utils.GenerateJWT(user.ID, user.Email)
	if err != nil {
		return nil, fmt.Errorf("error generating token: %v", err)
	}

	response := &models.LoginResponse{
		Token: token,
		User:  user.ToResponse(),
	}

	return response, nil
}
