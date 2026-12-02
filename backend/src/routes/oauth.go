package routes

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"evora/src/accounts"
	"evora/src/config"
	"evora/src/database"
	"evora/src/managers"
	"evora/src/server"
	"evora/src/utils"
)

const (
	refreshLifetime  = 86400
	farFutureExpiry  = "9999-12-02T01:12:01.100Z"
	eosOrganization  = "o-aa83a0a9bc45e98c80c1b1c9d92e9e"
	eosProductUser   = "00021c6e5a3e42cdbbdf174562fd6afc"
	eosOrgUser       = "0001103f1a9b43b1a5a3defb29deaffb"
	eosDeployment    = "62a9473a2dca46b29ccf17577fcf42d7"
	eosTokenExpires  = 1966580379
	eosTokenIssuedAt = 1966576779
)

var eosFeatures = []string{
	"AntiCheat", "CommerceService", "Connect", "ContentService", "Ecom", "EpicConnect",
	"Inventories", "LockerService", "MagpieService", "MatchmakingService", "PCBService", "QuestService", "Stats",
}

func clientIDFromBasic(header string) string {
	parts := strings.SplitN(header, " ", 2)
	if len(parts) < 2 {
		return ""
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(parts[1]))
	if err != nil {
		return ""
	}
	return strings.SplitN(string(decoded), ":", 2)[0]
}

func removeTokens(accountID string) {
	database.RemoveTokens(accountID)
}

func issueTokens(c *server.Ctx, user *database.User, clientID, grantType, deviceID string) {
	removeTokens(user.AccountID)
	access, err := managers.CreateToken(clientID, grantType, user, managers.TokenAccess)
	if err != nil {
		c.Error(err)
		return
	}
	refresh, err := managers.CreateToken(clientID, grantType, user, managers.TokenRefresh)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(O{
		{"access_token", "eg1~" + access},
		{"expires_in", managers.ExpiresIn},
		{"expires_at", farFutureExpiry},
		{"token_type", "bearer"},
		{"account_id", user.AccountID},
		{"client_id", clientID},
		{"internal_client", true},
		{"client_service", "fortnite"},
		{"refresh_token", "eg1~" + refresh},
		{"refresh_expires", refreshLifetime},
		{"refresh_expires_at", farFutureExpiry},
		{"displayName", user.Username},
		{"app", "fortnite"},
		{"in_app_id", user.AccountID},
		{"device_id", deviceID},
	})
}

func login(c *server.Ctx, name, password, clientID, grantType, deviceID string) {
	user, err := accounts.Login(name, password)
	switch {
	case errors.Is(err, accounts.ErrBanned):
		c.JSON(O{{"error", err.Error()}}, http.StatusForbidden)
	case errors.Is(err, accounts.ErrInvalidCredentials):
		c.JSON(O{{"error", err.Error()}}, http.StatusBadRequest)
	case err != nil:
		c.Error(err)
	default:
		issueTokens(c, user, clientID, grantType, deviceID)
	}
}

func oauth(app *server.App) {
	app.POST("/account/api/oauth/token", func(c *server.Ctx) {
		authHeader := c.Header("Authorization")
		if authHeader == "" {
			c.JSON(O{{"error", "Missing Authorization header"}}, http.StatusBadRequest)
			return
		}
		clientID := clientIDFromBasic(authHeader)
		if clientID == "" {
			c.JSON(emptyArr(), http.StatusNotFound)
			return
		}

		body := c.Form()
		deviceID := c.Header("X-Epic-Device-Id")
		if deviceID == "" {
			deviceID = utils.UUID()
		}

		switch body["grant_type"] {
		case "client_credentials":
			access := managers.Sign(jwt.MapClaims{"jti": utils.UUID()}, config.Get().JWTSecret)
			c.JSON(O{
				{"access_token", "eg1~" + access},
				{"expires_in", managers.ExpiresIn},
				{"expires_at", farFutureExpiry},
				{"token_type", "bearer"},
				{"client_id", utils.UUID()},
				{"internal_client", true},
				{"client_service", "fortnite"},
			})

		case "refresh_token":
			refreshToken := body["refresh_token"]
			if refreshToken == "" {
				c.JSON(O{{"error", "Missing refresh_token in request body"}}, http.StatusBadRequest)
				return
			}
			stored, found := database.FindToken(managers.CleanToken(refreshToken))
			if !found {
				c.JSON(O{{"error", "Invalid Refresh Token."}}, http.StatusBadRequest)
				return
			}
			user, err := database.UserByID(stored.AccountID)
			if err != nil {
				c.JSON(O{{"error", "Invalid Refresh Token."}}, http.StatusBadRequest)
				return
			}
			issueTokens(c, user, clientID, "refresh_token", deviceID)

		case "password":
			if body["username"] == "" {
				c.JSON(O{{"error", "Missing username or password in request body"}}, http.StatusBadRequest)
				return
			}
			login(c, body["username"], body["password"], clientID, "password", deviceID)

		case "exchange_code", "authorization_code":
			code := body["exchange_code"]
			if code == "" {
				code = body["code"]
			}
			if code == "" {
				c.JSON(O{{"error", "Missing exchange code in request body"}}, http.StatusBadRequest)
				return
			}
			login(c, code, "", clientID, body["grant_type"], deviceID)

		case "device_auth":
			user, err := database.UserByID(body["account_id"])
			if err != nil {
				c.JSON(O{{"error", "Invalid account credentials"}}, http.StatusBadRequest)
				return
			}
			issueTokens(c, user, clientID, "device_auth", deviceID)

		default:
			c.JSON(O{{"error", "grant_type_not_implemented"}}, http.StatusBadRequest)
		}
	})

	app.GET("/account/api/oauth/verify", func(c *server.Ctx) {
		token := managers.CleanToken(c.Header("Authorization"))
		claims := managers.Decode(token)
		accountID, displayName := "", ""
		if claims != nil {
			accountID, displayName = utils.Str(claims["sub"]), utils.Str(claims["dn"])
		}
		c.JSON(O{
			{"token", token},
			{"session_id", utils.ID()},
			{"token_type", "bearer"},
			{"account_id", accountID},
			{"client_id", utils.UUID()},
			{"internal_client", true},
			{"client_service", "fortnite"},
			{"expires_in", managers.ExpiresIn},
			{"expires_at", farFutureExpiry},
			{"app", "fortnite"},
			{"auth_method", "password"},
			{"device_id", utils.UUID()},
			{"displayName", displayName},
			{"in_app_id", accountID},
		})
	})

	app.POST("/auth/v1/oauth/token", func(c *server.Ctx) {
		body := c.Form()
		access := managers.Sign(jwt.MapClaims{
			"clientId":           utils.UUID(),
			"role":               "GameClient",
			"productId":          "prod-fn",
			"iss":                "eos",
			"env":                "prod",
			"nonce":              "NUBjE_gKkk2Xvhdr54YOCA",
			"organizationId":     eosOrganization,
			"features":           eosFeatures,
			"productUserId":      eosProductUser,
			"organizationUserId": eosOrgUser,
			"clientIp":           "127.0.0.1",
			"deploymentId":       body["deployment_id"],
			"sandboxId":          "fn",
			"tokenType":          "userToken",
			"exp":                eosTokenExpires,
			"iat":                eosTokenIssuedAt,
			"jti":                "589e0b0ee6d3444981eac054ac1425a2",
		}, utils.UUID())
		idToken := managers.Sign(jwt.MapClaims{
			"aud":       utils.UUID(),
			"sub":       utils.UUID(),
			"pfsid":     "fn",
			"pfdid":     utils.UUID(),
			"iss":       "http://127.0.0.1:443/auth/v1/oauth",
			"exp":       eosTokenExpires,
			"tokenType": "idToken",
			"iat":       eosTokenIssuedAt,
			"pfpid":     "prod-fn",
		}, utils.UUID())

		c.JSON(O{
			{"access_token", access},
			{"token_type", "bearer"},
			{"expires_at", "9999-12-27T12:46:19.086Z"},
			{"nonce", body["nonce"]},
			{"features", eosFeatures},
			{"organization_id", eosOrganization},
			{"product_id", "prod-fn"},
			{"sandbox_id", "fn"},
			{"deployment_id", eosDeployment},
			{"organization_user_id", eosOrgUser},
			{"product_user_id", eosProductUser},
			{"product_user_id_created", false},
			{"id_token", idToken},
			{"expires_in", managers.ExpiresIn},
		})
	})

	app.POST("/epic/oauth/v2/token", func(c *server.Ctx) {
		body := c.Form()
		refreshToken := body["refresh_token"]
		claims := managers.Decode(refreshToken)
		if claims == nil {
			c.JSON(O{})
			return
		}
		user, err := database.UserByName(utils.Str(claims["dn"]))
		if err != nil {
			c.JSON(O{})
			return
		}
		access := managers.Sign(jwt.MapClaims{"email": user.Email, "password": user.Password, "type": "access"}, config.Get().JWTSecret)
		c.JSON(O{
			{"scope", body["scope"]},
			{"token_type", "bearer"},
			{"access_token", access},
			{"expires_in", managers.ExpiresIn},
			{"expires_at", "9999-12-31T23:59:59.999Z"},
			{"refresh_token", refreshToken},
			{"refresh_expires_in", refreshLifetime},
			{"refresh_expires_at", "9999-12-31T23:59:59.999Z"},
			{"account_id", user.AccountID},
			{"client_id", utils.UUID()},
			{"application_id", utils.UUID()},
			{"selected_account_id", user.AccountID},
			{"id_token", utils.UUID()},
		})
	})

	app.POST("/epic/oauth/v2/revoke", func(c *server.Ctx) {
		c.NoContent()
	})

	app.DELETE("/account/api/oauth/sessions/kill", func(c *server.Ctx) {
		c.NoContent()
	})

	app.DELETE("/account/api/oauth/sessions/kill/:token", func(c *server.Ctx) {
		c.NoContent()
	})
}
