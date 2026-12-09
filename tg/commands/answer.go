package commands

import (
	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"

	"d0ctr/bldbr-bot/llm"
)

func init() {
	registerCommand(Answer)
}

var Answer = CommandDefinition{
	Name: "answer",
	Description: "{запрос?} сгенерировать текствой слоп",
	Response: answer,
}

func answer(b *gotgbot.Bot, ctx *ext.Context) error {
	return llm.CommandResponse(b, ctx)
}

