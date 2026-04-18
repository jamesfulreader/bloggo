package router

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jamesfulreader/bloggo/internal/handler"
	"github.com/jamesfulreader/bloggo/internal/middleware"
)

// Setup initializes the Gin engine and registers all application routes.
func Setup(postHandler *handler.PostHandler, userHandler *handler.UserHandler) *gin.Engine {
	r := gin.New()

	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())
	r.Use(middleware.RequestID())

	r.GET("/posts", postHandler.ListPostsHTML)
	r.GET("/posts/:id", postHandler.GetPostHTML)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/posts", postHandler.ListPosts)
		v1.POST("/posts", postHandler.CreatePost)
		v1.GET("/posts/:id", postHandler.GetPost)
		v1.PUT("/posts/:id", postHandler.UpdatePost)
		v1.PATCH("/posts/:id", postHandler.UpdatePostPartial)
		v1.DELETE("/posts/:id", postHandler.DeletePost)

		v1.GET("/me", middleware.Auth(os.Getenv("JWT_SECRET")), userHandler.GetUserRole)
	}

	return r
}
