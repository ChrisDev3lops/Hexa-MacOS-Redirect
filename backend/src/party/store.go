package party

import (
	"sync"
	"time"

	"evora/src/database"
	"evora/src/utils"
)

const (
	namespace      = "Fortnite"
	notifyPrefix   = "com.epicgames.social.party.notification.v0."
	defaultMaxSize = 16
	inviteLifetime = 4 * time.Hour
	pingLifetime   = time.Hour
	intentLifetime = time.Minute
	roleCaptain    = "CAPTAIN"
	roleMember     = "MEMBER"
)

type Connection struct {
	ID              string         `json:"id"`
	ConnectedAt     string         `json:"connected_at"`
	UpdatedAt       string         `json:"updated_at"`
	YieldLeadership bool           `json:"yield_leadership"`
	Meta            map[string]any `json:"meta"`
}

type Member struct {
	AccountID   string         `json:"account_id"`
	Meta        map[string]any `json:"meta"`
	Connections []Connection   `json:"connections"`
	Revision    int            `json:"revision"`
	UpdatedAt   string         `json:"updated_at"`
	JoinedAt    string         `json:"joined_at"`
	Role        string         `json:"role"`
}

type Invite struct {
	PartyID   string         `json:"party_id"`
	SentBy    string         `json:"sent_by"`
	Meta      map[string]any `json:"meta"`
	SentTo    string         `json:"sent_to"`
	SentAt    string         `json:"sent_at"`
	UpdatedAt string         `json:"updated_at"`
	ExpiresAt string         `json:"expires_at"`
	Status    string         `json:"status"`
}

type Ping struct {
	SentBy    string         `json:"sent_by"`
	SentTo    string         `json:"sent_to"`
	SentAt    string         `json:"sent_at"`
	ExpiresAt string         `json:"expires_at"`
	Meta      map[string]any `json:"meta"`
}

type Intention struct {
	RequesterID string         `json:"requester_id"`
	RequesteeID string         `json:"requestee_id"`
	Meta        map[string]any `json:"meta"`
	ExpiresAt   string         `json:"expires_at"`
	SentAt      string         `json:"sent_at"`
}

type Party struct {
	ID         string         `json:"id"`
	CreatedAt  string         `json:"created_at"`
	UpdatedAt  string         `json:"updated_at"`
	Config     map[string]any `json:"config"`
	Members    []*Member      `json:"members"`
	Applicants []any          `json:"applicants"`
	Meta       map[string]any `json:"meta"`
	Invites    []*Invite      `json:"invites"`
	Revision   int            `json:"revision"`
	Intentions []*Intention   `json:"intentions"`
}

type Store struct {
	lock       sync.Mutex
	parties    map[string]*Party
	pings      map[string]map[string]*Ping
	intentions map[string][]*Intention
}

var store = &Store{
	parties:    map[string]*Party{},
	pings:      map[string]map[string]*Ping{},
	intentions: map[string][]*Intention{},
}

func defaultConfig() map[string]any {
	return map[string]any{
		"type":              "DEFAULT",
		"joinability":       "OPEN",
		"discoverability":   "ALL",
		"sub_type":          "default",
		"max_size":          float64(defaultMaxSize),
		"invite_ttl":        inviteLifetime.Seconds(),
		"join_confirmation": false,
		"intention_ttl":     intentLifetime.Seconds(),
	}
}

func (p *Party) member(accountID string) *Member {
	for _, member := range p.Members {
		if member.AccountID == accountID {
			return member
		}
	}
	return nil
}

func (p *Party) captain() *Member {
	for _, member := range p.Members {
		if member.Role == roleCaptain {
			return member
		}
	}
	return nil
}

func (p *Party) memberIDs() []string {
	ids := make([]string, 0, len(p.Members))
	for _, member := range p.Members {
		ids = append(ids, member.AccountID)
	}
	return ids
}

func (p *Party) removeMember(accountID string) {
	kept := p.Members[:0]
	for _, member := range p.Members {
		if member.AccountID != accountID {
			kept = append(kept, member)
		}
	}
	p.Members = kept
}

func (p *Party) removeInvite(accountID string) *Invite {
	for i, invite := range p.Invites {
		if invite.SentTo == accountID {
			p.Invites = append(p.Invites[:i], p.Invites[i+1:]...)
			return invite
		}
	}
	return nil
}

func (p *Party) touch() {
	p.Revision++
	p.UpdatedAt = utils.ISO()
}

func (s *Store) partyOf(accountID string) *Party {
	for _, party := range s.parties {
		if party.member(accountID) != nil {
			return party
		}
	}
	return nil
}

func applyMetaPatch(target map[string]any, patch map[string]any) {
	for _, key := range utils.Arr(patch["delete"]) {
		delete(target, utils.Str(key))
	}
	for key, value := range utils.Map(patch["update"]) {
		target[key] = value
	}
}

func displayName(accountID string) string {
	user, err := database.UserByID(accountID)
	if err != nil {
		return accountID
	}
	return user.Username
}

func newConnection(raw map[string]any) Connection {
	now := utils.ISO()
	meta := utils.Map(raw["meta"])
	if meta == nil {
		meta = map[string]any{}
	}
	yield, _ := raw["yield_leadership"].(bool)
	return Connection{ID: utils.Str(raw["id"]), ConnectedAt: now, UpdatedAt: now, YieldLeadership: yield, Meta: meta}
}

func newMember(accountID, role string, body map[string]any) *Member {
	now := utils.ISO()
	meta := utils.Map(body["meta"])
	if meta == nil {
		meta = map[string]any{}
	}
	return &Member{
		AccountID:   accountID,
		Meta:        meta,
		Connections: []Connection{newConnection(utils.Map(body["connection"]))},
		Revision:    0,
		UpdatedAt:   now,
		JoinedAt:    now,
		Role:        role,
	}
}
