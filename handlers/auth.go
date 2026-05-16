package handlers

import (
	"net/http"
	"time"

	"golang-auth/database"
	"golang-auth/middleware"
	"golang-auth/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func Signup(c *gin.Context) {

	var user models.User

	c.BindJSON(&user)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(user.Password), 14)
	user.Password = string(hashedPassword)

	if user.Role == "" {
		user.Role = "user"
	}

	database.DB.Create(&user)

	c.JSON(http.StatusOK, gin.H{
		"message": "User registered successfully",
	})
}

func Login(c *gin.Context) {

	var input models.User
	var user models.User

	c.BindJSON(&input)

	database.DB.Where("email = ?", input.Email).First(&user)

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid credentials",
		})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email": user.Email,
		"role":  user.Role,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, _ := token.SignedString(middleware.JwtKey)

	c.JSON(http.StatusOK, gin.H{
		"token": tokenString,
	})
}

func Profile(c *gin.Context) {

	email, _ := c.Get("email")

	var user models.User

	database.DB.Where("email = ?", email).First(&user)

	c.JSON(http.StatusOK, user)
}

func GetUsers(c *gin.Context) {

	role, _ := c.Get("role")

	if role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Access denied",
		})
		return
	}

	var users []models.User

	database.DB.Find(&users)

	c.JSON(http.StatusOK, users)
}