package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/robiuzzaman4/nano/application/service"
	"github.com/robiuzzaman4/nano/infra/http/middleware"
	"github.com/robiuzzaman4/nano/internal/domain"
	"github.com/robiuzzaman4/nano/utils"
)

type TaskHandler struct {
	svc *service.TaskService
}

func NewTaskHandler(svc *service.TaskService) *TaskHandler {
	return &TaskHandler{
		svc: svc,
	}
}

// === create task handler ===
func (h *TaskHandler) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	// take user_id from context (auth token)
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.SendResponse(w, http.StatusUnauthorized, false, "User ID not found in session", nil)
		return
	}

	var t *domain.Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	t.UserID = userID
	t.Status = "todo"

	err := h.svc.Create(r.Context(), t)
	if err != nil {
		utils.SendResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	utils.SendResponse(w, http.StatusCreated, true, "Task created successfully", nil)
}

// === get all task handler ===
func (h *TaskHandler) GetAllTaskHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.svc.GetAll(r.Context())
	if err != nil {
		utils.SendResponse(w, http.StatusInternalServerError, false, "Failed to fetch tasks", nil)
		return
	}

	utils.SendResponse(w, http.StatusOK, true, "Task list fetched successfullly", tasks)
}

// === get task by id handler ===
func (h *TaskHandler) GetTaskByIdHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid ID format", nil)
		return
	}

	task, err := h.svc.GetById(r.Context(), id)
	if err != nil {
		utils.SendResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	if task == nil {
		utils.SendResponse(w, http.StatusNotFound, false, "Task not found", nil)
		return
	}

	utils.SendResponse(w, http.StatusOK, true, "Task found successfully", task)
}

// === get user specific tasks handler ===
func (h *TaskHandler) GetUserTasksHandler(w http.ResponseWriter, r *http.Request) {
	// take user_id from context (auth token)
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.SendResponse(w, http.StatusUnauthorized, false, "User ID not found in session", nil)
		return
	}

	tasks, err := h.svc.GetUserTasks(r.Context(), userID)
	if err != nil {
		utils.SendResponse(w, http.StatusInternalServerError, false, "Failed to fetch user tasks", nil)
		return
	}

	utils.SendResponse(w, http.StatusOK, true, "User task list fetched successfullly", tasks)
}

// === update task handler ===
func (h *TaskHandler) UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid ID format", nil)
		return
	}

	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.SendResponse(w, http.StatusUnauthorized, false, "User ID not found in session", nil)
		return
	}

	var t *domain.Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid JSON body", nil)
		return
	}

	t.UserID = userID

	if err := h.svc.Update(r.Context(), id, t); err != nil {
		utils.SendResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	utils.SendResponse(w, http.StatusOK, true, "Task updated successfully", nil)
}

// === delete task handler ===
func (h *TaskHandler) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid task ID", nil)
		return
	}

	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.SendResponse(w, http.StatusUnauthorized, false, "User ID not found in session", nil)
		return
	}

	if err := h.svc.Delete(r.Context(), id, userID); err != nil {
		utils.SendResponse(w, http.StatusInternalServerError, false, "Failed to delete task", nil)
		return
	}

	utils.SendResponse(w, http.StatusOK, true, "Task deleted", nil)
}

// === update task status handler ===
func (h *TaskHandler) UpdateTaskStatusHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid ID format", nil)
		return
	}

	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.SendResponse(w, http.StatusUnauthorized, false, "User ID not found in session", nil)
		return
	}

	type UpdateStatusRequest struct {
		Status domain.TaskStatus `json:"status"`
	}

	var payload UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		utils.SendResponse(w, http.StatusBadRequest, false, "Invalid JSON body", nil)
		return
	}

	if err := h.svc.UpdateStatus(r.Context(), id, userID, payload.Status); err != nil {
		utils.SendResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	utils.SendResponse(w, http.StatusOK, true, "Task status updated successfully", nil)
}
