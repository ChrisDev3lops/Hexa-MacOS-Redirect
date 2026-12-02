package party

import (
	"net/http"
	"time"

	"evora/src/managers"
	"evora/src/server"
	"evora/src/utils"
	"evora/src/xmpp"
)

const basePath = "/party/api/v1/Fortnite"

func epicError(c *server.Ctx, status int, code, message string, vars ...string) {
	if vars == nil {
		vars = []string{}
	}
	c.JSON(O{
		{"errorCode", code},
		{"errorMessage", message},
		{"messageVars", vars},
		{"numericErrorCode", status},
		{"originatingService", "party"},
		{"intent", "prod"},
	}, status)
}

func partyNotFound(c *server.Ctx, partyID string) {
	epicError(c, http.StatusNotFound, "errors.com.epicgames.social.party.party_not_found", "Sorry, we couldn't find a party by id "+partyID, partyID)
}

func memberNotFound(c *server.Ctx, accountID string) {
	epicError(c, http.StatusNotFound, "errors.com.epicgames.social.party.member_not_found", "Sorry, we couldn't find member "+accountID, accountID)
}

func callerID(c *server.Ctx) string {
	return managers.AccountFromToken(c.Header("Authorization"))
}

func expiresIn(duration time.Duration) string { return utils.ISOOf(time.Now().Add(duration)) }

func Register(app *server.App) {
	xmpp.OnDisconnect(leaveOnDisconnect)

	app.GET(basePath+"/user/:accountId", userSummary)
	app.GET(basePath+"/user/:accountId/notifications/undelivered/count", undeliveredCount)
	app.GET(basePath+"/user/:accountId/settings/privacy", privacySettings)
	app.PATCH(basePath+"/user/:accountId/settings/privacy", privacySettings)

	app.POST(basePath+"/parties", createParty)
	app.GET(basePath+"/parties/:partyId", getParty)
	app.PATCH(basePath+"/parties/:partyId", updateParty)
	app.DELETE(basePath+"/parties/:partyId", deleteParty)

	app.PATCH(basePath+"/parties/:partyId/members/:accountId/meta", updateMemberMeta)
	app.POST(basePath+"/parties/:partyId/members/:accountId/join", joinParty)
	app.DELETE(basePath+"/parties/:partyId/members/:accountId", leaveParty)
	app.POST(basePath+"/parties/:partyId/members/:accountId/promote", promoteMember)
	app.POST(basePath+"/parties/:partyId/members/:accountId/confirm", noContent)
	app.POST(basePath+"/parties/:partyId/members/:accountId/reject", noContent)
	app.POST(basePath+"/parties/:partyId/members/:accountId/conferences/connection", conferenceConnection)

	app.POST(basePath+"/parties/:partyId/invites/:accountId", sendInvite)
	app.DELETE(basePath+"/parties/:partyId/invites/:accountId", cancelInvite)
	app.POST(basePath+"/parties/:partyId/invites/:accountId/decline", declineInvite)

	app.POST(basePath+"/user/:accountId/pings/:pingerId", sendPing)
	app.DELETE(basePath+"/user/:accountId/pings/:pingerId", deletePing)
	app.GET(basePath+"/user/:accountId/pings/:pingerId/parties", pingerParties)
	app.POST(basePath+"/user/:accountId/pings/:pingerId/join", joinFromPing)

	app.POST(basePath+"/members/:accountId/intentions/:senderId", sendIntention)
}

func noContent(c *server.Ctx) { c.NoContent() }

func undeliveredCount(c *server.Ctx) {
	store.lock.Lock()
	defer store.lock.Unlock()
	accountID := c.Param("accountId")
	invites := 0
	for _, party := range store.parties {
		for _, invite := range party.Invites {
			if invite.SentTo == accountID {
				invites++
			}
		}
	}
	c.JSON(O{{"pings", len(store.pings[accountID])}, {"invites", invites}})
}

func privacySettings(c *server.Ctx) {
	c.JSON(O{{"receiveIntents", "ALL"}, {"receiveInvites", "ALL"}})
}

func userSummary(c *server.Ctx) {
	store.lock.Lock()
	defer store.lock.Unlock()
	accountID := c.Param("accountId")
	current, invites, pings := []*Party{}, []*Invite{}, []*Ping{}
	for _, party := range store.parties {
		if party.member(accountID) != nil {
			current = append(current, party)
		}
		for _, invite := range party.Invites {
			if invite.SentTo == accountID {
				invites = append(invites, invite)
			}
		}
	}
	for _, ping := range store.pings[accountID] {
		pings = append(pings, ping)
	}
	c.JSON(O{{"current", current}, {"pending", []any{}}, {"invites", invites}, {"pings", pings}})
}

func createParty(c *server.Ctx) {
	body := c.BindJSON()
	joinInfo := utils.Map(body["join_info"])
	accountID := xmpp.AccountFromJID(utils.Str(utils.Path(joinInfo, "connection", "id")))
	if accountID == "" {
		accountID = callerID(c)
	}

	store.lock.Lock()
	if previous := store.partyOf(accountID); previous != nil {
		removeFromParty(previous, accountID, false)
	}

	config := defaultConfig()
	for key, value := range utils.Map(body["config"]) {
		config[key] = value
	}
	meta := utils.Map(body["meta"])
	if meta == nil {
		meta = map[string]any{}
	}
	now := utils.ISO()
	party := &Party{
		ID:         utils.ID(),
		CreatedAt:  now,
		UpdatedAt:  now,
		Config:     config,
		Members:    []*Member{newMember(accountID, roleCaptain, joinInfo)},
		Applicants: []any{},
		Meta:       meta,
		Invites:    []*Invite{},
		Revision:   0,
		Intentions: []*Intention{},
	}
	store.parties[party.ID] = party
	store.lock.Unlock()

	c.JSON(party)
}

func getParty(c *server.Ctx) {
	store.lock.Lock()
	defer store.lock.Unlock()
	party := store.parties[c.Param("partyId")]
	if party == nil {
		partyNotFound(c, c.Param("partyId"))
		return
	}
	c.JSON(party)
}

func updateParty(c *server.Ctx) {
	body := c.BindJSON()
	store.lock.Lock()
	defer store.lock.Unlock()
	party := store.parties[c.Param("partyId")]
	if party == nil {
		partyNotFound(c, c.Param("partyId"))
		return
	}
	for key, value := range utils.Map(body["config"]) {
		party.Config[key] = value
	}
	patch := utils.Map(body["meta"])
	applyMetaPatch(party.Meta, patch)
	party.touch()
	notifyPartyUpdated(party, utils.Map(patch["update"]), utils.Arr(patch["delete"]))
	c.NoContent()
}

func deleteParty(c *server.Ctx) {
	store.lock.Lock()
	defer store.lock.Unlock()
	party := store.parties[c.Param("partyId")]
	if party == nil {
		partyNotFound(c, c.Param("partyId"))
		return
	}
	for _, member := range party.Members {
		notifyMemberLeft(party.memberIDs(), party, member.AccountID, false)
	}
	delete(store.parties, party.ID)
	c.NoContent()
}

func updateMemberMeta(c *server.Ctx) {
	patch := c.BindJSON()
	store.lock.Lock()
	defer store.lock.Unlock()
	party := store.parties[c.Param("partyId")]
	if party == nil {
		partyNotFound(c, c.Param("partyId"))
		return
	}
	member := party.member(c.Param("accountId"))
	if member == nil {
		memberNotFound(c, c.Param("accountId"))
		return
	}
	applyMetaPatch(member.Meta, patch)
	member.Revision++
	member.UpdatedAt = utils.ISO()
	party.UpdatedAt = member.UpdatedAt
	notifyMemberUpdated(party, member, utils.Map(patch["update"]), utils.Arr(patch["delete"]))
	c.NoContent()
}

func addMember(c *server.Ctx, party *Party, accountID string, body map[string]any) {
	if party.member(accountID) != nil {
		c.JSON(O{{"status", "JOINED"}, {"party_id", party.ID}})
		return
	}
	if previous := store.partyOf(accountID); previous != nil {
		removeFromParty(previous, accountID, false)
	}
	if len(party.Members) >= int(utils.Num(party.Config["max_size"])) {
		epicError(c, http.StatusForbidden, "errors.com.epicgames.social.party.party_is_full", "Party "+party.ID+" is full", party.ID)
		return
	}
	member := newMember(accountID, roleMember, body)
	party.Members = append(party.Members, member)
	party.removeInvite(accountID)
	delete(store.pings[accountID], party.captainID())
	party.touch()
	notifyMemberJoined(party, member)
	c.JSON(O{{"status", "JOINED"}, {"party_id", party.ID}})
}

func (p *Party) captainID() string {
	if captain := p.captain(); captain != nil {
		return captain.AccountID
	}
	return ""
}

func joinParty(c *server.Ctx) {
	body := c.BindJSON()
	store.lock.Lock()
	defer store.lock.Unlock()
	party := store.parties[c.Param("partyId")]
	if party == nil {
		partyNotFound(c, c.Param("partyId"))
		return
	}
	addMember(c, party, c.Param("accountId"), body)
}

func removeFromParty(party *Party, accountID string, kicked bool) {
	recipients := party.memberIDs()
	wasCaptain := party.captainID() == accountID
	party.removeMember(accountID)
	party.touch()
	notifyMemberLeft(recipients, party, accountID, kicked)

	if len(party.Members) == 0 {
		delete(store.parties, party.ID)
		return
	}
	if wasCaptain {
		party.Members[0].Role = roleCaptain
		party.touch()
		notifyNewCaptain(party, party.Members[0].AccountID)
	}
}

func leaveParty(c *server.Ctx) {
	store.lock.Lock()
	defer store.lock.Unlock()
	party := store.parties[c.Param("partyId")]
	if party == nil {
		partyNotFound(c, c.Param("partyId"))
		return
	}
	accountID := c.Param("accountId")
	if party.member(accountID) == nil {
		memberNotFound(c, accountID)
		return
	}
	caller := callerID(c)
	removeFromParty(party, accountID, caller != "" && caller != accountID)
	c.NoContent()
}

func leaveOnDisconnect(accountID string) {
	store.lock.Lock()
	defer store.lock.Unlock()
	if party := store.partyOf(accountID); party != nil {
		removeFromParty(party, accountID, false)
	}
	delete(store.pings, accountID)
}

func promoteMember(c *server.Ctx) {
	store.lock.Lock()
	defer store.lock.Unlock()
	party := store.parties[c.Param("partyId")]
	if party == nil {
		partyNotFound(c, c.Param("partyId"))
		return
	}
	target := party.member(c.Param("accountId"))
	if target == nil {
		memberNotFound(c, c.Param("accountId"))
		return
	}
	if captain := party.captain(); captain != nil {
		captain.Role = roleMember
	}
	target.Role = roleCaptain
	party.touch()
	notifyNewCaptain(party, target.AccountID)
	c.NoContent()
}

func conferenceConnection(c *server.Ctx) {
	c.JSON(O{{"providers", O{}}})
}

func sendInvite(c *server.Ctx) {
	body := c.BindJSON()
	store.lock.Lock()
	defer store.lock.Unlock()
	party := store.parties[c.Param("partyId")]
	if party == nil {
		partyNotFound(c, c.Param("partyId"))
		return
	}
	inviter := callerID(c)
	if inviter == "" {
		inviter = party.captainID()
	}
	invitee := c.Param("accountId")
	now := utils.ISO()
	party.removeInvite(invitee)
	invite := &Invite{
		PartyID:   party.ID,
		SentBy:    inviter,
		Meta:      body,
		SentTo:    invitee,
		SentAt:    now,
		UpdatedAt: now,
		ExpiresAt: expiresIn(inviteLifetime),
		Status:    "SENT",
	}
	party.Invites = append(party.Invites, invite)
	party.UpdatedAt = now
	notifyInvite(party, invite)

	if c.Query("sendPing") == "true" {
		ping := createPing(inviter, invitee, body)
		notifyPing(ping)
	}
	c.NoContent()
}

func cancelInvite(c *server.Ctx) {
	store.lock.Lock()
	defer store.lock.Unlock()
	party := store.parties[c.Param("partyId")]
	if party == nil {
		partyNotFound(c, c.Param("partyId"))
		return
	}
	if invite := party.removeInvite(c.Param("accountId")); invite != nil {
		notifyInviteCancelled(party, invite)
	}
	c.NoContent()
}

func declineInvite(c *server.Ctx) {
	store.lock.Lock()
	defer store.lock.Unlock()
	party := store.parties[c.Param("partyId")]
	if party == nil {
		partyNotFound(c, c.Param("partyId"))
		return
	}
	if invite := party.removeInvite(c.Param("accountId")); invite != nil {
		notifyInviteDeclined(party, invite)
	}
	c.NoContent()
}

func createPing(from, to string, meta map[string]any) *Ping {
	if meta == nil {
		meta = map[string]any{}
	}
	ping := &Ping{SentBy: from, SentTo: to, SentAt: utils.ISO(), ExpiresAt: expiresIn(pingLifetime), Meta: meta}
	if store.pings[to] == nil {
		store.pings[to] = map[string]*Ping{}
	}
	store.pings[to][from] = ping
	return ping
}

func sendPing(c *server.Ctx) {
	body := c.BindJSON()
	store.lock.Lock()
	defer store.lock.Unlock()
	ping := createPing(c.Param("pingerId"), c.Param("accountId"), utils.Map(body["meta"]))
	notifyPing(ping)
	c.JSON(ping)
}

func deletePing(c *server.Ctx) {
	store.lock.Lock()
	defer store.lock.Unlock()
	delete(store.pings[c.Param("accountId")], c.Param("pingerId"))
	c.NoContent()
}

func pingerParties(c *server.Ctx) {
	store.lock.Lock()
	defer store.lock.Unlock()
	parties := []*Party{}
	if party := store.partyOf(c.Param("pingerId")); party != nil {
		parties = append(parties, party)
	}
	c.JSON(parties)
}

func joinFromPing(c *server.Ctx) {
	body := c.BindJSON()
	store.lock.Lock()
	defer store.lock.Unlock()
	party := store.partyOf(c.Param("pingerId"))
	if party == nil {
		epicError(c, http.StatusNotFound, "errors.com.epicgames.social.party.ping_not_found", "Sorry, we couldn't find a ping for user "+c.Param("pingerId"), c.Param("pingerId"))
		return
	}
	delete(store.pings[c.Param("accountId")], c.Param("pingerId"))
	addMember(c, party, c.Param("accountId"), body)
}

func sendIntention(c *server.Ctx) {
	body := c.BindJSON()
	store.lock.Lock()
	defer store.lock.Unlock()
	intention := &Intention{
		RequesterID: c.Param("senderId"),
		RequesteeID: c.Param("accountId"),
		Meta:        body,
		ExpiresAt:   expiresIn(intentLifetime),
		SentAt:      utils.ISO(),
	}
	store.intentions[intention.RequesteeID] = append(store.intentions[intention.RequesteeID], intention)
	notifyIntention(intention)
	c.JSON(intention)
}
