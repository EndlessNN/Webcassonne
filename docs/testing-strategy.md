# Тестова стратегія Webcassonne

> Стек тестів — [ADR-0006](adr/0006-testing-stack.md), E2E — [ADR-0009](adr/0009-e2e-browser-tests.md). Очікувані значення — з [requirements.md §4](requirements.md#4-критерії-приймання-acceptance-criteria), [api.md](api.md), [tiles.md](tiles.md). Промпт: [prompts/6.1](../prompts/6.1_testing_strategy.md).

## 1. Межі

| Що | Як перевіряємо | Чому |
|---|---|---|
| Правила гри: стикування, допустимі позиції, скидання тайла, стопка | Автотести `game` | Найризикованіша логіка ([discovery.md](discovery.md), принцип 1); чисті функції без мережі |
| Стан кімнати й ходу: старт, черга, фази, помилки, `ABANDONED`, `FINISHED` | Автотести `room` | Тут поєднуються гравці й `game`; порядок перевірок з `api.md` §1 |
| Контракт REST і WebSocket: статуси, коди й тексти помилок, поля `room_state` | Автотести `httpapi` | Клієнт довіряє лише серверу; розбіжність з `api.md` ламає UI |
| Чисті функції клієнта: `nextRotation`, `highlightedCells`, `tileShapes` | Vitest у `web/src/game` | Логіку US-10, US-11 видно без браузера |
| Екрани у двох вікнах браузера: лобі, валідація, буфер обміну (і запасне поле), обертання й клавіша R, помилки розміщення, перетягування поля, синхронізація, кінець партії з банером переможця, «Партію перервано», «Нова кімната», рамка останнього тайла, «До центру», заголовок вкладки, помилки входу | E2E на Playwright у `web/e2e` ([ADR-0009](adr/0009-e2e-browser-tests.md)), у CI — job `e2e` | Зв'язка React ↔ WebSocket ↔ сервер, якої не бачать юніт-тести; повна партія — у демо-кімнаті з короткою стопкою |
| Вигляд поля й тайлів (мури, щити, кольори), випадкові ситуації колоди, два реальні комп'ютери, Windows/macOS | Ручний залишок ([testing-report.md §2.2](testing-report.md#22-лишається-вручну)) | Залежить від очей, колоди або середовища; E2E перевіряє написи й стан, а не малюнок |
| Відновлення після відключення, мобільна верстка, навантаження | Не перевіряємо | Поза MVP (requirements.md §2) |

## 2. Рівні й інструменти

| Рівень | Пакет / тека | Що перевіряє | Інструмент |
|---|---|---|---|
| Модульний | `server/internal/game` | `CheckPlacement`, `LegalPlacements`, `NewDeck`, `New`, `PlaceTile`, `SkipMeeple`, `ValidateCatalog` | `testing`, табличні тести |
| Сервісний | `server/internal/room` | `StartGame`, `PlaceTile`, `SkipMeeple`, `PlaceMeeple`, `Disconnect`, знімок (`Snapshot`) | `testing`, справжні `store.Memory` і `game` |
| Інтеграційний | `server/internal/httpapi` | REST і WS через справжній сервер: розбір повідомлень, `error` лише автору, `room_state` усім, `GET /api/tiles` | `net/http/httptest`, `github.com/coder/websocket` |
| Модульний (клієнт) | `web/src/game` | Обертання, підсвітка, геометрія тайла | Vitest, середовище `node` |
| Наскрізний (E2E) | `web/e2e` | Гравці в окремих контекстах браузера: `lobby.spec.ts` (US-01–US-05, валідація, запасне поле копіювання, 5 гравців і шостий, неіснуюча кімната), `turn.spec.ts` (перший хід: старт, обертання, помилки розміщення, «Без міпла», перетягування), `full-game.spec.ts` (партія в демо-кімнаті до фінальної таблиці, інваріанти без конкретних очок), `edge.spec.ts` (зайнятий нікнейм, почата партія, `ABANDONED`). Відповідність крокам колишнього ручного чекліста — [testing-report.md §2.1](testing-report.md#21-кроки-чекліста--e2e) | Playwright, Chromium; сервер піднімає `webServer` на порту 8091 з `DEMO_ROOM=1`, `DEMO_DECK_SIZE=6` |

**Правило:** логіку правил тестуємо в `game`, а не через WebSocket. `httpapi` перевіряє лише контракт і доставку (по одному сценарію на код помилки, а не всі варіанти стикування).

## 3. Історії → рівні

Стан після аудиту 6.3. Повна таблиця «сценарій → тест» — [testing-report.md §1](testing-report.md#1-покриті-історії-та-сценарії), ручні кроки — там само, §2.

| Історія | Рівень | Автотести | Лише вручну |
|---|---|---|---|
| US-01 | room, httpapi | `TestUS01_CreateRoom`, `TestCreateAndJoin_StatusCodes` | Форма на головній |
| US-02 | — | — | Копіювання, запасне поле |
| US-03 | room, httpapi | `TestUS03_Join`, `TestCreateAndJoin_StatusCodes`, `TestPreview`, `TestSocket_InvalidTokenRejectedBeforeUpgrade` | Сторінка запрошення |
| US-04 | room, httpapi | `TestUS04_*` (зокрема `TestUS04_LeaveGrace`), `TestHostLeavesLobby_*`, `TestLastPlayerLeaves_*`, `TestReconnect_*`, `TestSocket_LobbyUpdates` | Час появи й зникнення в лобі |
| US-05 | game, room, httpapi | `TestUS05_NewGame`, `TestUS05_StartGame`, `TestUS05_TurnOrderIsShuffled`, `TestSocket_US05_*` | Кнопка, підказка, напис для не організатора |
| US-06 | httpapi, web | `TestUS06_TileCatalog`, `TestSocket_US05_StartGame` (`tiles`), `tileShapes.test.ts` | Вигляд поля, мурів і щитів |
| US-07 | game, room, httpapi | `TestUS07_NotYourTurn` (game, room), `TestSocket_US07_US12_GameErrors` | «Ваш хід» / «Хід: …» |
| US-08 | — | — | Перетягування |
| US-09 | game, room | `TestUS09_DrawTile`, `TestUS09_DrawAfterTurn` | Повідомлення про скидання |
| US-10 | web | `rotation.test.ts` | Кнопка, клавіша R |
| US-11 | game, web | `TestUS11_LegalPlacements`, `highlight.test.ts` | Вигляд підсвітки |
| US-12 | game, room, httpapi | `TestUS12_PlaceTile` (game — тест першим; room), `TestUS12_PlaceTileTwoNeighbors`, `TestUS12_PlaceTileRejected`, `TestSocket_US07_US12_GameErrors`, `TestSocket_MessageFormat` | Клік, підказка |
| US-13 | game, room, httpapi, web | `TestUS13_FeatureOf`, `TestUS13_LegalMeepleSegments`, `TestUS13_PlaceMeeple`, `TestUS13_PlaceMeepleRejected` (game — тест першим; room), `TestSocket_US07_US12_GameErrors`, `TestSocket_US15_US21_FullGame` (`NO_MEEPLES_LEFT`), `meeple.test.ts` | Маркери на тайлі, міпл у кольорі гравця |
| US-14 | room, httpapi | `TestUS14_SkipMeeple`, `TestSocket_US15_US21_FullGame` | Кнопка «Без міпла» |
| US-15 | room, httpapi | `TestSocket_US15_US21_FullGame` (однаковий знімок у обох гравців 71 хід), `TestUS15_SnapshotIsIndependentCopy` | ≤ 2 с у двох вікнах |
| US-16 | game, room, httpapi | `TestUS09_DrawTile` (50 → 49), `TestUS14_SkipMeeple`, `TestSocket_US15_US21_FullGame` (`deckCount`, `meeplesInSupply`) | Лічильники на екрані |
| US-21, US-22, US-23, `FINISHED` | game, room, httpapi | `TestUS21_FinalIncompleteFeatures`, `TestUS22_FinalFields`, `TestUS23_FinalTable` (game — тест першим), `TestUS21_EndOfDeck` (game, room), `TestSocket_US15_US21_FullGame` | «Партію завершено» і фінальна таблиця в демо-кімнаті з короткою стопкою |
| Демо-кімната, `.env` (ADR-0008) | room, cmd/server | `TestDemoRoom`, `TestDemoRoom_LifecycleEdges`, `TestNoDemoRoom`, `TestNew_DeckSize` (game), `TestDemoConfig`, `TestParseEnv`, `TestLoadEnvFile` | Прогін з чистого клону за README |
| `ABANDONED` | room, httpapi | `TestAbandoned_DisconnectDuringGame`, `TestUS04_LeaveGrace`, `TestSocket_Abandoned` | «Партію перервано» |
| US-18, US-19 | game, room | `TestUS18_FeatureCompleteAndSize`, `TestUS18_MonasteryComplete`, `TestUS18_US19_ScoreCompleted` (усі 11 сценаріїв US-18 і 3 US-19; тест першим), `TestUS18_US20_ScoreThroughService` | Очки й повернення міпла в двох вікнах |
| US-20 | game, room, httpapi | `TestUS20_Score`, `TestUS20_ScoreAtStart`, `TestUS20_ScoreInRoomView`, `TestSocket_US15_US21_FullGame` (рахунок не спадає, однаковий у обох) | Табло «Очки» |
| US-21…US-23 | game | Наступний інкремент, **тести першими** (AGENTS.md §6); `FinalScores` поки з очок під час гри (`TestFinalScores`) | — |

## 4. Організація

| Що | Правило |
|---|---|
| Файли | Go: `*_test.go` у тому ж пакеті, поруч з кодом (`game/placement_test.go`). Web: `web/src/**/*.test.ts` поруч з функцією (`game/rotation.test.ts`) |
| Імена | `TestUSxx_<Що>` (`TestUS12_PlaceTile`); підтести — назва Gherkin-сценарію українською (`"клітинка без сусідів"`). Негативні випадки з `api.md` без сценарію в AC — назва з кодом помилки |
| Хелпери | У `helpers_test.go` свого пакета (`newTestService`, `newTestServer`, `newTestGame`); між пакетами не діляться |
| Vitest | Імпорт `describe`/`it`/`expect` явно з `'vitest'` (без глобалів: `tsconfig.app.json` має `types: ["vite/client"]`) |

## 5. Тестові дані та ізоляція

| Правило | Як у нашому коді |
|---|---|
| Свій стан у кожному тесті | Кожен тест створює `store.NewMemory()`, `room.NewService`, `httptest.NewServer` з `t.Cleanup(srv.Close)`; глобальних змінних у тестах немає |
| Без очікування виходу з лобі | `LeaveGrace = 0` (`newTestService`, `newTestServer`); сам таймер перевіряє `TestUS04_LeaveGrace` з паузою 50 мс і `select` з `time.After` |
| Випадковість | `game` отримує `*rand.Rand` параметром — у тестах `rand.New(rand.NewPCG(1, 2))`; у `room` — поле `rng` (тести в тому ж пакеті). Перевіряємо властивості: місця — перестановка 0…n−1, кольори унікальні за П-9, у стопці 71 тайл з кількостями з `tiles.md`; не конкретний порядок |
| Поле під сценарій | `model.Game` будується хелпером з типів `tiles.md` (стартовий D у (0, 0) + потрібні тайли й `Deck`), а не проходом через випадкову стопку |
| Без зависань | Без `time.Sleep`. Канали — `select` з `time.After`; WebSocket — `context.WithTimeout` (як у `TestSocket_LobbyUpdates`) |
| Джерело очікувань | Літерали з AC, `api.md`, `tiles.md` з коментарем «звідки»; не з виводу програми і не тією ж функцією (`edgeTypes` не рахує очікуване для `CheckPlacement`) |

## 6. Запуск

| Команда | Що робить |
|---|---|
| `npm test` (з кореня) | Go-тести + Vitest, ненульовий код при будь-якому падінні |
| `npm run test:go` / `go -C server test ./...` | Лише Go |
| `npm run test:web` / `npm --prefix web test` | Лише Vitest |
| `npm run test:e2e` | E2E у браузері (не входить у `npm test`). Перший раз — `npx --prefix web playwright install chromium`; на NixOS — `E2E_CHROMIUM_PATH` (ADR-0009). Прогін ≈ 19 с, 10 тестів. У CI — job `e2e` у `.github/workflows/ci.yml` |
| `go -C server test -race ./...` | Гонки даних. Linux/macOS; на Windows без gcc — без `-race` (prompts/5.2). Незалежність знімка від стану кімнати `-race` сам не ловить (мутація без `cloneGame` проходила) — її перевіряє `TestUS15_SnapshotIsIndependentCopy` |
| `go -C server test -cover ./...` | Орієнтир, не ціль. Зараз (після аудиту 6.3): `game` 77.8 %, `room` 86.1 %, `httpapi` 90.5 % |

### CI (GitHub Actions)

`.github/workflows/ci.yml` запускає на кожен push і pull request у `main` ті самі команди, що й таблиця вище (AGENTS.md §5). Версія Go — з `server/go.mod`, Node — з `engines` у `web/package.json`; секретів немає, `permissions: contents: read`.

| Job | ОС | Що перевіряє |
|---|---|---|
| `go` | ubuntu-latest | `go -C server vet ./...`, `gofmt -l server` (непорожній вивід — падіння), `go -C server test -race ./...` |
| `go-windows` | windows-latest | `go -C server test ./...` без `-race` (на Windows без gcc): проєкт збирається й проходить тести не лише на Linux |
| `web` | ubuntu-latest | `npm --prefix web ci`, `lint`, Vitest, `build` (з `tsc`) |
| `smoke` | ubuntu-latest, після `go` і `web` | Кроки README з чистого клону: `cp .env.example .env`, `npm run setup`, `npm start` у фоні; чекає `/api/health` до 60 с, перевіряє, що `/` віддає `index.html`, а `GET /api/rooms/PLAY22` — демо-кімнату в `LOBBY` |
| `e2e` | ubuntu-latest, після `web` | `npx --prefix web playwright install --with-deps chromium`, `npm run test:e2e` (сервер на :8091 піднімає Playwright); при падінні — артефакт `playwright-report` |

Бейдж статусу — перший рядок README під назвою. Локально workflow не запускається: справжня перевірка — запуск на GitHub.

## 7. Контроль якості тестів: «зламай код навмисно»

| Крок | Як |
|---|---|
| Що ламаємо | Умову, від якої залежить сценарій: дзеркальні точки в `sidesMatch` (`2-k` → `k`), `neighbors == 0` у `CheckPlacement`, `seat != g.CurrentSeat` у `PlaceTile`, `len(r.Players) < model.MinPlayers` у `StartGame`, `g.Discarded` у `draw`, фільтр за `rotation` у `highlightedCells` |
| Як | Одна мутація за раз (`==` → `!=`, `<` → `<=`, прибрати перевірку) → `npm run test:go` або `test:web` → записати, який тест упав |
| Повернення | `git checkout -- <файл>`; після всіх мутацій `git diff` коду продукту порожній |
| Якщо не впав жоден тест | Тест слабкий: посилити й повторити мутацію. Журнал — `testing-report.md` → «Журнал: зламай код навмисно» |
