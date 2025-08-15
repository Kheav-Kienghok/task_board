package controllers

import (
	"github.com/gin-gonic/gin"
	utils "github.com/kheav-kienghok/task_board/internal"
	"github.com/kheav-kienghok/task_board/internal/database"
	"github.com/kheav-kienghok/task_board/internal/middleware"
	"github.com/kheav-kienghok/task_board/internal/models"
	"github.com/kheav-kienghok/task_board/internal/tokens"

	"golang.org/x/crypto/bcrypt"
)

func hashPassword(password string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 11)
	if err != nil {
		return ""
	}
	return string(hash)
}

func checkPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

type UserController struct {
	db *database.Database
}

func NewUserController() *UserController {
	return &UserController{
		db: database.GlobalDB,
	}
}

func (uc *UserController) Register(c *gin.Context) {

	var user models.RegisterUser
	if err := c.ShouldBindJSON(&user); err != nil {
		utils.RegisterFailed(c)
		return
	}

	// Check if user already exists
	var existingUser models.User
	if err := uc.db.GetDB().Where("username = ? OR email = ?", user.Username, user.Email).First(&existingUser).Error; err == nil {
		utils.UserAlreadyExists(c)
		return
	}

	hashedPassword := hashPassword(user.Password)
	if hashedPassword == "" {
		utils.RegisterFailed(c)
		return
	}

	// Create user model with actual data
	userModel := models.User{
		Username: user.Username,
		Password: hashedPassword,
		Email:    user.Email,
	}
	if err := uc.db.GetDB().Create(&userModel).Error; err != nil {
		utils.RegisterFailed(c)
		return
	}

	// Create response without password
	userResponse := models.UserResponse{
		ID:       userModel.ID,
		Username: userModel.Username,
		Email:    userModel.Email,
	}

	utils.RegisterSuccess(c, userResponse)
}

func (uc *UserController) Login(c *gin.Context) {

	var loginUser models.LoginUser
	if err := c.ShouldBindJSON(&loginUser); err != nil {
		utils.MissingParams(c)
		return
	}

	var user models.User
	if err := uc.db.GetDB().Where("username = ?", loginUser.Username).First(&user).Error; err != nil {
		utils.InvalidCredentials(c)
		return
	}

	if !checkPassword(user.Password, loginUser.Password) {
		utils.InvalidCredentials(c)
		return
	}

	userData := tokens.UserTokenData{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	}

	token, err := tokens.GenerateToken(userData, tokens.ScopeAuth)
	if err != nil {
		utils.TokenFailed(c)
		return
	}
	userResponse := models.UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	}

	utils.LoginSuccessWithToken(c, userResponse, token)
	// utils.LoginSuccess(c, token)
}

func (uc *UserController) GetProfile(c *gin.Context) {

	user, err := middleware.GetCurrentUser(c)
	if err != nil {
		utils.UnauthorizedError(c, err)
		return
	}

	// Create response without password
	userResponse := models.UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	}

	utils.GetProfile(c, userResponse)
}
