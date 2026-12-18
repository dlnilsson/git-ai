package commit

import "testing"

func TestResolvePrefix(t *testing.T) {
	tests := []struct {
		template, branch, want string
	}{
		{"[ZT-0]", "ZT-36333-patch-1", "[ZT-36333]"},
		{"[ZT-0]", "feature/zt-42-fix", "[ZT-42]"},
		{"[ZT-0]", "main", "[ZT-0]"},
		{"[ZT-0]", "", "[ZT-0]"},
		{"[ZT-0]", "AB-12-thing", "[ZT-0]"},
		{"[ZT-0]", "XZT-12-thing", "[ZT-0]"},
		{"ZT-0:", "ZT-7", "ZT-7:"},
		{"[WIP]", "ZT-7", "[WIP]"},
	}
	for _, tt := range tests {
		if got := ResolvePrefix(tt.template, tt.branch); got != tt.want {
			t.Errorf("ResolvePrefix(%q, %q) = %q, want %q", tt.template, tt.branch, got, tt.want)
		}
	}
}

func TestApplyPrefix(t *testing.T) {
	tests := []struct {
		msg, prefix, want string
	}{
		{"feat: add x\n\nbody", "[ZT-1]", "[ZT-1] feat: add x\n\nbody"},
		{"[ZT-1] feat: add x", "[ZT-1]", "[ZT-1] feat: add x"},
		{"feat: add x", "", "feat: add x"},
	}
	for _, tt := range tests {
		if got := ApplyPrefix(tt.msg, tt.prefix); got != tt.want {
			t.Errorf("ApplyPrefix(%q, %q) = %q, want %q", tt.msg, tt.prefix, got, tt.want)
		}
	}
}
