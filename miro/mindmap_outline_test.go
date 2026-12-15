package miro

import (
	"context"
	"strings"
	"testing"
)

type fakeCards struct{ got []CreateCardArgs }

func (f *fakeCards) CreateCard(_ context.Context, args CreateCardArgs) (CreateCardResult, error) {
	f.got = append(f.got, args)
	return CreateCardResult{ID: "card1"}, nil
}

func TestCreateMindmap(t *testing.T) {
	cards := &fakeCards{}
	result, err := CreateMindmapWith(cards)(context.Background(), CreateMindmapArgs{
		BoardID: "b1", X: 7, Y: 9,
		Outline: "Raiz & cia\n< Esquerda\n  Detalhe\n    Fundo\n\n> a < b\r\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(cards.got) != 1 {
		t.Fatalf("created %d cards, want 1", len(cards.got))
	}
	card := cards.got[0]
	if want := "Mapa mental: Raiz &amp; cia" + mindmapCardMark; card.Title != want {
		t.Errorf("title = %q, want %q", card.Title, want)
	}
	want := "<p>Raiz &amp; cia</p><p>← Esquerda</p><p>&nbsp;&nbsp;Detalhe</p><p>&nbsp;&nbsp;&nbsp;&nbsp;Fundo</p><p>→ a &lt; b</p>"
	if card.Description != want {
		t.Errorf("description = %q, want %q", card.Description, want)
	}
	if card.X != 7 || card.Y != 9 || card.BoardID != "b1" {
		t.Errorf("card placed at %v,%v on %q", card.X, card.Y, card.BoardID)
	}
	if result.PlaceholderID != "card1" || result.Nodes != 5 || result.LeftBranches != 1 || result.RightBranches != 1 {
		t.Errorf("result = %+v", result)
	}
	if !strings.Contains(result.Message, "pending") {
		t.Errorf("message must say the map is pending: %q", result.Message)
	}
}

func TestMindmapOutlineBalancesUndecidedBranches(t *testing.T) {
	o, err := parseMindmapOutline("R\nA\n  a1\n  a2\nB\nC\n< D")
	if err != nil {
		t.Fatal(err)
	}
	var sides string
	for _, b := range o.branches {
		sides += b.side
	}
	// D already weighs on the left, so A goes right; B and C even it out.
	if sides != "><<<" {
		t.Errorf("sides = %q", sides)
	}
}

func TestMindmapOutlineRejects(t *testing.T) {
	for name, outline := range map[string]string{
		"empty":          " \n",
		"no branches":    "R",
		"indented root":  "  R\nA",
		"odd indent":     "R\nA\n   x",
		"skipped level":  "R\nA\n    x",
		"orphan":         "R\n  x",
		"too many nodes": "R\n" + strings.Repeat("A\n", maxMindmapNodes),
	} {
		if _, err := parseMindmapOutline(outline); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	cards := &fakeCards{}
	if _, err := CreateMindmapWith(cards)(context.Background(), CreateMindmapArgs{
		BoardID: "b1", Outline: "R\n" + strings.Repeat("x", maxMindmapDescription),
	}); err == nil || len(cards.got) != 0 {
		t.Errorf("too long: err = %v, cards = %d", err, len(cards.got))
	}
}
