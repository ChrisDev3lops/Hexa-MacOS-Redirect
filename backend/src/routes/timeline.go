package routes

import (
	"fmt"
	"time"

	"evora/src/server"
	"evora/src/utils"
)

func timeline(app *server.App) {
	app.GET("/fortnite/api/calendar/v1/timeline", func(c *server.Ctx) {
		ver, err := utils.GetVersion(c.Header("User-Agent"))
		if err != nil {
			c.Error(err)
			return
		}
		now := time.Now()
		y, m, d := now.Date()
		midnight := utils.ISOOf(time.Date(y, m, d+1, 0, 0, 0, 0, now.Location()).Add(-time.Minute))
		iso := utils.ISO()

		c.JSON(O{
			{"channels", O{
				{"client-matchmaking", O{{"states", emptyArr()}, {"cacheExpire", "9999-01-01T22:28:47.830Z"}}},
				{"client-events", O{
					{"states", []O{{
						{"validFrom", iso},
						{"activeEvents", []O{
							{{"eventType", fmt.Sprintf("EventFlag.Season%d", ver.Build)}, {"activeUntil", "9999-01-01T00:00:00.000Z"}, {"activeSince", iso}},
							{{"eventType", fmt.Sprintf("EventFlag.LobbySeason%d", ver.Build)}, {"activeUntil", "9999-01-01T00:00:00.000Z"}, {"activeSince", iso}},
							{{"eventType", "EventFlag.LTE_BlackMonday"}, {"activeUntil", "9999-01-01T00:00:00.000Z"}, {"activeSince", iso}},
						}},
						{"state", O{
							{"activeStorefronts", emptyArr()},
							{"eventNamedWeights", O{}},
							{"seasonNumber", ver.Build},
							{"seasonTemplateId", fmt.Sprintf("AthenaSeason:athenaseason%d", ver.Build)},
							{"matchXpBonusPoints", 0},
							{"eventPunchCardTemplateId", ""},
							{"seasonBegin", iso},
							{"seasonEnd", "9999-01-01T14:00:00Z"},
							{"seasonDisplayedEnd", "9999-01-01T07:30:00Z"},
							{"weeklyStoreEnd", midnight},
							{"stwEventStoreEnd", "9999-01-01T00:00:00.000Z"},
							{"stwWeeklyStoreEnd", "9999-01-01T00:00:00.000Z"},
							{"sectionStoreEnds", O{{"Featured", midnight}}},
							{"dailyStoreEnd", midnight},
						}},
					}}},
					{"cacheExpire", "9999-01-01T22:28:47.830Z"},
				}},
			}},
			{"eventsTimeOffsetHrs", 0},
			{"cacheIntervalMins", 10},
			{"currentTime", iso},
		})
	})
}
