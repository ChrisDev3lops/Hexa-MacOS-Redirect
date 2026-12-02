package managers

import (
	"encoding/base64"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"evora/src/config"
	"evora/src/database"
	"evora/src/utils"
)

const (
	TokenAccess  = "access"
	TokenRefresh = "refresh"
	ExpiresIn    = 28800
	maxDeviceID  = 1000000000
)

func Sign(claims jwt.MapClaims, secret string) string {
	if _, ok := claims["iat"]; !ok {
		claims["iat"] = time.Now().Unix()
	}
	s, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	return s
}

func CreateToken(clientID, grantType string, user *database.User, tokenType string) (string, error) {
	am := "refresh"
	if tokenType == TokenAccess {
		am = grantType
	}
	now := time.Now()
	claims := jwt.MapClaims{
		"app":           "fortnite",
		"sub":           user.AccountID,
		"dvid":          rand.IntN(maxDeviceID),
		"mver":          false,
		"clid":          clientID,
		"dn":            user.Username,
		"am":            am,
		"p":             base64.StdEncoding.EncodeToString([]byte(utils.UUID())),
		"iai":           user.AccountID,
		"sec":           1,
		"clsvc":         "fortnite",
		"t":             "s",
		"ic":            true,
		"jti":           utils.UUID(),
		"creation_date": utils.ISOOf(now),
		"expires_in":    ExpiresIn,
		"iat":           now.Unix(),
		"exp":           now.Unix() + ExpiresIn,
	}
	token := Sign(claims, config.Get().JWTSecret)

	database.AddToken(database.Token{AccountID: user.AccountID, Type: tokenType + "token", Token: token})
	return token, nil
}

func CleanToken(raw string) string {
	t := strings.TrimSpace(raw)
	if len(t) > 7 && strings.EqualFold(t[:7], "bearer ") {
		t = t[7:]
	}
	return strings.TrimPrefix(t, "eg1~")
}

func Decode(token string) jwt.MapClaims {
	claims := jwt.MapClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(CleanToken(token), claims); err != nil {
		return nil
	}
	return claims
}

func AccountFromToken(raw string) string {
	c := Decode(raw)
	if c == nil {
		return ""
	}
	return utils.Str(c["sub"])
}

func VerifyToken(r *http.Request) (*database.User, bool) {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return nil, false
	}
	accountID := AccountFromToken(auth)
	if accountID == "" {
		return nil, false
	}
	user, err := database.UserByID(accountID)
	if err != nil || user.Banned {
		return nil, false
	}
	return user, true
}
