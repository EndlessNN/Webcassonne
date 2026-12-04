package game

import (
	"slices"

	"github.com/EndlessNN/Webcassonne/server/internal/model"
)

// FinalScore — рядок фінальної таблиці (docs/api.md, finalScores).
type FinalScore struct {
	PlayerID                     string
	Road, City, Monastery, Field int
	Total                        int
	Winner                       bool
}

// Score — рахунок гравця: сума його нарахувань (US-20, docs/data-model.md ScoreEntry).
func Score(g *model.Game, playerID string) int {
	n := 0
	for _, e := range g.Scores {
		if e.PlayerID == playerID {
			n += e.Points
		}
	}
	return n
}

// LastTurnScores — нарахування під час гри за останній завершений хід (turnNumber − 1) у порядку нарахування
// (US-20, docs/api.md «game.lastTurnScores»); фінальні не входять. Ніколи не nil.
func LastTurnScores(g *model.Game) []model.ScoreEntry {
	out := []model.ScoreEntry{}
	for _, e := range g.Scores {
		if e.TurnNumber == g.TurnNumber-1 && !e.Final {
			out = append(out, e)
		}
	}
	return out
}

// FinalScores — фінальна таблиця (US-23) з усіх нарахувань партії: суми за категоріями, відсортовані за total спадно
// (при рівності — у порядку playerIDs, тобто ходу); winner — усі з найбільшим total.
// Фінальні нарахування (US-21, US-22, final: true) входять у ті самі категорії (US-23).
func FinalScores(g *model.Game, playerIDs []string) []FinalScore {
	out := make([]FinalScore, len(playerIDs))
	for i, id := range playerIDs {
		out[i].PlayerID = id
		for _, e := range g.Scores {
			if e.PlayerID != id {
				continue
			}
			switch e.Category {
			case model.FeatureRoad:
				out[i].Road += e.Points
			case model.FeatureCity:
				out[i].City += e.Points
			case model.FeatureMonastery:
				out[i].Monastery += e.Points
			case model.FeatureField:
				out[i].Field += e.Points
			}
			out[i].Total += e.Points
		}
	}
	slices.SortStableFunc(out, func(a, b FinalScore) int { return b.Total - a.Total })
	for i := range out {
		out[i].Winner = out[i].Total == out[0].Total
	}
	return out
}
