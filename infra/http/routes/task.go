package routes

import (
	"net/http"

	"github.com/robiuzzaman4/nano/infra/http/handler"
	"github.com/robiuzzaman4/nano/infra/http/middleware"
)

func TaskRoutes(mux *http.ServeMux, h *handler.TaskHandler) {

	// get all tasks
	mux.HandleFunc("GET /tasks", middleware.Auth([]string{"admin", "user"}, h.GetAllTaskHandler))

	// get a single task by ID
	mux.HandleFunc("GET /tasks/{id}", middleware.Auth([]string{"admin", "user"}, h.GetTaskByIdHandler))

	// create a new task
	mux.HandleFunc("POST /tasks", middleware.Auth([]string{"admin", "user"}, h.CreateTaskHandler))

	// update an existing task
	mux.HandleFunc("PATCH /tasks/{id}", middleware.Auth([]string{"admin", "user"}, h.UpdateTaskHandler))

	// delete a task
	mux.HandleFunc("DELETE /tasks/{id}", middleware.Auth([]string{"admin", "user"}, h.DeleteTaskHandler))

	// update task status
	mux.HandleFunc("PATCH /tasks/{id}/status", middleware.Auth([]string{"admin", "user"}, h.UpdateTaskStatusHandler))

	// user specific tasks
	mux.HandleFunc("GET /tasks/my", middleware.Auth([]string{"admin", "user"}, h.GetUserTasksHandler))

}
