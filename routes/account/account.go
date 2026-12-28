package account

import (
	"strconv"

	basemath "github.com/antonybholmes/go-sys/math"
	"github.com/antonybholmes/go-users/session"
	"github.com/rs/zerolog/log"

	historycache "github.com/antonybholmes/go-users/cache/history"
	userdb "github.com/antonybholmes/go-users/db"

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

	logins, ok := historycache.Get(c.Request.Context(), validator.User.ID)

	if ok {
		log.Debug().Msgf("Found login history for user %s", validator.User.ID.String())
		web.MakeDataResp(c, "", logins)
		return
	}

	// Oh dear, not in cache, need to fetch from DB

	loginHistory := GetLoginHistory(c)

	logins, err = userdb.LoginHistory(c.Request.Context(), validator.User.ID, loginHistory, false)
	if err != nil {
		web.BadReqResp(c, err)
		return
	}

	// Cache the login history for future requests
	historycache.Set(c.Request.Context(), validator.User.ID, logins)

	web.MakeDataResp(c, "", logins)
}
