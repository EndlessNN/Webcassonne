package game

import "github.com/EndlessNN/Webcassonne/server/internal/model"

// complete — чи завершена дорога або місто (US-18): кожна точка краю кожного сегмента об'єкта межує
// з покладеним тайлом. Замкнене кільце дороги відкритих точок не має, тож завершене.
func complete(tiles map[model.Position]model.PlacedTile, feature map[segRef]bool) bool {
	for r := range feature {
		pt := tiles[r.Pos]
		tt, _ := Tile(pt.TileTypeID)
		shift := 3 * (pt.Rotation / 90)
		for _, p := range tt.Segments[r.Seg].Points {
			i, _ := pointIndex(p)
			off := sideOffset[((i+shift)%12)/3]
			if _, ok := tiles[model.Position{X: r.Pos.X + off.X, Y: r.Pos.Y + off.Y}]; !ok {
				return false
			}
		}
	}
	return true
}

// tileCount — кількість різних тайлів об'єкта: тайл рахується один раз, навіть якщо об'єкт займає на ньому кілька сегментів.
func tileCount(feature map[segRef]bool) int {
	seen := map[model.Position]bool{}
	for r := range feature {
		seen[r.Pos] = true
	}
	return len(seen)
}

// pennants — кількість щитів у сегментах міста об'єкта.
func pennants(tiles map[model.Position]model.PlacedTile, feature map[segRef]bool) int {
	n := 0
	for r := range feature {
		tt, _ := Tile(tiles[r.Pos].TileTypeID)
		if tt.Segments[r.Seg].Pennant {
			n++
		}
	}
	return n
}

// monasteryComplete — чи зайняті всі 8 сусідніх клітинок (разом з діагональними) монастиря на p.
func monasteryComplete(tiles map[model.Position]model.PlacedTile, p model.Position) bool {
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if _, ok := tiles[model.Position{X: p.X + dx, Y: p.Y + dy}]; !ok {
				return false
			}
		}
	}
	return true
}

// scoreCompleted нараховує очки за об'єкти, завершені щойно покладеним тайлом (US-18), і повертає з них міплів
// (US-19). Перевіряються лише дороги й міста цього тайла та монастирі в квадраті 3×3 навколо нього;
// поля під час гри не рахуються. Викликається наприкінці ходу, тож міпл цього ходу вже враховано.
func scoreCompleted(g *model.Game) {
	if g.LastPlaced == nil {
		return
	}
	last := *g.LastPlaced
	tt, _ := Tile(g.Tiles[last].TileTypeID)
	scored := map[segRef]bool{}
	for s, seg := range tt.Segments {
		if seg.Type != model.FeatureRoad && seg.Type != model.FeatureCity || scored[segRef{last, s}] {
			continue
		}
		f := featureOf(g.Tiles, segRef{last, s})
		for r := range f {
			scored[r] = true
		}
		if !complete(g.Tiles, f) {
			continue
		}
		points := tileCount(f)
		if seg.Type == model.FeatureCity {
			points = 2*points + 2*pennants(g.Tiles, f)
		}
		award(g, f, seg.Type, points, false)
	}
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			p := model.Position{X: last.X + dx, Y: last.Y + dy}
			pt, ok := g.Tiles[p]
			if !ok {
				continue
			}
			mt, _ := Tile(pt.TileTypeID)
			for s, seg := range mt.Segments {
				if seg.Type == model.FeatureMonastery && monasteryComplete(g.Tiles, p) {
					award(g, map[segRef]bool{{p, s}: true}, model.FeatureMonastery, 9, false)
				}
			}
		}
	}
}

// award дає очки гравцям з найбільшою кількістю міплів на об'єкті (кожному лідеру — повну суму)
// і прибирає з поля всі міпли цього об'єкта. Без міплів — нічого не змінюється; при points = 0 міпли
// прибираються без записів. final — нарахування фінального підрахунку (US-21, US-22).
func award(g *model.Game, feature map[segRef]bool, category model.FeatureType, points int, final bool) {
	count := map[string]int{}
	var order []string // порядок першої появи — детермінований порядок записів
	kept := g.Meeples[:0:0]
	for _, m := range g.Meeples {
		if !feature[segRef{m.Pos, m.Segment}] {
			kept = append(kept, m)
			continue
		}
		if count[m.OwnerID] == 0 {
			order = append(order, m.OwnerID)
		}
		count[m.OwnerID]++
	}
	if len(order) == 0 {
		return
	}
	most := 0
	for _, n := range count {
		most = max(most, n)
	}
	for _, id := range order {
		if count[id] == most && points > 0 {
			g.Scores = append(g.Scores, model.ScoreEntry{PlayerID: id, Category: category, Points: points, TurnNumber: g.TurnNumber, Final: final})
		}
	}
	g.Meeples = kept
}

// scoreFinal — фінальний підрахунок після кінця стопки (US-21, US-22): кожен об'єкт, на якому лишилися міпли,
// рахується один раз за правилами незавершених об'єктів і полів; міпли знімаються в міру підрахунку, як в оригінальній
// грі. Завершених доріг, міст і монастирів з міплами тут уже немає: їх прибрав scoreCompleted.
func scoreFinal(g *model.Game) {
	for len(g.Meeples) > 0 {
		m := g.Meeples[0]
		f := featureOf(g.Tiles, segRef{m.Pos, m.Segment})
		var points int
		switch m.Feature {
		case model.FeatureRoad:
			points = tileCount(f)
		case model.FeatureCity:
			points = tileCount(f) + pennants(g.Tiles, f)
		case model.FeatureMonastery:
			points = neighbourhood(g.Tiles, m.Pos)
		case model.FeatureField:
			points = 3 * completedCitiesNear(g.Tiles, f)
		}
		award(g, f, m.Feature, points, true)
	}
}

// neighbourhood — кількість покладених тайлів у квадраті 3×3 з центром у p, разом з ним самим (1 + сусіди).
func neighbourhood(tiles map[model.Position]model.PlacedTile, p model.Position) int {
	n := 0
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if _, ok := tiles[model.Position{X: p.X + dx, Y: p.Y + dy}]; ok {
				n++
			}
		}
	}
	return n
}

// completedCitiesNear — кількість різних завершених міст, з якими межує поле (US-22): місто, що торкається поля
// в кількох місцях, рахується один раз. Межі беруться з adjacentCities сегментів поля (індекси сегментів
// тайла, тож від обертання не залежать).
func completedCitiesNear(tiles map[model.Position]model.PlacedTile, field map[segRef]bool) int {
	seen := map[segRef]bool{} // кожен сегмент уже знайденого міста
	n := 0
	for r := range field {
		tt, _ := Tile(tiles[r.Pos].TileTypeID)
		for _, a := range tt.Segments[r.Seg].AdjacentCities {
			start := segRef{r.Pos, a}
			if seen[start] {
				continue
			}
			city := featureOf(tiles, start)
			for c := range city {
				seen[c] = true
			}
			if complete(tiles, city) {
				n++
			}
		}
	}
	return n
}
