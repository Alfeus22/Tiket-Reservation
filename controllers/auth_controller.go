package controllers

import (
	"net/http"
	"os"
	"time"

	"github.com/Alfeus22/Tiket-go/config"
	"github.com/Alfeus22/Tiket-go/models"
	"github.com/Alfeus22/Tiket-go/repositories"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthController struct {
	userRepo *repositories.UserRepository
}

func NewAuthController(repo *repositories.UserRepository) *AuthController {
	return &AuthController{
		userRepo: repo,
	}
}

// register
func (ctrl *AuthController) Register(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// hasing passwod
	bytes, err := bcrypt.GenerateFromPassword([]byte(user.Password), 14)
	user.Password = string(bytes)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan ke database : " + err.Error()})
		return
	}

	c.JSON(201, gin.H{"message": "user berhasil dibuat"})

}

// login
func (ctrl *AuthController) Login(c *gin.Context) {
	var input struct {
		Identity string `gorm:"type:varchar(255);not null" json:"identity"`
		Password string `gorm:"type:varchar(255);not null" json:"password"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error :": err.Error()})
		return
	}

	if input.Identity == "" || input.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Field tidak boleh kosong"})
		return
	}

	//  cari username / email
	user, err := ctrl.userRepo.FindByIdentity(input.Identity)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username atau email salah"})
		return
	}
	// bandingkan password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password salah"})
		return
	}

	// generate jika password cocok
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &models.JWTClaims{
		UserID: user.ID,
		Role:   string(user.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	jwtSecretEnv := os.Getenv("JWT_SECRET")
	jwtSecret := []byte(jwtSecretEnv)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "berhasil login",
		"token":   tokenString,
	})

}
