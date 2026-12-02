package routes

import (
	"evora/src/database"
	"evora/src/server"
)

func arena(app *server.App) {
	app.GET("/api/v1/events/Fortnite/data/:accountId", func(c *server.Ctx) {
		raw, err := readJSON("src/resources/eventInfo.json")
		if err != nil {
			c.Error(err)
			return
		}
		c.JSON(raw)
	})

	app.GET("/api/v1/players/Fortnite/tokens", func(c *server.Ctx) {
		out := []O{}
		for _, id := range c.Queries("teamAccountIds") {
			t, err := database.FindTournament(id)
			tokens := []string{}
			if err == nil && t.Divisions != nil {
				tokens = t.Divisions
			}
			out = append(out, O{{"gameId", "Fortnite"}, {"accountId", id}, {"tokens", tokens}})
		}
		c.JSON(O{{"accounts", out}})
	})

	app.GET("/api/v1/events/Fortnite/:eventId/:eventWindowId/history/:accountId", func(c *server.Ctx) {
		c.JSON(emptyArr())
	})

	app.GET("/api/v1/players/Fortnite/:accountId", func(c *server.Ctx) {
		t, err := database.FindTournament(c.Param("accountId"))
		if err != nil {
			c.JSON(emptyArr(), 404)
			return
		}
		user, _ := database.UserByID(t.AccountID)
		name := ""
		if user != nil {
			name = user.Username
		}
		c.JSON(O{
			{"gameId", "Fortnite"},
			{"accountId", t.AccountID},
			{"displayName", name},
			{"tokens", t.Divisions},
			{"persistentScores", O{{"NormalHype", t.Hype}}},
		})
	})
}
