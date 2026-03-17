package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()

	r.POST("/send", func(c *gin.Context) {
		var req struct {
			Email string `json:"email"`
		}
		c.BindJSON(&req)
		sendMail(req.Email)
		c.JSON(200, gin.H{"status": "sent"})
	})

	r.Run(":8004")
}
