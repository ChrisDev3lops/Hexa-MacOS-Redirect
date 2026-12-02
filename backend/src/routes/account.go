package routes

import (
	"strings"

	"evora/src/database"
	"evora/src/server"
	"evora/src/utils"
)

const (
	maxAccountLookup = 100
	maxSearchResults = 100
)

func account(app *server.App) {
	app.GET("/account/api/public/account/:accountid", func(c *server.Ctx) {
		user, err := database.UserByID(c.Param("accountid"))
		if err != nil {
			c.JSON(emptyArr(), 404)
			return
		}
		c.JSON(O{
			{"id", user.AccountID},
			{"displayName", user.Username},
			{"email", user.Email},
			{"failedLoginAttempts", 0},
			{"lastLogin", utils.ISO()},
			{"numberOfDisplayNameChanges", 0},
			{"ageGroup", "UNKNOWN"},
			{"headless", false},
			{"country", "US"},
			{"lastName", "Server"},
			{"preferredLanguage", "en"},
			{"canUpdateDisplayName", false},
			{"tfaEnabled", false},
			{"emailVerified", true},
			{"minorVerified", false},
			{"minorExpected", false},
			{"minorStatus", "NOT_MINOR"},
			{"cabinedMode", false},
			{"hasHashedEmail", false},
		})
	})

	app.GET("/account/api/public/account", func(c *server.Ctx) {
		ids := c.Queries("accountId")
		users := database.UsersByIDs(ids, maxAccountLookup)
		if len(users) == 0 {
			c.JSON(emptyArr(), 404)
			return
		}
		out := make([]O, 0, len(users))
		for _, u := range users {
			out = append(out, O{{"id", u.AccountID}, {"displayName", u.Username}, {"externalAuths", O{}}})
		}
		c.JSON(out)
	})

	app.GET("/account/api/public/account/displayName/:username", func(c *server.Ctx) {
		user, err := database.UserByName(c.Param("username"))
		if err != nil {
			c.JSON(emptyArr(), 404)
			return
		}
		c.JSON(O{{"id", user.AccountID}, {"displayName", user.Username}, {"externalAuths", O{}}})
	})

	app.GET("/account/api/public/account/:accountId/externalAuths", func(c *server.Ctx) {
		c.JSON(emptyArr())
	})

	app.POST("/account/api/public/account/:accountId/externalAuths", func(c *server.Ctx) {
		c.JSON(emptyArr())
	})

	app.GET("/api/v1/search", func(c *server.Ctx) {
		prefix := c.Query("prefix")
		platform := c.Query("platform")
		if prefix == "" {
			c.JSON(O{})
			return
		}
		lower := strings.ToLower(prefix)
		users := database.SearchUsers(lower, maxSearchResults)
		out := make([]O, 0, len(users))
		for i, u := range users {
			matchType := "prefix"
			if lower == u.Username {
				matchType = "exact"
			}
			out = append(out, O{
				{"accountId", u.AccountID},
				{"matches", []O{{{"value", u.Username}, {"platform", platform}}}},
				{"matchType", matchType},
				{"epicMutuals", 0},
				{"sortPosition", i},
			})
		}
		c.JSON(out)
	})

	app.GET("/fortnite/api/game/v2/privacy/account/:accountId", func(c *server.Ctx) {
		c.JSON(O{{"accountId", c.Param("accountId")}, {"optOutOfPublicLeaderboards", false}})
	})
}
