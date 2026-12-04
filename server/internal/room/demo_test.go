package room

import (
	"testing"

	"github.com/EndlessNN/Webcassonne/server/internal/model"
)

// ADR-0008, docs/api.md «Демо-кімната»: кімната з кодом PLAY22 без гравців створюється тими самими функціями,
// що й POST /api/rooms; організатор — перший, хто приєднався; коротка стопка лише в ній; кінець — звичайним шляхом
// «Кінець стопки» з фінальним підрахунком; після FINISHED — нова порожня кімната з тим самим кодом.
func TestDemoRoom(t *testing.T) {
	const size = 6
	s := newTestService()
	code, err := s.CreateDemo(size)
	if err != nil {
		t.Fatal(err)
	}
	if code != DemoCode || DemoCode != "PLAY22" || s.store.RoomCount() != 1 {
		t.Fatalf("code = %q, rooms = %d", code, s.store.RoomCount())
	}
	if _, err := s.CreateDemo(size); err == nil {
		t.Fatal("друга демо-кімната створилася")
	}
	prev, err := s.Preview(DemoCode)
	if err != nil || prev.Status != model.RoomLobby || len(prev.Players) != 0 || prev.HostPlayerID != "" {
		t.Fatalf("preview = %+v, err = %v; want LOBBY без гравців", prev, err)
	}

	// Організатор — перший, хто приєднався; правила входу звичайні.
	oleg, err := s.Join(DemoCode, "Олег")
	if err != nil {
		t.Fatal(err)
	}
	iryna, err := s.Join(DemoCode, "Ірина")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Join(DemoCode, "олег"); err != ErrNicknameTaken {
		t.Fatalf("повторний нікнейм: err = %v", err)
	}
	r, _ := s.store.Get(DemoCode)
	if r.HostPlayerID != oleg.ID {
		t.Fatalf("host = %s, want Олег", r.HostPlayerID)
	}
	wantError(t, s.StartGame(DemoCode, iryna.ID), "NOT_HOST", "Почати гру може лише організатор")
	if err := s.StartGame(DemoCode, oleg.ID); err != nil {
		t.Fatal(err)
	}
	if got := len(state(s, r).Game.Deck); got != size-1 {
		t.Fatalf("deckCount на старті = %d, want %d", got, size-1)
	}

	// Грає перша допустима позиція без міпла; партія закінчується не пізніше ніж за size ходів.
	byID := map[string]*model.Player{oleg.ID: oleg, iryna.ID: iryna}
	turns := 0
	for snap := state(s, r); snap.Status == model.RoomPlaying; snap = state(s, r) {
		if turns++; turns > size {
			t.Fatalf("після %d ходів партія не завершилася", size)
		}
		active := byID[snap.SeatPlayer[snap.Game.CurrentSeat]]
		lp := snap.LegalPlacements[0]
		if err := s.PlaceTile(DemoCode, active.ID, lp.Pos, lp.Rotations[0]); err != nil {
			t.Fatal(err)
		}
		if err := s.SkipMeeple(DemoCode, active.ID); err != nil {
			t.Fatal(err)
		}
	}
	snap := state(s, r)
	if snap.Status != model.RoomFinished || len(snap.FinalScores) != 2 || len(snap.Game.Tiles) != 1+turns {
		t.Fatalf("status = %s, finalScores = %+v, tiles = %d, ходів = %d", snap.Status, snap.FinalScores, len(snap.Game.Tiles), turns)
	}

	// Після FINISHED запрошення відкриває нову порожню кімнату з тим самим кодом; старі токени не підходять.
	prev, err = s.Preview(DemoCode)
	if err != nil || prev.Status != model.RoomLobby || len(prev.Players) != 0 {
		t.Fatalf("після FINISHED preview = %+v, err = %v; want нова LOBBY", prev, err)
	}
	if err := s.ValidateConnect(DemoCode, oleg.Token); err != ErrInvalidToken {
		t.Fatalf("старий токен: err = %v, want INVALID_TOKEN", err)
	}
	andriy, err := s.Join(DemoCode, "Андрій")
	if err != nil {
		t.Fatal(err)
	}
	if r2, _ := s.store.Get(DemoCode); r2.HostPlayerID != andriy.ID || s.store.RoomCount() != 1 {
		t.Fatalf("host = %s, rooms = %d; want Андрій, 1", r2.HostPlayerID, s.store.RoomCount())
	}
}

// ADR-0008: після ABANDONED вхід створює нову кімнату; порожнє лобі демо-кімнати не видаляється і чекає нового
// першого гравця; шостий гравець — ROOM_FULL, як у звичайній кімнаті.
func TestDemoRoom_LifecycleEdges(t *testing.T) {
	s := newTestService()
	if _, err := s.CreateDemo(12); err != nil {
		t.Fatal(err)
	}

	t.Run("порожнє лобі не видаляється, новий перший гравець — організатор", func(t *testing.T) {
		oleg, err := s.Join(DemoCode, "Олег")
		if err != nil {
			t.Fatal(err)
		}
		s.Disconnect(mustConnect(t, s, DemoCode, oleg.Token))
		r, ok := s.store.Get(DemoCode)
		if !ok || len(r.Players) != 0 || r.HostPlayerID != "" {
			t.Fatalf("ok = %t, room = %+v; want порожня кімната без організатора", ok, r)
		}
		iryna, err := s.Join(DemoCode, "Ірина")
		if err != nil || r.HostPlayerID != iryna.ID {
			t.Fatalf("err = %v, host = %s; want Ірина", err, r.HostPlayerID)
		}
	})

	t.Run("шостий гравець — ROOM_FULL", func(t *testing.T) {
		for _, n := range []string{"Андрій", "Марта", "Тарас", "Оля"} {
			if _, err := s.Join(DemoCode, n); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.Join(DemoCode, "Зайвий"); err != ErrRoomFull {
			t.Fatalf("err = %v, want ROOM_FULL", err)
		}
	})

	t.Run("після ABANDONED вхід — у нову кімнату", func(t *testing.T) {
		r, _ := s.store.Get(DemoCode)
		host, other := r.Players[0], r.Players[1]
		if err := s.StartGame(DemoCode, host.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Join(DemoCode, "Пізній"); err != ErrGameStarted {
			t.Fatalf("вхід під час партії: err = %v, want GAME_ALREADY_STARTED", err)
		}
		s.Disconnect(mustConnect(t, s, DemoCode, other.Token))
		if r.Status != model.RoomAbandoned {
			t.Fatalf("status = %s, want ABANDONED", r.Status)
		}
		late, err := s.Join(DemoCode, "Пізній")
		if err != nil {
			t.Fatal(err)
		}
		r2, _ := s.store.Get(DemoCode)
		if r2 == r || r2.Status != model.RoomLobby || len(r2.Players) != 1 || r2.HostPlayerID != late.ID {
			t.Fatalf("room = %+v; want нова LOBBY з Пізнім-організатором", r2)
		}
	})
}

// Без демо-режиму поведінка не змінюється: кімнат немає, звичайна кімната грає повну стопку.
func TestNoDemoRoom(t *testing.T) {
	s := newTestService()
	if s.store.RoomCount() != 0 {
		t.Fatalf("rooms = %d, want 0", s.store.RoomCount())
	}
	if _, err := s.Preview(DemoCode); err != ErrRoomNotFound {
		t.Fatalf("preview PLAY22: err = %v, want ROOM_NOT_FOUND", err)
	}
	r, _, _ := startedGame(t, s)
	if got := len(state(s, r).Game.Deck); got != 70 {
		t.Fatalf("deckCount = %d, want 70", got)
	}

	// Демо-кімната не скорочує стопку звичайних кімнат.
	if _, err := s.CreateDemo(6); err != nil {
		t.Fatal(err)
	}
	r2, _, _ := startedGame(t, s)
	if got := len(state(s, r2).Game.Deck); got != 70 {
		t.Fatalf("звичайна кімната поруч із демо: deckCount = %d, want 70", got)
	}
}

// Регресія (знайдено E2E, ADR-0009): після відновлення демо-кімнати вкладка гравця попередньої партії
// закривається — нова партія з тим самим кодом не переривається, а нове лобі не змінюється.
func TestDemoRoom_OldPlayerDisconnectAfterRenew(t *testing.T) {
	s := newTestService()
	if _, err := s.CreateDemo(1); err != nil {
		t.Fatal(err)
	}
	oldA, _ := s.Join(DemoCode, "Олег")
	oldB, _ := s.Join(DemoCode, "Ірина")
	subA := mustConnect(t, s, DemoCode, oldA.Token)
	subB := mustConnect(t, s, DemoCode, oldB.Token)
	if err := s.StartGame(DemoCode, oldA.ID); err != nil {
		t.Fatal(err)
	}
	// Стопка з 1 тайла: перший хід завершує партію.
	r, _ := s.store.Get(DemoCode)
	snap := state(s, r)
	active := oldA
	if snap.SeatPlayer[snap.Game.CurrentSeat] == oldB.ID {
		active = oldB
	}
	lp := snap.LegalPlacements[0]
	if err := s.PlaceTile(DemoCode, active.ID, lp.Pos, lp.Rotations[0]); err != nil {
		t.Fatal(err)
	}
	if err := s.SkipMeeple(DemoCode, active.ID); err != nil {
		t.Fatal(err)
	}
	if r.Status != model.RoomFinished {
		t.Fatalf("status = %s, want FINISHED", r.Status)
	}

	// Нова партія в відновленій кімнаті.
	a, _ := s.Join(DemoCode, "Андрій")
	b, _ := s.Join(DemoCode, "Марта")
	s.Disconnect(subA) // стара вкладка закривається в лобі нової кімнати
	r2, _ := s.store.Get(DemoCode)
	if len(r2.Players) != 2 || r2.HostPlayerID != a.ID {
		t.Fatalf("лобі після відключення старого гравця: players = %d, host = %s", len(r2.Players), r2.HostPlayerID)
	}
	if err := s.StartGame(DemoCode, a.ID); err != nil {
		t.Fatal(err)
	}
	s.Disconnect(subB) // і ще одна — під час нової партії
	if r2.Status != model.RoomPlaying {
		t.Fatalf("status = %s, want PLAYING: відключення гравця іншої партії перервало нову", r2.Status)
	}
	_ = b
}

// ADR-0008: розмір стопки демо-кімнати — 1…71 (0 тут не означає «повна стопка», як у game.New).
func TestCreateDemo_DeckSizeBounds(t *testing.T) {
	for _, size := range []int{0, 72} {
		s := newTestService()
		if _, err := s.CreateDemo(size); err != errDemoDeckSize {
			t.Fatalf("size %d: err = %v, want %v", size, err, errDemoDeckSize)
		}
		if s.store.RoomCount() != 0 {
			t.Fatalf("size %d: кімнату створено попри помилку", size)
		}
	}
	if errDemoDeckSize.Error() != "розмір стопки демо-кімнати має бути від 1 до 71" {
		t.Fatalf("текст помилки: %q", errDemoDeckSize)
	}
}
