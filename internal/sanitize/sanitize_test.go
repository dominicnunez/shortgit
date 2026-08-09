package sanitize

import "testing"

func TestTextRedactsURLUserInfo(t *testing.T) {
	t.Parallel()
	input := "clone https://user:token@example.com/owner/repo.git"
	want := "clone https://***@example.com/owner/repo.git"
	if got := Text(input); got != want {
		t.Fatalf("Text() = %q, want %q", got, want)
	}
}
