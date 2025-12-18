package contollers

import (
	"example/web-service-gin/initialiser"
	model "example/web-service-gin/models"

	"github.com/gin-gonic/gin"
)

func PostCreate(c *gin.Context) {
	// get data from request
	var rqBody struct {
		Title string `json:"title" binding:"required"`
		Body  string `json:"body" binding:"required"`
	}

	// ✅ Bind request JSON to struct
	if err := c.ShouldBindJSON(&rqBody); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	// crate post
	post := model.Post{Title: rqBody.Title, Body: rqBody.Body}
	result := initialiser.DB.Create(&post) // pass pointer of data to Create

	if result.Error != nil {
		c.Status(400)
		c.Error(result.Error)
		return
	}

	c.JSON(200, gin.H{
		"message": "Post created successfully",
		"data":    post,
	})

}

// get posts
func PostData(c *gin.Context) {
	var posts []model.Post
	initialiser.DB.Find(&posts)

	c.JSON(200, gin.H{
		"message": "Post data successfully",
		"data":    posts,
	})
}

// get post by id

// update post

// delete post
