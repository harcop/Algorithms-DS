package leetcode

import "testing"

func TestNumMusicPlaylistsExamples(t *testing.T) {
	if got := numMusicPlaylists(3, 3, 1); got != 6 {
		t.Fatalf("numMusicPlaylists() = %d, want 6", got)
	}
	if got := numMusicPlaylists(2, 3, 0); got != 6 {
		t.Fatalf("numMusicPlaylists() = %d, want 6", got)
	}
	if got := numMusicPlaylists(2, 3, 1); got != 2 {
		t.Fatalf("numMusicPlaylists() = %d, want 2", got)
	}
}
