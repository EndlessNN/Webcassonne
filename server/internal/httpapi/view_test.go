package httpapi

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/EndlessNN/Webcassonne/server/internal/model"
	"github.com/EndlessNN/Webcassonne/server/internal/room"
)

// US-15, docs/api.md §3 «game.tiles»: тайли в порядку кладіння (за номером ходу), а не за координатами;
// останній елемент — покладений останнім. Порядок ходів навмисно не збігається з порядком (y, x).
func TestUS15_TilesInTurnOrder(t *testing.T) {
	snap := room.Snapshot{SeatPlayer: map[int]string{0: "p1"}, LastTurnScores: []model.ScoreEntry{}}
	snap.Game = &model.Game{Tiles: map[model.Position]model.PlacedTile{
		{X: 0, Y: 0}:  {Pos: model.Position{X: 0, Y: 0}, TileTypeID: "D", TurnNumber: 0},
		{X: 1, Y: 0}:  {Pos: model.Position{X: 1, Y: 0}, TileTypeID: "U", TurnNumber: 1},
		{X: 0, Y: -1}: {Pos: model.Position{X: 0, Y: -1}, TileTypeID: "E", Rotation: 180, TurnNumber: 2},
		{X: -1, Y: 0}: {Pos: model.Position{X: -1, Y: 0}, TileTypeID: "B", TurnNumber: 3},
	}}
	got := toGameView(snap).Tiles
	want := []placedTileView{
		{X: 0, Y: 0, TileTypeID: "D"},
		{X: 1, Y: 0, TileTypeID: "U"},
		{X: 0, Y: -1, TileTypeID: "E", Rotation: 180},
		{X: -1, Y: 0, TileTypeID: "B"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("tiles = %+v, want %+v", got, want)
	}
}

// US-20, docs/api.md §3 «game.lastTurnScores»: поля playerId, category, points (без turnNumber і final);
// порожні нарахування — [], а не null.
func TestUS20_LastTurnScoresView(t *testing.T) {
	tests := []struct {
		name   string
		scores []model.ScoreEntry
		want   string
	}{
		{"без очок", []model.ScoreEntry{}, `"lastTurnScores":[]`},
		{"місто", []model.ScoreEntry{{PlayerID: "p1", Category: model.FeatureCity, Points: 4, TurnNumber: 1}},
			`"lastTurnScores":[{"playerId":"p1","category":"CITY","points":4}]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snap := room.Snapshot{SeatPlayer: map[int]string{0: "p1"}, LastTurnScores: tt.scores}
			snap.Game = &model.Game{Tiles: map[model.Position]model.PlacedTile{}}
			b, err := json.Marshal(toGameView(snap))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(b), tt.want) {
				t.Fatalf("game = %s, want %s", b, tt.want)
			}
		})
	}
}
