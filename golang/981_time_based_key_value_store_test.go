package leetcode

import "testing"

func TestTimeMapExample(t *testing.T) {
	store := NewTimeMap()
	store.Set("foo", "bar", 1)
	if got := store.Get("foo", 1); got != "bar" {
		t.Fatalf("Get(foo, 1) = %q, want bar", got)
	}
	if got := store.Get("foo", 3); got != "bar" {
		t.Fatalf("Get(foo, 3) = %q, want bar", got)
	}
	store.Set("foo", "bar2", 4)
	if got := store.Get("foo", 4); got != "bar2" {
		t.Fatalf("Get(foo, 4) = %q, want bar2", got)
	}
	if got := store.Get("foo", 5); got != "bar2" {
		t.Fatalf("Get(foo, 5) = %q, want bar2", got)
	}
	if got := store.Get("foo", 0); got != "" {
		t.Fatalf("Get(foo, 0) = %q, want empty", got)
	}
}
