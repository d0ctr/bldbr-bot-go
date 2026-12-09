package commands

import (
	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"

	"d0ctr/bldbr-bot/tg/utils"
)

func init() {
	registerCommand(Ping)
}

var Ping = CommandDefinition{
	Name: "ping",
	Description: "pong",
	Response: ping,
}

func ping(bot *gotgbot.Bot, ctx *ext.Context) error {
	_, err := ctx.Message.Reply(bot, "<code>pong</code>", utils.GetDefaultMessageOpts())
	return err
}

