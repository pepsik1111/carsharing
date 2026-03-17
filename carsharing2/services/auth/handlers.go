package main

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Секретный ключ для подписи токенов (В реальном проекте хранить в ENV!)
var jwtKey = []byte("super_secret_key_diplom")

// Структура для токена
type Claims struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func registerHandler(dbConn any) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}

		// 1. Хешируем пароль перед сохранением
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
			return
		}

		// 2. Сохраняем пользователя
		// Используем QueryRow чтобы вернуть ID созданного юзера (пригодится)
		var userID int
		err = dbConn.(*sql.DB).QueryRow(
			"INSERT INTO users(email, password) VALUES($1, $2) RETURNING id",
			req.Email, string(hashedPassword),
		).Scan(&userID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User likely already exists"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "registered", "user_id": userID})
	}
}

func loginHandler(dbConn any) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}

		// 1. Ищем пользователя в БД
		var dbID int
		var dbHash string
		row := dbConn.(*sql.DB).QueryRow("SELECT id, password FROM users WHERE email=$1", req.Email)
		err := row.Scan(&dbID, &dbHash)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
			return
		}

		// 2. Сравниваем присланный пароль с хешем из БД
		err = bcrypt.CompareHashAndPassword([]byte(dbHash), []byte(req.Password))
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Wrong password"})
			return
		}

		// 3. Генерируем JWT токен
		expirationTime := time.Now().Add(24 * time.Hour)
		claims := &Claims{
			UserID: dbID,
			Email:  req.Email,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(expirationTime),
			},
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString(jwtKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"token": tokenString})
	}
}
