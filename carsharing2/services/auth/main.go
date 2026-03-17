package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	db := dbConnect()
	r := gin.Default()

	r.POST("/register", registerHandler(db))
	r.POST("/login", loginHandler(db))

	r.Run(":8001")
}
