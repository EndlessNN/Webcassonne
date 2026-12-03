package game

import (
	"maps"
	"slices"
	"testing"

	"github.com/EndlessNN/Webcassonne/server/internal/model"
)

// finalCase — останній хід партії: Ірина (місце 0 з 3) поклала last і пропускає міпла, стопка порожня,
// тож після ходу виконується фінальний підрахунок (spec final-scoring).
type finalCase struct {
	name       string
	extra      []model.PlacedTile
	last       model.PlacedTile
	meeples    []model.Meeple
	wantScores map[string]int
}

// finishLastTurn — грає останній хід і перевіряє спільні вимоги spec final-scoring: партія завершена,
// кожне фінальне нарахування має final і points > 0, а міплів на полі не лишилося (усі запаси — 7).
func finishLastTurn(t *testing.T, tt finalCase) *model.Game {
	t.Helper()
	g := meepleTurn(tt.last, tt.extra...)
	g.Deck = nil
	g.Meeples = tt.meeples
	if err := SkipMeeple(g, 0, 3); err != nil {
		t.Fatal(err)
	}
	if !Finished(g) {
		t.Fatal("партія не завершилася")
	}
	if got := sumScores(g); !maps.Equal(got, tt.wantScores) {
		t.Fatalf("очки = %v, want %v", got, tt.wantScores)
	}
	for _, e := range g.Scores {
		if !e.Final || e.Points <= 0 || e.TurnNumber != 5 {
			t.Fatalf("ScoreEntry = %+v, want final, points > 0, turn 5", e)
		}
	}
	if len(g.Meeples) != 0 {
		t.Fatalf("міпли на полі після фінального підрахунку: %+v", g.Meeples)
	}
	for _, id := range []string{"oleg", "iryna", "andriy"} {
		if n := MeeplesInSupply(g, id); n != model.MeeplesPerPlayer {
			t.Fatalf("запас %s = %d, want 7", id, n)
		}
	}
	return g
}

// Поля для сценаріїв US-21 з тайлів docs/tiles.md. Стартовий D у (0, 0): місто N, дорога E–W.
var (
	// Незавершена дорога з 4 тайлів: A 270° (кінець біля монастиря), D, U 90°, U 90°; схід (3, 0) відкритий.
	road4Open     = []model.PlacedTile{tile(-1, 0, "A", 270), tile(1, 0, "U", 90)}
	road4OpenLast = tile(2, 0, "U", 90)
	// Незавершене місто з 3 тайлів зі щитом: D, F 90° (щит, місто N–S), G 90°; північ (0, −3) відкрита.
	city3Pennant     = []model.PlacedTile{tile(0, -1, "F", 90)}
	city3PennantLast = tile(0, -2, "G", 90)
	// Монастир B під D з 5 сусідами: D, U 90° обабіч D, B обабіч монастиря; останній — B на (1, 1).
	monastery5     = []model.PlacedTile{tile(0, 1, "B", 0), tile(-1, 0, "U", 90), tile(1, 0, "U", 90), tile(-1, 1, "B", 0)}
	monastery5Last = tile(1, 1, "B", 0)
)

// US-21 (spec final-scoring, «Очки за незавершені об'єкти», «Міпли після фінального підрахунку»).
func TestUS21_FinalIncompleteFeatures(t *testing.T) {
	road, city, mon, field := model.FeatureRoad, model.FeatureCity, model.FeatureMonastery, model.FeatureField
	tests := []finalCase{
		{
			"незавершена дорога з 4 тайлів: Олег 4",
			road4Open, road4OpenLast,
			[]model.Meeple{meeple("oleg", 0, 0, 1, road)},
			map[string]int{"oleg": 4},
		},
		{
			"незавершене місто з 3 тайлів зі щитом: Ірина 4",
			city3Pennant, city3PennantLast,
			[]model.Meeple{meeple("iryna", 0, 0, 0, city)},
			map[string]int{"iryna": 4},
		},
		{
			"незавершений монастир з 5 сусідами: Андрій 6",
			monastery5, monastery5Last,
			[]model.Meeple{meeple("andriy", 0, 1, 0, mon)},
			map[string]int{"andriy": 6},
		},
		{
			// Міпли на одному об'єкті: дорога рахується один раз, обидва лідери отримують повну суму.
			"нічия на незавершеній дорозі: Олег та Ірина по 4",
			road4Open, road4OpenLast,
			[]model.Meeple{meeple("oleg", 0, 0, 1, road), meeple("iryna", 2, 0, 0, road)},
			map[string]int{"oleg": 4, "iryna": 4},
		},
		{
			// spec «Міпли після фінального підрахунку»: селянин на полі без завершених міст очок не дає, але знімається.
			"селянин без завершених міст знімається без очок, міпл на дорозі — 4",
			road4Open, road4OpenLast,
			[]model.Meeple{meeple("oleg", 0, 0, 3, field), meeple("iryna", 0, 0, 1, road)},
			map[string]int{"iryna": 4},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { finishLastTurn(t, tt) })
	}

	t.Run("спершу очки за об'єкт, завершений останнім тайлом, потім фінальні", func(t *testing.T) {
		// Останній A 90° завершує дорогу з 3 тайлів (міпл Олега), місто D (міпл Ірини) лишається незавершеним.
		g := meepleTurn(road3[1], road3[:1]...)
		g.Deck = nil
		g.Meeples = []model.Meeple{meeple("oleg", 0, 0, 1, road), meeple("iryna", 0, 0, 0, city)}
		if err := SkipMeeple(g, 0, 2); err != nil {
			t.Fatal(err)
		}
		want := []model.ScoreEntry{
			{PlayerID: "oleg", Category: road, Points: 3, TurnNumber: 5},
			{PlayerID: "iryna", Category: city, Points: 1, TurnNumber: 5, Final: true},
		}
		if !slices.Equal(g.Scores, want) || len(g.Meeples) != 0 {
			t.Fatalf("scores = %+v, meeples = %+v; want %+v, []", g.Scores, g.Meeples, want)
		}
	})

	t.Run("останній тайл скинуто: фінальний підрахунок відбувся", func(t *testing.T) {
		// C у стопці не лягає нікуди на closedCity; монастир B на (0, 1) має одного сусіда (D) — 1 + 1 = 2.
		g := afterPlacement(closedCity(), []string{"C"})
		g.Meeples = []model.Meeple{meeple("oleg", 0, 1, 0, mon)}
		if err := SkipMeeple(g, 0, 2); err != nil {
			t.Fatal(err)
		}
		if !Finished(g) || !slices.Equal(g.Discarded, []string{"C"}) {
			t.Fatalf("finished = %t, discarded = %v", Finished(g), g.Discarded)
		}
		want := []model.ScoreEntry{{PlayerID: "oleg", Category: mon, Points: 2, TurnNumber: 5, Final: true}}
		if !slices.Equal(g.Scores, want) || len(g.Meeples) != 0 {
			t.Fatalf("scores = %+v, meeples = %+v; want %+v, []", g.Scores, g.Meeples, want)
		}
	})

	t.Run("партія не скінчилася — фінального підрахунку немає", func(t *testing.T) {
		g := meepleTurn(road4OpenLast, road4Open...) // у стопці ще U, B
		g.Meeples = []model.Meeple{meeple("oleg", 0, 0, 1, road)}
		if err := SkipMeeple(g, 0, 2); err != nil {
			t.Fatal(err)
		}
		if Finished(g) || len(g.Scores) != 0 || len(g.Meeples) != 1 {
			t.Fatalf("finished = %t, scores = %+v, meeples = %+v", Finished(g), g.Scores, g.Meeples)
		}
	})
}

// Поля для сценаріїв US-22 з тайлів docs/tiles.md. Місто D+E: D у (0, 0) (місто N) і E 180° у (0, −1) (місто S) —
// завершене місто з 2 тайлів. Поле E 180° (сегмент 1) займає сторони W, N, E тайла (0, −1);
// поле D між містом і дорогою (сегмент 2) — окреме поле.
var (
	cityDE = tile(0, -1, "E", 180)
	// Поле E 180° продовжують E 90° на (1, −1) (місто на сході, незавершене) і E 270° на (−1, −1)
	// (місто на заході, завершене E 90° на (−2, −1)).
	fieldEastOpen = tile(1, -1, "E", 90)
	fieldWestDone = []model.PlacedTile{tile(-1, -1, "E", 270), tile(-2, -1, "E", 90)}
	// Завершує місто E 90° на (1, −1).
	fieldEastDone = tile(2, -1, "E", 270)
	// Поле D (сегмент 2) і поле E 180° з'єднуються через U 90° на (1, 0) і B на (1, −1).
	joinU = tile(1, 0, "U", 90)
	joinB = tile(1, -1, "B", 0)
	// Під D: H на (0, 1) (поле N–S між містами W і E), міста H завершують E 90° на (−1, 1) і E 270° на (1, 1).
	belowH = []model.PlacedTile{tile(0, 1, "H", 0), tile(1, 1, "E", 270)}
)

// US-22 (spec final-scoring, «Очки за поля», «Хто отримує фінальні очки»).
func TestUS22_FinalFields(t *testing.T) {
	field, city := model.FeatureField, model.FeatureCity
	tests := []finalCase{
		{
			"поле з двома завершеними містами і одним незавершеним: Олег 6",
			append([]model.PlacedTile{cityDE, fieldEastOpen}, fieldWestDone[0]), fieldWestDone[1],
			[]model.Meeple{meeple("oleg", 0, -1, 1, field)},
			map[string]int{"oleg": 6},
		},
		{
			"нічия на полі: Олег та Ірина по 3",
			[]model.PlacedTile{cityDE}, fieldEastOpen,
			[]model.Meeple{meeple("oleg", 0, -1, 1, field), meeple("iryna", 1, -1, 1, field)},
			map[string]int{"oleg": 3, "iryna": 3},
		},
		{
			"більшість на полі з трьома завершеними містами: Ірина 9, Андрій 0",
			append([]model.PlacedTile{cityDE, fieldEastOpen}, fieldWestDone...), fieldEastDone,
			[]model.Meeple{meeple("iryna", 0, -1, 1, field), meeple("andriy", -1, -1, 1, field), meeple("iryna", 1, -1, 1, field)},
			map[string]int{"iryna": 9},
		},
		{
			"одне місто межує з двома полями: Олег і Ірина по 3",
			nil, cityDE,
			[]model.Meeple{meeple("oleg", 0, 0, 2, field), meeple("iryna", 0, -1, 1, field)},
			map[string]int{"oleg": 3, "iryna": 3},
		},
		{
			"поле межує лише з незавершеним містом: Андрій 0",
			nil, tile(1, 0, "U", 90),
			[]model.Meeple{meeple("andriy", 0, 0, 2, field)},
			map[string]int{},
		},
		{
			// Поле D (сегмент 2) → U 90° → B → поле E 180° торкається міста D+E і на D, і на E.
			"місто межує з полем з двох боків: Олег 3, а не 6",
			[]model.PlacedTile{cityDE, joinU}, joinB,
			[]model.Meeple{meeple("oleg", 1, -1, 1, field)},
			map[string]int{"oleg": 3},
		},
		{
			// Дорога D розділяє поле між містом і дорогою (Олег, місто D+E) і поле на півдні (Ірина, два міста H).
			"поле, розділене дорогою: Олег 3, Ірина 6",
			append([]model.PlacedTile{cityDE}, belowH...), tile(-1, 1, "E", 90),
			[]model.Meeple{meeple("oleg", 0, 0, 2, field), meeple("iryna", 0, 1, 2, field)},
			map[string]int{"oleg": 3, "iryna": 6},
		},
		{
			// Поле D (Олег) і поле E 180° (Ірина) були окремими; U 90° і E 90° на (1, −1) з'єднали їх,
			// а місто E 90° завершене E 270° на (2, −1): поле межує з містом D+E і містом (1, −1)+(2, −1).
			"поля, об'єднані під час гри: Олег та Ірина по 6",
			[]model.PlacedTile{cityDE, joinU, fieldEastDone}, fieldEastOpen,
			[]model.Meeple{meeple("oleg", 0, 0, 2, field), meeple("iryna", 0, -1, 1, field)},
			map[string]int{"oleg": 6, "iryna": 6},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := finishLastTurn(t, tt)
			for _, e := range g.Scores {
				if e.Category != field {
					t.Fatalf("категорія = %s, want FIELD", e.Category)
				}
			}
		})
	}

	t.Run("селянин і міпл у місті: категорії FIELD і CITY", func(t *testing.T) {
		g := finishLastTurn(t, finalCase{
			"", []model.PlacedTile{cityDE}, fieldEastOpen,
			[]model.Meeple{meeple("oleg", 0, -1, 1, field), meeple("iryna", 1, -1, 0, city)},
			map[string]int{"oleg": 3, "iryna": 1},
		})
		want := []model.ScoreEntry{
			{PlayerID: "oleg", Category: field, Points: 3, TurnNumber: 5, Final: true},
			{PlayerID: "iryna", Category: city, Points: 1, TurnNumber: 5, Final: true},
		}
		if !slices.Equal(g.Scores, want) {
			t.Fatalf("scores = %+v, want %+v", g.Scores, want)
		}
	})
}
