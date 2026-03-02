package response

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response represents a standardized API response
type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"` // Data can be anything, or nil on error
}

// ErrorResponse sends a JSON error response
func ErrorResponse(c *gin.Context, code int, message string, err error) {
	details := ""
	if err != nil {
		details = err.Error()
		// Log the error internally
		slog.Error("API Error", slog.Int("code", code), slog.String("message", message), slog.String("details", details))
	}

	c.JSON(code, Response{
		Code: code,
		Msg:  message,
		Data: details, // Return error details in data field for consistency, or use a separate field?
		// Usually "data" is for payload. Let's keep it simple or follow common patterns.
		// If we want "standardized", maybe we can put details in data or just ignore it for now.
		// The user said "standardized". Let's use `Data` for error details or null.
		// Let's assume Data holds the error details string if strictly needed, or maybe an object.
	})
}

// SuccessResponse sends a standard success response
func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: 200,
		Msg:  "success",
		Data: data,
	})
}

// CreatedResponse sends a created response
func CreatedResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Response{
		Code: 201,
		Msg:  "created",
		Data: data,
	})
}
