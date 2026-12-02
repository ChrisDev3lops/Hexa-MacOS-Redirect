package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"

	"evora/src/bot"
	"evora/src/config"
	"evora/src/creation"
	"evora/src/database"
	"evora/src/friends"
	"evora/src/matchmaker"
	"evora/src/mcp"
	"evora/src/party"
	"evora/src/routes"
	"evora/src/server"
	"evora/src/utils"
)

const readHeaderTimeout = 10 * time.Second

func listen(name string, port int, handler http.Handler) {
	srv := &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: handler, ReadHeaderTimeout: readHeaderTimeout}
	utils.Log(fmt.Sprintf("%s running on port %d", name, port))
	if err := srv.ListenAndServe(); err != nil {
		utils.LogError(fmt.Sprintf("%s stopped: %v", name, err))
		os.Exit(1)
	}
}

func main() {
	_ = godotenv.Load()
	cfg := config.Register()

	if err := database.Open(cfg.DataDir); err != nil {
		utils.LogError("Couldnt open the data folder: " + err.Error())
		os.Exit(1)
	}

	app := server.New()
	app.Log = cfg.Log
	routes.Register(app)
	mcp.Register(app)
	party.Register(app)
	friends.Register(app)

	if err := creation.WriteCatalog(); err != nil {
		utils.LogError("Couldnt write the catalog: " + err.Error())
	}

	go bot.Start()

	realtime := matchmaker.Handler()
	go listen("XMPP", cfg.XMPPPort, realtime)
	if cfg.MatchmakerPort != cfg.XMPPPort {
		go listen("Matchmaker", cfg.MatchmakerPort, realtime)
	}
	listen("Evora", cfg.Port, app)
}
