package routes

import (
	"fmt"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"evora/src/config"
	"evora/src/managers"
	"evora/src/server"
	"evora/src/utils"
)

const (
	matchmakingSecret = "Evora"
	maxPublicPlayers  = 100
	beaconPort        = 15009
)

func matchmaking(app *server.App) {
	app.GET("/fortnite/api/game/v2/matchmakingservice/ticket/player/:accountId", func(c *server.Ctx) {
		bucketID := c.Query("bucketId")
		parts := strings.Split(bucketID, ":")
		region, playlist := "", ""
		if len(parts) > 3 {
			region, playlist = parts[2], parts[3]
		}

		signed := managers.Sign(jwt.MapClaims{
			"accountId": c.Param("accountId"),
			"region":    region,
			"playlist":  playlist,
			"bucket":    bucketID,
		}, matchmakingSecret)
		segments := strings.Split(signed, ".")

		c.JSON(O{
			{"serviceUrl", fmt.Sprintf("ws://127.0.0.1:%d", config.Get().MatchmakerPort)},
			{"ticketType", "mms-player"},
			{"payload", segments[0] + "." + segments[1]},
			{"signature", segments[2]},
		})
	})

	app.GET("/fortnite/api/game/v2/matchmaking/account/:accountId/session/:sessionId", func(c *server.Ctx) {
		c.JSON(O{{"accountId", c.Param("accountId")}, {"sessionId", c.Param("sessionId")}, {"key", "none"}})
	})

	app.GET("/fortnite/api/matchmaking/session/findPlayer/:accountId", func(c *server.Ctx) {
		c.JSON(emptyArr())
	})

	app.GET("/fortnite/api/matchmaking/session/:session_id", func(c *server.Ctx) {
		cfg := config.Get()
		serverName := "[DS]fortnite-liveeugcec1c2e30ubrevora0a-z8hj-1968"
		c.JSON(O{
			{"id", c.Param("session_id")},
			{"ownerId", strings.ToUpper(utils.ID())},
			{"ownerName", serverName},
			{"serverName", serverName},
			{"serverAddress", cfg.GameServerIP},
			{"serverPort", cfg.GameServerPort},
			{"maxPublicPlayers", maxPublicPlayers},
			{"openPublicPlayers", maxPublicPlayers},
			{"maxPrivatePlayers", 0},
			{"openPrivatePlayers", 0},
			{"attributes", O{
				{"REGION_s", "NAE"},
				{"GAMEMODE_s", "FORTATHENA"},
				{"ALLOWBROADCASTING_b", true},
				{"SUBREGION_s", "GB"},
				{"DCID_s", "FORTNITE-LIVEEUGCEC1C2E30UBREVORA0A-14840880"},
				{"tenant_s", "Fortnite"},
				{"MATCHMAKINGPOOL_s", "Any"},
				{"STORMSHIELDDEFENSETYPE_i", 0},
				{"HOTFIXVERSION_i", 0},
				{"PLAYLISTNAME_s", "Playlist_DefaultSolo"},
				{"SESSIONKEY_s", strings.ToUpper(utils.ID())},
				{"TENANT_s", "Fortnite"},
				{"BEACONPORT_i", beaconPort},
			}},
			{"publicPlayers", emptyArr()},
			{"privatePlayers", emptyArr()},
			{"totalPlayers", 0},
			{"allowJoinInProgress", false},
			{"shouldAdvertise", false},
			{"isDedicated", false},
			{"usesStats", false},
			{"allowInvites", false},
			{"usesPresence", false},
			{"allowJoinViaPresence", true},
			{"allowJoinViaPresenceFriendsOnly", false},
			{"buildUniqueId", nil},
			{"lastUpdated", utils.ISO()},
			{"started", false},
		})
	})

	app.POST("/fortnite/api/matchmaking/session/*/join", func(c *server.Ctx) {
		c.JSON(emptyArr(), 200)
	})

	app.POST("/fortnite/api/matchmaking/session/matchMakingRequest", func(c *server.Ctx) {
		c.JSON(emptyArr())
	})
}
