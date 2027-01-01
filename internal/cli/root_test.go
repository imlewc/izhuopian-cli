package cli

import "testing"

func TestNormalizeCommandName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"izhuopian spy", "spy"},
		{"izhuopian video download", "video.download"},
		{"izhuopian auth login", "auth.login"},
		{"izhuopian", ""},
		{"  ", ""},
	}
	for _, tc := range cases {
		if got := normalizeCommandName(tc.in); got != tc.want {
			t.Fatalf("normalizeCommandName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
