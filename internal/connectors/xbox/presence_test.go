package xbox

import "testing"

func TestParsePresence(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		playing bool
		title   string
		wantErr bool
	}{
		{"tableau, en jeu", `[{"state":"Online","devices":[{"titles":[{"id":"750323071","name":"Home","state":"Active"},{"id":"1","name":"Halo","state":"Active"}]}]}]`, true, "Home", false},
		{"tableau vide", `[]`, false, "", false},
		{"enveloppe, hors ligne", `{"code":200,"content":{"xuid":"2535","state":"Offline","lastSeen":{"deviceType":"XboxSeries","titleId":"1","titleName":"Halo","timestamp":"2026-12-24T09:00:00Z"}}}`, false, "", false},
		{"enveloppe, en jeu", `{"code":200,"content":{"xuid":"2535","state":"Online","devices":[{"titles":[{"id":"42","name":"Forza","state":"Active"}]}]}}`, true, "Forza", false},
		{"enveloppe, contenu en tableau", `{"code":200,"content":[{"state":"Online","devices":[{"titles":[{"id":"7","name":"Sea of Thieves","state":"Active"}]}]}]}`, true, "Sea of Thieves", false},
		{"objet seul", `{"state":"Online","devices":[{"titles":[{"id":"9","name":"Minecraft","state":"Background"}]}]}`, false, "", false},
		{"enveloppe en erreur", `{"code":429,"content":{}}`, false, "", true},
		{"vide", ``, false, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, err := parsePresence([]byte(c.raw))
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
			if p == nil {
				t.Fatal("presence nil")
			}
			if p.Playing != c.playing || p.TitleName != c.title {
				t.Fatalf("got playing=%v title=%q, want playing=%v title=%q", p.Playing, p.TitleName, c.playing, c.title)
			}
		})
	}
}
