package errors_middleware

import (
	"errors"
	"fmt"
	"match-me-web/internal"
	"net/http"
	"strings"
)

type responseWriter struct {
	http.ResponseWriter
	code int
}

type AppError struct {
	Err     error  // Original error
	Message string // Custom error message
	Code    int    // HTTP status code
}

func ErrorHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// Log the panic or error if needed
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()

		rw := &responseWriter{w, http.StatusOK} // Custom response writer

		next.ServeHTTP(rw, r)

		if rw.code >= 400 {
			http.Error(w, http.StatusText(rw.code), rw.code)
		}
	})
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.code = code
	rw.ResponseWriter.WriteHeader(code)
}
func (e *AppError) Error() string {
	return fmt.Sprintf("AppError: %s (Code: %d)", e.Message, e.Code)
}

// Function to handle errors uniformly
func HandleError(w http.ResponseWriter, err error) {
	var appErr *AppError

	internal.Logger.Printf("Error received: %T - %v\n", err, err) // Debug: Print error type and details

	// Check if err is of type *AppError
	if errors.As(err, &appErr) {
		internal.Logger.Print("Handling AppError:", appErr.Message)

		// Handle specific error cases
		switch appErr.Message {
		case "user not found":
			http.Error(w, "User not found", http.StatusNotFound)
		default:
			http.Error(w, appErr.Error(), appErr.Code)
		}
		return
	}

	// Check for other specific error types
	if strings.Contains(err.Error(), "user not found") {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	if strings.Contains(err.Error(), "unauthorized") {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Handle other types of errors
	internal.Logger.Println("Handling Internal Server Error:", err)
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}
