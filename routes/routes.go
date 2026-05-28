package routes

import (
	"github.com/Alfeus22/Tiket-go/controllers"
	admin "github.com/Alfeus22/Tiket-go/controllers/admin"
	"github.com/Alfeus22/Tiket-go/repositories"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	userRepo := repositories.NewUserReposiroty()
	authCtrl := controllers.NewAuthController(userRepo)

	r.POST("/register", authCtrl.Register)
	r.POST("/login", authCtrl.Login)

	eventRepo := repositories.NewEventRepository()
	eventCtrl := admin.NewEventRepository(eventRepo)

	// Event
	r.POST("/createEvent", eventCtrl.CreateEvents)

	tiketRepo := repositories.NewTiketRepository()
	tiketCtrl := admin.NewTiketRepository(tiketRepo)
	// TIKET
	r.POST("createTiket", tiketCtrl.CreateTiket)

}
