package game

import (
	"errors"
	"slices"
	"testing"

	"github.com/EndlessNN/Webcassonne/server/internal/model"
)

// meepleTurn — хід Ірини (місце 0) з 2 гравців у фазі PLACE_MEEPLE: щойно покладено last, у стопці U і B.
func meepleTurn(last model.PlacedTile, extra ...model.PlacedTile) *model.Game {
	last.PlacedBy, last.TurnNumber = "iryna", 5
	p := last.Pos
	return &model.Game{
		Deck: []string{"U", "B"}, CurrentTile: last.TileTypeID, CurrentSeat: 0, Phase: model.PhasePlaceMeeple,
		TurnNumber: 5, LastPlaced: &p, Tiles: board(append(extra, last)...),
	}
}

// withoutMeeples — усі 7 міплів гравця вже на полі (позиції поза грою не впливають на зайнятість об'єктів).
func withoutMeeples(g *model.Game, playerID string) {
	for i := range model.MeeplesPerPlayer {
		g.Meeples = append(g.Meeples, model.Meeple{OwnerID: playerID, Pos: pos(100, i), Feature: model.FeatureRoad})
	}
}

var (
	// A під D: монастир (0), дорога на південь (1), поле (2), з'єднане з південним полем D.
	tileA = model.PlacedTile{Pos: pos(0, 1), TileTypeID: "A"}
	// J 180° праворуч від D: місто (0) на півдні, дорога (1) продовжує дорогу D, поля (2, 3).
	tileJ = model.PlacedTile{Pos: pos(1, 0), TileTypeID: "J", Rotation: 180}
	// E 180° над D: місто (0) з'єднується з містом D, поле (1).
	tileE = model.PlacedTile{Pos: pos(0, -1), TileTypeID: "E", Rotation: 180}
)

// US-13 (spec meeple-placement, «Допустимі сегменти для міпла»).
func TestUS13_LegalMeepleSegments(t *testing.T) {
	tests := []struct {
		name  string
		setup func() *model.Game
		want  []int
	}{
		{"вільні монастир, дорога, поле", func() *model.Game { return meepleTurn(tileA) }, []int{0, 1, 2}},
		{"вільні місто, дорога, поля", func() *model.Game { return meepleTurn(tileJ) }, []int{0, 1, 2, 3}},
		{"об'єкт уже зайнятий: місто з'єдналося з містом, де стоїть міпл Олега", func() *model.Game {
			g := meepleTurn(tileE)
			g.Meeples = []model.Meeple{{OwnerID: "oleg", Pos: pos(0, 0), Segment: 0, Feature: model.FeatureCity}}
			return g
		}, []int{1}},
		{"немає вільних міплів", func() *model.Game {
			g := meepleTurn(tileA)
			withoutMeeples(g, "iryna")
			return g
		}, []int{}},
		{"фаза PLACE_TILE", func() *model.Game {
			g := meepleTurn(tileA)
			g.Phase, g.LastPlaced = model.PhasePlaceTile, nil
			return g
		}, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := LegalMeepleSegments(tt.setup(), "iryna")
			if got == nil || !slices.Equal(got, tt.want) {
				t.Fatalf("legal = %#v, want %v", got, tt.want)
			}
		})
	}
}

// US-13 (spec meeple-placement, «Розміщення міпла»).
func TestUS13_PlaceMeeple(t *testing.T) {
	t.Run("міпл на вільну дорогу", func(t *testing.T) {
		g := meepleTurn(tileA)
		if MeeplesInSupply(g, "iryna") != 7 {
			t.Fatal("підготовка: у Ірини не 7 міплів")
		}
		if err := PlaceMeeple(g, 0, 2, "iryna", 1); err != nil {
			t.Fatal(err)
		}
		want := model.Meeple{OwnerID: "iryna", Pos: pos(0, 1), Segment: 1, Feature: model.FeatureRoad}
		if !slices.Equal(g.Meeples, []model.Meeple{want}) {
			t.Fatalf("meeples = %+v, want %+v", g.Meeples, want)
		}
		if n := MeeplesInSupply(g, "iryna"); n != 6 {
			t.Fatalf("у Ірини %d вільних міплів, want 6", n)
		}
		// Хід переходить до наступного гравця, як після skip_meeple.
		if g.CurrentSeat != 1 || g.Phase != model.PhasePlaceTile || g.TurnNumber != 6 || g.CurrentTile != "U" || g.LastPlaced != nil {
			t.Fatalf("seat = %d, phase = %s, turn = %d, tile = %q, last = %v", g.CurrentSeat, g.Phase, g.TurnNumber, g.CurrentTile, g.LastPlaced)
		}
	})

	roles := []struct {
		name string
		tile model.PlacedTile
		seg  int
		want model.FeatureType
	}{
		{"дорога — розбійник", tileA, 1, model.FeatureRoad},
		{"місто — лицар", tileJ, 0, model.FeatureCity},
		{"монастир — монах", tileA, 0, model.FeatureMonastery},
		{"поле — селянин", tileA, 2, model.FeatureField},
	}
	for _, tt := range roles {
		t.Run("роль: "+tt.name, func(t *testing.T) {
			g := meepleTurn(tt.tile)
			if err := PlaceMeeple(g, 0, 2, "iryna", tt.seg); err != nil {
				t.Fatal(err)
			}
			if len(g.Meeples) != 1 || g.Meeples[0].Feature != tt.want || g.Meeples[0].Segment != tt.seg {
				t.Fatalf("meeples = %+v, want %s на сегменті %d", g.Meeples, tt.want, tt.seg)
			}
		})
	}

	t.Run("лише один міпл за хід", func(t *testing.T) {
		g := meepleTurn(tileJ)
		if err := PlaceMeeple(g, 0, 2, "iryna", 0); err != nil {
			t.Fatal(err)
		}
		before := snapshotOf(g)
		if err := PlaceMeeple(g, 0, 2, "iryna", 1); !errors.Is(err, ErrNotYourTurn) {
			t.Fatalf("err = %v, want %v", err, ErrNotYourTurn)
		}
		assertUnchanged(t, before, g)
	})

	// Міпл ставиться й одразу йде у фінальний підрахунок (spec final-scoring): монастир A під D має одного
	// сусіда — 1 + 1 = 2 очки, міпл знімається з поля.
	t.Run("міпл на останньому тайлі стопки завершує партію", func(t *testing.T) {
		g := meepleTurn(tileA)
		g.Deck = nil
		if err := PlaceMeeple(g, 0, 2, "iryna", 0); err != nil {
			t.Fatal(err)
		}
		want := []model.ScoreEntry{{PlayerID: "iryna", Category: model.FeatureMonastery, Points: 2, TurnNumber: 5, Final: true}}
		if !Finished(g) || len(g.Meeples) != 0 || !slices.Equal(g.Scores, want) {
			t.Fatalf("finished = %t, meeples = %+v, scores = %+v", Finished(g), g.Meeples, g.Scores)
		}
	})

	t.Run("без міпла, коли вільних міплів немає", func(t *testing.T) {
		g := meepleTurn(tileA)
		withoutMeeples(g, "iryna")
		if err := SkipMeeple(g, 0, 2); err != nil {
			t.Fatal(err)
		}
		if g.CurrentSeat != 1 || MeeplesInSupply(g, "iryna") != 0 {
			t.Fatalf("seat = %d, міплів у Ірини %d", g.CurrentSeat, MeeplesInSupply(g, "iryna"))
		}
	})
}

// US-13 (spec meeple-placement, «Відхилення place_meeple»): перша помилка за порядком перевірок, стан не змінюється.
func TestUS13_PlaceMeepleRejected(t *testing.T) {
	tests := []struct {
		name  string
		setup func() *model.Game
		seat  int
		seg   int
		want  error
	}{
		{"NOT_YOUR_TURN: місце Олега", func() *model.Game { return meepleTurn(tileA) }, 1, 0, ErrNotYourTurn},
		{"WRONG_PHASE: фаза PLACE_TILE", func() *model.Game {
			g := meepleTurn(tileA)
			g.Phase, g.LastPlaced = model.PhasePlaceTile, nil
			return g
		}, 0, 0, ErrWrongPhase},
		{"NO_MEEPLES_LEFT: 0 вільних міплів", func() *model.Game {
			g := meepleTurn(tileA)
			withoutMeeples(g, "iryna")
			return g
		}, 0, 0, ErrNoMeeplesLeft},
		{"NO_MEEPLES_LEFT раніше за ILLEGAL_MEEPLE", func() *model.Game {
			g := meepleTurn(tileA)
			withoutMeeples(g, "iryna")
			return g
		}, 0, 99, ErrNoMeeplesLeft},
		{"ILLEGAL_MEEPLE: місто зайняте міплом Олега", func() *model.Game {
			g := meepleTurn(tileE)
			g.Meeples = []model.Meeple{{OwnerID: "oleg", Pos: pos(0, 0), Segment: 0, Feature: model.FeatureCity}}
			return g
		}, 0, 0, ErrIllegalMeeple},
		{"ILLEGAL_MEEPLE: сегмента немає на щойно покладеному тайлі", func() *model.Game { return meepleTurn(tileA) }, 0, 3, ErrIllegalMeeple},
		{"ILLEGAL_MEEPLE: від'ємний сегмент", func() *model.Game { return meepleTurn(tileA) }, 0, -1, ErrIllegalMeeple},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := tt.setup()
			before := snapshotOf(g)
			if err := PlaceMeeple(g, tt.seat, 2, "iryna", tt.seg); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			assertUnchanged(t, before, g)
		})
	}
}
