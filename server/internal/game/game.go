package game

import (
	"errors"
	"math/rand/v2"
	"slices"
	"sync"

	"github.com/EndlessNN/Webcassonne/server/internal/model"
)

// Помилки дій гравця. Коди для клієнта — у room за docs/api.md.
var (
	ErrNotYourTurn = errors.New("зараз хід іншого гравця")
	ErrWrongPhase  = errors.New("дія не відповідає фазі ходу")
	ErrNoPlayers   = errors.New("кількість гравців має бути додатною")

	ErrDeckSize = errors.New("розмір стопки має бути від 0 до 71")

	ErrNoMeeplesLeft = errors.New("у гравця немає вільних міплів")
	ErrIllegalMeeple = errors.New("міпла не можна поставити на цей сегмент")
)

var validCatalog = sync.OnceValue(func() error { return ValidateCatalog(catalog) })

// NewDeck — стопка з 71 тайла: усі тайли каталогу, крім одного стартового, перемішані генератором rng.
// Верх стопки — Deck[0].
func NewDeck(rng *rand.Rand) []string {
	deck := make([]string, 0, TotalTiles-1)
	for _, t := range catalog {
		n := t.Count
		if t.IsStart {
			n-- // стартовий екземпляр уже на полі
		}
		for range n {
			deck = append(deck, t.ID)
		}
	}
	rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	return deck
}

// New — нова партія (US-05): стартовий тайл у (0, 0) з обертанням 0, перемішана стопка,
// перший у черзі (місце 0) одразу тягне тайл (US-09). Порядок місць визначає room.
// deckSize — кількість тайлів у стопці без стартового: 0 — повна стопка з 71 тайла, 1…71 — перші deckSize тайлів
// перемішаної повної стопки (коротка стопка демо-кімнати, ADR-0008).
func New(rng *rand.Rand, deckSize int) (*model.Game, error) {
	if err := validCatalog(); err != nil {
		return nil, err
	}
	if deckSize < 0 || deckSize > TotalTiles-1 {
		return nil, ErrDeckSize
	}
	deck := NewDeck(rng)
	if deckSize > 0 {
		deck = deck[:deckSize]
	}
	start := model.Position{X: 0, Y: 0}
	g := &model.Game{
		Deck:       deck,
		Phase:      model.PhasePlaceTile,
		TurnNumber: 1,
		Tiles:      map[model.Position]model.PlacedTile{start: {Pos: start, TileTypeID: StartTileID()}},
	}
	draw(g)
	return g, nil
}

// MeeplesInSupply — 7 мінус міпли гравця на полі (US-16).
func MeeplesInSupply(g *model.Game, playerID string) int {
	n := model.MeeplesPerPlayer
	for _, m := range g.Meeples {
		if m.OwnerID == playerID {
			n--
		}
	}
	return n
}

// Finished — стопка скінчилася: поточного тайла немає, партія завершена.
func Finished(g *model.Game) bool { return g.CurrentTile == "" }

// PlaceTile кладе поточний тайл (US-12). Порядок перевірок — як у docs/api.md:
// формат (обертання) → партія не завершена → активний гравець → фаза → правила стикування.
// При помилці стан не змінюється.
func PlaceTile(g *model.Game, seat int, playerID string, pos model.Position, rotation int) error {
	if !ValidRotation(rotation) {
		return ErrInvalidRotation
	}
	if Finished(g) {
		return ErrWrongPhase
	}
	if seat != g.CurrentSeat {
		return ErrNotYourTurn
	}
	if g.Phase != model.PhasePlaceTile {
		return ErrWrongPhase
	}
	if err := CheckPlacement(g.Tiles, g.CurrentTile, pos, rotation); err != nil {
		return err
	}
	g.Tiles[pos] = model.PlacedTile{Pos: pos, TileTypeID: g.CurrentTile, Rotation: rotation, PlacedBy: playerID, TurnNumber: g.TurnNumber}
	g.LastPlaced = &pos
	g.Phase = model.PhasePlaceMeeple
	return nil
}

// SkipMeeple завершує хід без міпла (US-14): наступний гравець тягне тайл (endTurn).
func SkipMeeple(g *model.Game, seat, players int) error {
	if players <= 0 {
		return ErrNoPlayers
	}
	if Finished(g) {
		return ErrWrongPhase
	}
	if seat != g.CurrentSeat {
		return ErrNotYourTurn
	}
	if g.Phase != model.PhasePlaceMeeple {
		return ErrWrongPhase
	}
	endTurn(g, seat, players)
	return nil
}

// LegalMeepleSegments — сегменти щойно покладеного тайла, на які гравець може поставити міпла (US-13):
// лише у фазі PLACE_MEEPLE, лише якщо в гравця є вільні міпли і лише ті, чий об'єкт не має жодного міпла.
// Ніколи не nil, щоб у JSON був [].
func LegalMeepleSegments(g *model.Game, playerID string) []int {
	legal := []int{}
	if Finished(g) || g.Phase != model.PhasePlaceMeeple || g.LastPlaced == nil || MeeplesInSupply(g, playerID) == 0 {
		return legal
	}
	last := *g.LastPlaced
	tt, _ := Tile(g.Tiles[last].TileTypeID)
	for s := range tt.Segments {
		feature := featureOf(g.Tiles, segRef{Pos: last, Seg: s})
		if !slices.ContainsFunc(g.Meeples, func(m model.Meeple) bool { return feature[segRef{Pos: m.Pos, Seg: m.Segment}] }) {
			legal = append(legal, s)
		}
	}
	return legal
}

// PlaceMeeple ставить міпла активного гравця на сегмент щойно покладеного тайла і завершує хід (US-13).
// Порядок перевірок (docs/api.md §1): партія не завершена → активний гравець → фаза → вільні міпли → сегмент.
// При помилці стан не змінюється.
func PlaceMeeple(g *model.Game, seat, players int, playerID string, segment int) error {
	if players <= 0 {
		return ErrNoPlayers
	}
	if Finished(g) {
		return ErrWrongPhase
	}
	if seat != g.CurrentSeat {
		return ErrNotYourTurn
	}
	if g.Phase != model.PhasePlaceMeeple {
		return ErrWrongPhase
	}
	if MeeplesInSupply(g, playerID) == 0 {
		return ErrNoMeeplesLeft
	}
	if !slices.Contains(LegalMeepleSegments(g, playerID), segment) {
		return ErrIllegalMeeple
	}
	tt, _ := Tile(g.Tiles[*g.LastPlaced].TileTypeID)
	g.Meeples = append(g.Meeples, model.Meeple{OwnerID: playerID, Pos: *g.LastPlaced, Segment: segment, Feature: tt.Segments[segment].Type})
	endTurn(g, seat, players)
	return nil
}

// endTurn — спільне завершення ходу для skip_meeple і place_meeple: підрахунок завершених об'єктів (US-18, US-19),
// потім наступний гравець тягне тайл.
// Якщо тайлів, які можна покласти, не лишилося, партія завершується (Finished) фінальним підрахунком
// (US-21, US-22), а місце, номер ходу і фаза лишаються значеннями на момент завершення (docs/api.md).
func endTurn(g *model.Game, seat, players int) {
	scoreCompleted(g)
	if !draw(g) {
		scoreFinal(g)
		return
	}
	g.CurrentSeat = (seat + 1) % players
	g.TurnNumber++
	g.Phase = model.PhasePlaceTile
	g.LastPlaced = nil
}

// draw тягне тайли з верху стопки (US-09). Тайл, який нікуди не лягає, скидається в g.Discarded,
// і тягнеться наступний. Повертає false, якщо стопка скінчилася (CurrentTile = "").
func draw(g *model.Game) bool {
	g.Discarded = nil
	for len(g.Deck) > 0 {
		id := g.Deck[0]
		g.Deck = g.Deck[1:]
		if canPlaceAnywhere(g.Tiles, id) {
			g.CurrentTile = id
			return true
		}
		g.Discarded = append(g.Discarded, id)
	}
	g.CurrentTile = ""
	return false
}

func canPlaceAnywhere(tiles map[model.Position]model.PlacedTile, tileTypeID string) bool {
	for _, pos := range frontier(tiles) {
		for _, r := range Rotations {
			if CheckPlacement(tiles, tileTypeID, pos, r) == nil {
				return true
			}
		}
	}
	return false
}
