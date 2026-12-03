package game

import (
	"maps"
	"slices"
	"testing"

	"github.com/EndlessNN/Webcassonne/server/internal/model"
)

// ref — коротший запис сегмента тайла в таблицях.
func ref(x, y, seg int) segRef { return segRef{Pos: pos(x, y), Seg: seg} }

// US-13 (spec meeple-placement, «Об'єкт складається з з'єднаних сегментів»): об'єкт — сегменти одного типу на
// кількох тайлах, з'єднані через точки сусідніх країв. Обертання сусідів 90/180/270 перевіряються окремо.
func TestUS13_FeatureOf(t *testing.T) {
	tests := []struct {
		name  string
		tiles map[model.Position]model.PlacedTile
		start segRef
		want  []segRef
	}{
		{
			// E 180° над D: місто E на півдні стикується з містом D на півночі.
			"місто з'єднується через новий тайл",
			board(model.PlacedTile{Pos: pos(0, -1), TileTypeID: "E", Rotation: 180}),
			ref(0, 0, 0),
			[]segRef{ref(0, 0, 0), ref(0, -1, 0)},
		},
		{
			// F 270°: місто E–W стає N–S і з'єднує D з E 180° над ним — об'єкт через три тайли.
			"місто через три тайли, сусід 270°",
			board(
				model.PlacedTile{Pos: pos(0, -1), TileTypeID: "F", Rotation: 270},
				model.PlacedTile{Pos: pos(0, -2), TileTypeID: "E", Rotation: 180},
			),
			ref(0, -2, 0),
			[]segRef{ref(0, 0, 0), ref(0, -1, 0), ref(0, -2, 0)},
		},
		{
			// H 90°: міста E і W стають S і N. Південне з'єднується з D, північне — окремий об'єкт.
			"два окремі міста типу H: з'єднане",
			board(model.PlacedTile{Pos: pos(0, -1), TileTypeID: "H", Rotation: 90}),
			ref(0, 0, 0),
			[]segRef{ref(0, 0, 0), ref(0, -1, 0)},
		},
		{
			"два окремі міста типу H: окреме",
			board(model.PlacedTile{Pos: pos(0, -1), TileTypeID: "H", Rotation: 90}),
			ref(0, -1, 1),
			[]segRef{ref(0, -1, 1)},
		},
		{
			// J 180°: дорога-поворот E–S стає W–N і продовжує дорогу D зі сходу.
			"дорога з поворотом, сусід 180°",
			board(model.PlacedTile{Pos: pos(1, 0), TileTypeID: "J", Rotation: 180}),
			ref(0, 0, 1),
			[]segRef{ref(0, 0, 1), ref(1, 0, 1)},
		},
		{
			// U 90°: дорога E–W. Північне поле D (E0, W2) з'єднується з полем U, що містить W2.
			"поле, розділене дорогою: північ",
			board(model.PlacedTile{Pos: pos(1, 0), TileTypeID: "U", Rotation: 90}),
			ref(0, 0, 2),
			[]segRef{ref(0, 0, 2), ref(1, 0, 2)},
		},
		{
			"поле, розділене дорогою: південь",
			board(model.PlacedTile{Pos: pos(1, 0), TileTypeID: "U", Rotation: 90}),
			ref(0, 0, 3),
			[]segRef{ref(0, 0, 3), ref(1, 0, 1)},
		},
		{
			"монастир — окремий об'єкт",
			board(model.PlacedTile{Pos: pos(0, 1), TileTypeID: "B"}),
			ref(0, 1, 0),
			[]segRef{ref(0, 1, 0)},
		},
		{
			// Поле навколо монастиря B з'єднується з південним полем D.
			"поле навколо монастиря",
			board(model.PlacedTile{Pos: pos(0, 1), TileTypeID: "B"}),
			ref(0, 1, 1),
			[]segRef{ref(0, 0, 3), ref(0, 1, 1)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := slices.Collect(maps.Keys(featureOf(tt.tiles, tt.start)))
			if !sameRefs(got, tt.want) {
				t.Fatalf("featureOf = %v, want %v", got, tt.want)
			}
		})
	}
}

// sameRefs — однакові множини сегментів без урахування порядку.
func sameRefs(a, b []segRef) bool {
	if len(a) != len(b) {
		return false
	}
	set := make(map[segRef]bool, len(a))
	for _, r := range a {
		set[r] = true
	}
	for _, r := range b {
		if !set[r] {
			return false
		}
	}
	return true
}
