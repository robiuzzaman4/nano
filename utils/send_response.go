package utils

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Status  int         `json:"status"`
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func SendResponse(w http.ResponseWriter, status int, success bool, message string, data interface{}) {

	// set content type
	w.Header().Set("Content-Type", "application/json")

	// set header
	w.WriteHeader(200)

	// create response instance
	res := Response{
		Status:  status,
		Success: success,
		Message: message,
		Data:    data,
	}

	// send json response
	encoder := json.NewEncoder(w)
	encoder.Encode(res)
}
