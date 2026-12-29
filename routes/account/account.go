package account

import (
	"strconv"

	basemath "github.com/antonybholmes/go-sys/math"
	"github.com/antonybholmes/go-users/session"
	"github.com/rs/zerolog/log"

	historycache "github.com/antonybholmes/go-users/cache/history"

	"github.com/antonybholmes/go-web"

	"github.com/gin-gonic/gin"
)

const (
	DefaultLoginHistory = 5
	MaxLoginHistory     = 100
)

func GetLoginHistory(c *gin.Context) int {
	loginHistory, err := strconv.Atoi(c.Query("history"))

	if err != nil {
		loginHistory = DefaultLoginHistory
	}

	loginHistory = basemath.Clamp(loginHistory, 1, MaxLoginHistory)

	return loginHistory
}

// Read the account session. Can also be used to determin if session is valid
func UserRoute(c *gin.Context) {

	validator, err := session.
		NewValidator(c).
		LoadAuthUserFromToken().
		Ok()

	if err != nil {
		web.BadReqResp(c, err)
		return
	}

	web.MakeDataResp(c, "", validator.User)
}

func LoginHistoryRoute(c *gin.Context) {

	validator, err := session.NewValidator(c).LoadBasicUserFromToken().Ok()

	if err != nil {
		web.BadReqResp(c, err)
		return
	}

	loginHistory := GetLoginHistory(c)

	logins, err := historycache.Get(c.Request.Context(), validator.User.ID, loginHistory)

	if err != nil {
		log.Debug().Msgf("Login history not found for user %s", validator.User.ID.String())
		web.BadReqResp(c, err)
		return
	}

	web.MakeDataResp(c, "", logins)
}
