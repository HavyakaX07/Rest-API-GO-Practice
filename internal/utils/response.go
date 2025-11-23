package utils

import (
	"encoding/json"
	"log"
	"net/http"
	"github.com/go-playground/validator/v10"	
)

type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type ErrorResponseData struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Error   interface{} `json:"error,omitempty"`
}

func newResponse(status, message string, data interface{}) *Response {
	return &Response{
		Status:  status,
		Message: message,
		Data:    data,
	}
}

func SuccessResponse(w http.ResponseWriter, message string, data interface{}) {
	resp := newResponse("success", message, data)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

func ErrorResponse(w http.ResponseWriter, statusCode int, message string, err interface{}) {
	resp := &ErrorResponseData{
		Status:  "error",
		Message: message,
		Error:   err,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if encErr := json.NewEncoder(w).Encode(resp); encErr != nil {
		log.Printf("Error encoding JSON response: %v", encErr)
	}
}

func ValidationErrorResponse(w http.ResponseWriter, errs validator.ValidationErrors) {
	var errorMsgs = []string
	for _, err := range errs {
		switch err.ActualTag() {
		case "required":
			errorMsgs = append(errorMsgs,fmt.Sprintf("%s is required", err.Field()))

		case "email":
			errorMsgs = append(errorMsgs, fmt.Sprintf("%s must be a valid email", err.Field()))

		default:
			errorMsgs = append(errorMsgs, fmt.Sprintf("%s is not valid", err.Field()))
		}
	}
	ErrorResponse(w, http.StatusBadRequest, "Validation error", errors)
}
