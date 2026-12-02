package mcp

import (
	"evora/src/database"
	"evora/src/server"
	"evora/src/utils"
)

type O = server.O

type Change = map[string]any

type Session struct {
	AccountID string
	ProfileID string
	Profiles  map[string]any
	Profile   map[string]any
}

func emptyResponse(profileID string) O {
	return O{
		{"profileRevision", 0},
		{"profileId", profileID},
		{"profileChangesBaseRevision", 0},
		{"profileChanges", []any{}},
		{"profileCommandRevision", 0},
		{"serverTime", utils.ISO()},
		{"multiUpdate", []any{}},
		{"responseVersion", 1},
	}
}

func profileIDOr(c *server.Ctx, fallback string) string {
	if id := c.Query("profileId"); id != "" {
		return id
	}
	return fallback
}

func open(c *server.Ctx, profileID string) (*Session, bool) {
	accountID := c.Param("accountId")
	profiles, err := database.LoadProfiles(accountID)
	if err != nil || profiles == nil {
		c.JSON(emptyResponse(profileID))
		return nil, false
	}
	profile := utils.Map(profiles[profileID])
	if profile == nil {
		c.JSON(emptyResponse(profileID))
		return nil, false
	}
	return &Session{AccountID: accountID, ProfileID: profileID, Profiles: profiles, Profile: profile}, true
}

func (s *Session) Items() map[string]any { return utils.EnsureMap(s.Profile, "items") }

func (s *Session) Attributes() map[string]any {
	return utils.EnsureMap(utils.EnsureMap(s.Profile, "stats"), "attributes")
}

func (s *Session) Item(id string) map[string]any { return utils.Map(s.Items()[id]) }

func (s *Session) Revision() float64 { return utils.Num(s.Profile["rvn"]) }

func (s *Session) CommandRevision() float64 { return utils.Num(s.Profile["commandRevision"]) }

func bump(profile map[string]any) {
	profile["rvn"] = utils.Num(profile["rvn"]) + 1
	profile["commandRevision"] = utils.Num(profile["commandRevision"]) + 1
	profile["updated"] = utils.ISO()
}

func (s *Session) Bump() { bump(s.Profile) }

func (s *Session) Save() error {
	return database.SaveProfile(s.AccountID, s.ProfileID, s.Profile)
}

func (s *Session) ApplyProfileChanges(c *server.Ctx) {
	base := s.Revision()
	s.Bump()
	if err := s.Save(); err != nil {
		c.Error(err)
		return
	}
	c.JSON(O{
		{"profileRevision", s.Revision()},
		{"profileId", s.ProfileID},
		{"profileChangesBaseRevision", base},
		{"profileChanges", s.FullUpdate()},
		{"profileCommandRevision", s.CommandRevision()},
		{"serverTime", utils.ISO()},
		{"multiUpdate", []any{}},
		{"responseVersion", 1},
	})
}

func (s *Session) Respond(c *server.Ctx, base float64, changes, multiUpdate []any) {
	c.JSON(O{
		{"profileRevision", s.Revision()},
		{"profileId", s.ProfileID},
		{"profileChangesBaseRevision", base},
		{"profileChanges", changes},
		{"profileCommandRevision", s.Revision()},
		{"serverTime", utils.ISO()},
		{"multiUpdate", multiUpdate},
		{"responseVersion", 1},
	})
}

func (s *Session) FullUpdate() []any {
	return []any{Change{"changeType": "fullProfileUpdate", "profile": s.Profile}}
}
