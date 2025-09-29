package controllers

import (
	"project-buku/config"
	"project-buku/models"
	"project-buku/utils"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

var secretKey = []byte("secret-key")

func Login(c *gin.Context) {
	var user models.User
	var req models.User

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := config.DB.QueryRow("SELECT id, username, password FROM users WHERE username=$1", req.Username).
		Scan(&user.ID, &user.Username, &user.Password)

	if err != nil || !utils.CheckPasswordHash(req.Password, user.Password) {
		c.JSON(401, gin.H{"error": "Invalid username/password"})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * 2).Unix(),
	})

	tokenString, _ := token.SignedString(secretKey)

	c.JSON(200, gin.H{
		"token": tokenString,
	})
}
