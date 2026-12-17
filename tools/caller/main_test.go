package main

import "testing"

func TestRunRequiresExplicitInputs(t *testing.T) {
	t.Parallel()
	for _, voice := range []string{"", "unknown", "joey"} {
		t.Run(voice, func(t *testing.T) {
			t.Parallel()
			if err := run(voice, "", t.TempDir(), false); err == nil {
				t.Fatal("accepted missing source or unsupported voice")
			}
		})
	}
}
