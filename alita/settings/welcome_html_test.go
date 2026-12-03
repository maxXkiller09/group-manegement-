package settings

import "testing"

func TestValidateWelcomeHTML(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		wantErr bool
	}{
		{name: "plain text", text: "Welcome {mention}!"},
		{name: "basic formatting", text: "<b>Welcome</b> <i>{first}</i>"},
		{name: "safe link", text: `<a href="https://example.com">Rules</a>`},
		{name: "spoiler", text: `<span class="tg-spoiler">hidden</span>`},
		{name: "telegram user link", text: `<a href="tg://user?id=12345">member</a>`},
		{name: "script rejected", text: "<script>alert(1)</script>", wantErr: true},
		{name: "event handler rejected", text: `<b onclick="x">bad</b>`, wantErr: true},
		{name: "unsafe link rejected", text: `<a href="javascript:alert(1)">bad</a>`, wantErr: true},
		{name: "unbalanced tag", text: "<b>missing close", wantErr: true},
		{name: "mismatched nesting", text: "<b><i>x</b></i>", wantErr: true},
		{name: "unknown entity", text: "A &bad; B", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateWelcomeHTML(tt.text)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateWelcomeHTML(%q) error = %v, wantErr %t", tt.text, err, tt.wantErr)
			}
		})
	}
}
