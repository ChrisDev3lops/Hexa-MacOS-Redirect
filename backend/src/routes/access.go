package routes

import (
	"evora/src/database"
	"evora/src/server"
)

func access(app *server.App) {
	app.GET("/fortnite/api/v2/versioncheck/:platform", func(c *server.Ctx) {
		c.JSON(O{{"type", "NO_UPDATE"}})
	})

	app.GET("/fortnite/api/versioncheck", func(c *server.Ctx) {
		c.JSON(O{{"type", "NO_UPDATE"}})
	})

	app.GET("/waitingroom/api/waitingroom", func(c *server.Ctx) {
		c.NoContent()
	})

	app.POST("/publickey/v2/publickey", func(c *server.Ctx) {
		c.JSON(emptyArr())
	})

	app.GET("/epic/id/v2/sdk/accounts", func(c *server.Ctx) {
		user, _ := database.UserByID(c.Query("accountId"))
		id, name := "", ""
		if user != nil {
			id, name = user.AccountID, user.Username
		}
		c.JSON([]O{{
			{"accountId", id},
			{"displayName", name},
			{"preferredLanguage", "en"},
			{"cabinedMode", false},
			{"empty", false},
		}})
	})

	app.GET("/launcher/api/public/distributionpoints", func(c *server.Ctx) {
		c.JSON(O{{"distributions", []string{
			"https://epicgames-download1.akamaized.net/",
			"https://download.epicgames.com/",
			"https://download2.epicgames.com/",
			"https://download3.epicgames.com/",
			"https://download4.epicgames.com/",
			"https://fastly-download.epicgames.com/",
		}}})
	})

	app.GET("/fortnite/api/receipts/v1/account/:accountid/receipts", func(c *server.Ctx) {
		c.JSON(O{})
	})

	app.GET("/fortnite/api/entitlementCheck", func(c *server.Ctx) {
		c.JSON(emptyArr(), 200)
	})

	app.POST("/datarouter/api/v1/public/data", func(c *server.Ctx) {
		c.JSON(emptyArr(), 200)
	})

	app.POST("/datarouter/api/v1/public/data/clients", func(c *server.Ctx) {
		c.JSON(emptyArr(), 200)
	})

	app.POST("/fortnite/api/game/v2/tryPlayOnPlatform/account/*", func(c *server.Ctx) {
		c.SetHeader("Content-Type", "text/plain")
		c.Text("true")
	})

	app.GET("/fortnite/api/game/v2/enabled_features", func(c *server.Ctx) {
		c.JSON(emptyArr())
	})

	app.POST("/fortnite/api/game/v2/grant_access/*", func(c *server.Ctx) {
		c.JSON(emptyArr(), 200)
	})

	app.GET("/eulatracking/api/shared/agreements/fn", func(c *server.Ctx) {
		c.JSON(O{})
	})

	app.GET("/eulatracking/api/public/agreements/fn/account/:accountId", func(c *server.Ctx) {
		c.NoContent()
	})

	app.GET("/fortnite/api/game/v2/br-inventory/account/:accountId", func(c *server.Ctx) {
		c.JSON(O{{"stash", O{{"globalcash", 0}}}})
	})

	app.GET("/socialban/api/public/v1/:accountId", func(c *server.Ctx) {
		c.JSON(O{{"bans", emptyArr()}, {"warnings", emptyArr()}})
	})

	app.GET("/fortnite/api/statsv2/account/:accountId", func(c *server.Ctx) {
		c.JSON(O{{"startTime", 0}, {"endTime", 0}, {"stats", O{}}, {"accountId", c.Param("accountId")}})
	})

	app.GET("/statsproxy/api/statsv2/account/:accountId", func(c *server.Ctx) {
		c.JSON(O{{"startTime", 0}, {"endTime", 0}, {"stats", O{}}, {"accountId", c.Param("accountId")}})
	})

	app.POST("/statsproxy/api/statsv2/query", func(c *server.Ctx) {
		c.JSON(emptyArr())
	})

	app.GET("/fortnite/api/stats/accountId/:accountId/bulk/window/alltime", func(c *server.Ctx) {
		c.JSON(emptyArr())
	})

	app.POST("/fortnite/api/feedback/*", func(c *server.Ctx) {
		c.JSON(emptyArr(), 200)
	})

	app.POST("/fortnite/api/statsv2/query", func(c *server.Ctx) {
		c.JSON(emptyArr())
	})

	app.GET("/presence/api/v1/_/:accountId/settings/subscriptions", func(c *server.Ctx) {
		c.JSON(emptyArr())
	})

	app.GET("/api/v1/Fortnite/get", func(c *server.Ctx) {
		c.JSON(O{})
	})

	app.GET("/region", func(c *server.Ctx) {
		c.JSON(O{
			{"continent", O{{"code", "NA"}, {"geoname_id", 6255149}, {"names", O{{"en", "North America"}}}}},
			{"country", O{{"iso_code", "US"}, {"names", O{{"en", "United States"}}}}},
			{"subdivisions", emptyArr()},
		})
	})
}
