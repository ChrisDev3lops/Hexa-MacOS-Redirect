package routes

import "evora/src/server"

func keychain(app *server.App) {
	app.GET("/fortnite/api/storefront/v2/keychain", func(c *server.Ctx) {
		sendJSONFile(c, "src/resources/storefront/keychain.json")
	})
}
