package utils

import "github.com/gin-gonic/gin"

func ValidationError(c *gin.Context, fields map[string]string) {
	c.JSON(400, gin.H{
		"error": "validation failed",
		"fields": fields,
	})
}

func Error(c *gin.Context, code int, message string) {
	c.JSON(code, gin.H{"error": message})
}