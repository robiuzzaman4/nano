package routes

import (
	"net/http"

	"github.com/robiuzzaman4/nano/infra/http/handler"
	"github.com/robiuzzaman4/nano/infra/http/middleware"
)

func UserRoutes(mux *http.ServeMux, h *handler.UserHandler) {

	// get all users
	mux.HandleFunc("GET /users", middleware.Auth([]string{"admin"}, h.GetAllUserHandler))

	// get a single user by ID
	mux.HandleFunc("GET /users/{id}", middleware.Auth([]string{"admin"}, h.GetUserByIdHandler))

	// create a new user
	mux.HandleFunc("POST /users", h.CreateUserHandler)

	// update an existing user
	mux.HandleFunc("PATCH /users/{id}", middleware.Auth([]string{"admin"}, h.UpdateUserHandler))

	// delete a user
	mux.HandleFunc("DELETE /users/{id}", middleware.Auth([]string{"admin"}, h.DeleteUserHandler))

	// === auth routes ===

	// login user
	mux.HandleFunc("POST /auth/login", h.LoginHandler)
}
