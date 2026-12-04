# Tasks

## 1. Об'єкти в `game` (тест першим)

- [x] 1.1 Написати табличні тести `featureOf` у `server/internal/game/feature_test.go`: місто через два тайли, дорога з поворотом (J/K), поле, розділене дорогою (два об'єкти), два окремі міста типу H, монастир сам по собі, сусід з обертанням 90/180/270. Перевірка: тести компілюються й падають до реалізації (`go -C server test ./internal/game`)
- [x] 1.2 Реалізувати `featureOf(tiles, pos, seg)` обходом через точки країв (design.md, рішення 1), перевикориставши `edgePoints`, `sideOffset` і правило дзеркальних точок з `edges.go`. Перевірка: тести 1.1 проходять

## 2. Допустимі сегменти й розміщення міпла в `game` (тест першим)

- [x] 2.1 Написати тести `LegalMeepleSegments` за сценаріями spec «Допустимі сегменти для міпла»: вільні об'єкти кожного типу, місто з'єдналося з містом з міплом Олега, 0 вільних міплів → `[]`, фаза `PLACE_TILE` → `[]`. Перевірка: тести падають до реалізації
- [x] 2.2 Реалізувати `LegalMeepleSegments(g, playerID)` (design.md, рішення 2). Перевірка: тести 2.1 проходять
- [x] 2.3 Написати тести `PlaceMeeple` за сценаріями spec «Розміщення міпла» і «Відхилення place_meeple»: 7 → 6 міплів і хід переходить далі, роль = тип сегмента, другий міпл → `ErrNotYourTurn`, 0 міплів → `ErrNoMeeplesLeft` раніше за `ErrIllegalMeeple`, сегмент не зі списку → `ErrIllegalMeeple`, `PLACE_TILE` → `ErrWrongPhase`, стан після відмови не змінюється, міпл на останньому тайлі стопки завершує партію. Перевірка: тести падають до реалізації
- [x] 2.4 Винести завершення ходу з `SkipMeeple` у спільну функцію й реалізувати `PlaceMeeple` з порядком перевірок з design.md, рішення 3; додати `ErrNoMeeplesLeft`, `ErrIllegalMeeple`. Перевірка: тести 2.3 і всі наявні тести `SkipMeeple` проходять (`go -C server test ./internal/game`)

## 3. Кімната й контракт

- [x] 3.1 Додати в `docs/api.md` §1 рядок `NO_MEEPLES_LEFT` — «Немає вільних міплів»; прибрати shortcut до US-13 у §1 і в описі `legalMeepleSegments`; змінити ⏳ на ✅ для US-13 у заголовку каналу кімнати. Перевірка: `grep -n "Shortcut до US-13" docs/api.md` нічого не знаходить
- [x] 3.2 `room`: `PlaceMeeple` викликає `game.PlaceMeeple` під м'ютексом і мапить помилки (`ErrNoMeeplesLeft` → `NO_MEEPLES_LEFT` з текстом з api.md, `ErrIllegalMeeple` → `ILLEGAL_MEEPLE`); `Snapshot` отримує `LegalMeepleSegments`. Замінити shortcut-тест `TestUS13_PlaceMeepleRejectedUntilImplemented` тестами `TestUS13_*` за сценаріями spec (поведінка змінюється за рішенням історії, а не щоб тест пройшов). Перевірка: `go -C server test ./internal/room` проходить
- [x] 3.3 `httpapi`: віддавати `snap.LegalMeepleSegments` (завжди `[]`, а не `null`), оновити shortcut-перевірки в `httpapi/game_test.go`; додати по одному WS-сценарію на `NO_MEEPLES_LEFT` і `ILLEGAL_MEEPLE` (помилка лише автору) і на успішний `place_meeple` (`room_state` усім з міплом). Перевірка: `go -C server test ./internal/httpapi` проходить

## 4. Клієнт

- [x] 4.1 Додати чисту функцію вибору маркерів у `web/src/game` (лише активному гравцю, лише у `PLACE_MEEPLE`, лише сегменти з `legalMeepleSegments`) з Vitest-тестом, як `highlightedCells`. Перевірка: `npm --prefix web test` проходить
- [x] 4.2 `Game`: запам'ятовувати координати свого `place_tile` після `room_state` з фазою `PLACE_MEEPLE`; `Board`: малювати клікабельні маркери на `segmentAnchor` і надсилати `place_meeple`. Кнопка «Без міпла» лишається. Перевірка: `npm --prefix web run lint` і `npm --prefix web run build` проходять

## 5. Інтеграційна перевірка

- [x] 5.1 Ручний smoke у двох вікнах браузера: міпл на дорогу, місто, монастир, поле; зайняте місто не пропонується; у другого гравця маркерів немає; з 0 міплів лишається лише «Без міпла». Записати результат у `docs/testing-report.md` і рядок US-13 у `docs/testing-strategy.md` §3
  - *Закрито рішенням команди 2026-12-04: покрито автотестами, вручну не перевірялось.* Правила — `TestUS13_FeatureOf`, `TestUS13_LegalMeepleSegments`, `TestUS13_PlaceMeeple`, `TestUS13_PlaceMeepleRejected` (game, room), `meeple.test.ts`; у браузері — `web/e2e/full-game.spec.ts` (міпли на маркери, у другого гравця маркерів немає), `turn.spec.ts` («Без міпла»). Вигляд міплів на полі й конкретні типи об'єктів (залежать від колоди) очима не перевірені.
- [x] 5.2 Повний прогін: `npm test`, `go -C server vet ./...`, `gofmt -l server` (порожньо), `npm --prefix web run lint`, `npm --prefix web run build`. Перевірка: усе зелене

## Workflow follow-up

- Після рев'ю PR — `/opsx:archive add-meeple-placement`, щоб spec `meeple-placement` потрапила в `openspec/specs/`.
- Оновити рядок «Стан» в `AGENTS.md` §1: US-13 реалізовано.
