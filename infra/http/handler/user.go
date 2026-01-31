package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/robiuzzaman4/nano/application/service"
	"github.com/robiuzzaman4/nano/internal/domain"
	"github.com/robiuzzaman4/nano/utils"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{
		svc: svc,
	}
}

// === login user handler ===
func (h *UserHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var creds struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid input", nil)
		return
	}

	token, err := h.svc.Login(r.Context(), creds.Email, creds.Password)
	if err != nil {
		utils.SendResponse(w, http.StatusUnauthorized, false, err.Error(), nil)
		return
	}

	utils.SendResponse(w, http.StatusOK, true, "Login successful", map[string]string{"token": token})
}

// === create user handler ===
func (h *UserHandler) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var u *domain.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	u.Role = "user"

	err := h.svc.Create(r.Context(), u)
	if err != nil {
		utils.SendResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	utils.SendResponse(w, http.StatusCreated, true, "User created successfully", nil)
}

// === get all user handler ===
func (h *UserHandler) GetAllUserHandler(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.GetAll(r.Context())
	if err != nil {
		utils.SendResponse(w, http.StatusInternalServerError, false, "Failed to fetch users", nil)
		return
	}

	utils.SendResponse(w, http.StatusOK, true, "User list fetched successfullly", users)
}

// === get user by id handler ===
func (h *UserHandler) GetUserByIdHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid ID format", nil)
		return
	}

	user, err := h.svc.GetById(r.Context(), id)
	if err != nil {
		utils.SendResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	if user == nil {
		utils.SendResponse(w, http.StatusNotFound, false, "User not found", nil)
		return
	}

	utils.SendResponse(w, http.StatusOK, true, "User found successfully", user)
}

// === update user handler ===
func (h *UserHandler) UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid ID format", nil)
		return
	}

	var u *domain.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid JSON body", nil)
		return
	}

	if err := h.svc.Update(r.Context(), id, u); err != nil {
		utils.SendResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	utils.SendResponse(w, http.StatusOK, true, "User updated successfully", nil)
}

// === delete user handler ===
func (h *UserHandler) DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid ID", nil)
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		utils.SendResponse(w, http.StatusInternalServerError, false, "Delete failed", nil)
		return
	}

	utils.SendResponse(w, http.StatusOK, true, "User deleted", nil)
}
