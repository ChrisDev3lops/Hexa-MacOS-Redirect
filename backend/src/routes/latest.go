package routes

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"evora/src/config"
	"evora/src/server"
)

var proxyClient = &http.Client{Timeout: 5 * time.Minute}

func latest(app *server.App) {
	app.GET("/launcher/api/public/assets/:platform/:catalogItemId/:appName", func(c *server.Ctx) {
		ver, ok := version(c)
		if !ok {
			return
		}
		appName := c.Param("appName")
		c.JSON(O{
			{"appName", appName},
			{"labelName", c.Query("label") + "-" + c.Param("platform")},
			{"buildVersion", ver.CL},
			{"catalogItemId", c.Param("catalogItemId")},
			{"expires", "9999-09-23T23:59:59.999Z"},
			{"items", O{{"MANIFEST", O{
				{"signature", "evora"},
				{"distribution", fmt.Sprintf("http://localhost:%d/", config.Get().Port)},
				{"path", "Builds/Fortnite/Content/CloudDir/Evora.manifest"},
				{"additionalDistributions", emptyArr()},
			}}}},
			{"assetId", appName},
		})
	})

	app.GET("/hotconfigs/v2/livefn.json", func(c *server.Ctx) {
		host := "fngw-mcp-gc-livefn.ol.epicgames.com"
		c.JSON(O{{"HotConfigData", []O{{
			{"AppId", "livefn"},
			{"EpicApp", "FortniteLivefn"},
			{"Modules", []O{{
				{"ModuleName", "GameServiceMcp"},
				{"Endpoints", O{
					{"Android", host},
					{"DedicatedServer", "fngw-mcp-ds-livefn.ol.epicgames.com"},
					{"Default", host},
					{"IOS", host},
					{"Linux", host},
					{"Mac", host},
					{"PS4", host},
					{"PS5", host},
					{"Switch", host},
					{"Windows", host},
					{"XB1", host},
					{"XSX", host},
					{"XboxOneGDK", host},
				}},
			}}},
		}}}})
	})

	app.GET("/Builds/Fortnite/Content/CloudDir/*", func(c *server.Ctx) {
		rest := c.Param("wildcard")
		switch {
		case strings.HasPrefix(rest, "ChunksV4/"):
			res, err := proxyClient.Get("https://epicgames-download1.akamaized.net" + c.R.URL.Path)
			if err != nil {
				c.Error(err)
				return
			}
			defer res.Body.Close()
			c.SetHeader("Content-Type", "application/octet-stream")
			c.W.WriteHeader(res.StatusCode)
			_, _ = io.Copy(c.W, res.Body)
		case strings.HasSuffix(rest, ".ini"):
			data, err := os.ReadFile("static/assets/stuff.ini")
			if err != nil {
				c.Error(err)
				return
			}
			c.Raw(data, "application/octet-stream")
		default:
			data, err := os.ReadFile("static/assets/Evora.manifest")
			if err != nil {
				c.Error(err)
				return
			}
			c.Raw(data, "application/octet-stream")
		}
	})
}
