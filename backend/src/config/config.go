package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port               int
	DataDir            string
	Maintenance        bool
	BotToken           string
	Log                bool
	Sections           string
	EnableShop         bool
	Weekly             bool
	Creators           string
	JWTSecret          string
	XMPPPort           int
	MatchmakerPort     int
	GameServerIP       string
	GameServerPort     int
	LogXMPP            bool
	MacRedirectPath    string
	AutoCreateAccounts bool
	RequirePasswords   bool
}

var cfg *Config

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(env(key, "")))
	if err != nil {
		return def
	}
	return n
}

func Register() *Config {
	cfg = &Config{
		Port:               envInt("PORT", 3551),
		DataDir:            env("DATA_DIR", "data"),
		Maintenance:        env("MAINTENANCE", "false") == "true",
		BotToken:           env("BOT_TOKEN", ""),
		Log:                env("ENABLE_LOGGING", "true") == "true",
		Sections:           env("SECTIONS", "Evora Bundle"),
		EnableShop:         env("ENABLE_SHOP", "false") == "true",
		Weekly:             env("WEEKLY", "false") == "true",
		Creators:           env("CREATORS", ""),
		JWTSecret:          env("JWT_SECRET", "Secret"),
		XMPPPort:           envInt("XMPP_PORT", 70),
		MatchmakerPort:     envInt("MATCHMAKER_PORT", 80),
		GameServerIP:       env("GAMESERVER_IP", "127.0.0.1"),
		GameServerPort:     envInt("GAMESERVER_PORT", 7777),
		LogXMPP:            env("ENABLE_XMPP_LOGGING", "false") == "true",
		MacRedirectPath:    env("MAC_REDIRECT_PATH", "../redirect/libEvoraRedirect.dylib"),
		AutoCreateAccounts: env("AUTO_CREATE_ACCOUNTS", "true") == "true",
		RequirePasswords:   env("REQUIRE_PASSWORDS", "false") == "true",
	}
	return cfg
}

func Get() *Config {
	if cfg == nil {
		return Register()
	}
	return cfg
}
