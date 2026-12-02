package routes

import (
	"evora/src/database"
	"evora/src/server"
	"evora/src/utils"
)

const firstArenaSeason = 8

func events(app *server.App) {
	app.GET("/api/v1/events/Fortnite/download/:accountId", func(c *server.Ctx) {
		ver, ok := version(c)
		if !ok {
			return
		}
		if ver.Build < firstArenaSeason {
			c.JSON(O{})
			return
		}
		user, err := database.UserByID(c.Param("accountId"))
		if err != nil {
			c.JSON(emptyArr(), 404)
			return
		}
		t, err := database.FindTournament(user.AccountID)
		if err != nil {
			c.JSON(emptyArr(), 404)
			return
		}
		raw, err := readJSON("src/resources/eventInfo.json")
		if err != nil {
			c.Error(err)
			return
		}
		event := utils.Map(raw)
		player := utils.EnsureMap(event, "player")
		player["accountId"] = t.AccountID
		player["persistentScores"] = map[string]any{"NormalHype": t.Hype}
		divisions := t.Divisions
		if divisions == nil {
			divisions = []string{}
		}
		player["tokens"] = divisions
		c.JSON(event)
	})

	app.GET("/api/v1/events/Fortnite/:eventId/history/:accountId", func(c *server.Ctx) {
		accountID := c.Param("accountId")
		c.JSON([]O{{
			{"scoreKey", O{
				{"gameId", "Fortnite"},
				{"eventId", c.Param("eventId")},
				{"eventWindowId", "evoralg_cup1"},
				{"_scoreId", nil},
			}},
			{"teamId", accountID},
			{"teamAccountIds", []string{accountID}},
			{"liveSessionId", nil},
			{"pointsEarned", 0},
			{"score", 0},
			{"rank", 1},
			{"percentile", 0},
			{"pointBreakdown", O{
				{"TEAM_ELIMS_STAT_INDEX:1", O{{"timesAchieved", 1}, {"pointsEarned", 0}}},
				{"PLACEMENT_STAT_INDEX:2", O{{"timesAchieved", 1}, {"pointsEarned", 0}}},
			}},
			{"sessionHistory", []O{{}}},
			{"unscoredSessions", emptyArr()},
		}})
	})

	app.POST("/fortnite/api/game/v2/events/v2/setSubgroup/*", func(c *server.Ctx) {
		c.JSON(emptyArr())
	})

	app.GET("/api/v1/leaderboards/Fortnite/:eventId/:eventWindowId/:accountId", func(c *server.Ctx) {
		users := database.AllUsers()
		entries := make([]O, 0, len(users))
		for _, u := range users {
			name := u.Username
			if name == "" {
				name = "Unknown"
			}
			entries = append(entries, O{
				{"teamId", u.AccountID},
				{"displayNames", []string{name}},
				{"score", 2},
				{"rank", 1},
				{"pointBreakdown", O{{"PLACEMENT_STAT_INDEX:13", O{{"timesAchieved", 1}, {"pointsEarned", 2}}}}},
				{"sessionHistory", []O{{
					{"sessionId", utils.UUID()},
					{"endTime", utils.ISO()},
					{"trackedStats", O{
						{"PLACEMENT_STAT_INDEX", 1},
						{"GainedHealthTimes", 1},
						{"TIME_ALIVE_STAT", 1},
						{"MATCH_PLAYED_STAT", 1},
						{"PLACEMENT_TIEBREAKER_STAT", 1},
						{"DamageDealt", 1},
						{"DamageReceived", 1},
						{"VICTORY_ROYALE_STAT", 1},
						{"Headshots", 1},
						{"Travel_Distance_Ground", 1},
						{"TEAM_ELIMS_STAT_INDEX", 1},
						{"GainedShieldTimes", 1},
					}},
				}}},
			})
		}
		c.JSON(O{
			{"gameId", "Fortnite"},
			{"eventId", c.Param("eventId")},
			{"eventWindowId", c.Param("eventWindowId")},
			{"page", 0},
			{"totalPages", 1},
			{"updatedTime", utils.ISO()},
			{"entryTemplate", O{
				{"gameId", "Fortnite"},
				{"eventId", c.Param("eventId")},
				{"eventWindowId", c.Param("eventWindowId")},
				{"teamAccountIds", emptyArr()},
				{"pointsEarned", 1},
				{"score", 1.0},
				{"rank", 1},
				{"percentile", 0.1},
				{"tokens", []string{"GroupIdentity_GeoIdentity_fortnite"}},
				{"teamId", c.Param("accountId")},
				{"liveSessionId", nil},
				{"pointBreakdown", O{}},
				{"sessionHistory", emptyArr()},
			}},
			{"entries", entries},
			{"liveSessions", O{}},
		})
	})
}
