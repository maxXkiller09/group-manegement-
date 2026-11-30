//go:build testtools

package modules

import (
	"testing"

	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
)

// These cases complete dispatcher-level anonymous-admin proof/replay coverage
// for the remaining registered ban/kick aliases. Handler-only tests do not
// prove that the target survives the anonymous-admin confirmation replay.
func TestAnonymousAdminBanAndKickAliasesRunAfterProof(t *testing.T) {
	useRealLocales(t)

	for _, command := range []struct {
		name          string
		text          string
		method        string
		replyTarget   bool
		deleteCommand bool
		deleteReply   bool
		timed         bool
	}{
		{name: "ban", text: "/ban 42", method: "banChatMember"},
		{name: "silent ban", text: "/sban 42", method: "banChatMember", deleteCommand: true},
		{name: "temporary ban", text: "/tban 42 1h", method: "banChatMember", timed: true},
		{name: "delete ban", text: "/dban", method: "banChatMember", replyTarget: true, deleteReply: true},
		{name: "unban", text: "/unban 42", method: "unbanChatMember"},
		{name: "silent kick", text: "/skick 42", method: "unbanChatMember", deleteCommand: true},
	} {
		t.Run(command.name, func(t *testing.T) {
			f := newAdminChatFixture(t)
			dispatcher := ext.NewDispatcher(&ext.DispatcherOpts{MaxRoutines: -1})
			LoadBans(dispatcher)
			LoadBotUpdates(dispatcher)

			ctx := newModuleMessageContext(f.bot, f.chat, f.admin, command.text)
			if command.replyTarget {
				target := gotgbot.User{Id: 42, FirstName: "Member"}
				ctx.EffectiveMessage.ReplyToMessage = &gotgbot.Message{
					MessageId: 404,
					Date:      1,
					Chat:      f.chat,
					From:      &target,
					Text:      "message being moderated",
				}
			}

			dispatchAnonymousAdminCommand(t, dispatcher, f, ctx)

			call := f.client.onlyCall(t, command.method)
			assertParams(t, call, targetParams(f.chat.Id, 42))
			if command.timed && call.Params["until_date"] == nil {
				t.Fatalf("%s did not preserve the temporary ban expiry", command.name)
			}
			if command.deleteCommand {
				assertDeleted(t, f.client, f.chat.Id, ctx.EffectiveMessage.MessageId)
			}
			if command.deleteReply {
				assertDeleted(t, f.client, f.chat.Id, ctx.EffectiveMessage.ReplyToMessage.MessageId)
			}
		})
	}
}
