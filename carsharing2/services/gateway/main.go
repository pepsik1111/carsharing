package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/gin-gonic/gin"
)

// Функция-прокси. Она создает обработчик, который пересылает запрос на target (целевой сервис)
func proxy(targetHost string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Парсим адрес целевого сервиса (например, http://auth:8001)
		remote, err := url.Parse(targetHost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid proxy target"})
			return
		}

		// Создаем ReverseProxy
		proxy := httputil.NewSingleHostReverseProxy(remote)

		// Настраиваем, чтобы заголовки не терялись
		proxy.Director = func(req *http.Request) {
			req.Header = c.Request.Header
			req.Host = remote.Host
			req.URL.Scheme = remote.Scheme
			req.URL.Host = remote.Host
			req.URL.Path = c.Request.URL.Path // Сохраняем путь (/login, /cars и т.д.)
		}

		// Выполняем запрос
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

func main() {
	r := gin.Default()

	// --- МАРШРУТИЗАЦИЯ ---

	// 1. Сервис AUTH (http://auth:8001)
	r.POST("/register", proxy("http://auth:8001"))
	r.POST("/login", proxy("http://auth:8001"))

	// 2. Сервис CARS (http://cars:8002)
	r.GET("/cars", proxy("http://cars:8002"))

	// 3. Сервис ORDERS (http://orders:8003)
	// Обрати внимание: мы просто перечисляем все ручки, которые есть в Orders
	r.POST("/rent", proxy("http://orders:8003"))
	r.POST("/stop_rent", proxy("http://orders:8003"))
	r.GET("/history", proxy("http://orders:8003"))

	fmt.Println("🚀 Gateway running on :8080")
	r.Run(":8080")
}
