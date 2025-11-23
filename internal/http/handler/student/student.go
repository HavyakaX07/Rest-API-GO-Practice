package student

import (
	"net/http",
	"encoding/json",
	"io",
	"errors",
	"github.com/HavyakaX07/rest-site-go/internal/dto"
	"github.com/HavyakaX07/rest-site-go/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func CreateStudentHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var studentDto dto.StudentDto
	    err := json.NewDecoder(r.Body).Decode(&studentDto)
		// Basic sanity checks
		if errors.Is(err, io.EOF) {
			response.ErrorResponse(w, http.StatusBadRequest, "Request body is empty", nil)
			return
		}
		// Basic validation checks
		if err := validator.New().Struct(studentDto); err != nil {
			if validationErrs, ok := err.(validator.ValidationErrors); ok {
				response.ValidationErrorResponse(w, validationErrs)
				return
			}
			response.ErrorResponse(w, http.StatusBadRequest, "Invalid request body", err.Error())
			return
		}
		// Do some processing with studentDto, e.g., save to database (omitted for brevity)
		response.SuccessResponse(w, "Student created successfully", studentDto)
	}
}
