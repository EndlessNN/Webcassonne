package game

import (
	"slices"
	"testing"

	"github.com/EndlessNN/Webcassonne/server/internal/model"
)

func entry(id string, c model.FeatureType, points int) model.ScoreEntry {
	return model.ScoreEntry{PlayerID: id, Category: c, Points: points, TurnNumber: 1}
}

// US-20 (spec feature-scoring, «Поточний рахунок»): рахунок — сума нарахувань гравця.
func TestUS20_Score(t *testing.T) {
	g := &model.Game{}
	if Score(g, "oleg") != 0 {
		t.Fatal("рахунок на старті не 0")
	}
	g.Scores = []model.ScoreEntry{entry("oleg", model.FeatureCity, 12)}
	if Score(g, "oleg") != 12 {
		t.Fatal("підготовка: у Олега не 12")
	}
	// «Оновлення рахунку»: 12 + 3 за дорогу = 15; рахунок Ірини не змінюється.
	g.Scores = append(g.Scores, entry("oleg", model.FeatureRoad, 3))
	if Score(g, "oleg") != 15 || Score(g, "iryna") != 0 {
		t.Fatalf("Олег %d, Ірина %d; want 15, 0", Score(g, "oleg"), Score(g, "iryna"))
	}
}

// spec feature-scoring, «Фінальна таблиця з очок під час гри».
func TestFinalScores(t *testing.T) {
	tests := []struct {
		name   string
		scores []model.ScoreEntry
		want   []FinalScore
	}{
		{
			"фінальна таблиця відповідає табло",
			[]model.ScoreEntry{
				entry("iryna", model.FeatureCity, 6),
				entry("oleg", model.FeatureRoad, 4), entry("oleg", model.FeatureRoad, 5), entry("oleg", model.FeatureCity, 4),
			},
			[]FinalScore{
				{PlayerID: "oleg", Road: 9, City: 4, Total: 13, Winner: true},
				{PlayerID: "iryna", City: 6, Total: 6},
			},
		},
		{
			"нічия на 0: усі переможці, порядок ходу",
			nil,
			[]FinalScore{{PlayerID: "iryna", Winner: true}, {PlayerID: "oleg", Winner: true}},
		},
		{
			"нічия лідерів: обидва переможці, порядок ходу; монастир — окрема категорія",
			[]model.ScoreEntry{entry("oleg", model.FeatureMonastery, 9), entry("iryna", model.FeatureCity, 4), entry("iryna", model.FeatureRoad, 5)},
			[]FinalScore{
				{PlayerID: "iryna", Road: 5, City: 4, Total: 9, Winner: true},
				{PlayerID: "oleg", Monastery: 9, Total: 9, Winner: true},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FinalScores(&model.Game{Scores: tt.scores}, []string{"iryna", "oleg"}) // порядок ходу
			if !slices.Equal(got, tt.want) {
				t.Fatalf("finalScores = %+v\nwant %+v", got, tt.want)
			}
		})
	}
}
