package routes

import (
	"example.com/restapi/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine){
	//events
	server.GET("/events", getEvents)
	server.GET("/events/:id", getEvent)

	authenticated := server.Group("/")
	authenticated.Use(middlewares.Authenticate)//2nd way to execute middleware
	server.POST("/events", middlewares.Authenticate, createEvent)//1st var to execute middleware
	authenticated.POST("/events/:id", updateEvent)
	authenticated.DELETE("/events/:id", deleteEvent)

	//users
	server.POST("/signup", signup)
	server.POST("/login", login)
	server.POST("/events/:id/register", )
	server.DELETE("/events/:id/register", )

}