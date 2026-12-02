# Evora Backend

Universal Fortnite backend written in Go. No database needed: like LawinServer v1, everything is stored as JSON files in `data/`.
A Go port of [Core-Backend](https://github.com/1lunarxx/Core-Backend) by Lunar, rebranded as Evora and extended with XMPP, Party V2, Friends and a matchmaker.

## Features

- [x] Universal Support/Latest
- [x] Shop and Section Generator
- [x] Easy Setup
- [x] Cloud Storage
- [x] Maintenance System
- [x] Discord Bot
- [x] Purchasing
- [x] Matchmaking/Matchmaker
- [x] Logging in with Epic Games
- [x] XMPP (presence, whispers, party chat rooms)
- [x] Party System V2 (parties, invites, pings, join requests, promote, kick)
- [x] Friends (requests, accept, remove, block, alias, notes)

## Requirements

- Go 1.24+: https://go.dev/dl/

## How to use

Accounts, profiles, friends and tournaments are saved under `DATA_DIR` (default `data/`): `accounts.json`, `tournaments.json`, `profiles/<accountId>.json` and `friends/<accountId>.json`. Login tokens live in memory, so players sign in again after a restart.

1. Copy `.env.example` to `.env` and fill in your values.
2. Run `start.bat` on Windows or `./start.sh` on macOS/Linux.

| Service    | Default port | Setting           |
|------------|--------------|-------------------|
| HTTP API   | 3551         | `PORT`            |
| XMPP       | 70           | `XMPP_PORT`       |
| Matchmaker | 80           | `MATCHMAKER_PORT` |

The XMPP address the game uses lives in `static/hotfixes/DefaultEngine.ini` (`ServerAddr` / `ServerPort`); keep it in sync with `XMPP_PORT`.
If XMPP and the matchmaker share a port, connections are routed by the `xmpp` WebSocket subprotocol.

**Logging in:** like LawinServer v1, any email or username logs in. The account is created on first login (`AUTO_CREATE_ACCOUNTS`). Passwords are only checked when `REQUIRE_PASSWORDS=true`.

**Changing the shop:** edit `config/shop_config.json`. The first five items go in Featured, the next seven in Daily.

**Discord bot:** create a bot, put its token in `BOT_TOKEN`. Commands: `/register`, `/epic`, `/delete`, `/ban`, `/unban`, `/fulllocker`.

**macOS redirect:** `redirect/macos` builds `libEvoraRedirect.dylib`, which sends the game's Epic traffic to `http://127.0.0.1:3551` (override with `-backend=` or `EVORA_BACKEND`). Build it with `make -C redirect/macos`; Evora serves it to the launcher at `/evora/redirect/macos`.

**Launcher API:** `/evora/login`, `/evora/heartbeat`, `/evora/players`, `/evora/servers` and `/evora/shop` back the Evora launcher.

**Game server:** `GAMESERVER_IP` / `GAMESERVER_PORT` are what matchmaking sends players to.

## Differences from Core-Backend

- Any login works and creates its account automatically; set `REQUIRE_PASSWORDS=true` to check passwords.
- Refresh-token logins work (the original queried the wrong field).
- `/epic` accounts are linked to the Discord user, so `/delete` works for them.
- `/Builds/.../CloudDir` serves the manifest, the `.ini` and proxies chunks instead of always returning the manifest.
- Weekly quests read the bundle files that ship in `src/resources/quests/weekly`.
- Party System V2 and the social tab are enabled in the hotfixes.
