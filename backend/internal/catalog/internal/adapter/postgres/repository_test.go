package postgres

import "testing"

func TestFRCAT02_LikePatternSearchesKeywordsLiterally(t *testing.T) {
	cases := map[string]string{
		"":           "",
		"python":     "%python%",
		"100%":       `%100\%%`,
		"snake_case": `%snake\_case%`,
		`a\b`:        `%a\\b%`,
	}
	for in, want := range cases {
		if got := likePattern(in); got != want {
			t.Errorf("likePattern(%q) = %q, want %q", in, got, want)
		}
	}
}
