package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/francis-perbs/auth-system-go/middleware"
	"github.com/francis-perbs/auth-system-go/models"
)

// UserHandler contains HTTP handlers for user-related endpoints
type UserHandler struct {
	userRepo *models.UserRepository
}

// NewUserHandler creates new user handler
func NewUserHandler(userRepo *models.UserRepository) *UserHandler {
	return &UserHandler{
		userRepo: userRepo,
	}
}

// UserResponse represents the user data returned to clients
type UserResponse struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

// Profile returns the authenticated user's profile
func (h *UserHandler) Profile(w http.ResponseWriter, r *http.Request) {
	// Get user ID from request context (set by auth middleware)
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get user from database
	user, err := h.userRepo.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Return user profile (exclude sensitive data)
	response := UserResponse{
		ID:       user.ID.String(),
		Email:    user.Email,
		Username: user.Username,
	}

	w.Header().Set("Context-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
