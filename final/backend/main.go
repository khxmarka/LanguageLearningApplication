package main

import (
	"log"
	"os"

	"language-learning-app/database"
	"language-learning-app/handlers"
	"language-learning-app/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize database
	if err := database.InitDB(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer database.CloseDB()

	// Setup router
	r := gin.Default()

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	config.AllowCredentials = true
	r.Use(cors.New(config))

	// Public routes
	r.POST("/api/auth/register", handlers.Register)
	r.POST("/api/auth/login", handlers.Login)

	// Public course viewing
	r.GET("/api/courses", handlers.GetCourses)
	r.GET("/api/courses/:id", handlers.GetCourse)

	// Protected routes
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		// User routes
		api.GET("/auth/profile", handlers.GetProfile)

		// Course routes (protected enrollment)
		api.POST("/courses/:id/enroll", handlers.EnrollInCourse)
		api.GET("/my-courses", handlers.GetMyCourses)

		// Progress routes
		api.POST("/lessons/:id/complete", handlers.MarkLessonComplete)
		api.GET("/courses/:id/progress", handlers.GetProgress)
		api.GET("/progress", handlers.GetAllProgress)

		// Admin routes
		admin := api.Group("/admin")
		admin.Use(middleware.AdminMiddleware())
		{
			admin.POST("/courses", handlers.CreateCourse)
			admin.PUT("/courses/:id", handlers.UpdateCourse)
			admin.DELETE("/courses/:id", handlers.DeleteCourse)

			admin.GET("/lessons", handlers.GetLessons)
			admin.GET("/lessons/:id", handlers.GetLesson)
			admin.POST("/lessons", handlers.CreateLesson)
			admin.PUT("/lessons/:id", handlers.UpdateLesson)
			admin.DELETE("/lessons/:id", handlers.DeleteLesson)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
