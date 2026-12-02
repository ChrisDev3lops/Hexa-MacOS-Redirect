package routes

import (
	"fmt"

	"evora/src/creation"
	"evora/src/server"
	"evora/src/utils"
)

const (
	welcomeTitle = "Evora"
	welcomeBody  = "Welcome to Evora!"
	cmLobbyTile  = "https://cdn2.unrealengine.com/Fortnite/fortnite-game/playlistinformation/CM_LobbyTileArt-1024x512-fbcd48db36552ccb1ab4021b722ea29d515377cc.jpg"
)

func content(app *server.App) {
	app.GET("/content/api/pages/fortnite-game", func(c *server.Ctx) {
		ver, ok := version(c)
		if !ok {
			return
		}
		now := utils.ISO()
		stage := fmt.Sprintf("season%d", ver.Build)

		playlist := func(image, name string) O {
			return O{{"image", image}, {"playlist_name", name}, {"hidden", false}, {"special_border", "None"}, {"_type", "FortPlaylistInfo"}}
		}
		playlistImage := func(image, name string) O {
			return O{{"image", image}, {"_type", "PlaylistImageEntry"}, {"playlistname", name}}
		}

		c.JSON(O{
			{"_title", "Fortnite Game"},
			{"_activeDate", now},
			{"lastModified", now},
			{"_locale", "en-US"},
			{"tournamentinformation", O{
				{"_activeDate", now},
				{"_locale", "en-US"},
				{"_templateName", "FortniteGameTournamentInfo"},
				{"_title", "tournamentinformation"},
				{"conversion_config", O{
					{"_type", "Conversion Config"},
					{"containerName", "tournament_info"},
					{"contentName", "tournaments"},
					{"enableReferences", true},
				}},
				{"lastModified", "0001-01-01T00:00:00"},
				{"tournament_info", O{
					{"_type", "Tournaments Info"},
					{"tournaments", []O{
						{
							{"_type", "Tournament Display Info"},
							{"loading_screen_image", "https://cdn.projecthelix.website/Arena_Playlist.png"},
							{"playlist_tile_image", "https://cdn.projecthelix.website/Arena_Playlist.png"},
							{"title_line_1", "LATEGAME ARENA"},
							{"title_line_2", nil},
							{"tournament_display_id", "ARENA_SOLO"},
						},
						{
							{"loading_screen_image", ""},
							{"poster_back_image", "https://cdn2.unrealengine.com/Fortnite/fortnite-game/tournaments/AlphaTournament_Solo_Back-750x1080-994abaad723dd8bd579d6c4518d5a44c9fcebc85.jpg"},
							{"_type", "Tournament Display Info"},
							{"pin_earned_text", ""},
							{"tournament_display_id", "evoralg"},
							{"background_text_color", "04208F"},
							{"poster_fade_color", "000F4A"},
							{"secondary_color", "000F4A"},
							{"title_color", "FFFFFF"},
							{"background_right_color", "00F0FF"},
							{"highlight_color", "F7FF00"},
							{"primary_color", "FFFFFF"},
							{"shadow_color", "04208F"},
							{"background_left_color", "124AEC"},
							{"base_color", "FFFFFF"},
							{"schedule_info", "June 8, 2025"},
							{"flavor_description", "Get Top 5 To Earn Prizes!"},
							{"poster_front_image", "https://cdn2.unrealengine.com/Fortnite/fortnite-game/tournaments/AlphaTournament_Solo2_Front-750x1080-681e9a01f2634c711543b36cd30245b1b0846f7c.jpg"},
							{"short_format_title", ""},
							{"title_line_2", "Lategame Cash Cup"},
							{"title_line_1", "Evora"},
							{"details_description", "Evora Tournament"},
							{"long_format_title", ""},
						},
					}},
				}},
			}},
			{"playlistinformation", O{
				{"frontend_matchmaking_header_style", "None"},
				{"_title", "playlistinformation"},
				{"frontend_matchmaking_header_text", ""},
				{"playlist_info", O{
					{"_type", "Playlist Information"},
					{"playlists", []O{
						playlist("", "Playlist_DefaultSolo"),
						playlist(cmLobbyTile, "Playlist_PlaygroundV2"),
						playlist("", "Playlist_DefaultDuo"),
						playlist("", "Playlist_DefaultSquad"),
					}},
				}},
				{"_noIndex", false},
				{"_activeDate", now},
				{"lastModified", now},
				{"_locale", "en-US"},
			}},
			{"playlistimages", O{
				{"playlistimages", O{
					{"images", []O{
						playlistImage("", "Playlist_DefaultSolo"),
						playlistImage(cmLobbyTile, "Playlist_PlaygroundV2"),
						playlistImage("", "Playlist_DefaultDuo"),
						playlistImage("", "Playlist_DefaultSquad"),
					}},
					{"_type", "PlaylistImageList"},
				}},
				{"_title", "playlistimages"},
				{"_activeDate", now},
				{"lastModified", now},
				{"_locale", "en-US"},
			}},
			{"emergencynotice", O{
				{"news", O{
					{"_type", "Battle Royale News"},
					{"messages", []O{{
						{"hidden", false},
						{"_type", "CommonUI Simple Message Base"},
						{"title", welcomeTitle},
						{"body", welcomeBody},
						{"spotlight", true},
					}}},
				}},
				{"_title", "emergencynotice"},
				{"_noIndex", false},
				{"alwaysShow", false},
				{"_activeDate", now},
				{"lastModified", now},
				{"_locale", "en-US"},
			}},
			{"emergencynoticev2", O{
				{"jcr:isCheckedOut", true},
				{"_title", "emergencynoticev2"},
				{"_noIndex", false},
				{"emergencynotices", O{
					{"_type", "Emergency Notices"},
					{"emergencynotices", []O{{
						{"gamemodes", emptyArr()},
						{"hidden", false},
						{"_type", "CommonUI Emergency Notice Base"},
						{"title", welcomeTitle},
						{"body", welcomeBody},
					}}},
				}},
				{"_activeDate", now},
				{"lastModified", now},
				{"_locale", "en-US"},
			}},
			{"lobby", O{
				{"stage", stage},
				{"_title", "lobby"},
				{"_activeDate", now},
				{"lastModified", now},
				{"_locale", "en-US"},
			}},
			{"dynamicbackgrounds", O{
				{"backgrounds", O{
					{"backgrounds", []O{{{"stage", stage}, {"_type", "DynamicBackground"}, {"key", "lobby"}}}},
					{"_type", "DynamicBackgroundList"},
				}},
				{"_title", "dynamicbackgrounds"},
				{"_noIndex", false},
				{"_activeDate", now},
				{"lastModified", now},
				{"_locale", "en-US"},
				{"_templateName", "FortniteGameDynamicBackgrounds"},
			}},
			{"shopSections", creation.CreateSection()},
			{"_suggestedPrefetch", emptyArr()},
		})
	})
}
