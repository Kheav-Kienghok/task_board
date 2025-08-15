package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/kheav-kienghok/task_board/internal/models"
)

type APIResponse struct {
	Message string      `json:"message"`
	Status  string      `json:"status"`
	Data    interface{} `json:"data,omitempty"`
}

func JSONResponse(c *gin.Context, statusCode int, message, status string, data interface{}) {
	c.IndentedJSON(statusCode, APIResponse{
		Message: message,
		Status:  status,
		Data:    data,
	})
}

func MissingParams(c *gin.Context) {
	JSONResponse(c, 400, "Missing Parameters", "error", nil)
}

func InvalidCredentials(c *gin.Context) {
	JSONResponse(c, 401, "Invalid credentials", "error", nil)
}

func LoginSuccess(c *gin.Context, token string) {
	JSONResponse(c, 200, "Login successful", "success", token)
}

func LoginSuccessWithToken(c *gin.Context, userResponse models.UserResponse, token string) {
	JSONResponse(c, 200, "Login successful", "success", gin.H{
		"user":  userResponse,
		"token": token,
	})
}

func RegisterFailed(c *gin.Context) {
	JSONResponse(c, 500, "Failed to register user", "error", nil)
}

func RegisterSuccess(c *gin.Context, userResponse interface{}) {
	JSONResponse(c, 200, "User registered successfully", "success", userResponse)
}

func UserAlreadyExists(c *gin.Context) {
	JSONResponse(c, 409, "User already exists", "error", nil)
}

func GetProfile(c *gin.Context, data interface{}) {
	JSONResponse(c, 200, "Profile retrieved successfully", "success", data)
}

func TokenFailed(c *gin.Context) {
	JSONResponse(c, 401, "Failed to generate token", "error", nil)
}

func UnauthorizedError(c *gin.Context, err error) {
	JSONResponse(c, 401, "Unauthorized: "+err.Error(), "error", nil)
}
