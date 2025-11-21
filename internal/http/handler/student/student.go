package student

import (
	"net/http"
)

func CreateStudentHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Implementation for creating a student
		w.Write([]byte("Create Student Handler"))
	}
}
