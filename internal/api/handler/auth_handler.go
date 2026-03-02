package handler

import (
	"net/http"
	"ruleshub/internal/api/response"
	"ruleshub/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(s *service.AuthService) *AuthHandler {
	return &AuthHandler{service: s}
}

// Login godoc
// @Summary User Login
// @Description Login with username and password to get JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body object{username=string,password=string} true "Login Credentials"
// @Success 200 {object} response.Response{data=object{token=string}} "Success"
// @Failure 400 {object} response.Response "Invalid Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Router /login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	token, err := h.service.Login(req.Username, req.Password)
	if err != nil {
		response.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials", err)
		return
	}

	response.SuccessResponse(c, gin.H{"token": token})
}
