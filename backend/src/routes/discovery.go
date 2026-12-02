package routes

import (
	"os"

	"evora/src/server"
	"evora/src/utils"
)

const motdImage = "https://cdn1.epicgames.com/offer/fn/Blade_2560x1440_2560x1440-95718a8046a942675a0bc4d27560e2bb"

func discovery(app *server.App) {
	app.GET("/fortnite/api/discovery/accessToken/:branch", func(c *server.Ctx) {
		c.JSON(O{{"branchName", c.Param("branch")}, {"appId", "Fortnite"}, {"token", "Evora"}})
	})

	app.POST("/api/v2/discovery/surface/*", func(c *server.Ctx) {
		sendJSONFile(c, "src/resources/discovery.json")
	})

	app.POST("/api/v1/links/lock-status/:accountId/check", func(c *server.Ctx) {
		c.JSON(O{{"results", emptyArr()}, {"hasMore", false}})
	})

	app.POST("/api/v1/fortnite-br/surfaces/*/target", func(c *server.Ctx) {
		id := utils.UUID()
		c.JSON(O{
			{"contentType", "collection"},
			{"contentid", "fortnite-br-br-motd-collection"},
			{"tcid", id},
			{"contentMeta", `"` + id + `":[` + id + `]}`},
			{"contentItems", []O{{
				{"contentType", "content-item"},
				{"contentid", id},
				{"tcid", id},
				{"contentFields", O{
					{"Buttons", []O{{
						{"Action", O{
							{"_type", "MotdDiscoveryAction"},
							{"category", "set_br_playlists"},
							{"islandCode", "set_br_playlists"},
							{"shouldOpen", true},
						}},
						{"Style", "0"},
						{"Text", "Play Now"},
						{"_type", "Button"},
					}}},
					{"FullScreenBackground", O{
						{"Image", []O{
							{{"width", 1920}, {"height", 1080}, {"url", motdImage}},
							{{"width", 960}, {"height", 540}, {"url", motdImage}},
						}},
						{"_type", "FullScreenBackground"},
					}},
					{"FullScreenBody", "Evora Backend"},
					{"FullScreenTitle", "Evora"},
					{"TeaserBackground", O{
						{"Image", []O{{{"width", 1024}, {"height", 512}, {"url", motdImage}}}},
						{"_type", "TeaserBackground"},
					}},
					{"TeaserTitle", "Evora"},
					{"VerticalTextLayout", false},
				}},
				{"contentSchemaName", "DynamicMotd"},
				{"contentHash", "c93adbc7a8a9f94a916de62aa443e2d6"},
			}}},
		})
	})

	menu := func(c *server.Ctx) {
		const path = "src/resources/discovery/menu.json"
		if _, err := os.Stat(path); err != nil {
			sendJSONFile(c, "src/resources/discovery.json")
			return
		}
		sendJSONFile(c, path)
	}
	app.POST("/fortnite/api/game/v2/creative/discovery/surface/*", menu)
	app.POST("/api/v1/discovery/surface/*", menu)
}
