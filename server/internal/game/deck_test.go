package game

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

// ADR-0008 «Коротка стопка»: перші N тайлів уже перемішаної повної стопки, стартовий тайл у N не входить;
// 0 — повна стопка з 71 тайла; поза 0…71 — помилка.
func TestNew_DeckSize(t *testing.T) {
	full := NewDeck(rand.New(rand.NewPCG(7, 8)))
	tests := []struct {
		name     string
		size     int
		wantDeck int // len(Deck) після першого витягування: N − 1
	}{
		{"повна стопка", 0, 70},
		{"коротка стопка з 12 тайлів", 12, 11},
		{"один тайл", 1, 0},
		{"межа 71 — повна", 71, 70},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, err := New(rand.New(rand.NewPCG(7, 8)), tt.size)
			if err != nil {
				t.Fatal(err)
			}
			if len(g.Deck) != tt.wantDeck || g.CurrentTile == "" {
				t.Fatalf("deck = %d, currentTile = %q; want %d і тайл у першого гравця", len(g.Deck), g.CurrentTile, tt.wantDeck)
			}
			// Той самий генератор — той самий порядок: коротка стопка є початком повної.
			n := tt.wantDeck + 1
			if got := append([]string{g.CurrentTile}, g.Deck...); !slices.Equal(got, full[:n]) {
				t.Fatalf("стопка = %v, want перші %d з повної %v", got, n, full[:n])
			}
		})
	}
	for _, size := range []int{-1, 72} {
		if _, err := New(rand.New(rand.NewPCG(7, 8)), size); !errors.Is(err, ErrDeckSize) {
			t.Fatalf("size %d: err = %v, want ErrDeckSize", size, err)
		}
	}
}
