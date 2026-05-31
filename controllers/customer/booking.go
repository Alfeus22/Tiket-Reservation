package customer

import (
	"net/http"
	"time"

	"github.com/Alfeus22/Tiket-go/models"
	"github.com/Alfeus22/Tiket-go/repositories"
	"github.com/gin-gonic/gin"
)

type BookingController struct {
	bookingRepo *repositories.BookingRepository
}

func NewBookingRepository(repo *repositories.BookingRepository) *BookingController {
	return &BookingController{
		bookingRepo: repo,
	}
}

// create booking by user
func (ctrl *BookingController) CreateBooking(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "login terlebih dahulu"})
		return
	}

	var userID uint
	switch v := userIDVal.(type) {
	case uint:
		userID = v
	case float64:
		userID = uint(v)
	case int:
		userID = uint(v)
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Tipe data user ID tidak valid "})
		return
	}

	var input struct {
		ID_TIKET uint `json:"id_tiket"`
		Amount   int  `json:"amount"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	booking := models.Booking{
		ID_TIKET:      input.ID_TIKET,
		ID_USER:       userID,
		Amount:        input.Amount,
		CreateAt:      time.Now(),
		StatusPayment: "PENDING",
	}

	if err := ctrl.bookingRepo.CreateRepository(&booking); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal book tiket"})
		return
	}

	c.JSON(201, gin.H{
		"message": "berhasil booking tiket",
		"data":    booking,
	})

}
