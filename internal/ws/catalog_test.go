package ws

import (
	"testing"

	"github.com/knightsofeternity/kfire-server/internal/store"
)

func TestCatalogVersion(t *testing.T) {
	icon := "https://kfire.example/game-icons/droidarium.png"
	a := store.Game{Slug: "droidarium", Name: "Droidarium", Platform: "pc", IconURL: &icon, ExecutableNames: []string{"droidarium.exe"}}
	b := store.Game{Slug: "wardogs", Name: "WARDOGS", Platform: "pc", ExecutableNames: []string{"a.exe", "b.exe"}}

	base := CatalogVersion([]store.Game{a, b})
	if len(base) != 16 {
		t.Fatalf("version length = %d, want 16", len(base))
	}
	if got := CatalogVersion([]store.Game{b, a}); got != base {
		t.Fatalf("row order changed the version: %s != %s", got, base)
	}
	if got := CatalogVersion([]store.Game{b}); got == base {
		t.Fatal("removing a game kept the version")
	}
	c := b
	c.ExecutableNames = []string{"a.exe", "c.exe"}
	if got := CatalogVersion([]store.Game{a, c}); got == base {
		t.Fatal("changing an executable kept the version")
	}
	d := b
	d.ExecutableNames = []string{"a.exeb.exe"}
	if got := CatalogVersion([]store.Game{a, d}); got == base {
		t.Fatal("merging two executables kept the version")
	}
	e := b
	e.Hidden = true
	if got := CatalogVersion([]store.Game{a, e}); got != base {
		t.Fatal("hiding a game changed the version, clients do not download that flag")
	}
}
