package routes

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	"evora/src/accounts"
	"evora/src/creation"
	"evora/src/database"
	"evora/src/server"
	"evora/src/utils"
	"evora/src/xmpp"
)

const (
	cosmeticIconURL  = "https://fortnite-api.com/images/cosmetics/br/%s/icon.png"
	heartbeatTimeout = 2 * time.Minute
)

var (
	heartbeatLock sync.Mutex
	heartbeats    = map[string]time.Time{}
)

var cosmeticTypes = map[string]string{
	"AthenaCharacter": "Outfit",
	"AthenaPickaxe":   "Pickaxe",
	"AthenaDance":     "Emote",
	"AthenaGlider":    "Glider",
	"AthenaBackpack":  "Back Bling",
	"AthenaItemWrap":  "Wrap",
}

func cosmeticIcon(templateID string) string {
	id := templateID
	if colon := strings.Index(id, ":"); colon >= 0 {
		id = id[colon+1:]
	}
	if id == "" {
		return ""
	}
	return strings.Replace(cosmeticIconURL, "%s", strings.ToLower(id), 1)
}

func favoriteSkin(accountID string) string {
	profiles, err := database.LoadProfiles(accountID)
	if err != nil {
		return ""
	}
	return cosmeticIcon(utils.Str(utils.Path(profiles, "athena", "stats", "attributes", "favorite_character")))
}

func activeLauncherSessions() int {
	heartbeatLock.Lock()
	defer heartbeatLock.Unlock()
	active := 0
	for session, seen := range heartbeats {
		if time.Since(seen) > heartbeatTimeout {
			delete(heartbeats, session)
			continue
		}
		active++
	}
	return active
}

func shopSections() []O {
	data, err := os.ReadFile(creation.CatalogPath)
	if err != nil {
		return []O{}
	}
	var catalog struct {
		Storefronts []creation.Storefront `json:"storefronts"`
	}
	if json.Unmarshal(data, &catalog) != nil {
		return []O{}
	}

	titles := map[string]string{"BRWeeklyStorefront": "Featured", "BRDailyStorefront": "Daily"}
	sections := []O{}
	for _, storefront := range catalog.Storefronts {
		title, ok := titles[storefront.Name]
		if !ok {
			continue
		}
		items := []O{}
		for _, entry := range storefront.CatalogEntries {
			if len(entry.ItemGrants) == 0 || len(entry.Prices) == 0 {
				continue
			}
			templateID := entry.ItemGrants[0].TemplateID
			kind, name, _ := strings.Cut(templateID, ":")
			items = append(items, O{
				{"Name", name},
				{"Price", entry.Prices[0].FinalPrice},
				{"Image", cosmeticIcon(templateID)},
				{"Rarity", ""},
				{"Type", cosmeticTypes[kind]},
				{"Href", ""},
			})
		}
		sections = append(sections, O{{"Title", title}, {"Items", items}})
	}
	return sections
}

func launcher(app *server.App) {
	app.POST("/evora/login", func(c *server.Ctx) {
		form := c.Form()
		user, err := accounts.Login(form["email"], form["password"])
		switch {
		case errors.Is(err, accounts.ErrBanned):
			c.JSON(O{{"Status", "Banned"}})
		case err != nil:
			c.JSON(O{{"Status", "Error"}, {"Message", err.Error()}})
		default:
			c.JSON(O{
				{"Status", "Success"},
				{"Username", user.Username},
				{"Email", user.Email},
				{"Skin", favoriteSkin(user.AccountID)},
			})
		}
	})

	app.POST("/evora/heartbeat", func(c *server.Ctx) {
		session := c.Form()["sessionId"]
		if session != "" {
			heartbeatLock.Lock()
			heartbeats[session] = time.Now()
			heartbeatLock.Unlock()
		}
		c.JSON(O{{"Status", "Success"}})
	})

	app.GET("/evora/players", func(c *server.Ctx) {
		c.JSON(O{{"Amount", max(xmpp.OnlineCount(), activeLauncherSessions())}})
	})

	app.GET("/evora/servers", func(c *server.Ctx) {
		c.JSON(O{{"servers", []any{}}})
	})

	app.GET("/evora/shop", func(c *server.Ctx) {
		now := time.Now()
		year, month, day := now.Date()
		rotation := time.Date(year, month, day+1, 0, 0, 0, 0, now.Location())
		c.JSON(O{{"Sections", shopSections()}, {"RotationDate", utils.ISOOf(rotation)}})
	})
}
