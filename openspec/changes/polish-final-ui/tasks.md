# Tasks

## 1. Контракт: docs/api.md → сервер → types.ts (один коміт)

- [x] 1.1 `docs/api.md` §3: у прикладі й таблиці полів `room_state` додати `game.lastTurnScores` (US-20, правило з design D2), гарантію порядку `game.tiles` за ходами (US-15, D1) і уточнити «Чого в знімку немає»; перевірити, що формат прикладу збігається з D2, а позначка — ✅ лише після 1.4
- [x] 1.2 Тест першим (`server/internal/room/game_test.go`): `TestUS20_LastTurnScores` — на старті `[]`; після `place_meeple` на місто, що завершується (сценарій `TestUS18_US20_ScoreThroughService`), `[{active, CITY, 4}]`; після `place_tile` наступного гравця — те саме; після ходу через `skip_meeple` без очок — `[]`; у `FINISHED` (сценарій `TestUS21_EndOfDeck`) — `[]`. Показати червоний вивід `go -C server test ./internal/room/ -run US20_LastTurnScores`
- [x] 1.3 Тест першим (`server/internal/httpapi/game_test.go`): `toGameView` повертає `tiles` у порядку `TurnNumber` для знімка з тайлами, де порядок ходів ≠ порядок (y, x), а `lastTurnScores` серіалізується як `[]`, а не `null`, і з полями `playerId`, `category`, `points`. Показати червоний вивід
- [x] 1.4 Сервер: `game.LastTurnScores(g)` (чиста функція), `Snapshot.LastTurnScores` у `room.snapshot` лише для `PLAYING`, `scoreAwardView` і сортування `tiles` за `TurnNumber` у `httpapi.toGameView`; перевірити: тести з 1.2 і 1.3 зелені, `go -C server test ./...`, `go -C server vet ./...`, `gofmt -l server` порожній
- [x] 1.5 `web/src/api/types.ts`: `ScoreAward` і `GameView.lastTurnScores` поле в поле з `docs/api.md`; перевірити `npm --prefix web run build` (tsc)

## 2. Чисті функції клієнта (web/src/game, Vitest)

- [x] 2.1 `web/src/game/screen.ts` + `screen.test.ts`: `lastTile` (1 тайл → `null`, кілька → останній) і `tabTitle` (свій хід у `PLAYING` → «Ваш хід — Webcassonne», чужий хід, `FINISHED`, `ABANDONED` → «Webcassonne»); перевірити `npm --prefix web test`
- [x] 2.2 `scoreHintLines`: «+4 Олег — місто»; нічия на дорозі з 3 тайлів → «+3 Олег — дорога», «+3 Ірина — дорога» у порядку сервера; `[]` → `[]`; усі чотири категорії українською; перевірити Vitest з очікуваннями-літералами
- [x] 2.3 `winnerNames` і `winnerBanner`: AC US-23 «Перемога одного гравця» (78/65/59 → «Переможець: Олег») і «Нічия» (70/70/60 → «Переможці: Олег, Ірина»); перевірити Vitest

## 3. Компоненти, favicon і CSS

- [x] 3.1 `Board.tsx`: рамка навколо `lastTile` (`data-testid="last-tile"`, `pointer-events: none`) і кнопка «До центру», що повертає центр до стартового тайла (D6); перевірити `npm --prefix web run lint` і `build`
- [x] 3.2 `Game.tsx`: підказка про очки з ключем `turnNumber` і таймером 5 с у компоненті (D3), лише в `PLAYING`; заголовок вкладки через `tabTitle` (D7); перевірити lint і build
- [x] 3.3 `Game.tsx`: банер «Партію завершено» + «Переможець: …»/«Переможці: …», фінальна таблиця одразу під банером з 🏆, «Нова кімната» → `/`; банер «Партію перервано» + «Нова кімната» для `ABANDONED` (D5); перевірити lint і build
- [x] 3.4 `web/e2e/full-game.spec.ts`: локатор табло `getByRole('table').filter({ hasText: 'Міпли' })` замість `.first()` без зміни очікувань (D5); перевірити `npm run test:e2e` — усі наявні E2E зелені
- [x] 3.5 `web/public/favicon.svg` і `<link rel="icon">` у `web/index.html`; перевірити, що `web/dist/favicon.svg` є після `npm --prefix web run build`, а `curl -sI http://localhost:8090/favicon.svg` дає `200` і `image/svg+xml`
- [x] 3.6 `web/src/index.css`: CSS-змінні, світла й темна теми через `prefers-color-scheme`, банери, підказка, табло (`tabular-nums`), кнопки, без мобільної верстки (D8); перевірити lint і build
- [x] 3.7 `web/src/App.tsx`: «Сервер недоступний» радить `npm start`, як README; перевірити build

## 4. Інтеграційна перевірка

- [x] 4.1 Повний набір: `go -C server vet ./...`, `go -C server test -race ./...`, `gofmt -l server`, `npm --prefix web test`, `npm --prefix web run lint`, `npm --prefix web run build`, `npm run test:e2e` — з виводом у звіті
- [ ] 4.2 Ручна перевірка в двох вікнах з демо-кімнатою `PLAY22` (робить команда, 7.1 промпт 4): рамка останнього тайла в обох вікнах, підказка «+N <нікнейм> — <тип>» один раз і зникає, «До центру», заголовок вкладки у фоновій вкладці, банер переможця і фінальна таблиця, «Партію перервано», «Нова кімната», favicon, світла й темна теми

## Workflow follow-up

- Після рев'ю й ручної перевірки — `/opsx:archive polish-final-ui` (7.1 промпт 4, крок Б): `game-screen` стане новою capability, вимога «Нарахування останнього ходу» додасться до `openspec/specs/feature-scoring/spec.md`.
