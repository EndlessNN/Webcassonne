package room

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/EndlessNN/Webcassonne/server/internal/game"
	"github.com/EndlessNN/Webcassonne/server/internal/model"
)

// newLobby — кімната з організатором names[0] і рештою гравців; помилки підготовки валять тест.
func newLobby(t *testing.T, s *Service, names ...string) (*model.Room, []*model.Player) {
	t.Helper()
	r, host, err := s.Create(names[0])
	if err != nil {
		t.Fatal(err)
	}
	players := []*model.Player{host}
	for _, n := range names[1:] {
		p, err := s.Join(r.Code, n)
		if err != nil {
			t.Fatal(err)
		}
		players = append(players, p)
	}
	return r, players
}

// startedGame — партія 2 гравців (Олег — організатор, Ірина); повертає активного й неактивного гравця.
func startedGame(t *testing.T, s *Service) (r *model.Room, active, passive *model.Player) {
	t.Helper()
	r, ps := newLobby(t, s, "Олег", "Ірина")
	if err := s.StartGame(r.Code, ps[0].ID); err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		if p.Seat == r.Game.CurrentSeat {
			active = p
		} else {
			passive = p
		}
	}
	if active == nil || passive == nil {
		t.Fatalf("місця після старту: %+v", ps)
	}
	return r, active, passive
}

// state — знімок кімнати під м'ютексом сервісу.
func state(s *Service, r *model.Room) Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return snapshot(r)
}

// wantError — помилка з кодом і текстом з docs/api.md §1.
func wantError(t *testing.T, err error, code, message string) {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) || e.Code != code || e.Message != message {
		t.Fatalf("err = %v, want %s: %s", err, code, message)
	}
}

// assertSameState — після відхиленої дії знімок кімнати (статус, гравці, партія з тайлами, стопкою, скинутими,
// фазою, ходом, а також похідні legalPlacements, міпли й рахунок) повністю збігається зі знімком до дії.
func assertSameState(t *testing.T, before, after Snapshot) {
	t.Helper()
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("стан змінився попри помилку:\nдо    %s\nпісля %s", describe(before), describe(after))
	}
}

func describe(s Snapshot) string {
	out := fmt.Sprintf("status=%s host=%s finishedAt=%v players=", s.Status, s.HostPlayerID, s.FinishedAt)
	for _, p := range s.Players {
		out += fmt.Sprintf("[%s seat=%d color=%s] ", p.Nickname, p.Seat, p.Color)
	}
	if g := s.Game; g != nil {
		out += fmt.Sprintf("game={%+v lastPlaced=%v}", *g, g.LastPlaced)
	}
	return out + fmt.Sprintf(" legal=%v meeples=%v", s.LegalPlacements, s.MeeplesInSupply)
}

// US-05: запуск партії. Очікування — з AC US-05, П-9 і docs/api.md.
func TestUS05_StartGame(t *testing.T) {
	colors := []model.Color{model.ColorRed, model.ColorBlue, model.ColorGreen, model.ColorYellow, model.ColorBlack}

	success := []struct {
		name  string
		names []string
	}{
		{"успішний старт", []string{"Олег", "Ірина", "Андрій"}},
		{"2 гравці — мінімум", []string{"Олег", "Ірина"}},
		{"5 гравців — максимум", []string{"Олег", "Ірина", "Андрій", "Марта", "Тарас"}},
	}
	for _, tt := range success {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestService()
			r, ps := newLobby(t, s, tt.names...)
			subs := make([]*Sub, len(ps))
			for i, p := range ps {
				sub, err := s.Connect(r.Code, p.Token)
				if err != nil {
					t.Fatal(err)
				}
				subs[i] = sub
			}

			if err := s.StartGame(r.Code, ps[0].ID); err != nil {
				t.Fatalf("StartGame: %v", err)
			}

			// Усі бачать ігровий стіл: кожна підписка отримує знімок PLAYING.
			for i, sub := range subs {
				select {
				case snap := <-sub.Updates:
					if snap.Status != model.RoomPlaying || snap.Game == nil {
						t.Fatalf("гравець %d: status = %s", i, snap.Status)
					}
				case <-time.After(time.Second):
					t.Fatalf("гравець %d не отримав знімок", i)
				}
			}

			snap := state(s, r)
			if len(snap.Players) != len(tt.names) {
				t.Fatalf("players = %d, want %d", len(snap.Players), len(tt.names))
			}
			// Порядок ходів: місця — перестановка 0…n−1; колір — за місцем (П-9); 7 міплів у кожного.
			seen := map[int]bool{}
			for _, p := range snap.Players {
				if p.Seat < 0 || p.Seat >= len(tt.names) || seen[p.Seat] {
					t.Fatalf("місця не перестановка: %+v", snap.Players)
				}
				seen[p.Seat] = true
				if p.Color != colors[p.Seat] {
					t.Fatalf("%s: місце %d, колір %s, want %s", p.Nickname, p.Seat, p.Color, colors[p.Seat])
				}
				if snap.MeeplesInSupply[p.ID] != 7 {
					t.Fatalf("%s: міплів %d, want 7", p.Nickname, snap.MeeplesInSupply[p.ID])
				}
			}

			g := snap.Game
			// Стартовий тайл у центрі; лічильник стопки 70; ходить місце 0, хід 1.
			if start, ok := g.Tiles[model.Position{}]; len(g.Tiles) != 1 || !ok || start.TileTypeID != "D" || start.Rotation != 0 {
				t.Fatalf("tiles = %+v", g.Tiles)
			}
			if len(g.Deck) != 70 || g.CurrentTile == "" {
				t.Fatalf("deckCount = %d, currentTile = %q", len(g.Deck), g.CurrentTile)
			}
			if g.CurrentSeat != 0 || g.Phase != model.PhasePlaceTile || g.TurnNumber != 1 {
				t.Fatalf("seat = %d, phase = %s, turn = %d", g.CurrentSeat, g.Phase, g.TurnNumber)
			}
			// Поточний гравець — той, у кого місце 0.
			first := snap.SeatPlayer[g.CurrentSeat]
			found := false
			for _, p := range snap.Players {
				if p.ID == first {
					found = p.Seat == 0
				}
			}
			if !found {
				t.Fatalf("поточний гравець %q не має місця 0", first)
			}
			if len(snap.LegalPlacements) == 0 {
				t.Fatal("legalPlacements порожні у фазі PLACE_TILE")
			}
		})
	}

	lobbyUnchanged := func(t *testing.T, s *Service, r *model.Room) {
		t.Helper()
		snap := state(s, r)
		if snap.Status != model.RoomLobby || snap.Game != nil {
			t.Fatalf("status = %s, game = %+v", snap.Status, snap.Game)
		}
		for _, p := range snap.Players {
			if p.Seat != -1 || p.Color != "" {
				t.Fatalf("%s: seat = %d, color = %q", p.Nickname, p.Seat, p.Color)
			}
		}
	}

	t.Run("NOT_ENOUGH_PLAYERS", func(t *testing.T) {
		s := newTestService()
		r, ps := newLobby(t, s, "Олег")
		wantError(t, s.StartGame(r.Code, ps[0].ID), "NOT_ENOUGH_PLAYERS", "Потрібно щонайменше 2 гравці")
		lobbyUnchanged(t, s, r)
	})

	t.Run("NOT_HOST", func(t *testing.T) {
		s := newTestService()
		r, ps := newLobby(t, s, "Олег", "Ірина")
		wantError(t, s.StartGame(r.Code, ps[1].ID), "NOT_HOST", "Почати гру може лише організатор")
		lobbyUnchanged(t, s, r)
	})

	t.Run("GAME_ALREADY_STARTED", func(t *testing.T) {
		s := newTestService()
		r, active, passive := startedGame(t, s)
		before := state(s, r)
		// Статус перевіряється раніше за автора (api.md), тож і не організатор отримує GAME_ALREADY_STARTED.
		for _, p := range []*model.Player{active, passive} {
			wantError(t, s.StartGame(r.Code, p.ID), "GAME_ALREADY_STARTED", "Партія вже почалася")
			assertSameState(t, before, state(s, r))
		}
	})
}

// US-05 «порядок ходів визначено випадково»: один прогін випадковість не доводить, тому фіксуємо генератор
// кімнати (поле rng, AGENTS.md: генератор передається параметром) 20 сідами і перевіряємо, що порядок місць
// залежить від генератора, а не від порядку входу: трапляються різні порядки, і організатор ходить не завжди першим.
func TestUS05_TurnOrderIsShuffled(t *testing.T) {
	orders := map[string]bool{}
	hostFirst := 0
	const seeds = 20
	for seed := range uint64(seeds) {
		s := newTestService()
		s.rng = rand.New(rand.NewPCG(seed, 2))
		r, ps := newLobby(t, s, "Олег", "Ірина", "Андрій")
		if err := s.StartGame(r.Code, ps[0].ID); err != nil {
			t.Fatal(err)
		}
		snap := state(s, r) // гравці в порядку входу: перший — організатор
		order := ""
		for _, p := range snap.Players {
			order += strconv.Itoa(p.Seat)
		}
		orders[order] = true
		if snap.Players[0].Seat == 0 {
			hostFirst++
		}
	}
	if len(orders) < 2 || hostFirst == seeds {
		t.Fatalf("порядок місць не залежить від генератора: порядки %v, організатор першим у %d з %d", orders, hostFirst, seeds)
	}
}

// US-07: спроба діяти не у свій хід — дія не виконується, стан не змінюється.
func TestUS07_NotYourTurn(t *testing.T) {
	s := newTestService()
	r, _, passive := startedGame(t, s)
	snap := state(s, r)
	if len(snap.LegalPlacements) == 0 || len(snap.LegalPlacements[0].Rotations) == 0 {
		t.Fatalf("підготовка: legalPlacements = %+v", snap.LegalPlacements)
	}
	before := snap
	legal := snap.LegalPlacements[0]

	actions := []struct {
		name string
		do   func() error
	}{
		{"покласти тайл на допустиму позицію", func() error {
			return s.PlaceTile(r.Code, passive.ID, legal.Pos, legal.Rotations[0])
		}},
		// api.md: автор перевіряється раніше за правило гри.
		{"покласти тайл на зайняту клітинку", func() error { return s.PlaceTile(r.Code, passive.ID, model.Position{}, 0) }},
		// api.md: автор перевіряється раніше за фазу (skip_meeple у PLACE_TILE).
		{"пропустити міпла", func() error { return s.SkipMeeple(r.Code, passive.ID) }},
	}
	for _, a := range actions {
		t.Run(a.name, func(t *testing.T) {
			wantError(t, a.do(), "NOT_YOUR_TURN", "Зараз хід іншого гравця")
			assertSameState(t, before, state(s, r))
		})
	}
}

// setTurn — підміняє поточний тайл і стопку активного гравця, щоб сценарій не залежав від перемішування.
func setTurn(s *Service, r *model.Room, currentTile string, deck []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r.Game.CurrentTile = currentTile
	r.Game.Deck = deck
}

// US-12 через сервер: успішне розміщення і тексти ILLEGAL_PLACEMENT з docs/api.md §1.
// Поле — лише стартовий D (обертання 0): N місто, E/W поле-дорога-поле, S поле. Тайл — E (місто на півночі).
func TestUS12_PlaceTile(t *testing.T) {
	errorsCases := []struct {
		name     string
		pos      model.Position
		rotation int
		code     string
		message  string
	}{
		// AC «Недопустима позиція»: місто E (обертання 0) проти поля на півдні D.
		{"недопустима позиція", model.Position{X: 0, Y: 1}, 0, "ILLEGAL_PLACEMENT", "Сторони тайлів мають збігатися"},
		{"клітинка без сусідів", model.Position{X: 5, Y: 5}, 0, "ILLEGAL_PLACEMENT", "Тайл має межувати з іншим тайлом"},
		{"зайнята клітинка", model.Position{}, 0, "ILLEGAL_PLACEMENT", "Клітинка вже зайнята"},
		{"VALIDATION_ERROR: обертання 45", model.Position{X: 0, Y: -1}, 45, "VALIDATION_ERROR", "Неправильне повідомлення"},
	}
	for _, tt := range errorsCases {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestService()
			r, active, _ := startedGame(t, s)
			setTurn(s, r, "E", []string{"C", "U", "B", "B"})
			before := state(s, r)

			wantError(t, s.PlaceTile(r.Code, active.ID, tt.pos, tt.rotation), tt.code, tt.message)
			assertSameState(t, before, state(s, r))
		})
	}

	t.Run("розміщення на допустиму позицію", func(t *testing.T) {
		s := newTestService()
		r, active, _ := startedGame(t, s)
		setTurn(s, r, "E", []string{"C", "U", "B", "B"})
		seat := r.Game.CurrentSeat

		// E 180°: місто на півдні ↔ місто D на півночі.
		if err := s.PlaceTile(r.Code, active.ID, model.Position{X: 0, Y: -1}, 180); err != nil {
			t.Fatal(err)
		}
		snap := state(s, r)
		g := snap.Game
		placed, ok := g.Tiles[model.Position{X: 0, Y: -1}]
		if !ok || placed.TileTypeID != "E" || placed.Rotation != 180 || placed.PlacedBy != active.ID || len(g.Tiles) != 2 {
			t.Fatalf("tiles = %+v", g.Tiles)
		}
		// Ірині пропонується поставити міпла або пропустити: фаза PLACE_MEEPLE, хід той самий.
		if g.Phase != model.PhasePlaceMeeple || g.CurrentSeat != seat || len(g.Deck) != 4 || g.TurnNumber != 1 {
			t.Fatalf("phase = %s, seat = %d, deck = %d, turn = %d", g.Phase, g.CurrentSeat, len(g.Deck), g.TurnNumber)
		}
		// api.md: legalPlacements лише у фазі PLACE_TILE.
		if len(snap.LegalPlacements) != 0 {
			t.Fatalf("legalPlacements = %+v, want []", snap.LegalPlacements)
		}

		// api.md WRONG_PHASE: другий place_tile у фазі PLACE_MEEPLE.
		before := snap
		wantError(t, s.PlaceTile(r.Code, active.ID, model.Position{X: 0, Y: 1}, 180), "WRONG_PHASE", "Ця дія зараз недоступна")
		assertSameState(t, before, state(s, r))
	})
}

// US-09 через сервер: після ходу наступний гравець тягне тайл; тайл, який неможливо покласти, скидається.
func TestUS09_DrawAfterTurn(t *testing.T) {
	s := newTestService()
	r, active, passive := startedGame(t, s)
	setTurn(s, r, "E", []string{"C", "U", "B", "B"})

	// E 180° над D закриває місто: далі C (місто на всіх сторонах) не лягає нікуди (див. game.TestUS09_DrawTile).
	if err := s.PlaceTile(r.Code, active.ID, model.Position{X: 0, Y: -1}, 180); err != nil {
		t.Fatal(err)
	}
	if err := s.SkipMeeple(r.Code, active.ID); err != nil {
		t.Fatal(err)
	}

	snap := state(s, r)
	g := snap.Game
	if !slices.Equal(g.Discarded, []string{"C"}) || g.CurrentTile != "U" || len(g.Deck) != 2 {
		t.Fatalf("discarded = %v, currentTile = %q, deckCount = %d; want [C], U, 2", g.Discarded, g.CurrentTile, len(g.Deck))
	}
	if snap.SeatPlayer[g.CurrentSeat] != passive.ID || g.TurnNumber != 2 || g.Phase != model.PhasePlaceTile {
		t.Fatalf("current = %s, turn = %d, phase = %s", snap.SeatPlayer[g.CurrentSeat], g.TurnNumber, g.Phase)
	}
	if snap.Status != model.RoomPlaying || len(snap.LegalPlacements) == 0 {
		t.Fatalf("status = %s, legalPlacements = %+v", snap.Status, snap.LegalPlacements)
	}
}

// US-15: знімок, який отримала підписка, серіалізується поза s.mu (httpapi), тож він має бути незалежною копією:
// подальші зміни кімнати його не змінюють. -race цього не ловить, якщо читання й запис не перетнулися в часі.
func TestUS15_SnapshotIsIndependentCopy(t *testing.T) {
	t.Run("старт партії не змінює знімок лобі", func(t *testing.T) {
		s := newTestService()
		r, ps := newLobby(t, s, "Олег", "Ірина")
		sub := mustConnect(t, s, r.Code, ps[0].Token)
		snap := recv(t, sub)

		if err := s.StartGame(r.Code, ps[0].ID); err != nil {
			t.Fatal(err)
		}
		// Знімок лобі: місця −1, кольорів немає, партії немає (api.md: color, seat — null у LOBBY).
		if snap.Status != model.RoomLobby || snap.Game != nil || len(snap.Players) != 2 {
			t.Fatalf("знімок змінився: status = %s, game = %+v, players = %d", snap.Status, snap.Game, len(snap.Players))
		}
		for _, p := range snap.Players {
			if p.Seat != -1 || p.Color != "" {
				t.Fatalf("знімок лобі змінився після старту: %s seat = %d, color = %q", p.Nickname, p.Seat, p.Color)
			}
		}
	})

	t.Run("хід не змінює знімок партії", func(t *testing.T) {
		s := newTestService()
		r, active, _ := startedGame(t, s)
		setTurn(s, r, "E", []string{"C", "U", "B", "B"})
		sub := mustConnect(t, s, r.Code, active.Token)
		snap := recv(t, sub)
		seat := snap.Game.CurrentSeat

		// E 180° над D, без міпла: далі C скидається (як у TestUS09_DrawAfterTurn) — змінюються тайли, стопка,
		// поточний тайл, скинуті, фаза, місце, номер ходу, останній покладений.
		if err := s.PlaceTile(r.Code, active.ID, model.Position{X: 0, Y: -1}, 180); err != nil {
			t.Fatal(err)
		}
		if err := s.SkipMeeple(r.Code, active.ID); err != nil {
			t.Fatal(err)
		}

		g := snap.Game
		if len(g.Tiles) != 1 || g.Tiles[model.Position{}] != (model.PlacedTile{TileTypeID: "D"}) {
			t.Fatalf("тайли у знімку змінилися: %+v", g.Tiles)
		}
		if !slices.Equal(g.Deck, []string{"C", "U", "B", "B"}) || g.CurrentTile != "E" || len(g.Discarded) != 0 {
			t.Fatalf("стопка у знімку змінилася: deck = %v, currentTile = %q, discarded = %v", g.Deck, g.CurrentTile, g.Discarded)
		}
		if g.Phase != model.PhasePlaceTile || g.CurrentSeat != seat || g.TurnNumber != 1 || g.LastPlaced != nil {
			t.Fatalf("хід у знімку змінився: phase = %s, seat = %d, turn = %d, lastPlaced = %v", g.Phase, g.CurrentSeat, g.TurnNumber, g.LastPlaced)
		}
		if snap.Status != model.RoomPlaying || len(snap.LegalPlacements) != 2 {
			t.Fatalf("status = %s, legalPlacements = %+v", snap.Status, snap.LegalPlacements)
		}
	})
}

// allActions — кожна ігрова дія від імені гравця; для перевірки «після завершення будь-яка дія — WRONG_PHASE».
func allActions(s *Service, code, playerID string) map[string]error {
	return map[string]error{
		"place_tile":   s.PlaceTile(code, playerID, model.Position{X: 1, Y: 0}, 90),
		"place_meeple": s.PlaceMeeple(code, playerID, 0),
		"skip_meeple":  s.SkipMeeple(code, playerID),
	}
}

// assertFinalState — після FINISHED чи ABANDONED ігрові дії дають WRONG_PHASE, start_game — GAME_ALREADY_STARTED
// (api.md §1), закриття з'єднання стан не змінює (api.md §3), знімок лишається тим самим.
func assertFinalState(t *testing.T, s *Service, r *model.Room, players []*model.Player, subs []*Sub) {
	t.Helper()
	before := state(s, r)
	for _, p := range players {
		for name, err := range allActions(s, r.Code, p.ID) {
			if !errors.Is(err, ErrWrongPhase) {
				t.Fatalf("%s від %s: err = %v, want %v", name, p.Nickname, err, ErrWrongPhase)
			}
		}
		wantError(t, s.StartGame(r.Code, p.ID), "GAME_ALREADY_STARTED", "Партія вже почалася")
	}
	for _, sub := range subs {
		s.Disconnect(sub)
	}
	assertSameState(t, before, state(s, r))
	if _, ok := s.store.Get(r.Code); !ok {
		t.Fatal("кімнату видалено після закриття з'єднань")
	}
}

// US-21 «Останній тайл скинуто» через сервер (api.md «Кінець стопки»): кімната FINISHED, finishedAt заповнено,
// фінальний підрахунок виконано. Активний гравець ставить селянина на поле E 180°, яке межує із завершеним містом
// D+E, — 3 очки за поле (US-22); finalScores — рядок на кожного гравця, розбивка = total = рахунок у табло,
// міплів на полі немає, запаси — 7 (spec final-scoring).
func TestUS21_EndOfDeck(t *testing.T) {
	tests := []struct {
		name          string
		deck          []string
		wantDiscarded []string
	}{
		// E 180° над D закриває місто — C після нього нікуди не лягає (як у TestUS09_DrawAfterTurn).
		{"останній тайл скинуто", []string{"C"}, []string{"C"}},
		{"стопка порожня", []string{}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestService()
			r, active, passive := startedGame(t, s)
			subs := []*Sub{mustConnect(t, s, r.Code, active.Token), mustConnect(t, s, r.Code, passive.Token)}
			setTurn(s, r, "E", tt.deck)
			seat := state(s, r).Game.CurrentSeat
			if err := s.PlaceTile(r.Code, active.ID, model.Position{X: 0, Y: -1}, 180); err != nil {
				t.Fatal(err)
			}
			recv(t, subs[0])
			recv(t, subs[1])
			if err := s.PlaceMeeple(r.Code, active.ID, 1); err != nil {
				t.Fatal(err)
			}

			// Обидва гравці отримують знімок завершеної партії.
			for i, sub := range subs {
				if snap := recv(t, sub); snap.Status != model.RoomFinished {
					t.Fatalf("підписка %d: status = %s", i, snap.Status)
				}
			}
			snap := state(s, r)
			g := snap.Game
			if snap.Status != model.RoomFinished || snap.FinishedAt.IsZero() {
				t.Fatalf("status = %s, finishedAt = %v", snap.Status, snap.FinishedAt)
			}
			if g.CurrentTile != "" || len(g.Deck) != 0 || !slices.Equal(g.Discarded, tt.wantDiscarded) || len(g.Tiles) != 2 {
				t.Fatalf("currentTile = %q, deck = %v, discarded = %v, tiles = %d", g.CurrentTile, g.Deck, g.Discarded, len(g.Tiles))
			}
			// api.md: місце, хід і фаза — значення на момент завершення; legalPlacements лише в PLAYING.
			if g.CurrentSeat != seat || g.TurnNumber != 1 || g.Phase != model.PhasePlaceMeeple || len(snap.LegalPlacements) != 0 {
				t.Fatalf("seat = %d, turn = %d, phase = %s, legalPlacements = %+v", g.CurrentSeat, g.TurnNumber, g.Phase, snap.LegalPlacements)
			}
			if len(snap.FinalScores) != 2 {
				t.Fatalf("finalScores = %+v, want 2 рядки", snap.FinalScores)
			}
			want := []game.FinalScore{{PlayerID: active.ID, Field: 3, Total: 3, Winner: true}, {PlayerID: passive.ID}}
			if !slices.Equal(snap.FinalScores, want) {
				t.Fatalf("finalScores = %+v, want %+v", snap.FinalScores, want)
			}
			ids := map[string]bool{}
			for _, f := range snap.FinalScores {
				ids[f.PlayerID] = true
				if f.Road+f.City+f.Monastery+f.Field != f.Total || f.Total != snap.Score[f.PlayerID] || snap.MeeplesInSupply[f.PlayerID] != 7 {
					t.Fatalf("%s: розбивка %+v, рахунок %d, запас %d", f.PlayerID, f, snap.Score[f.PlayerID], snap.MeeplesInSupply[f.PlayerID])
				}
			}
			if len(g.Meeples) != 0 {
				t.Fatalf("міпли на полі після фінального підрахунку: %+v", g.Meeples)
			}
			if !ids[active.ID] || !ids[passive.ID] {
				t.Fatalf("finalScores = %+v, want по рядку на кожного гравця", snap.FinalScores)
			}

			assertFinalState(t, s, r, []*model.Player{active, passive}, subs)
		})
	}
}

// Перервана партія (api.md §3): гравець закрив вкладку в PLAYING і не повернувся — кімната ABANDONED, гравець
// лишається в players, finishedAt заповнено, решта отримує знімок; далі будь-яка ігрова дія — WRONG_PHASE.
func TestAbandoned_DisconnectDuringGame(t *testing.T) {
	for _, leaver := range []string{"активний гравець", "неактивний гравець"} {
		t.Run(leaver, func(t *testing.T) {
			s := newTestService()
			r, active, passive := startedGame(t, s)
			stays, leaves := active, passive
			if leaver == "активний гравець" {
				stays, leaves = passive, active
			}
			staySub := mustConnect(t, s, r.Code, stays.Token)
			leaveSub := mustConnect(t, s, r.Code, leaves.Token)
			recv(t, staySub) // знімок про підключення другого
			before := state(s, r)

			s.Disconnect(leaveSub)
			snap := recv(t, staySub)
			if snap.Status != model.RoomAbandoned || snap.FinishedAt.IsZero() || len(snap.Players) != 2 {
				t.Fatalf("status = %s, finishedAt = %v, players = %d", snap.Status, snap.FinishedAt, len(snap.Players))
			}
			// Партія застигла: поле, стопка, хід ті самі; legalPlacements лише в PLAYING; finalScores лише у FINISHED.
			g, was := snap.Game, before.Game
			if len(g.Tiles) != 1 || len(g.Deck) != len(was.Deck) || g.CurrentSeat != was.CurrentSeat || g.TurnNumber != 1 ||
				len(snap.LegalPlacements) != 0 || snap.FinalScores != nil {
				t.Fatalf("game = %+v, legalPlacements = %+v, finalScores = %+v", *g, snap.LegalPlacements, snap.FinalScores)
			}

			assertFinalState(t, s, r, []*model.Player{active, passive}, []*Sub{staySub})
		})
	}
}

// placeMeepleTurn — Ірина (активна) поклала E 180° над D: місто E (сегмент 0) з'єдналося з містом D, поле (1).
func placeMeepleTurn(t *testing.T) (s *Service, r *model.Room, active, passive *model.Player) {
	t.Helper()
	s = newTestService()
	r, active, passive = startedGame(t, s)
	setTurn(s, r, "E", []string{"U", "B"})
	if err := s.PlaceTile(r.Code, active.ID, model.Position{X: 0, Y: -1}, 180); err != nil {
		t.Fatal(err)
	}
	return s, r, active, passive
}

// setMeeples — підміняє міпли на полі.
func setMeeples(s *Service, r *model.Room, meeples []model.Meeple) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r.Game.Meeples = meeples
}

// US-13 через сервер (spec meeple-placement): legalMeepleSegments у знімку, міпл на полі, хід переходить далі.
// Міпл ставиться на поле (сегмент 1): місто E+D завершується цим тайлом, і міпл на ньому одразу повернувся б (US-18).
func TestUS13_PlaceMeeple(t *testing.T) {
	s, r, active, passive := placeMeepleTurn(t)
	if got := state(s, r).LegalMeepleSegments; !slices.Equal(got, []int{0, 1}) {
		t.Fatalf("legalMeepleSegments = %v, want [0 1]", got)
	}

	if err := s.PlaceMeeple(r.Code, active.ID, 1); err != nil {
		t.Fatal(err)
	}
	snap := state(s, r)
	g := snap.Game
	want := model.Meeple{OwnerID: active.ID, Pos: model.Position{X: 0, Y: -1}, Segment: 1, Feature: model.FeatureField}
	if !slices.Equal(g.Meeples, []model.Meeple{want}) || snap.MeeplesInSupply[active.ID] != 6 || snap.MeeplesInSupply[passive.ID] != 7 {
		t.Fatalf("meeples = %+v, meeplesInSupply = %v", g.Meeples, snap.MeeplesInSupply)
	}
	if snap.SeatPlayer[g.CurrentSeat] != passive.ID || g.Phase != model.PhasePlaceTile || g.TurnNumber != 2 {
		t.Fatalf("current = %s, phase = %s, turn = %d", snap.SeatPlayer[g.CurrentSeat], g.Phase, g.TurnNumber)
	}
	// Фаза PLACE_TILE: сегментів для міпла немає, і це [], а не nil.
	if snap.LegalMeepleSegments == nil || len(snap.LegalMeepleSegments) != 0 {
		t.Fatalf("legalMeepleSegments = %#v, want []", snap.LegalMeepleSegments)
	}
}

// US-18, US-19, US-20 через сервер: Ірина ставить міпла на місто E, яке цим тайлом завершується з містом D (2 тайли).
// У знімку рахунок 4, міпл повернувся, у суперника 0. На старті рахунок кожного — 0.
func TestUS18_US20_ScoreThroughService(t *testing.T) {
	s, r, active, passive := placeMeepleTurn(t)
	if got := state(s, r).Score; got[active.ID] != 0 || got[passive.ID] != 0 || len(got) != 2 {
		t.Fatalf("рахунок до завершення = %v, want 0 у кожного", got)
	}
	if err := s.PlaceMeeple(r.Code, active.ID, 0); err != nil {
		t.Fatal(err)
	}
	snap := state(s, r)
	if snap.Score[active.ID] != 4 || snap.Score[passive.ID] != 0 {
		t.Fatalf("рахунок = %v, want 4 і 0", snap.Score)
	}
	if len(snap.Game.Meeples) != 0 || snap.MeeplesInSupply[active.ID] != 7 {
		t.Fatalf("meeples = %+v, meeplesInSupply = %v", snap.Game.Meeples, snap.MeeplesInSupply)
	}
}

// US-20 «Рахунок на старті».
func TestUS20_ScoreAtStart(t *testing.T) {
	s := newTestService()
	r, active, passive := startedGame(t, s)
	if got := state(s, r).Score; got[active.ID] != 0 || got[passive.ID] != 0 || len(got) != 2 {
		t.Fatalf("рахунок = %v, want 0 у кожного з 2 гравців", got)
	}
}

// US-13 «Об'єкт уже зайнятий» і «Немає вільних міплів»: що пропонується в legalMeepleSegments.
func TestUS13_LegalMeepleSegments(t *testing.T) {
	t.Run("місто з'єдналося з містом, де стоїть міпл Олега", func(t *testing.T) {
		s, r, _, passive := placeMeepleTurn(t)
		setMeeples(s, r, []model.Meeple{{OwnerID: passive.ID, Pos: model.Position{}, Segment: 0, Feature: model.FeatureCity}})
		if got := state(s, r).LegalMeepleSegments; !slices.Equal(got, []int{1}) {
			t.Fatalf("legalMeepleSegments = %v, want [1]", got)
		}
	})
	t.Run("0 вільних міплів", func(t *testing.T) {
		s, r, active, _ := placeMeepleTurn(t)
		setMeeples(s, r, sevenMeeples(active.ID))
		if got := state(s, r).LegalMeepleSegments; got == nil || len(got) != 0 {
			t.Fatalf("legalMeepleSegments = %#v, want []", got)
		}
		// Фаза не пропускається автоматично: хід завершує skip_meeple.
		if g := state(s, r).Game; g.Phase != model.PhasePlaceMeeple {
			t.Fatalf("phase = %s, want PLACE_MEEPLE", g.Phase)
		}
		if err := s.SkipMeeple(r.Code, active.ID); err != nil {
			t.Fatal(err)
		}
	})
}

// sevenMeeples — усі міпли гравця на полі, поза об'єктами поточної партії.
func sevenMeeples(playerID string) []model.Meeple {
	out := make([]model.Meeple, model.MeeplesPerPlayer)
	for i := range out {
		out[i] = model.Meeple{OwnerID: playerID, Pos: model.Position{X: 100, Y: i}, Feature: model.FeatureRoad}
	}
	return out
}

// US-13: тексти й порядок помилок place_meeple (api.md §1): автор → фаза → вільні міпли → сегмент.
// Стан після відмови не змінюється.
func TestUS13_PlaceMeepleRejected(t *testing.T) {
	tests := []struct {
		name          string
		placeTile     bool // спершу покласти тайл (фаза PLACE_MEEPLE)
		byActive      bool
		noMeeples     bool
		segments      []int
		code, message string
	}{
		{"ILLEGAL_MEEPLE: сегмента немає на щойно покладеному тайлі", true, true, false, []int{2, -1, 99}, "ILLEGAL_MEEPLE", "Міпла не можна поставити на цей сегмент"},
		{"NO_MEEPLES_LEFT раніше за сегмент", true, true, true, []int{0, 1, 99}, "NO_MEEPLES_LEFT", "Немає вільних міплів"},
		{"WRONG_PHASE: фаза PLACE_TILE", false, true, false, []int{0, 1}, "WRONG_PHASE", "Ця дія зараз недоступна"},
		{"NOT_YOUR_TURN: фаза PLACE_MEEPLE", true, false, false, []int{0, 1}, "NOT_YOUR_TURN", "Зараз хід іншого гравця"},
		{"NOT_YOUR_TURN раніше за фазу", false, false, false, []int{0, 1}, "NOT_YOUR_TURN", "Зараз хід іншого гравця"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestService()
			r, active, passive := startedGame(t, s)
			setTurn(s, r, "E", []string{"U", "B"})
			if tt.placeTile {
				if err := s.PlaceTile(r.Code, active.ID, model.Position{X: 0, Y: -1}, 180); err != nil {
					t.Fatal(err)
				}
			}
			if tt.noMeeples {
				setMeeples(s, r, sevenMeeples(active.ID))
			}
			author := passive
			if tt.byActive {
				author = active
			}
			before := state(s, r)
			for _, segment := range tt.segments {
				wantError(t, s.PlaceMeeple(r.Code, author.ID, segment), tt.code, tt.message)
			}
			assertSameState(t, before, state(s, r))
		})
	}
}

// US-14 «Пропуск»: хід переходить до наступного гравця, вільних міплів у гравця стільки ж, скільки було.
// AC бере 5 міплів; тут міплів на полі немає, тож у запасі 7 (api.md, meeplesInSupply).
func TestUS14_SkipMeeple(t *testing.T) {
	s := newTestService()
	r, active, passive := startedGame(t, s)
	setTurn(s, r, "E", []string{"U", "B"})
	if err := s.PlaceTile(r.Code, active.ID, model.Position{X: 0, Y: -1}, 180); err != nil {
		t.Fatal(err)
	}
	if err := s.SkipMeeple(r.Code, active.ID); err != nil {
		t.Fatal(err)
	}
	snap := state(s, r)
	g := snap.Game
	if snap.SeatPlayer[g.CurrentSeat] != passive.ID || g.Phase != model.PhasePlaceTile || g.TurnNumber != 2 {
		t.Fatalf("current = %s, phase = %s, turn = %d; want %s, PLACE_TILE, 2", snap.SeatPlayer[g.CurrentSeat], g.Phase, g.TurnNumber, passive.ID)
	}
	// US-16: стопка −1 (U у руки наступного), міплів у кожного 7.
	if g.CurrentTile != "U" || len(g.Deck) != 1 || snap.MeeplesInSupply[active.ID] != 7 || snap.MeeplesInSupply[passive.ID] != 7 {
		t.Fatalf("currentTile = %q, deckCount = %d, meeplesInSupply = %v", g.CurrentTile, len(g.Deck), snap.MeeplesInSupply)
	}
}

// US-20, spec feature-scoring «Нарахування останнього ходу»: у PLAYING знімок містить нарахування ходу turnNumber − 1.
// Ірина (активна) ставить міпла на місто E, яке цим тайлом завершується з містом D: 2 тайли = 4 очки (як у
// TestUS18_US20_ScoreThroughService). Нарахування не змінюються до наступного переходу ходу; хід без очок дає [].
func TestUS20_LastTurnScores(t *testing.T) {
	s, r, active, passive := placeMeepleTurn(t)
	if got := state(s, r).LastTurnScores; got == nil || len(got) != 0 {
		t.Fatalf("на старті lastTurnScores = %#v, want []", got)
	}
	if err := s.PlaceMeeple(r.Code, active.ID, 0); err != nil {
		t.Fatal(err)
	}
	want := []model.ScoreEntry{{PlayerID: active.ID, Category: model.FeatureCity, Points: 4, TurnNumber: 1}}
	snap := state(s, r)
	if snap.Game.TurnNumber != 2 || !slices.Equal(snap.LastTurnScores, want) {
		t.Fatalf("turn = %d, lastTurnScores = %+v, want 2, %+v", snap.Game.TurnNumber, snap.LastTurnScores, want)
	}

	// Наступний гравець кладе тайл: той самий turnNumber, ті самі нарахування.
	p := snap.LegalPlacements[0]
	if err := s.PlaceTile(r.Code, passive.ID, p.Pos, p.Rotations[0]); err != nil {
		t.Fatal(err)
	}
	if got := state(s, r).LastTurnScores; !slices.Equal(got, want) {
		t.Fatalf("після place_tile lastTurnScores = %+v, want %+v", got, want)
	}

	// Хід без міплів на завершених об'єктах — без нарахувань.
	if err := s.SkipMeeple(r.Code, passive.ID); err != nil {
		t.Fatal(err)
	}
	snap = state(s, r)
	if snap.Game.TurnNumber != 3 || snap.LastTurnScores == nil || len(snap.LastTurnScores) != 0 {
		t.Fatalf("turn = %d, lastTurnScores = %#v, want 3, []", snap.Game.TurnNumber, snap.LastTurnScores)
	}
}

// US-20: у FINISHED підказок немає — lastTurnScores = [], хоча останній хід завершив місто (очки — у finalScores).
func TestUS20_LastTurnScoresFinished(t *testing.T) {
	s := newTestService()
	r, active, _ := startedGame(t, s)
	setTurn(s, r, "E", []string{})
	if err := s.PlaceTile(r.Code, active.ID, model.Position{X: 0, Y: -1}, 180); err != nil {
		t.Fatal(err)
	}
	if err := s.PlaceMeeple(r.Code, active.ID, 0); err != nil {
		t.Fatal(err)
	}
	snap := state(s, r)
	if snap.Status != model.RoomFinished || snap.Score[active.ID] != 4 {
		t.Fatalf("status = %s, score = %v, want FINISHED і 4", snap.Status, snap.Score)
	}
	if snap.LastTurnScores == nil || len(snap.LastTurnScores) != 0 {
		t.Fatalf("lastTurnScores = %#v, want []", snap.LastTurnScores)
	}
}
