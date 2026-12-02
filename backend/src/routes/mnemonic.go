package routes

import (
	"evora/src/server"
	"evora/src/utils"
)

func discoveryResults() []any {
	raw, err := readJSON("src/resources/discovery.json")
	if err != nil {
		return nil
	}
	panels := utils.Arr(utils.Path(raw, "Panels"))
	if len(panels) < 2 {
		return nil
	}
	pages := utils.Arr(utils.Path(panels[1], "Pages"))
	if len(pages) == 0 {
		return nil
	}
	return utils.Arr(utils.Path(pages[0], "results"))
}

func mnemonic(app *server.App) {
	app.POST("/links/api/fn/mnemonic", func(c *server.Ctx) {
		out := []any{}
		for _, r := range discoveryResults() {
			out = append(out, utils.Path(r, "linkData"))
		}
		c.JSON(out)
	})

	app.GET("/links/api/fn/mnemonic/:playlist", func(c *server.Ctx) {
		for _, r := range discoveryResults() {
			if utils.Str(utils.Path(r, "linkData", "mnemonic")) == c.Param("playlist") {
				c.JSON(r)
				return
			}
		}
		c.JSON(O{})
	})

	app.GET("/links/api/fn/mnemonic/:playlistId/related", func(c *server.Ctx) {
		id := c.Param("playlistId")
		if id == "" {
			id = "Playlist_DefaultSolo"
		}
		now := utils.ISO()
		c.JSON(O{
			{"parentLinks", emptyArr()},
			{"links", O{{id, O{
				{"namespace", "fn"},
				{"accountId", "epic"},
				{"creatorName", "Epic"},
				{"mnemonic", id},
				{"linkType", "BR:Playlist"},
				{"metadata", O{
					{"image_url", ""},
					{"image_urls", O{{"url_s", ""}, {"url_xs", ""}, {"url_m", ""}, {"url", ""}}},
					{"locale", "en"},
					{"title", "Solo"},
					{"alt_title", O{{"en", "Solo"}}},
					{"alt_tagline", O{{"en", ""}}},
					{"matchmaking", O{{"override_playlist", id}}},
				}},
				{"version", 95},
				{"active", true},
				{"disabled", false},
				{"created", now},
				{"published", now},
				{"descriptionTags", emptyArr()},
				{"moderationStatus", "Approved"},
			}}}},
		})
	})
}
