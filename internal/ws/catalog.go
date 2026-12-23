package ws

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"sort"

	"github.com/knightsofeternity/kfire-server/internal/store"
)

// The games catalog version tells desktop clients when to download the
// catalog again (about 11 000 games, 2 MB), instead of every 24 hours whatever
// happens: a game added on the server used to stay undetected for up to a day.
//
// It costs no request. The version rides the hello_ack every client already
// receives on connecting, and every deploy restarts the server, so every
// client reconnects and compares. A catalog changed while the server runs
// (admin or scheduled Discord re-sync) is announced with one catalog_changed
// message; clients then fetch at a random moment of the next minute, so the
// guild does not download it all at once.

// CatalogVersion fingerprints exactly what a client downloads from
// GET /api/v1/games: name, slug, platform, icon and executables. It does not
// depend on row order (games sharing a name come back in any order).
func CatalogVersion(games []store.Game) string {
	sorted := make([]store.Game, len(games))
	copy(sorted, games)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Slug < sorted[j].Slug })

	h := sha256.New()
	for _, g := range sorted {
		h.Write([]byte(g.Slug))
		h.Write([]byte{0})
		h.Write([]byte(g.Name))
		h.Write([]byte{0})
		h.Write([]byte(g.Platform))
		h.Write([]byte{0})
		if g.IconURL != nil {
			h.Write([]byte(*g.IconURL))
		}
		h.Write([]byte{0})
		for _, e := range g.ExecutableNames {
			h.Write([]byte(e))
			h.Write([]byte{1})
		}
		h.Write([]byte{2})
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// RefreshCatalogVersion recomputes the catalog version, and tells connected
// clients when it changed. Call it at startup and after any change to the
// games table that clients download.
func (h *Hub) RefreshCatalogVersion(ctx context.Context) {
	list, err := h.store.ListGames(ctx)
	if err != nil {
		slog.Error("ws: catalog version", "err", err)
		return
	}
	v := CatalogVersion(list)
	old := h.catalogVersion.Swap(&v)
	if old == nil || *old == v {
		return
	}
	slog.Info("ws: games catalog changed", "catalog_version", v)
	h.Broadcast("catalog_changed", map[string]any{"catalog_version": v})
}

// currentCatalogVersion is "" until the first RefreshCatalogVersion.
func (h *Hub) currentCatalogVersion() string {
	if v := h.catalogVersion.Load(); v != nil {
		return *v
	}
	return ""
}
