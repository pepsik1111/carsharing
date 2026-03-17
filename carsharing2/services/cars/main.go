package main

import (
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	db := dbConnect()
	r := gin.Default()

	r.GET("/cars", func(c *gin.Context) {
		// Добавляем lat и lng в запрос
		rows, err := db.Query("SELECT id, model, is_available, lat, lng FROM cars")
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to query cars", "details": err.Error()})
			return
		}
		defer rows.Close()

		var cars []gin.H
		for rows.Next() {
			var id int
			var model string
			var free bool
			var lat, lng float64 // Новые переменные

			err := rows.Scan(&id, &model, &free, &lat, &lng)
			if err != nil {
				continue
			}

			cars = append(cars, gin.H{
				"id":    id,
				"model": model,
				"free":  free,
				"lat":   lat,
				"lng":   lng,
			})
		}
		c.JSON(200, cars)
	})

	r.Run(":8002")
}
