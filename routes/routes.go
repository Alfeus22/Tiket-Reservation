package routes

import (
	"github.com/Alfeus22/Tiket-go/controllers"
	"github.com/Alfeus22/Tiket-go/repositories"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	userRepo := repositories.NewUserReposiroty()
	authCtrl := controllers.NewAuthController(userRepo)

	r.POST("/register", authCtrl.Register)
	r.POST("/login", authCtrl.Login)

}
