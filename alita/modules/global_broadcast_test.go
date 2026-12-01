package modules

import (
	"strings"
	"testing"
)

func TestValidGlobalLogSetupCommand(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{name: "setup", args: []string{"loggc", "setup"}, want: true},
		{name: "case insensitive setup", args: []string{"loggc", "SETUP"}, want: true},
		{name: "missing subcommand", args: []string{"loggc"}, want: false},
		{name: "wrong subcommand", args: []string{"loggc", "status"}, want: false},
		{name: "extra arguments", args: []string{"loggc", "setup", "extra"}, want: false},
		{name: "empty", args: nil, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validGlobalLogSetupCommand(tt.args); got != tt.want {
				t.Fatalf("validGlobalLogSetupCommand(%v) = %t, want %t", tt.args, got, tt.want)
			}
		})
	}
}

func TestCancelBroadcastPreviewRemovesOnlyOwnersPreview(t *testing.T) {
	broadcastState.Lock()
	previousPreviews := broadcastState.previews
	broadcastState.previews = map[int64]broadcastPreview{
		101: {ownerID: 101, message: "first"},
		202: {ownerID: 202, message: "second"},
	}
	broadcastState.Unlock()
	t.Cleanup(func() {
		broadcastState.Lock()
		broadcastState.previews = previousPreviews
		broadcastState.Unlock()
	})

	if !cancelBroadcastPreview(101) {
		t.Fatal("cancelBroadcastPreview(101) = false, want true")
	}
	broadcastState.Lock()
	_, firstExists := broadcastState.previews[101]
	_, secondExists := broadcastState.previews[202]
	broadcastState.Unlock()
	if firstExists {
		t.Fatal("owner 101 preview was not removed")
	}
	if !secondExists {
		t.Fatal("cancelling owner 101 also removed owner 202 preview")
	}
	if cancelBroadcastPreview(303) {
		t.Fatal("cancelBroadcastPreview for an owner without a preview = true, want false")
	}
}

func TestValidBroadcastMessageUsesTelegramUTF16Limit(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    bool
	}{
		{name: "empty", message: "", want: false},
		{name: "plain text", message: "NexGuard update", want: true},
		{name: "exact UTF-16 limit", message: strings.Repeat("😀", 2000), want: true},
		{name: "over UTF-16 limit", message: strings.Repeat("😀", 2001), want: false},
		{name: "invalid UTF-8", message: string([]byte{0xff}), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validBroadcastMessage(tt.message); got != tt.want {
				t.Fatalf("validBroadcastMessage() = %v, want %v", got, tt.want)
			}
		})
	}
}
