package contollers

import (
	"net/http"

	"example/web-service-gin/initialiser"
	model "example/web-service-gin/models"

	"github.com/gin-gonic/gin"
)

func PostCreate(c *gin.Context) {
	var rqBody struct {
		Title string `json:"title" binding:"required"`
		Body  string `json:"body" binding:"required"`
	}

	if err := c.ShouldBindJSON(&rqBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	post := model.Post{Title: rqBody.Title, Body: rqBody.Body}
	result := initialiser.DB.Create(&post)

	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Post created successfully",
		"data":    post,
	})
}

// get all posts
func PostData(c *gin.Context) {
	var posts []model.Post
	initialiser.DB.Find(&posts)

	c.JSON(http.StatusOK, gin.H{
		"message": "Post data successfully",
		"data":    posts,
	})
}

// get post by id
func GetPostByID(c *gin.Context) {
	id := c.Param("id")
	var post model.Post

	result := initialiser.DB.First(&post, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Post not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Post fetched successfully",
		"data":    post,
	})
}

// update post
func UpdatePost(c *gin.Context) {
	id := c.Param("id")
	var post model.Post

	// find post
	if err := initialiser.DB.First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Post not found",
		})
		return
	}

	var rqBody struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}

	if err := c.ShouldBindJSON(&rqBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// update fields
	post.Title = rqBody.Title
	post.Body = rqBody.Body

	initialiser.DB.Save(&post)

	c.JSON(http.StatusOK, gin.H{
		"message": "Post updated successfully",
		"data":    post,
	})
}

// delete post
func DeletePost(c *gin.Context) {
	id := c.Param("id")
	var post model.Post

	if err := initialiser.DB.First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Post not found",
		})
		return
	}

	initialiser.DB.Delete(&post)

	c.JSON(http.StatusOK, gin.H{
		"message": "Post deleted successfully",
	})
}
