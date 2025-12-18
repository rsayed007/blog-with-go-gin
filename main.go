package main

import (
	"example/web-service-gin/contollers"
	"example/web-service-gin/initialiser"

	"github.com/gin-gonic/gin"
)

func init() {
	initialiser.LoadEnv()
	initialiser.ConnectToDB()
}

func main() {
	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	//router.GET("/", contollers.PostCreate)
	router.POST("/post", contollers.PostCreate)
	router.GET("/posts", contollers.PostData)

	router.Run() // listens on 0.0.0.0:8080 by default
}
