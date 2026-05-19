package routes

import (
	"github.com/geekreflex/notes-api/internal/handlers"
	"github.com/geekreflex/notes-api/internal/middleware"
	"github.com/geekreflex/notes-api/internal/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(db *gorm.DB) *gin.Engine {
	router := gin.New()

	router.Use(middleware.Logger())
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	userRepo := repository.NewUserRepository(db)
	noteRepo := repository.NewNoteRepository(db)

	authHandler := handlers.NewAuthHandler(userRepo)
	noteHandler := handlers.NewNoteHandler(noteRepo)

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		notes := api.Group("/notes")
		notes.Use(middleware.AuthRequired())
		{
			notes.GET("", noteHandler.GetAllNotes)
			notes.GET("/:id", noteHandler.GetNoteById)
			notes.POST("", noteHandler.CreateNote)
			notes.PUT("/:id", noteHandler.UpdateNote)
			notes.DELETE("/:id", noteHandler.DeleteNote)
		}
	}

	return router
}
