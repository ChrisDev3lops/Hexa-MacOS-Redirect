# Hexa-MacOS-Redirect

Hexa-MacOS-Redirect is an OGFN project for running a macOS Fortnite build with a local Evora backend. It includes:

- a Go backend with HTTP, XMPP, matchmaking, accounts, parties, friends, and shop support;
- a Tauri and React launcher; and
- a macOS Objective-C redirect library.

> **Educational and private-server project:** Only use builds and accounts you own or are authorized to use.

## Project structure

```text
.
├── backend/       # Go backend and JSON data storage
├── launcher/      # React frontend and Tauri/Rust launcher
└── redirect/      # macOS dylib and launch scripts
```

## Requirements

### Backend

- macOS, Linux, or Windows
- Go 1.24 or newer
- Available ports `3551`, `70`, and `80`

### macOS redirect

- macOS
- Xcode Command Line Tools
- A compatible Fortnite macOS build
- `clang`, `make`, `xcrun`, and `codesign`

### Launcher

- Node.js 20 or newer
- npm
- Rust and Cargo
- Tauri 2 system prerequisites
- Xcode Command Line Tools on macOS

## Quick start

### 1. Clone the repository

```bash
git clone https://github.com/ChrisDev3lops/Hexa-MacOS-Redirect.git
cd Hexa-MacOS-Redirect
```

### 2. Configure the backend

```bash
cd backend
cp .env.example .env
```

Review `backend/.env` and change the example values:

```dotenv
PORT=3551
DATA_DIR="data"
MAINTENANCE=false
BOT_TOKEN="YOUR_TOKEN"
ENABLE_LOGGING=true
JWT_SECRET="ChangeThisSecret"

XMPP_PORT=70
MATCHMAKER_PORT=80
ENABLE_XMPP_LOGGING=false

AUTO_CREATE_ACCOUNTS=true
REQUIRE_PASSWORDS=false

MAC_REDIRECT_PATH="../redirect/libEvoraRedirect.dylib"

GAMESERVER_IP="127.0.0.1"
GAMESERVER_PORT=7777
```

Always replace `JWT_SECRET` with a unique secret.

### 3. Start the backend

macOS or Linux:

```bash
cd backend
chmod +x start.sh
./start.sh
```

Windows:

```bat
cd backend
start.bat
```

The backend uses these default ports:

| Service | Port | Setting |
|---|---:|---|
| HTTP API | 3551 | `PORT` |
| XMPP | 70 | `XMPP_PORT` |
| Matchmaker | 80 | `MATCHMAKER_PORT` |

Verify the HTTP server at:

```text
http://127.0.0.1:3551
```

### 4. Build the macOS redirect library

Install Xcode Command Line Tools if needed:

```bash
xcode-select --install
```

Then build the library:

```bash
cd redirect
make
```

This creates:

```text
redirect/libEvoraRedirect.dylib
```

The library targets both Intel and Apple Silicon macOS builds.

### 5. Prepare Fortnite

Run this only on a copy you are authorized to modify:

```bash
cd redirect
./prepare.sh "/path/to/Fortnite build or FortniteClient.app"
```

The script removes quarantine metadata, ad-hoc signs libraries, and ad-hoc signs `.app` bundles.

### 6. Launch Fortnite

```bash
cd redirect
./launch.sh "/path/to/FortniteClient.app"
```

Use a custom backend address if needed:

```bash
./launch.sh "/path/to/FortniteClient.app" \
  -backend=http://127.0.0.1:3551
```

The script injects `libEvoraRedirect.dylib` and starts the game with its required Epic arguments.

## Run the Tauri launcher

```bash
cd launcher
npm install
npm run tauri dev
```

Build a desktop bundle:

```bash
npm run tauri build
```

Vite serves the development frontend at:

```text
http://localhost:1420
```

## Backend settings

Accounts, profiles, friends, and tournaments are stored as JSON files in `DATA_DIR`.

| Setting | Purpose |
|---|---|
| `PORT` | HTTP API port |
| `DATA_DIR` | JSON data directory |
| `JWT_SECRET` | Authentication token secret |
| `XMPP_PORT` | XMPP and realtime WebSocket port |
| `MATCHMAKER_PORT` | Matchmaking port |
| `AUTO_CREATE_ACCOUNTS` | Create accounts on first login |
| `REQUIRE_PASSWORDS` | Require valid passwords |
| `MAC_REDIRECT_PATH` | Dylib path used by launcher integration |
| `GAMESERVER_IP` | Matchmaking game server IP |
| `GAMESERVER_PORT` | Matchmaking game server port |
| `ENABLE_SHOP` | Enable the shop |
| `WEEKLY` | Enable weekly quest support |
| `MAINTENANCE` | Enable maintenance mode |
| `BOT_TOKEN` | Discord bot token |

The login system can automatically create accounts with `AUTO_CREATE_ACCOUNTS=true`. Set `REQUIRE_PASSWORDS=true` to enforce passwords.

Keep custom XMPP settings synchronized with:

```text
backend/static/hotfixes/DefaultEngine.ini
```

## Shop configuration

Edit:

```text
backend/config/shop_config.json
```

The first five items are placed in the Featured section. The next seven items are placed in the Daily section.

## Launcher API

The backend provides endpoints used by the launcher:

- `/evora/login`
- `/evora/heartbeat`
- `/evora/players`
- `/evora/servers`
- `/evora/shop`

## Run tests

```bash
cd backend
go test ./...
```

The repository includes smoke and end-to-end test files in `backend/`.

## Troubleshooting

### Port already in use

Stop the process using the port or change `PORT`, `XMPP_PORT`, or `MATCHMAKER_PORT` in `backend/.env`.

### The dylib cannot be found

Build it again:

```bash
cd redirect
make
```

Confirm `MAC_REDIRECT_PATH="../redirect/libEvoraRedirect.dylib"` matches the path used from the backend directory.

### Hardened runtime blocks injection

Run:

```bash
cd redirect
./prepare.sh "/path/to/Fortnite build"
```

Hardened or independently signed executables may require a local copy that can be resigned.

### Backend does not start

Check that:

- Go 1.24 or newer is installed;
- `backend/.env` exists;
- required ports are available; and
- the process can write to `DATA_DIR`.

## Security

- Do not expose backend ports to untrusted networks without firewall or authentication protections.
- Replace example secrets before deployment.
- Do not commit `.env` or generated account data.
- Review scripts before modifying signed or restricted applications.
- Apple security features may prevent library injection or modified binaries from running.

## License

No license file is currently included. Consider all rights reserved until a license is explicitly added.