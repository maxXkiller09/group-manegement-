//go:build testtools

package modules

import (
	"fmt"
	"testing"

	"github.com/PaulSonOfLars/gotgbot/v2"

	"github.com/PaulSonOfLars/gotgbot/v2/ext"

	"github.com/divkix/Alita_Robot/alita/db/warns"
)

// These tests exercise the real command descriptors and anonymous-admin
// proof/replay path, rather than calling moderation handlers directly.
func TestAnonymousAdminMuteAliasesRunAfterProof(t *testing.T) {
	useRealLocales(t)

	for _, command := range []struct {
		name string
		text string
	}{
		{name: "mute", text: "/mute 42"},
		{name: "smute", text: "/smute 42"},
		{name: "tmute", text: "/tmute 42 1h"},
		{name: "dmute", text: "/dmute 42"},
	} {
		t.Run(command.name, func(t *testing.T) {
			f := newAdminChatFixture(t)
			dispatcher := ext.NewDispatcher(&ext.DispatcherOpts{MaxRoutines: -1})
			LoadMutes(dispatcher)
			LoadBotUpdates(dispatcher)

			ctx := newModuleMessageContext(f.bot, f.chat, f.admin, command.text)
			if command.name == "dmute" {
				target := gotgbot.User{Id: 42, FirstName: "Member"}
				ctx.EffectiveMessage.ReplyToMessage = &gotgbot.Message{
					MessageId: 404, Date: 1, Chat: f.chat, From: &target, Text: "message being muted",
				}
			}
			dispatchAnonymousAdminCommand(t, dispatcher, f, ctx)

			calls := f.client.callsFor("restrictChatMember")
			if len(calls) != 1 {
				t.Fatalf("%s restrictChatMember calls = %d, want exactly one after proof", command.name, len(calls))
			}
			assertParams(t, calls[0], targetParams(f.chat.Id, 42))
		})
	}
}

func TestAnonymousAdminWarnAliasesRunAfterProof(t *testing.T) {
	useRealLocales(t)

	for _, command := range []struct {
		name string
		text string
	}{
		{name: "warn", text: "/warn 42 repeated spam"},
		{name: "swarn", text: "/swarn 42"},
		{name: "dwarn", text: "/dwarn 42 repeated spam"},
	} {
		t.Run(command.name, func(t *testing.T) {
			f := newAdminChatFixture(t)
			dispatcher := ext.NewDispatcher(&ext.DispatcherOpts{MaxRoutines: -1})
			LoadWarns(dispatcher)
			LoadBotUpdates(dispatcher)

			ctx := newModuleMessageContext(f.bot, f.chat, f.admin, command.text)
			dispatchAnonymousAdminCommand(t, dispatcher, f, ctx)

			count, entries := warns.GetWarns(42, f.chat.Id)
			if count != 1 || len(entries) != 1 {
				t.Fatalf("%s stored warns = %d/%d, want exactly one after proof", command.name, count, len(entries))
			}
			if command.name == "warn" || command.name == "dwarn" {
				if entries[0].Reason != "repeated spam" {
					t.Fatalf("%s stored reason = %q, want %q", command.name, entries[0].Reason, "repeated spam")
				}
			}
		})
	}
}

// A command in a forum topic with only Telegram's implicit reply to the
// topic-root service message must not moderate the topic creator. This runs
// through the registered command descriptors, not the domain handlers alone.
func TestModerationDispatchersTreatTopicRootAsNoReply(t *testing.T) {
	useRealLocales(t)

	for _, command := range []struct {
		name string
		text string
		load func(*ext.Dispatcher)
	}{
		{name: "ban", text: "/ban", load: LoadBans},
		{name: "mute", text: "/mute", load: LoadMutes},
		{name: "warn", text: "/warn", load: LoadWarns},
	} {
		t.Run(command.name, func(t *testing.T) {
			f := newAdminChatFixture(t)
			f.chat.IsForum = true
			dispatcher := ext.NewDispatcher(&ext.DispatcherOpts{MaxRoutines: -1})
			command.load(dispatcher)

			ctx := sentInTopic(newModuleMessageContext(f.bot, f.chat, f.admin, command.text), nil)
			if err := dispatcher.ProcessUpdate(f.bot, ctx.Update, nil); err != nil {
				t.Fatalf("ProcessUpdate(%s) error = %v", command.text, err)
			}

			for _, method := range []string{"banChatMember", "restrictChatMember", "unbanChatMember"} {
				if calls := f.client.callsFor(method); len(calls) != 0 {
					t.Fatalf("%s triggered %s %d times for the topic root", command.name, method, len(calls))
				}
			}
			if count, _ := warns.GetWarns(topicCreator.Id, f.chat.Id); count != 0 {
				t.Fatalf("%s warned topic creator %d times", command.name, count)
			}
			if command.name == "warn" {
				if sends := f.client.callsFor("sendMessage"); len(sends) == 0 {
					t.Fatal("warn without a real reply did not answer with usage/help")
				}
			}
		})
	}
}

func TestModerationDispatcherTopicRootDoesNotDeleteTopicCreationMessage(t *testing.T) {
	useRealLocales(t)
	f := newAdminChatFixture(t)
	f.chat.IsForum = true
	dispatcher := ext.NewDispatcher(&ext.DispatcherOpts{MaxRoutines: -1})
	LoadBans(dispatcher)

	ctx := sentInTopic(newModuleMessageContext(f.bot, f.chat, f.admin, "/dban"), nil)
	if err := dispatcher.ProcessUpdate(f.bot, ctx.Update, nil); err != nil {
		t.Fatalf("ProcessUpdate(/dban) error = %v", err)
	}
	for _, call := range f.client.callsFor("deleteMessage") {
		if fmt.Sprint(call.Params["message_id"]) == fmt.Sprint(forumTopicID) {
			t.Fatal("moderation dispatcher deleted the forum topic creation message")
		}
	}
}
