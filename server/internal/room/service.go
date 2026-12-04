// Package room — кімнати й лобі: створення (US-01), вхід (US-03), живий список гравців (US-04);
// партія: старт (US-05), хід (US-07, US-12, US-14), перервана партія (ABANDONED).
package room

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	mrand "math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/EndlessNN/Webcassonne/server/internal/game"
	"github.com/EndlessNN/Webcassonne/server/internal/model"
	"github.com/EndlessNN/Webcassonne/server/internal/store"
)

// Error — помилка з кодом із docs/api.md §1.
type Error struct {
	Code    string
	Message string
	Field   string // для VALIDATION_ERROR
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

var (
	ErrRoomNotFound   = &Error{Code: "ROOM_NOT_FOUND", Message: "Кімнату не знайдено"}
	ErrRoomFull       = &Error{Code: "ROOM_FULL", Message: "Кімната заповнена (максимум 5 гравців)"}
	ErrGameStarted    = &Error{Code: "GAME_ALREADY_STARTED", Message: "Партія вже почалася"}
	ErrNicknameTaken  = &Error{Code: "NICKNAME_TAKEN", Message: "Цей нікнейм уже зайнятий у кімнаті", Field: "nickname"}
	ErrInvalidToken   = &Error{Code: "INVALID_TOKEN", Message: "Недійсний токен гравця"}
	errEmptyNickname  = &Error{Code: "VALIDATION_ERROR", Message: "Введіть нікнейм", Field: "nickname"}
	errLongNickname   = &Error{Code: "VALIDATION_ERROR", Message: "Нікнейм — від 1 до 20 символів", Field: "nickname"}
	errDemoExists     = errors.New("демо-кімната вже існує")
	errDemoDeckSize   = errors.New("розмір стопки демо-кімнати має бути від 1 до 71")
	codeAlphabet      = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	defaultLeaveGrace = 2 * time.Second
)

// Sub — WebSocket-підписка гравця на знімки кімнати.
type Sub struct {
	RoomCode string
	PlayerID string
	Updates  chan Snapshot // буфер 1: у каналі завжди лише найсвіжіший знімок
	Done     chan struct{} // закривається, коли гравець підключився з іншої вкладки
}

type Service struct {
	// shortcut: один м'ютекс на всі кімнати; якщо кімнат стане тисячі — м'ютекс на кімнату.
	mu    sync.Mutex
	store *store.Memory
	subs  map[string]*Sub // playerID → поточна підписка
	now   func() time.Time
	rng   *mrand.Rand // порядок місць і стопка; використовується лише під s.mu
	// LeaveGrace — скільки чекати повторного підключення, перш ніж прибрати гравця з лобі.
	// Покриває подвійне монтування React StrictMode; AC US-04 дозволяє до 5 с.
	LeaveGrace time.Duration
	// demoDeckSize — розмір стопки демо-кімнати (ADR-0008); 0 — демо-кімнати немає.
	demoDeckSize int
}

// DemoCode — фіксований код демо-кімнати (ADR-0008); проходить формат коду з docs/data-model.md.
const DemoCode = "PLAY22"

func NewService(s *store.Memory) *Service {
	var seed [32]byte
	_, _ = rand.Read(seed[:]) // crypto/rand.Read з Go 1.24 не повертає помилок
	return &Service{store: s, subs: map[string]*Sub{}, now: time.Now, rng: mrand.New(mrand.NewChaCha8(seed)), LeaveGrace: defaultLeaveGrace}
}

// Create створює кімнату з творцем-організатором (US-01).
func (s *Service) Create(nickname string) (*model.Room, *model.Player, error) {
	nickname, err := validateNickname(nickname)
	if err != nil {
		return nil, nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := s.newPlayer(nickname)
	if err != nil {
		return nil, nil, err
	}
	for {
		code, err := randomCode()
		if err != nil {
			return nil, nil, err
		}
		if r := s.newRoom(code, p); s.store.Add(r) {
			return r, p, nil
		}
	}
}

// CreateDemo створює демо-кімнату DemoCode без гравців з короткою стопкою deckSize (1…71, ADR-0008).
// Далі діють звичайні правила: організатор — перший, хто приєднався.
func (s *Service) CreateDemo(deckSize int) (string, error) {
	if deckSize < 1 || deckSize > game.TotalTiles-1 {
		return "", errDemoDeckSize
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.store.Add(s.newRoom(DemoCode, nil)) {
		return "", errDemoExists
	}
	s.demoDeckSize = deckSize
	return DemoCode, nil
}

// newRoom — нова кімната в LOBBY; host — творець-організатор (US-01) або nil для порожньої демо-кімнати.
func (s *Service) newRoom(code string, host *model.Player) *model.Room {
	r := &model.Room{Code: code, Status: model.RoomLobby, CreatedAt: s.now(), Players: []*model.Player{}}
	if host != nil {
		r.HostPlayerID = host.ID
		r.Players = append(r.Players, host)
	}
	return r
}

// isDemo — чи це демо-кімната (лише коли демо-режим увімкнено).
func (s *Service) isDemo(code string) bool { return s.demoDeckSize > 0 && code == DemoCode }

// renewDemo замінює завершену або перервану демо-кімнату новою порожньою з тим самим кодом (ADR-0008).
// Гравці старої партії зберігають останній знімок, але їхні токени до нової кімнати не підходять. Викликати під s.mu.
func (s *Service) renewDemo(code string) {
	if !s.isDemo(code) {
		return
	}
	if r, ok := s.store.Get(code); ok && r.Status != model.RoomFinished && r.Status != model.RoomAbandoned {
		return
	}
	s.store.Delete(code)
	s.store.Add(s.newRoom(code, nil))
}

// Preview повертає кімнату для сторінки запрошення (US-03). Результат лише для читання.
func (s *Service) Preview(code string) (model.Room, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.renewDemo(code)
	r, ok := s.store.Get(code)
	if !ok {
		return model.Room{}, ErrRoomNotFound
	}
	return snapshot(r).Room, nil
}

// Join додає гравця в лобі (US-03).
func (s *Service) Join(code, nickname string) (*model.Player, error) {
	nickname, err := validateNickname(nickname)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	s.renewDemo(code)
	r, ok := s.store.Get(code)
	switch {
	case !ok:
		return nil, ErrRoomNotFound
	case r.Status != model.RoomLobby:
		return nil, ErrGameStarted
	case len(r.Players) >= model.MaxPlayers:
		return nil, ErrRoomFull
	}
	for _, p := range r.Players {
		if strings.EqualFold(p.Nickname, nickname) {
			return nil, ErrNicknameTaken
		}
	}
	p, err := s.newPlayer(nickname)
	if err != nil {
		return nil, err
	}
	r.Players = append(r.Players, p)
	if r.HostPlayerID == "" { // порожня демо-кімната: організатор — перший, хто приєднався (ADR-0008)
		r.HostPlayerID = p.ID
	}
	s.broadcast(r)
	return p, nil
}

// ValidateConnect перевіряє, чи можна підключитися до кімнати з токеном без побічних ефектів.
func (s *Service) ValidateConnect(code, token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	r, ok := s.store.Get(code)
	if !ok {
		return ErrRoomNotFound
	}
	if findByToken(r, token) == nil {
		return ErrInvalidToken
	}
	return nil
}

// Connect реєструє WebSocket-підписку гравця і розсилає свіжий знімок (US-04).
func (s *Service) Connect(code, token string) (*Sub, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	r, ok := s.store.Get(code)
	if !ok {
		return nil, ErrRoomNotFound
	}
	p := findByToken(r, token)
	if p == nil {
		return nil, ErrInvalidToken
	}
	if old := s.subs[p.ID]; old != nil {
		close(old.Done)
	}
	sub := &Sub{RoomCode: code, PlayerID: p.ID, Updates: make(chan Snapshot, 1), Done: make(chan struct{})}
	s.subs[p.ID] = sub
	s.broadcast(r)
	return sub, nil
}

// Disconnect знімає підписку. Якщо гравець не підключився знову за LeaveGrace, у лобі він вибуває,
// а партія в PLAYING переривається (ABANDONED).
func (s *Service) Disconnect(sub *Sub) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.subs[sub.PlayerID] != sub {
		return // підписку вже замінено новою вкладкою
	}
	delete(s.subs, sub.PlayerID)
	if s.LeaveGrace == 0 {
		s.leave(sub.RoomCode, sub.PlayerID)
		return
	}
	time.AfterFunc(s.LeaveGrace, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.subs[sub.PlayerID] == nil {
			s.leave(sub.RoomCode, sub.PlayerID)
		}
	})
}

// leave прибирає гравця з лобі, передає роль організатора, видаляє порожню кімнату.
// Під час партії переводить кімнату в ABANDONED; у кінцевих статусах нічого не змінює. Викликати під s.mu.
func (s *Service) leave(code, playerID string) {
	r, ok := s.store.Get(code)
	if !ok || !slices.ContainsFunc(r.Players, func(p *model.Player) bool { return p.ID == playerID }) {
		return // гравець іншої кімнати з тим самим кодом (відновлена демо-кімната, ADR-0008)
	}
	switch r.Status {
	case model.RoomPlaying:
		r.Status = model.RoomAbandoned
		r.FinishedAt = s.now()
		s.broadcast(r)
		return
	case model.RoomLobby:
	default:
		return
	}
	for i, p := range r.Players {
		if p.ID == playerID {
			r.Players = append(r.Players[:i], r.Players[i+1:]...)
			break
		}
	}
	if len(r.Players) == 0 {
		if s.isDemo(code) { // демо-кімната чекає нового першого гравця (ADR-0008)
			r.HostPlayerID = ""
			return
		}
		s.store.Delete(code)
		return
	}
	if r.HostPlayerID == playerID {
		r.HostPlayerID = r.Players[0].ID // гравці впорядковані за часом входу (П-8)
	}
	s.broadcast(r)
}

// broadcast кладе знімок у канал кожного підключеного гравця кімнати. Викликати під s.mu.
func (s *Service) broadcast(r *model.Room) {
	snap := snapshot(r)
	for _, p := range r.Players {
		sub := s.subs[p.ID]
		if sub == nil {
			continue
		}
		select { // викидаємо застарілий знімок, якщо клієнт ще не встиг його отримати
		case <-sub.Updates:
		default:
		}
		sub.Updates <- snap
	}
}

func (s *Service) newPlayer(nickname string) (*model.Player, error) {
	id, err := uuid4()
	if err != nil {
		return nil, err
	}
	token, err := randomHex(16)
	if err != nil {
		return nil, err
	}
	return &model.Player{ID: id, Nickname: nickname, Token: token, Seat: -1, JoinedAt: s.now()}, nil
}

func validateNickname(n string) (string, error) {
	n = strings.TrimSpace(n)
	switch l := utf8.RuneCountInString(n); {
	case l == 0:
		return "", errEmptyNickname
	case l > model.MaxNicknameLength:
		return "", errLongNickname
	}
	return n, nil
}

func findByToken(r *model.Room, token string) *model.Player {
	for _, p := range r.Players {
		if token != "" && p.Token == token {
			return p
		}
	}
	return nil
}

func randomCode() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = codeAlphabet[int(b[i])%len(codeAlphabet)] // 256 % 32 == 0, тож розподіл рівномірний
	}
	return string(b), nil
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func uuid4() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}
