package bot

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"time"

	"github.com/bwmarrin/discordgo"
	"golang.org/x/crypto/bcrypt"

	"evora/src/creation"
	"evora/src/database"
	"evora/src/utils"
)

const (
	allCosmeticsPath = "src/resources/utilities/allCosmetics.json"
	footerText       = "Evora Backend"
	passwordCost     = 10
	randomEmailMin   = 1000000
	randomEmailRange = 9000000
	randomPairs      = 4
)

func noPermission(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	if isAdmin(i) {
		return false
	}
	replyEmbed(s, i, embed("Evora", "You do not have permissions to use this command.", colorRed))
	return true
}

func findTarget(s *discordgo.Session, i *discordgo.InteractionCreate) *database.User {
	user, err := database.UserByDiscord(option(i, "user"))
	if err != nil {
		replyEmbed(s, i, embed("Evora", "Couldn't find the selected user.", colorRed))
		return nil
	}
	return user
}

func setBanned(banned bool) func(s *discordgo.Session, i *discordgo.InteractionCreate) {
	return func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if noPermission(s, i) {
			return
		}
		user := findTarget(s, i)
		if user == nil {
			return
		}
		action, done, already := "unbanning", "Successfully unbanned user!", "User is not banned!"
		if banned {
			action, done, already = "banning", "Successfully banned user!", "User is already banned!"
		}
		if user.Banned == banned {
			replyEmbed(s, i, embed("Evora", already, colorRed))
			return
		}
		if err := database.UpdateUser(user.AccountID, func(stored *database.User) { stored.Banned = banned }); err != nil {
			utils.LogError(err)
			replyEmbed(s, i, embed("Evora", "We ran into an error while "+action+" the selected user, please try again later.", colorRed))
			return
		}
		replyEmbed(s, i, embed("Evora", done, colorGreen))
	}
}

func banCommand() command {
	return command{
		definition: &discordgo.ApplicationCommand{
			Name:                     "ban",
			Description:              "Ban a user from evora!",
			Options:                  []*discordgo.ApplicationCommandOption{stringOption("user", "Users Discord ID", true)},
			DefaultMemberPermissions: adminOnly,
		},
		execute: setBanned(true),
	}
}

func unbanCommand() command {
	return command{
		definition: &discordgo.ApplicationCommand{
			Name:                     "unban",
			Description:              "Unban a user from evora!",
			Options:                  []*discordgo.ApplicationCommandOption{stringOption("user", "Users Discord ID", true)},
			DefaultMemberPermissions: adminOnly,
		},
		execute: setBanned(false),
	}
}

func deleteCommand() command {
	return command{
		definition: &discordgo.ApplicationCommand{Name: "delete", Description: "Delete your Evora account"},
		execute: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			user, err := database.UserByDiscord(caller(i).ID)
			if err != nil {
				replyEmbed(s, i, embed("Evora", "You are not registered!", colorRed))
				return
			}
			if _, err := database.LoadProfiles(user.AccountID); err != nil {
				replyEmbed(s, i, embed("Evora", "Please contact support, your profile was not found.", colorOrange))
				return
			}
			if err := database.DeleteAccount(user.AccountID); err != nil {
				utils.LogError(err)
				replyEmbed(s, i, embed("Evora", "We ran into a error while deleting your account, please try again later.", colorRed))
				return
			}
			replyEmbed(s, i, embed("Evora", "Your Evora account has been successfully deleted.", colorGreen))
		},
	}
}

func randomPassword() string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const digits = "0123456789"
	password := make([]byte, 0, randomPairs*2)
	for range randomPairs {
		password = append(password, letters[rand.IntN(len(letters))], digits[rand.IntN(len(digits))])
	}
	return string(password)
}

func welcome(username string, fields ...*discordgo.MessageEmbedField) *discordgo.MessageEmbed {
	e := embed("Welcome to Evora!", fmt.Sprintf("Welcome **%s**! Your account has been created.", username), colorMint)
	e.Fields = fields
	e.Footer = &discordgo.MessageEmbedFooter{Text: footerText}
	return e
}

func field(name, value string) *discordgo.MessageEmbedField {
	return &discordgo.MessageEmbedField{Name: name, Value: value, Inline: true}
}

func registerCommand() command {
	return command{
		definition: &discordgo.ApplicationCommand{
			Name:        "register",
			Description: "Create a Evora account!",
			Options: []*discordgo.ApplicationCommandOption{
				stringOption("username", "Username", true),
				stringOption("email", "Email", true),
				stringOption("password", "Password", true),
			},
		},
		execute: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			username, email, password := option(i, "username"), option(i, "email"), option(i, "password")
			if email == "" {
				email = fmt.Sprintf("%d@evora.dev", randomEmailMin+rand.IntN(randomEmailRange))
			}
			if password == "" {
				password = randomPassword()
			}
			discordID := caller(i).ID

			if _, err := database.UserByDiscord(discordID); err == nil {
				replyText(s, i, "You already have an account. Please delete in via /delete!")
				return
			}
			if _, err := database.UserByName(username); err == nil {
				replyText(s, i, "Username is already being used.")
				return
			}
			if _, err := database.UserByEmail(email); err == nil {
				replyText(s, i, "Email is already being used.")
				return
			}

			hashed, err := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
			if err != nil {
				replyText(s, i, "Could not make your account, please contact support!")
				return
			}
			accountID := utils.ID()
			profiles, err := creation.CreateProfiles(accountID)
			if err != nil {
				utils.LogError(err)
				replyText(s, i, "Could not make your account, please contact support!")
				return
			}
			user := &database.User{
				AccountID: accountID,
				Username:  username,
				Email:     email,
				Password:  string(hashed),
				Created:   time.Now(),
				Banned:    false,
				DiscordID: discordID,
			}
			if err := database.CreateAccount(user, profiles); err != nil {
				utils.LogError(err)
				replyText(s, i, "Could not make your account, please contact support!")
				return
			}
			replyEmbed(s, i, welcome(username, field("Email", email), field("Account ID", accountID)))
		},
	}
}

var nonAlphanumeric = regexp.MustCompile(`[^a-zA-Z0-9]`)

func epicCommand() command {
	return command{
		definition: &discordgo.ApplicationCommand{
			Name:        "epic",
			Description: "Register with your Epic Games account!",
			Options:     []*discordgo.ApplicationCommandOption{stringOption("code", "Authorization code", false)},
		},
		execute: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			code := option(i, "code")
			if code == "" {
				e := embed("Login with Epic Games", "Click the link below to get your authorization code.\nCopy the authorization code and run:\n\n`/epic code:YOUR_authorizationCode`", colorBlue)
				e.Fields = []*discordgo.MessageEmbedField{{Name: "Login Link", Value: "[Click Here](" + creation.EpicAuthLink + ")"}}
				e.Footer = &discordgo.MessageEmbedFooter{Text: footerText}
				replyEmbed(s, i, e)
				return
			}

			discordID := caller(i).ID
			if _, err := database.UserByDiscord(discordID); err == nil {
				replyText(s, i, "You already have an account. Please delete in via /delete!")
				return
			}

			deferReply(s, i)
			epic := creation.NewEpicClient()
			if err := epic.Login(code); err != nil {
				followUp(s, i, "Invalid or expired authorization code.", nil)
				return
			}
			if _, err := database.UserByName(epic.Username); err == nil {
				followUp(s, i, "You already have an account. Please delete in via /delete!", nil)
				return
			}
			profiles, err := creation.CreateProfilesFromBearer(epic)
			if err != nil {
				utils.LogError(err)
				followUp(s, i, "Invalid or expired authorization code.", nil)
				return
			}

			password := utils.ID()
			hashed, _ := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
			email := nonAlphanumeric.ReplaceAllString(epic.Username, "") + "@evorafn.dev"
			user := &database.User{
				AccountID: epic.AccountID,
				Username:  epic.Username,
				Email:     email,
				Password:  string(hashed),
				Created:   time.Now(),
				Banned:    false,
				DiscordID: discordID,
			}
			if err := database.CreateAccount(user, profiles); err != nil {
				utils.LogError(err)
				followUp(s, i, "Could not make your account, please contact support!", nil)
				return
			}
			followUp(s, i, "", welcome(epic.Username, field("Email", email), field("Account ID", epic.AccountID), field("Password", password)))
		},
	}
}

func fullLockerCommand() command {
	return command{
		definition: &discordgo.ApplicationCommand{
			Name:                     "fulllocker",
			Description:              "Give a user full locker!",
			Options:                  []*discordgo.ApplicationCommandOption{stringOption("user", "Users Discord ID", true)},
			DefaultMemberPermissions: adminOnly,
		},
		execute: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			if noPermission(s, i) {
				return
			}
			user := findTarget(s, i)
			if user == nil {
				return
			}
			profiles, err := database.LoadProfiles(user.AccountID)
			if err != nil {
				replyEmbed(s, i, embed("Evora", "User is missing a profile!", colorRed))
				return
			}
			failed := embed("Evora", "We ran into an error while giving full locker, please try again later.", colorRed)

			if !user.HasFL {
				deferReply(s, i)
				data, err := os.ReadFile(allCosmeticsPath)
				if err != nil {
					utils.LogError(err)
					followUp(s, i, "", failed)
					return
				}
				allItems := map[string]any{}
				if err := json.Unmarshal(data, &allItems); err != nil {
					utils.LogError(err)
					followUp(s, i, "", failed)
					return
				}
				items := utils.EnsureMap(utils.EnsureMap(profiles, "athena"), "items")
				for id, item := range allItems {
					items[id] = item
				}
				if err := database.SaveProfiles(user.AccountID, profiles); err != nil {
					utils.LogError(err)
					followUp(s, i, "", failed)
					return
				}
				_ = database.UpdateUser(user.AccountID, func(stored *database.User) { stored.HasFL = true })
				followUp(s, i, "", embed("Evora", "Successfully gave Full Locker!", colorGreen))
				return
			}
			replyEmbed(s, i, embed("Evora", "Successfully gave Full Locker!", colorGreen))
		},
	}
}
