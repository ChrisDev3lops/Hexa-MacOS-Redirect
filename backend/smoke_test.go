package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"evora/src/config"
	"evora/src/creation"
	"evora/src/friends"
	"evora/src/matchmaker"
	"evora/src/mcp"
	"evora/src/party"
	"evora/src/routes"
	"evora/src/server"
	"evora/src/xmpp"
)

const userAgent = "Fortnite/++Fortnite+Release-12.41-CL-12905909 Windows/10.0.19045.1.256.64bit"

func TestSmoke(t *testing.T) {
	config.Register()
	app := server.New()
	routes.Register(app)
	mcp.Register(app)
	party.Register(app)
	friends.Register(app)
	srv := httptest.NewServer(app)
	defer srv.Close()

	if err := creation.WriteCatalog(); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		method, path string
		status       int
		contains     string
	}{
		{"GET", "/fortnite/api/calendar/v1/timeline", 200, "EventFlag.Season12"},
		{"GET", "/content/api/pages/fortnite-game", 200, "Welcome to Evora!"},
		{"GET", "/content/api/pages/fortnite-game/", 200, "shopSections"},
		{"GET", "/sdk/v1/default", 200, "watermark"},
		{"GET", "/sdk/v1/whatever", 200, "-934553538"},
		{"GET", "/fortnite/api/storefront/v2/catalog", 200, "BRWeeklyStorefront"},
		{"GET", "/fortnite/api/storefront/v2/keychain", 200, "Pickaxe"},
		{"GET", "/fortnite/api/cloudstorage/system", 200, "DefaultEngine.ini"},
		{"GET", "/fortnite/api/cloudstorage/system/DefaultEngine.ini", 200, "bUsePartySystemV2=true"},
		{"GET", "/lightswitch/api/service/bulk/status", 200, `"UP"`},
		{"GET", "/fortnite/api/v2/versioncheck/Windows", 200, "NO_UPDATE"},
		{"GET", "/waitingroom/api/waitingroom", 204, ""},
		{"GET", "/fortnite/api/game/v2/matchmakingservice/ticket/player/abc?bucketId=x:y:NAE:playlist_defaultsolo", 200, "mms-player"},
		{"GET", "/links/api/fn/mnemonic/Playlist_DefaultSolo/related", 200, "BR:Playlist"},
		{"POST", "/api/v1/fortnite-br/surfaces/motd/target", 200, "Evora Backend"},
		{"POST", "/api/v2/discovery/surface/abc", 200, "Panels"},
		{"POST", "/api/v1/assets/Fortnite/a/b", 200, "CreativeDiscoverySurface_Frontend"},
		{"GET", "/Builds/Fortnite/Content/CloudDir/Evora.manifest", 200, ""},
		{"GET", "/Builds/Fortnite/Content/CloudDir/Full.ini", 200, "Evora.manifest"},
		{"GET", "/launcher/api/public/assets/Windows/x/Fortnite?label=Live", 200, "Evora.manifest"},
		{"POST", "/account/api/oauth/token", 400, "Missing Authorization header"},
		{"GET", "/party/api/v1/Fortnite/parties/nope", 404, "party_not_found"},
		{"GET", "/nope", 404, "Route not found!"},
		{"OPTIONS", "/anything", 204, ""},
		{"GET", "/evora/redirect/macos", 200, ""},
		{"GET", "/evora/shop", 200, "CID_184_Athena_Commando_M_DurrburgerWorker"},
		{"GET", "/evora/servers", 200, "servers"},
	}
	for _, tc := range cases {
		req, _ := http.NewRequest(tc.method, srv.URL+tc.path, nil)
		req.Header.Set("User-Agent", userAgent)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != tc.status || !strings.Contains(string(body), tc.contains) {
			t.Errorf("%s %s -> %d %.200s", tc.method, tc.path, res.StatusCode, body)
		}
	}

	req, _ := http.NewRequest("POST", srv.URL+"/account/api/oauth/token", strings.NewReader("grant_type=client_credentials"))
	req.Header.Set("Authorization", "basic ZWM2ODRiOGM2ODdmNDc5ZmFkZWEzY2IyYWQ4M2Y1YzY6ZTFmMzFjMjExZjI4NDEzMTg2MjYyZDM3YTEzZmM4NGQ=")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var token map[string]any
	_ = json.NewDecoder(res.Body).Decode(&token)
	if !strings.HasPrefix(token["access_token"].(string), "eg1~") {
		t.Errorf("client_credentials: %v", token)
	}

	var catalog creation.Catalog
	data, _ := json.Marshal(creation.CreateCatalog())
	_ = json.Unmarshal(data, &catalog)
	var weekly creation.Storefront
	_ = json.Unmarshal(catalog.Storefronts[0], &weekly)
	if len(weekly.CatalogEntries) != 5 || weekly.CatalogEntries[0].OfferID != "AthenaCharacter:CID_184_Athena_Commando_M_DurrburgerWorker" {
		t.Errorf("weekly storefront wrong: %+v", weekly.CatalogEntries)
	}

	realtime := httptest.NewServer(matchmaker.Handler())
	defer realtime.Close()
	wsURL := "ws" + strings.TrimPrefix(realtime.URL, "http")

	mm, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	var states []string
	_ = mm.SetReadDeadline(time.Now().Add(10 * time.Second))
	for len(states) < 5 {
		_, msg, err := mm.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		var status struct {
			Name    string         `json:"name"`
			Payload map[string]any `json:"payload"`
		}
		_ = json.Unmarshal(msg, &status)
		state, _ := status.Payload["state"].(string)
		states = append(states, status.Name+":"+state)
	}
	mm.Close()
	if strings.Join(states, ",") != "StatusUpdate:Connecting,StatusUpdate:Waiting,StatusUpdate:Queued,StatusUpdate:SessionAssignment,Play:" {
		t.Errorf("matchmaker states: %v", states)
	}

	dialer := websocket.Dialer{Subprotocols: []string{"xmpp"}}
	xc, resp, err := dialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Header.Get("Sec-WebSocket-Protocol") != "xmpp" {
		t.Errorf("xmpp subprotocol not negotiated")
	}
	_ = xc.WriteMessage(websocket.TextMessage, []byte(`<open xmlns="urn:ietf:params:xml:ns:xmpp-framing" to="prod.ol.epicgames.com" version="1.0"/>`))
	_ = xc.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, open, _ := xc.ReadMessage()
	_, features, _ := xc.ReadMessage()
	if !strings.Contains(string(open), "<open") || !strings.Contains(string(features), "<mechanism>PLAIN</mechanism>") {
		t.Errorf("xmpp handshake: %s %s", open, features)
	}
	xc.Close()

	node, err := xmpp.Parse([]byte(`<presence to="Party-abc@muc.prod.ol.epicgames.com/nick"><x xmlns="http://jabber.org/protocol/muc"/><status>{"Status":"hi"}</status></presence>`))
	if err != nil || node.Name() != "presence" || xmpp.AccountFromJID(node.Attr("to")) != "Party-abc" || node.ChildText("status") == "" {
		t.Errorf("stanza parse failed: %v %+v", err, node)
	}
}
