package game

import "github.com/EndlessNN/Webcassonne/server/internal/model"

// segRef — сегмент конкретного покладеного тайла: позиція й індекс у TileType.Segments.
type segRef struct {
	Pos model.Position
	Seg int
}

// featureOf — об'єкт (docs/data-model.md, Feature), до якого належить сегмент start: усі сегменти одного типу,
// з'єднані через точки сусідніх країв. Обчислюється з поля на вимогу (US-13). Монастир точок не має,
// тож його об'єкт — він сам.
func featureOf(tiles map[model.Position]model.PlacedTile, start segRef) map[segRef]bool {
	seen := map[segRef]bool{start: true}
	queue := []segRef{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		pt := tiles[cur.Pos]
		tt, _ := Tile(pt.TileTypeID)
		shift := 3 * (pt.Rotation / 90)
		for _, p := range tt.Segments[cur.Seg].Points {
			i, _ := pointIndex(p)
			i = (i + shift) % 12 // точка на полі після обертання
			side, k := i/3, i%3
			nb := model.Position{X: cur.Pos.X + sideOffset[side].X, Y: cur.Pos.Y + sideOffset[side].Y}
			npt, ok := tiles[nb]
			if !ok {
				continue
			}
			j := ((side+2)%4)*3 + 2 - k // дзеркальна точка сусіда, як у sidesMatch
			next := segRef{Pos: nb, Seg: segmentAt(npt, j)}
			if next.Seg >= 0 && !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return seen
}

// segmentAt — індекс сегмента тайла, якому належить точка i на полі (після обертання); -1, якщо жодному.
func segmentAt(pt model.PlacedTile, i int) int {
	tt, _ := Tile(pt.TileTypeID)
	orig := edgePoints[(i-3*(pt.Rotation/90)+12)%12]
	for s, seg := range tt.Segments {
		for _, p := range seg.Points {
			if p == orig {
				return s
			}
		}
	}
	return -1
}
