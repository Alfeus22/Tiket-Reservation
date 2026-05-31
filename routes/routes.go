package routes

import (
	"github.com/Alfeus22/Tiket-go/controllers"
	admin "github.com/Alfeus22/Tiket-go/controllers/admin"
	customer "github.com/Alfeus22/Tiket-go/controllers/customer"
	middlewares "github.com/Alfeus22/Tiket-go/midllewares"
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
	r.POST("/createTiket", tiketCtrl.CreateTiket)

	// USER
	bookingRepo := repositories.NewBookingRepository()
	bookingCtrl := customer.NewBookingRepository(bookingRepo)
	protected := r.Group("/api")
	protected.Use(middlewares.AuthMiddleware())
	{
		protected.POST("/Booking", bookingCtrl.CreateBooking)
	}
}
