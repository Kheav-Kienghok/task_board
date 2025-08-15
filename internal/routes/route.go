package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kheav-kienghok/task_board/internal/controllers"
	"github.com/kheav-kienghok/task_board/internal/middleware"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	// Initialize controllers
	userController := controllers.NewUserController()
	taskController := controllers.NewTaskController()
	userMiddleware := middleware.NewUserMiddleware()

	api := router.Group("/api/v1")

	// Public routes
	api.POST("/register", userController.Register)
	api.POST("/login", userController.Login)

	// Protected routes
	protected := api.Group("/")
	protected.Use(userMiddleware.GinAuthenticate())
	protected.Use(userMiddleware.GinRequireUser())
	{
		protected.GET("/profile", userController.GetProfile)

		// Task routes
		protected.GET("/tasks", taskController.ListTasks)
		protected.GET("/tasks/:id", taskController.GetTask)
		protected.POST("/tasks", taskController.CreateTask)
		protected.PUT("/tasks/:id", taskController.UpdateTask)
		protected.DELETE("/tasks/:id", taskController.DeleteTask)
	}

	return router
}
