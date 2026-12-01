package atcore

import (
	"strings"
	"testing"
)

func FuzzParse(f *testing.F) {
	f.Add("")
	f.Add("--root /r --base main")
	f.Add("--commit 0123456789abcdef0123456789abcdef01234567") // E16 source: a made-up 40-hex seed for the fuzz target, a fixture that decides nothing
	f.Add("--nope")
	f.Add("stray --commit zz")
	f.Fuzz(func(t *testing.T, s string) {
		got, err := Parse(strings.Fields(s))
		if err == nil && got.Commit != "" && len(got.Commit) != 40 {
			t.Fatalf("accepted commit %q of length %d", got.Commit, len(got.Commit))
		}
	})
}
