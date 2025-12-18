package main

import (
	"example/web-service-gin/initialiser"
	model "example/web-service-gin/models"
)

func init() {
	initialiser.LoadEnv()
	initialiser.ConnectToDB()
}
func main() {
	initialiser.DB.AutoMigrate(&model.Post{})
}
