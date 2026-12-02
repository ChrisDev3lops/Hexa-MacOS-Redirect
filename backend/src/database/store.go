package database

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"evora/src/utils"
)

var (
	ErrNotFound = errors.New("not found")
	ErrExists   = errors.New("account already exists")
)

var (
	lock        sync.RWMutex
	root        string
	users       = map[string]*User{}
	tournaments = map[string]*Tournament{}

	tokenLock sync.Mutex
	tokens    = map[string]Token{}
)

const filePermissions = 0o644

func accountsFile() string    { return filepath.Join(root, "accounts.json") }
func tournamentsFile() string { return filepath.Join(root, "tournaments.json") }
func profileFile(accountID string) string {
	return filepath.Join(root, "profiles", filepath.Base(accountID)+".json")
}
func friendsFile(accountID string) string {
	return filepath.Join(root, "friends", filepath.Base(accountID)+".json")
}

func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	staging := path + ".tmp"
	if err := os.WriteFile(staging, data, filePermissions); err != nil {
		return err
	}
	return os.Rename(staging, path)
}

func Open(directory string) error {
	lock.Lock()
	defer lock.Unlock()
	root = directory
	for _, folder := range []string{root, filepath.Join(root, "profiles"), filepath.Join(root, "friends")} {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			return err
		}
	}

	var storedUsers []*User
	if err := readJSON(accountsFile(), &storedUsers); err != nil && !IsNotFound(err) {
		return err
	}
	for _, user := range storedUsers {
		users[user.AccountID] = user
	}

	var storedTournaments []*Tournament
	if err := readJSON(tournamentsFile(), &storedTournaments); err != nil && !IsNotFound(err) {
		return err
	}
	for _, tournament := range storedTournaments {
		tournaments[tournament.AccountID] = tournament
	}

	utils.LogDebug("Loaded " + utils.Plural(len(users), "account") + " from " + root)
	return nil
}

func saveUsers() error {
	list := make([]*User, 0, len(users))
	for _, user := range users {
		list = append(list, user)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Created.Before(list[j].Created) })
	return writeJSON(accountsFile(), list)
}

func saveTournaments() error {
	list := make([]*Tournament, 0, len(tournaments))
	for _, tournament := range tournaments {
		list = append(list, tournament)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].AccountID < list[j].AccountID })
	return writeJSON(tournamentsFile(), list)
}

func findUser(match func(*User) bool) (*User, error) {
	lock.RLock()
	defer lock.RUnlock()
	for _, user := range users {
		if match(user) {
			copied := *user
			return &copied, nil
		}
	}
	return nil, ErrNotFound
}

func UserByID(accountID string) (*User, error) {
	lock.RLock()
	defer lock.RUnlock()
	user, ok := users[accountID]
	if !ok || accountID == "" {
		return nil, ErrNotFound
	}
	copied := *user
	return &copied, nil
}

func UserByEmail(email string) (*User, error) {
	return findUser(func(user *User) bool { return email != "" && strings.EqualFold(user.Email, email) })
}

func UserByName(username string) (*User, error) {
	return findUser(func(user *User) bool { return username != "" && strings.EqualFold(user.Username, username) })
}

func UserByDiscord(discordID string) (*User, error) {
	return findUser(func(user *User) bool { return discordID != "" && user.DiscordID == discordID })
}

func filterUsers(match func(*User) bool, limit int) []User {
	lock.RLock()
	defer lock.RUnlock()
	found := []User{}
	for _, user := range users {
		if match(user) {
			found = append(found, *user)
		}
	}
	sort.Slice(found, func(i, j int) bool { return found[i].Created.Before(found[j].Created) })
	if limit > 0 && len(found) > limit {
		found = found[:limit]
	}
	return found
}

func AllUsers() []User { return filterUsers(func(*User) bool { return true }, 0) }

func UsersByIDs(accountIDs []string, limit int) []User {
	wanted := map[string]bool{}
	for _, id := range accountIDs {
		wanted[id] = true
	}
	return filterUsers(func(user *User) bool { return wanted[user.AccountID] }, limit)
}

func SearchUsers(prefix string, limit int) []User {
	prefix = strings.ToLower(prefix)
	return filterUsers(func(user *User) bool {
		return !user.Banned && strings.HasPrefix(strings.ToLower(user.Username), prefix)
	}, limit)
}

func UpdateUser(accountID string, change func(user *User)) error {
	lock.Lock()
	defer lock.Unlock()
	user, ok := users[accountID]
	if !ok {
		return ErrNotFound
	}
	change(user)
	return saveUsers()
}

func CreateAccount(user *User, profiles map[string]any) error {
	lock.Lock()
	defer lock.Unlock()
	for _, existing := range users {
		if existing.AccountID == user.AccountID ||
			strings.EqualFold(existing.Email, user.Email) ||
			strings.EqualFold(existing.Username, user.Username) ||
			(user.DiscordID != "" && existing.DiscordID == user.DiscordID) {
			return ErrExists
		}
	}
	if err := writeJSON(profileFile(user.AccountID), profiles); err != nil {
		return err
	}
	stored := *user
	users[user.AccountID] = &stored
	tournaments[user.AccountID] = &Tournament{AccountID: user.AccountID, Divisions: []string{"NormalArenaDiv1"}}
	if err := saveUsers(); err != nil {
		return err
	}
	return saveTournaments()
}

func DeleteAccount(accountID string) error {
	lock.Lock()
	defer lock.Unlock()
	if _, ok := users[accountID]; !ok {
		return ErrNotFound
	}
	delete(users, accountID)
	delete(tournaments, accountID)
	_ = os.Remove(profileFile(accountID))
	_ = os.Remove(friendsFile(accountID))
	RemoveTokens(accountID)
	if err := saveUsers(); err != nil {
		return err
	}
	return saveTournaments()
}

func LoadProfiles(accountID string) (map[string]any, error) {
	lock.RLock()
	defer lock.RUnlock()
	if _, ok := users[accountID]; !ok {
		return nil, ErrNotFound
	}
	profiles := map[string]any{}
	if err := readJSON(profileFile(accountID), &profiles); err != nil {
		return nil, err
	}
	return profiles, nil
}

func SaveProfiles(accountID string, profiles map[string]any) error {
	lock.Lock()
	defer lock.Unlock()
	if _, ok := users[accountID]; !ok {
		return ErrNotFound
	}
	return writeJSON(profileFile(accountID), profiles)
}

func SaveProfile(accountID, profileID string, profile any) error {
	lock.Lock()
	defer lock.Unlock()
	if _, ok := users[accountID]; !ok {
		return ErrNotFound
	}
	profiles := map[string]any{}
	if err := readJSON(profileFile(accountID), &profiles); err != nil && !IsNotFound(err) {
		return err
	}
	profiles[profileID] = profile
	return writeJSON(profileFile(accountID), profiles)
}

func FindTournament(accountID string) (*Tournament, error) {
	lock.RLock()
	defer lock.RUnlock()
	tournament, ok := tournaments[accountID]
	if !ok {
		return nil, ErrNotFound
	}
	copied := *tournament
	copied.Divisions = append([]string{}, tournament.Divisions...)
	return &copied, nil
}

func emptyList(list *[]FriendEntry) {
	if *list == nil {
		*list = []FriendEntry{}
	}
}

func GetFriends(accountID string) (*FriendsDoc, error) {
	lock.RLock()
	defer lock.RUnlock()
	doc := FriendsDoc{AccountID: accountID}
	if err := readJSON(friendsFile(accountID), &doc); err != nil && !IsNotFound(err) {
		return nil, err
	}
	doc.AccountID = accountID
	for _, list := range []*[]FriendEntry{&doc.List.Accepted, &doc.List.Incoming, &doc.List.Outgoing, &doc.List.Blocked} {
		emptyList(list)
	}
	return &doc, nil
}

func SaveFriends(doc *FriendsDoc) error {
	lock.Lock()
	defer lock.Unlock()
	return writeJSON(friendsFile(doc.AccountID), doc)
}

func AddToken(token Token) {
	tokenLock.Lock()
	defer tokenLock.Unlock()
	tokens[token.Token] = token
}

func FindToken(value string) (Token, bool) {
	tokenLock.Lock()
	defer tokenLock.Unlock()
	token, ok := tokens[value]
	return token, ok
}

func RemoveTokens(accountID string) {
	tokenLock.Lock()
	defer tokenLock.Unlock()
	for value, token := range tokens {
		if token.AccountID == accountID {
			delete(tokens, value)
		}
	}
}
