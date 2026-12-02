package bot

import (
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"evora/src/config"
	"evora/src/utils"
)

const (
	colorRed    = 0xED4245
	colorGreen  = 0x57F287
	colorOrange = 0xE67E22
	colorBlue   = 0x00AAFF
	colorMint   = 0x00FF99

	commandFailed = "Couldnt load this commmand, please restart your discord or try again later!"
)

type command struct {
	definition *discordgo.ApplicationCommand
	execute    func(s *discordgo.Session, i *discordgo.InteractionCreate)
}

var adminOnly = func() *int64 {
	permission := int64(discordgo.PermissionAdministrator)
	return &permission
}()

func commands() map[string]command {
	list := []command{banCommand(), unbanCommand(), deleteCommand(), registerCommand(), epicCommand(), fullLockerCommand()}
	byName := make(map[string]command, len(list))
	for _, cmd := range list {
		byName[cmd.definition.Name] = cmd
	}
	return byName
}

func Start() {
	token := strings.TrimSpace(config.Get().BotToken)
	token = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(token, "Bot "), "bot "))
	if token == "" || token == "YOUR_TOKEN" {
		utils.LogError("BOT_TOKEN is not set, the Discord bot will not start.")
		return
	}

	session, err := discordgo.New("Bot " + token)
	if err != nil {
		utils.LogError("Couldnt create the Discord bot: " + err.Error())
		return
	}
	session.Identify.Intents = discordgo.IntentsGuilds
	registered := commands()

	session.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		if err := s.UpdateWatchStatus(0, "Evora"); err != nil {
			utils.LogError(err)
		}
		definitions := make([]*discordgo.ApplicationCommand, 0, len(registered))
		for _, cmd := range registered {
			definitions = append(definitions, cmd.definition)
		}
		if _, err := s.ApplicationCommandBulkOverwrite(s.State.User.ID, "", definitions); err != nil {
			utils.LogError("Failed to register commands: " + err.Error())
		}
		utils.Log("Logged in as " + s.State.User.Username)
	})

	session.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type != discordgo.InteractionApplicationCommand {
			return
		}
		cmd, ok := registered[i.ApplicationCommandData().Name]
		if !ok {
			replyText(s, i, commandFailed)
			return
		}
		defer func() {
			if recovered := recover(); recovered != nil {
				utils.LogError(recovered)
				replyText(s, i, commandFailed)
			}
		}()
		cmd.execute(s, i)
	})

	if err := session.Open(); err != nil {
		utils.LogError("Couldnt log in to Discord: " + err.Error())
	}
}

func embed(title, description string, color int) *discordgo.MessageEmbed {
	return &discordgo.MessageEmbed{
		Title:       title,
		Description: description,
		Color:       color,
		Timestamp:   time.Now().Format(time.RFC3339),
	}
}

func replyEmbed(s *discordgo.Session, i *discordgo.InteractionCreate, e *discordgo.MessageEmbed) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Embeds: []*discordgo.MessageEmbed{e}, Flags: discordgo.MessageFlagsEphemeral},
	})
}

func replyText(s *discordgo.Session, i *discordgo.InteractionCreate, content string) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: content, Flags: discordgo.MessageFlagsEphemeral},
	})
}

func deferReply(s *discordgo.Session, i *discordgo.InteractionCreate) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	})
}

func followUp(s *discordgo.Session, i *discordgo.InteractionCreate, content string, e *discordgo.MessageEmbed) {
	edit := &discordgo.WebhookEdit{}
	if content != "" {
		edit.Content = &content
	}
	if e != nil {
		edit.Embeds = &[]*discordgo.MessageEmbed{e}
	}
	_, _ = s.InteractionResponseEdit(i.Interaction, edit)
}

func option(i *discordgo.InteractionCreate, name string) string {
	for _, opt := range i.ApplicationCommandData().Options {
		if opt.Name == name {
			return opt.StringValue()
		}
	}
	return ""
}

func caller(i *discordgo.InteractionCreate) *discordgo.User {
	if i.Member != nil && i.Member.User != nil {
		return i.Member.User
	}
	return i.User
}

func isAdmin(i *discordgo.InteractionCreate) bool {
	return i.Member != nil && i.Member.Permissions&discordgo.PermissionAdministrator != 0
}

func stringOption(name, description string, required bool) *discordgo.ApplicationCommandOption {
	return &discordgo.ApplicationCommandOption{
		Type:        discordgo.ApplicationCommandOptionString,
		Name:        name,
		Description: description,
		Required:    required,
	}
}
