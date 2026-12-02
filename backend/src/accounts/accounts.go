package accounts

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"evora/src/config"
	"evora/src/creation"
	"evora/src/database"
	"evora/src/utils"
)

const (
	passwordCost      = 10
	maxUsernameLength = 24
	maxNameAttempts   = 50
	fallbackUsername  = "Player"
	generatedDomain   = "evora.dev"
)

var (
	ErrInvalidCredentials = errors.New("Invalid account credentials")
	ErrBanned             = errors.New("User is banned")

	unsafeUsername = regexp.MustCompile(`[^A-Za-z0-9_.\- ]`)
)

func splitLogin(login string) (email, username string) {
	login = strings.TrimSpace(login)
	if at := strings.Index(login, "@"); at > 0 {
		return strings.ToLower(login), login[:at]
	}
	return strings.ToLower(login) + "@" + generatedDomain, login
}

func cleanUsername(name string) string {
	name = strings.TrimSpace(unsafeUsername.ReplaceAllString(name, ""))
	if name == "" {
		name = fallbackUsername
	}
	if len(name) > maxUsernameLength {
		name = name[:maxUsernameLength]
	}
	return name
}

func usernameTaken(name string) bool {
	_, err := database.UserByName(name)
	return err == nil
}

func availableUsername(base string) (string, error) {
	if !usernameTaken(base) {
		return base, nil
	}
	for attempt := 2; attempt <= maxNameAttempts; attempt++ {
		candidate := fmt.Sprintf("%s%d", base, attempt)
		if !usernameTaken(candidate) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("no free username for %s", base)
}

func find(email, username string) *database.User {
	if user, err := database.UserByEmail(email); err == nil {
		return user
	}
	if user, err := database.UserByName(username); err == nil {
		return user
	}
	return nil
}

func create(email, username, password string) (*database.User, error) {
	name, err := availableUsername(cleanUsername(username))
	if err != nil {
		return nil, err
	}
	if password == "" {
		password = utils.ID()
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
	if err != nil {
		return nil, err
	}
	accountID := utils.ID()
	profiles, err := creation.CreateProfiles(accountID)
	if err != nil {
		return nil, err
	}
	user := &database.User{
		AccountID: accountID,
		Email:     email,
		Username:  name,
		Password:  string(hashed),
		Created:   time.Now(),
	}
	if err := database.CreateAccount(user, profiles); err != nil {
		return nil, err
	}
	utils.Log("Created account " + name + " (" + email + ")")
	return user, nil
}

func Login(login, password string) (*database.User, error) {
	email, username := splitLogin(login)
	if email == "" || username == "" {
		return nil, ErrInvalidCredentials
	}
	cfg := config.Get()

	user := find(email, username)
	if user == nil {
		if !cfg.AutoCreateAccounts {
			return nil, ErrInvalidCredentials
		}
		return create(email, username, password)
	}
	if cfg.RequirePasswords && bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}
	if user.Banned {
		return nil, ErrBanned
	}
	return user, nil
}
