package api

import "testing"

func TestValidSourceScheme(t *testing.T) {
	t.Parallel()
	t.Run("repository", func(t *testing.T) {
		if !ValidSourceScheme("repository") {
			t.Fatal("repository scheme rejected")
		}
	})
	t.Run("reserved and malformed", func(t *testing.T) {
		for _, scheme := range []string{"file", "attachment", "http", "https", "data", "javascript", "blob", "", "Repository", "-repo", "repo/other"} {
			if ValidSourceScheme(scheme) {
				t.Errorf("unexpected valid scheme %q", scheme)
			}
		}
	})
}
