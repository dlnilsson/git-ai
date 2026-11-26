package providers

import "testing"

func TestWrapAISummary(t *testing.T) {
	tests := []struct {
		name         string
		message      string
		noAssistedBy bool
		want         string
	}{
		{
			name:    "subject and body",
			message: "feat: add thing\n\nWhy it matters.\n\n- point one",
			want:    "feat: add thing\n\n<details>\n<summary>\n\nAI Summary\n----------\n\n</summary>\n\n> feat: add thing\n>\n> Why it matters.\n>\n> - point one\n\nAssisted-by: Claude:opus\n\n</details>",
		},
		{
			name:    "subject only",
			message: "feat: add thing",
			want:    "feat: add thing",
		},
		{
			name:         "subject only without trailer",
			message:      "feat: add thing",
			noAssistedBy: true,
			want:         "feat: add thing",
		},
		{
			name:         "body without trailer",
			message:      "feat: add thing\n\nWhy it matters.\n\n- point one",
			noAssistedBy: true,
			want:         "feat: add thing\n\n<details>\n<summary>\n\nAI Summary\n----------\n\n</summary>\n\n> feat: add thing\n>\n> Why it matters.\n>\n> - point one\n\n</details>",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WrapAISummary(tt.message, "Claude", "opus", tt.noAssistedBy); got != tt.want {
				t.Fatalf("WrapAISummary() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatAISummary(t *testing.T) {
	const message = "feat: add thing\n\nWhy it matters."
	tests := []struct {
		name         string
		noAssistedBy bool
		wrap         bool
		want         string
	}{
		{
			name: "plain with trailer",
			want: "feat: add thing\n\nWhy it matters.\n\nAssisted-by: Claude:opus",
		},
		{
			name:         "plain without trailer",
			noAssistedBy: true,
			want:         "feat: add thing\n\nWhy it matters.",
		},
		{
			name: "wrapped",
			wrap: true,
			want: WrapAISummary(message, "Claude", "opus", false),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatAISummary(message, "Claude", "opus", tt.noAssistedBy, tt.wrap); got != tt.want {
				t.Fatalf("FormatAISummary() = %q, want %q", got, tt.want)
			}
		})
	}
}
