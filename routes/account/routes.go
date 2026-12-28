package account

import (
	"github.com/antonybholmes/go-edb-module-service/config"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup,
	rulesMiddleware gin.HandlerFunc,
	cfg *config.AppConfig) {

	accountGroup := r.Group("/account", rulesMiddleware)

	accountGroup.GET("", UserRoute)
	accountGroup.GET("/login-history", LoginHistoryRoute)

}
