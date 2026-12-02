package routes

import (
	"bytes"
	"encoding/json"
	"os"

	"evora/src/server"
	"evora/src/utils"
)

type O = server.O

func Register(app *server.App) {
	access(app)
	arena(app)
	keychain(app)
	redirect(app)
	launcher(app)
	account(app)
	affiliates(app)
	assets(app)
	cloudstorage(app)
	content(app)
	discovery(app)
	events(app)
	latest(app)
	lightswitch(app)
	matchmaking(app)
	mnemonic(app)
	oauth(app)
	sdk(app)
	storefront(app)
	timeline(app)
}

func readJSON(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var v any
	err = json.Unmarshal(data, &v)
	return v, err
}

func sendJSONFile(c *server.Ctx, path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		c.Error(err)
		return
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, data); err != nil {
		c.Error(err)
		return
	}
	c.Raw(buf.Bytes(), "application/json")
}

func version(c *server.Ctx) (utils.Version, bool) {
	v, err := utils.GetVersion(c.Header("User-Agent"))
	if err != nil {
		c.JSON(O{{"error", "Incorrect HTTP Method"}})
		return v, false
	}
	return v, true
}

func emptyArr() []any { return []any{} }
