package admin

import (
	"net/http"
	"time"

	"github.com/Alfeus22/Tiket-go/models"
	"github.com/Alfeus22/Tiket-go/repositories"
	"github.com/gin-gonic/gin"
)

type EventController struct {
	eventRepo *repositories.EventRepository
}

func NewEventRepository(repo *repositories.EventRepository) *EventController {
	return &EventController{
		eventRepo: repo,
	}
}

// create event
func (ctrl *EventController) CreateEvents(c *gin.Context) {
	var input struct {
		NameEvent string `json:"name_event"`
		DateStr   string `json:"time_event"`
		Desc      string `json:"desc"`
		Organizer string `json:"organizer"`
		Location  string `json:"location"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// konversi tanggal
	parseDate, err := time.Parse("2006-01-02 15:04", input.DateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format tanggal salah gunakan format YYYY-MM-DD HH:MM"})
		return
	}

	event := models.Events{
		NameEvent: input.NameEvent,
		DateEvent: parseDate,
		Desc:      input.Desc,
		Organizer: input.Organizer,
		Location:  input.Location,
	}

	if err := ctrl.eventRepo.Create(&event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat event"})
		return
	}

	c.JSON(201, gin.H{
		"message": "event berhasil dibuat",
		"event":   event,
	})

}
