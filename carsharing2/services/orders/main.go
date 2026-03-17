package main

import (
	"bytes"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	db := dbConnect()
	r := gin.Default()

	// Группа с защитой (как мы делали ранее)
	protected := r.Group("/")
	protected.Use(AuthMiddleware())
	{
		protected.POST("/rent", func(c *gin.Context) {
			// 1. Получаем ID пользователя из токена (безопасно)
			userID, exists := c.Get("userID")
			userEmail, _ := c.Get("email")

			if !exists {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authorized"})
				return
			}

			var req struct {
				CarID int `json:"car_id"`
			}
			if err := c.BindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid car_id"})
				return
			}

			// --- НАЧАЛО ТРАНЗАКЦИИ ---
			tx, err := db.Begin()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start transaction"})
				return
			}

			// Шаг 2. Пытаемся забронировать машину
			// Ключевой момент: AND is_available=true
			// Если машина уже false, запрос выполнится, но затронет 0 строк.
			res, err := tx.Exec("UPDATE cars SET is_available=false WHERE id=$1 AND is_available=true", req.CarID)
			if err != nil {
				tx.Rollback() // Откат, если ошибка SQL
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error updating car"})
				return
			}

			rowsAffected, err := res.RowsAffected()
			if err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Error checking rows"})
				return
			}

			if rowsAffected == 0 {
				tx.Rollback()
				// 409 Conflict - стандартный код для таких ситуаций
				c.JSON(http.StatusConflict, gin.H{"error": "Car is already rented or does not exist"})
				return
			}

			// Шаг 3. Создаем запись о заказе
			// Обрати внимание: используем tx.Exec, а не db.Exec
			_, err = tx.Exec("INSERT INTO orders(user_id, car_id) VALUES($1, $2)", userID.(int), req.CarID)
			if err != nil {
				tx.Rollback()
				// Возвращаем доступность машины обратно (хотя Rollback это и так сделает, но для надежности)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
				return
			}

			// Шаг 4. Фиксируем транзакцию
			err = tx.Commit()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction"})
				return
			}
			// --- КОНЕЦ ТРАНЗАКЦИИ ---

			// Уведомление отправляем уже ПОСЛЕ успешной транзакции
			// Если сервис писем упадет, заказ всё равно считается успешным
			go func() {
				http.Post(
					"http://notify:8004/send",
					"application/json",
					bytes.NewBuffer([]byte(`{"email":"`+userEmail.(string)+`"}`)),
				)
			}()

			c.JSON(http.StatusOK, gin.H{"status": "car rented", "car_id": req.CarID})
		})

		const PricePerMinute = 10.0

		protected.POST("/stop_rent", func(c *gin.Context) {
			userID, exists := c.Get("userID")
			if !exists {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authorized"})
				return
			}

			var req struct {
				CarID int `json:"car_id"`
			}
			if err := c.BindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid car_id"})
				return
			}

			tx, err := db.Begin()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start transaction"})
				return
			}

			// 1. Получаем время начала аренды для активного заказа
			var startTime time.Time
			// Обрати внимание: мы ищем заказ, который ЕЩЕ НЕ завершен (is_finished=false)
			err = tx.QueryRow(
				"SELECT start_time FROM orders WHERE user_id=$1 AND car_id=$2 AND is_finished=false",
				userID.(int), req.CarID,
			).Scan(&startTime)

			if err != nil {
				tx.Rollback()
				c.JSON(http.StatusBadRequest, gin.H{"error": "Active order not found"})
				return
			}

			// 2. Считаем длительность и стоимость
			endTime := time.Now()
			// .Sub возвращает разницу, .Minutes() переводит в минуты (float64)
			durationMinutes := endTime.Sub(startTime).Minutes()

			// Округлим стоимость до 2 знаков (простая логика)
			if durationMinutes < 0 {
				durationMinutes = 0
			} // Защита от багов времени
			finalCost := durationMinutes * PricePerMinute

			// 3. Обновляем заказ: ставим статус, время конца и цену
			_, err = tx.Exec(
				"UPDATE orders SET is_finished=true, end_time=$1, cost=$2 WHERE user_id=$3 AND car_id=$4 AND is_finished=false",
				endTime, finalCost, userID.(int), req.CarID,
			)
			if err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update order"})
				return
			}

			// 4. Освобождаем машину
			_, err = tx.Exec("UPDATE cars SET is_available=true WHERE id=$1", req.CarID)
			if err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to free car"})
				return
			}

			err = tx.Commit()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit"})
				return
			}

			// Возвращаем чек пользователю
			c.JSON(http.StatusOK, gin.H{
				"status":  "rent finished",
				"car_id":  req.CarID,
				"minutes": int(durationMinutes),               // Показываем целые минуты
				"cost":    fmt.Sprintf("%.2f RUB", finalCost), // Красивый формат цены
			})
		})

		protected.GET("/history", func(c *gin.Context) {
			userID, exists := c.Get("userID")
			if !exists {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authorized"})
				return
			}

			// Выбираем только ЗАВЕРШЕННЫЕ поездки (is_finished = true)
			// JOIN позволяет получить название машины (c.model) вместо простого ID
			rows, err := db.Query(
				`SELECT o.id, c.model, o.start_time, o.end_time, o.cost 
				 FROM orders o 
				 JOIN cars c ON o.car_id = c.id 
				 WHERE o.user_id = $1 AND o.is_finished = true 
				 ORDER BY o.start_time DESC`,
				userID.(int),
			)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch history", "details": err.Error()})
				return
			}
			defer rows.Close()

			var history []gin.H
			for rows.Next() {
				var id int
				var model string
				var start, end time.Time
				var cost float64

				// Сканируем данные из базы в переменные
				if err := rows.Scan(&id, &model, &start, &end, &cost); err != nil {
					continue // Если одна строка битая, пропускаем её, но не ломаем весь список
				}

				history = append(history, gin.H{
					"order_id": id,
					"car":      model,
					"date":     start.Format("2006-01-02 15:04"), // Красивый формат даты
					"duration": int(end.Sub(start).Minutes()),    // Длительность в минутах
					"cost":     fmt.Sprintf("%.2f RUB", cost),
				})
			}

			// Если поездок нет, возвращаем пустой массив, а не null
			if history == nil {
				history = []gin.H{}
			}

			c.JSON(http.StatusOK, history)
		})

	}

	r.Run(":8003")
}
