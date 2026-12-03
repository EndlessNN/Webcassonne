package game

import (
	"maps"
	"slices"
	"testing"

	"github.com/EndlessNN/Webcassonne/server/internal/model"
)

// tile — коротший запис покладеного тайла в таблицях.
func tile(x, y int, id string, rotation int) model.PlacedTile {
	return model.PlacedTile{Pos: pos(x, y), TileTypeID: id, Rotation: rotation}
}

// Поля для сценаріїв US-18 з тайлів docs/tiles.md. Стартовий D у (0, 0): місто N, дорога E–W.
var (
	// Дорога з 3 тайлів: A 270° (дорога на схід до монастиря), D, A 90° (дорога на захід до монастиря).
	road3 = []model.PlacedTile{tile(-1, 0, "A", 270), tile(1, 0, "A", 90)}
	// Дорога з 4 тайлів без кінця на сході: A 270°, D, U 90°, і (2, 0) порожня.
	road3Open = []model.PlacedTile{tile(-1, 0, "A", 270), tile(1, 0, "U", 90)}
	// Кільце дороги з 4 тайлів-поворотів V під D.
	ring4 = []model.PlacedTile{tile(0, 1, "V", 270), tile(1, 1, "V", 0), tile(0, 2, "V", 180), tile(1, 2, "V", 90)}
	// Місто з 2 тайлів: D і E 180° над ним.
	city2 = []model.PlacedTile{tile(0, -1, "E", 180)}
	// Місто з 4 тайлів зі щитом: D, F 90° (щит, місто N–S), G 90° (місто N–S), E 180°.
	city4Pennant = []model.PlacedTile{tile(0, -1, "F", 90), tile(0, -2, "G", 90), tile(0, -3, "E", 180)}
	// Монастир B під D і 7 сусідів; восьмий — (1, 2).
	monastery7 = []model.PlacedTile{
		tile(0, 1, "B", 0),
		tile(-1, 0, "U", 90), tile(1, 0, "U", 90),
		tile(-1, 1, "B", 0), tile(1, 1, "B", 0),
		tile(-1, 2, "B", 0), tile(0, 2, "B", 0),
	}
	eighth = tile(1, 2, "B", 0)
)

// US-18 (spec feature-scoring, «Завершеність об'єкта», «Очки за завершений об'єкт»): завершеність і розмір.
func TestUS18_FeatureCompleteAndSize(t *testing.T) {
	tests := []struct {
		name         string
		tiles        []model.PlacedTile
		start        segRef
		wantComplete bool
		wantTiles    int
		wantPennants int
	}{
		{"дорога з 3 тайлів з двома кінцями", road3, ref(0, 0, 1), true, 3, 0},
		{"дорога з відкритим кінцем", road3Open, ref(0, 0, 1), false, 3, 0},
		{"замкнене кільце дороги з 4 тайлів", ring4, ref(0, 1, 0), true, 4, 0},
		{"місто з 2 тайлів", city2, ref(0, 0, 0), true, 2, 0},
		{"місто з 4 тайлів з одним щитом", city4Pennant, ref(0, -3, 0), true, 4, 1},
		{"незавершене місто: лише D", nil, ref(0, 0, 0), false, 1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tiles := board(tt.tiles...)
			f := featureOf(tiles, tt.start)
			if got := complete(tiles, f); got != tt.wantComplete {
				t.Fatalf("complete = %t, want %t", got, tt.wantComplete)
			}
			if got := tileCount(f); got != tt.wantTiles {
				t.Fatalf("tileCount = %d, want %d", got, tt.wantTiles)
			}
			if got := pennants(tiles, f); got != tt.wantPennants {
				t.Fatalf("pennants = %d, want %d", got, tt.wantPennants)
			}
		})
	}

	t.Run("кілька сегментів одного тайла — один тайл", func(t *testing.T) {
		f := map[segRef]bool{ref(0, 0, 1): true, ref(0, 0, 2): true, ref(1, 0, 0): true}
		if got := tileCount(f); got != 2 {
			t.Fatalf("tileCount = %d, want 2", got)
		}
	})
}

// US-18 «Завершений монастир»: 8 сусідніх клітинок, зокрема діагональні.
func TestUS18_MonasteryComplete(t *testing.T) {
	if monasteryComplete(board(monastery7...), pos(0, 1)) {
		t.Fatal("монастир із 7 сусідами завершений")
	}
	if !monasteryComplete(board(append(monastery7, eighth)...), pos(0, 1)) {
		t.Fatal("монастир із 8 сусідами не завершений")
	}
}

// Поля для сценаріїв об'єднання міст (US-18): дві або три частини, які з'єднує тайл на (1, −1).
var (
	// Місто 1: D і N 180° (місто S+E) над ним, відкрите на схід. Місто 2: N 270° (місто W+S) на (2, −1) і E на (2, 0).
	twoCities = []model.PlacedTile{tile(0, -1, "N", 180), tile(2, -1, "N", 270), tile(2, 0, "E", 0)}
	// Місто 3: E 180° на (1, −2), відкрите на південь.
	thirdCity = tile(1, -2, "E", 180)
)

// sumScores — очки кожного гравця з g.Scores.
func sumScores(g *model.Game) map[string]int {
	out := map[string]int{}
	for _, e := range g.Scores {
		out[e.PlayerID] += e.Points
	}
	return out
}

func meeple(owner string, x, y, seg int, f model.FeatureType) model.Meeple {
	return model.Meeple{OwnerID: owner, Pos: pos(x, y), Segment: seg, Feature: f}
}

// US-18, US-19 (spec feature-scoring): очки й повернення міплів наприкінці ходу. Активна — Ірина (місце 0 з 3);
// last — щойно покладений тайл; action — place_meeple на сегмент або skip_meeple (segment < 0).
func TestUS18_US19_ScoreCompleted(t *testing.T) {
	road, city, mon, field := model.FeatureRoad, model.FeatureCity, model.FeatureMonastery, model.FeatureField
	tests := []struct {
		name        string
		extra       []model.PlacedTile
		last        model.PlacedTile
		meeples     []model.Meeple
		segment     int // -1 — skip_meeple
		wantScores  map[string]int
		wantMeeples []model.Meeple // міпли, що лишилися на полі
	}{
		{
			"завершена дорога: Олег 3",
			road3[:1], road3[1],
			[]model.Meeple{meeple("oleg", 0, 0, 1, road)}, -1,
			map[string]int{"oleg": 3}, nil,
		},
		{
			"завершене місто зі щитом: Ірина 10",
			city4Pennant[:2], city4Pennant[2],
			[]model.Meeple{meeple("iryna", 0, -1, 0, city)}, -1,
			map[string]int{"iryna": 10}, nil,
		},
		{
			"місто з двох тайлів: Андрій 4",
			nil, city2[0],
			[]model.Meeple{meeple("andriy", 0, 0, 0, city)}, -1,
			map[string]int{"andriy": 4}, nil,
		},
		{
			"завершений монастир: Андрій 9",
			monastery7, eighth,
			[]model.Meeple{meeple("andriy", 0, 1, 0, mon)}, -1,
			map[string]int{"andriy": 9}, nil,
		},
		{
			"нічия за більшість: Олег і Ірина по 6",
			[]model.PlacedTile{tile(0, -1, "G", 90)}, tile(0, -2, "E", 180),
			[]model.Meeple{meeple("oleg", 0, 0, 0, city), meeple("iryna", 0, -1, 0, city)}, -1,
			map[string]int{"oleg": 6, "iryna": 6}, nil,
		},
		{
			"більшість міплів: Олег 5, Ірина 0, усі міпли повертаються",
			[]model.PlacedTile{tile(-2, 0, "A", 270), tile(-1, 0, "U", 90), tile(1, 0, "U", 90)}, tile(2, 0, "A", 90),
			[]model.Meeple{meeple("oleg", -1, 0, 0, road), meeple("oleg", 1, 0, 0, road), meeple("iryna", 0, 0, 1, road)}, -1,
			map[string]int{"oleg": 5}, nil,
		},
		{
			"завершений об'єкт без міплів: рахунок не змінюється",
			[]model.PlacedTile{tile(-1, 0, "A", 270), tile(1, 0, "U", 90)}, tile(2, 0, "A", 90),
			nil, -1,
			map[string]int{}, nil,
		},
		{
			// A під D — дорога з 1 тайла, відкрита на південь; Ірина кладе A 180° і ставить міпла на дорогу (сегмент 1).
			"міпл на тайлі, що завершує дорогу: Ірина 2 і міпл одразу в запасі",
			[]model.PlacedTile{tile(0, 1, "A", 0)}, tile(0, 2, "A", 180),
			nil, 1,
			map[string]int{"iryna": 2}, nil,
		},
		{
			"об'єднання двох зайнятих міст: Олег та Ірина по 10, Андрій 0",
			twoCities, tile(1, -1, "G", 0),
			[]model.Meeple{meeple("oleg", 0, 0, 0, city), meeple("iryna", 2, 0, 0, city)}, -1,
			map[string]int{"oleg": 10, "iryna": 10}, nil,
		},
		{
			"об'єднання дає більшість: Олег 12, Ірина 0, усі три міпли повертаються",
			append(append([]model.PlacedTile{}, twoCities...), thirdCity), tile(1, -1, "R", 0),
			[]model.Meeple{meeple("oleg", 0, 0, 0, city), meeple("oleg", 1, -2, 0, city), meeple("iryna", 2, 0, 0, city)}, -1,
			map[string]int{"oleg": 12}, nil,
		},
		{
			"замкнене кільце дороги: Андрій 4",
			ring4[:3], ring4[3],
			[]model.Meeple{meeple("andriy", 0, 1, 0, road)}, -1,
			map[string]int{"andriy": 4}, nil,
		},
		{
			// US-19 «Міпл на незавершеному об'єкті»: місто D+E завершується, дорога D — ні.
			"міпл на незавершеній дорозі лишається",
			nil, city2[0],
			[]model.Meeple{meeple("andriy", 0, 0, 0, city), meeple("iryna", 0, 0, 1, road)}, -1,
			map[string]int{"andriy": 4}, []model.Meeple{meeple("iryna", 0, 0, 1, road)},
		},
		{
			// US-19 «Селянин не повертається»: селянин Олега на полі D між містом і дорогою.
			"селянин лишається, коли сусіднє місто завершується",
			nil, city2[0],
			[]model.Meeple{meeple("oleg", 0, 0, 2, field), meeple("andriy", 0, 0, 0, city)}, -1,
			map[string]int{"andriy": 4}, []model.Meeple{meeple("oleg", 0, 0, 2, field)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := meepleTurn(tt.last, tt.extra...)
			g.Meeples = tt.meeples
			var err error
			if tt.segment < 0 {
				err = SkipMeeple(g, 0, 3)
			} else {
				err = PlaceMeeple(g, 0, 3, "iryna", tt.segment)
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := sumScores(g); !maps.Equal(got, tt.wantScores) {
				t.Fatalf("очки = %v, want %v", got, tt.wantScores)
			}
			if !slices.Equal(g.Meeples, tt.wantMeeples) {
				t.Fatalf("міпли на полі = %+v, want %+v", g.Meeples, tt.wantMeeples)
			}
			for _, e := range g.Scores {
				if e.Points <= 0 || e.TurnNumber != 5 || e.Final {
					t.Fatalf("ScoreEntry = %+v, want points > 0, turn 5, не фінальне", e)
				}
			}
			// Хід перейшов далі, як без підрахунку.
			if g.CurrentSeat != 1 || g.TurnNumber != 6 {
				t.Fatalf("seat = %d, turn = %d", g.CurrentSeat, g.TurnNumber)
			}
		})
	}

	t.Run("категорія нарахування — тип об'єкта", func(t *testing.T) {
		g := meepleTurn(city4Pennant[2], city4Pennant[:2]...)
		g.Meeples = []model.Meeple{meeple("iryna", 0, -1, 0, city)}
		if err := SkipMeeple(g, 0, 2); err != nil {
			t.Fatal(err)
		}
		want := []model.ScoreEntry{{PlayerID: "iryna", Category: city, Points: 10, TurnNumber: 5}}
		if !slices.Equal(g.Scores, want) || MeeplesInSupply(g, "iryna") != 7 {
			t.Fatalf("scores = %+v, міплів %d; want %+v, 7", g.Scores, MeeplesInSupply(g, "iryna"), want)
		}
	})

	t.Run("підрахунок на останньому тайлі стопки", func(t *testing.T) {
		g := meepleTurn(road3[1], road3[:1]...)
		g.Deck = nil
		g.Meeples = []model.Meeple{meeple("oleg", 0, 0, 1, road)}
		if err := SkipMeeple(g, 0, 2); err != nil {
			t.Fatal(err)
		}
		if !Finished(g) || sumScores(g)["oleg"] != 3 || len(g.Meeples) != 0 {
			t.Fatalf("finished = %t, scores = %v, meeples = %+v", Finished(g), sumScores(g), g.Meeples)
		}
	})

	t.Run("незавершене місто не дає очок", func(t *testing.T) {
		g := meepleTurn(tile(0, -1, "G", 90))
		g.Meeples = []model.Meeple{meeple("oleg", 0, 0, 0, city)}
		if err := SkipMeeple(g, 0, 2); err != nil {
			t.Fatal(err)
		}
		if len(g.Scores) != 0 || len(g.Meeples) != 1 {
			t.Fatalf("scores = %+v, meeples = %+v", g.Scores, g.Meeples)
		}
	})
}
