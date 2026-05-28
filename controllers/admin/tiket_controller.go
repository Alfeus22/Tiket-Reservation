package admin

import (
	"net/http"

	"github.com/Alfeus22/Tiket-go/models"
	"github.com/Alfeus22/Tiket-go/repositories"
	"github.com/gin-gonic/gin"
)

type TiketController struct {
	tiketRepo *repositories.TiketRepository
}

func NewTiketRepository(repo *repositories.TiketRepository) *TiketController {
	return &TiketController{
		tiketRepo: repo,
	}

}

//  create order tiket

func (ctrl *TiketController) CreateTiket(c *gin.Context) {

	var input struct {
		ID_EVENT uint   `json:"id_event"`
		Stock    int    `json:"stock"`
		Price    int    `json:"price"`
		Image    string `json:"image"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	tiket := models.Tiket{
		ID_EVENT: input.ID_EVENT,
		Stock:    input.Stock,
		Price:    input.Price,
		Image:    input.Image,
	}

	if err := ctrl.tiketRepo.CreateOrderTiket(&tiket); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat tiket"})
		return
	}
	c.JSON(201, gin.H{
		"message": "berhasil membuat tiket",
		"data":    tiket,
	})

}
