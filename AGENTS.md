# AGENTS.md — інструкції для ШІ-асистентів

Робоча угода для всіх ШІ-агентів (Claude, Gemini, Codex, Copilot тощо) у репозиторії **Webcassonne**. `CLAUDE.md` і `GEMINI.md` лише імпортують цей файл; усі правила пишемо тут.

---

## 1. Суть проєкту

- **Що це:** вебзастосунок, що емулює базову настільну гру «Carcassonne» з онлайн-мультиплеєром у браузері та автоматичним підрахунком очок.
- **Для кого:** «Організатор віддаленого вечора» — збирає друзів з різних міст на партію під голосовий дзвінок, правила знає сам. Продукт не навчає правилам.
- **Цикл:** створити кімнату → запросити за посиланням → почати партію → ходи (тайл → міпл) → автоматичний підрахунок → фінальна таблиця.
- **Контекст:** навчальний проєкт, 3 людини, один семестр. Наприкінці — живе демо повної партії 2–5 гравців.
- **Стан:** фінальний MVP: реалізовано всі історії MVP US-01–US-16 і US-18–US-23 (US-17 відкладено): лобі, хід з міплами, очки під час гри з поверненням міплів, фінальний підрахунок незавершених об'єктів і полів, фінальна таблиця, перервана партія (`ABANDONED`); полірування екрана партії (зміна `polish-final-ui`: банер переможця, рамка останнього тайла, підказка про очки з `game.lastTurnScores`, «До центру», заголовок вкладки). CI — `.github/workflows/ci.yml`. Демо-кімната `PLAY22` з короткою стопкою вмикається `DEMO_ROOM=1` ([ADR-0008](docs/adr/0008-demo-room.md)); сервер сам читає `.env`. Сховище — пам'ять процесу, перезапуск сервера видаляє кімнати.

---

## 2. Джерела правди

Перед кодом читай відповідний документ. Якщо документа немає або він суперечить запиту — зупинись і спитай.

| Що | Де |
|---|---|
| Персони, межі MVP, ризики, ранні дослідження | [`docs/discovery.md`](docs/discovery.md) |
| Історії US-01…US-23 і критерії приймання (Gherkin) | [`docs/requirements.md`](docs/requirements.md) |
| Сутності, життєві цикли, заборони, припущення | [`docs/technical-analysis.md`](docs/technical-analysis.md) |
| Архітектурні рішення | [`docs/adr/`](docs/adr/) |
| Модель даних (поля, ключі, унікальність) | [`docs/data-model.md`](docs/data-model.md) |
| REST, WebSocket, коди помилок | [`docs/api.md`](docs/api.md) |
| Каталог 72 тайлів | [`docs/tiles.md`](docs/tiles.md) (звірено з фізичною копією), превʼю — `docs/tiles-preview.html` |

Критерії приймання — специфікація поведінки: один Gherkin-сценарій = щонайменше один тест.

### Процес: зміни OpenSpec

Роботу плануємо й здаємо як зміни OpenSpec у [`openspec/`](openspec/) (CLI `openspec`, `npm i -g @fission-ai/openspec`; рішення — [ADR-0007](docs/adr/0007-openspec-workflow.md), статус «запропоновано»). Скіли або slash-команди:

1. `/opsx:propose` — створити зміну (proposal, specs, design, tasks); вимоги беруться з `docs/requirements.md`, а не вигадуються.
2. `/opsx:apply` — реалізувати tasks; задачу відмічати лише після її перевірки.
3. `/opsx:archive` — після рев'ю злити specs зміни в [`openspec/specs/`](openspec/specs/) — поточну поведінку системи.

Antigravity: `/opsx-propose`, `/opsx-apply`, `/opsx-archive`.

---

## 3. Стек

- **Бекенд:** Go 1.26, `net/http` (`http.ServeMux`). WebSocket — `github.com/coder/websocket`, додається з US-04.
- **Фронтенд:** React 19 + TypeScript (strict) + Vite, лінтер oxlint. Поле — SVG без бібліотек.
- **Сховище:** пам'ять процесу (`server/internal/store`), бази даних немає ([ADR-0004](docs/adr/0004-in-memory-storage.md)).
- **Тести:** `go test` (табличні тести) для `game`, `room`, `httpapi`; Vitest (середовище `node`) для чистих функцій `web/src/game`; `npm test` з кореня запускає обидва ([ADR-0006](docs/adr/0006-testing-stack.md)). E2E у браузері — Playwright (лише Chromium) у `web/e2e`, окрема команда `npm run test:e2e`, у `npm test` не входить ([ADR-0009](docs/adr/0009-e2e-browser-tests.md)). Що й на якому рівні тестуємо — [`docs/testing-strategy.md`](docs/testing-strategy.md); тести з критеріїв приймання пишемо за скілом [`.claude/skills/tests-from-ac`](.claude/skills/tests-from-ac/SKILL.md) (матриця, тести, «зламай код навмисно»); результати — [`docs/testing-report.md`](docs/testing-report.md).

Нова технологія або бібліотека (БД, router, state-менеджер, UI-кіт, Socket.IO, веб-фреймворк) — рішення команди через новий ADR. Пропонуй, не впроваджуй.

---

## 4. Структура

```text
docs/                    документація і контракти (див. §2)
prompts/                 промпти етапів курсу
server/                  Go-модуль github.com/EndlessNN/Webcassonne/server
  cmd/server/            main: .env (envfile.go), демо-кімната (demo.go), роутер, роздача web/dist;
                         PORT (8090), WEB_DIR (../web/dist), DEMO_ROOM, DEMO_DECK_SIZE — див. .env.example
  internal/httpapi/      REST/WS-обробники, єдиний формат помилок (errors.go)
  internal/model/        структури з docs/data-model.md, без логіки
  internal/store/        сховище кімнат у пам'яті
  internal/room/         кімнати й лобі: створення, вхід, підписки на знімки, демо-кімната; партія: старт, дії ходу,
                         FINISHED, ABANDONED (game.go)
  internal/game/         чисті правила: каталог тайлів (catalog.go = docs/tiles.md), стикування, допустимі позиції,
                         стопка (зокрема коротка), хід, об'єкти (feature.go), міпли, підрахунок (scoring.go, score.go)
web/                     React + TS + Vite
  src/api/               types.ts (дзеркало docs/api.md), client.ts
  src/App.tsx            вибір екрана: головна, запрошення /r/{code}, лобі
  src/pages/             Home (US-01), Invite (US-03), Lobby (US-02, US-04, US-05), NicknameForm,
                         Game (екран партії), Board (SVG-поле, US-08), TileShape (схематичний тайл)
  src/game/              чисті функції клієнта без React: обертання, підсвітка, геометрія тайла, тексти екрана партії (screen.ts)
  e2e/                   E2E на Playwright: два гравці в окремих контекстах браузера (ADR-0009);
                         playwright.config.ts піднімає сервер на :8091 з демо-кімнатою
```

Залежності лише в один бік: `httpapi` → `room` → `game` → `model`. `store` знає лише `model`. `game` не знає про мережу, кімнати й сховище.

---

## 5. Команди

```bash
# Запуск усього (з кореня): .env з шаблону, залежності й збірка UI, сервер на http://localhost:8090
cp .env.example .env                # Windows PowerShell: Copy-Item .env.example .env
npm run setup                       # = npm --prefix web ci && npm --prefix web run build
npm start                           # = go -C server run ./cmd/server

# Dev-режим UI з гарячим перезавантаженням (другий термінал; /api проксіюється на :8090)
npm --prefix web run dev            # http://localhost:5173

# Тести (з кореня; перед першим запуском — npm run setup)
npm test                            # усі: Go + Vitest
npm run test:go                     # = go -C server test ./...
npm run test:web                    # = npm --prefix web test (Vitest)
go -C server test -race ./...       # гонки даних (потрібен gcc)
go -C server test -cover ./...      # покриття — орієнтир
npm run test:e2e                    # E2E у браузері (Playwright, Chromium); не входить у npm test
                                    # перший раз: npx --prefix web playwright install chromium
                                    # NixOS: E2E_CHROMIUM_PATH=<шлях до chromium з nixpkgs> (ADR-0009)
                                    # у CI (.github/workflows/ci.yml): jobs go, go-windows, web, smoke, e2e

# Перевірки
go -C server vet ./...
gofmt -l server                     # має нічого не вивести
npm --prefix web run lint
npm --prefix web run build          # включає tsc
```

`go test -race` потребує cgo (gcc). На Windows без gcc запускай без `-race`.

Перед тим як сказати «готово», запусти перевірки зміненої частини і чесно повідом результат.

---

## 6. Правила кодогенерації

### Загальні
- Ідентифікатори й коміти — англійською. Коментарі, документація й тексти UI — українською.
- Терміни глосарію, без синонімів:

  | Українською | У коді |
  |---|---|
  | тайл / тип тайла / стопка | `PlacedTile` / `TileType` / `Deck` |
  | міпл | `Meeple` |
  | дорога / місто / щит / монастир / поле | `Road` / `City` / `Pennant` / `Monastery` / `Field` |
  | об'єкт / сегмент | `Feature` / `Segment` |
  | кімната / організатор / гравець | `Room` / `Host` / `Player` |
  | хід / фаза / обертання | `Turn` / `Phase` / `Rotation` |

- Одна задача = одна історія `US-XX`. Згадуй її в назві тесту й коміті (`feat(US-03): join room by link`).
- Найменша зміна, що закриває історію. Не рефактори сусідній код без прохання.

### Сервер (Go)
- **Сервер — єдине джерело правди.** Валідує кожну дію, рахує очки, розсилає `room_state`.
- Помилки — лише через `writeError` у форматі `docs/api.md` §1 і лише з кодами з таблиці там.
- `internal/game`: чисті детерміновані функції без I/O, `time.Now()` і глобального `rand` (генератор передається параметром).
- Для US-12, US-13, US-18, US-21, US-22 — **тест першим**, числа з Gherkin-сценаріїв.
- Стан кімнати змінюється лише під її м'ютексом або в одній горутині кімнати.
- Помилки повертай як `error`; `panic` у бізнес-логіці заборонено.

### Клієнт (React/TS)
- Без `any`. Типи в `src/api/types.ts` збігаються з `docs/api.md` поле в поле.
- Клієнт не вирішує, чи хід допустимий, і не рахує очки: бере `legalPlacements`, `legalMeepleSegments`, `score`, `finalScores` із сервера.
- UI показує `error.message`, а поведінку обирає за `error.code`.

### Зміна контракту
Порядок: `docs/api.md` або `docs/data-model.md` → `server/` → `web/src/api/types.ts`. Усе в одному коміті.

---

## 7. Інженерні заборони

- **Не вигадуй поля, повідомлення, ендпоінти й коди помилок.** Перевіряй `docs/api.md` і `docs/data-model.md`. Немає в контракті — запропонуй зміну документа й чекай згоди.
- **Не вигадуй правила гри й очікувані очки.** Джерело — `docs/requirements.md` §4. Неоднозначно — спитай.
- **Не вигадуй склад тайлів.** Лише з `docs/tiles.md`; поки його немає — зупинись.
- **Не змінюй очікувані значення в тестах, щоб тест пройшов.** І не видаляй, не пропускай (`t.Skip`, `.skip`) і не коментуй тести.
- **Не виходь за межі MVP:** без акаунтів, БД, відновлення після відключення, оновлення сторінки, чату, ботів, доповнень, рейтингу, таймерів, мобільної верстки, довідки з правил.
- **Не відправляй клієнтам** токени інших гравців і порядок стопки.
- **Не додавай залежності** (Go-модулі, npm-пакети) без погодження.
- **Не редагуй** `docs/discovery.md` (дослідницькі розділи), `docs/requirements.md`, `docs/adr/` і `prompts/` без прямого прохання. Нове рішення — новий ADR, а не правка старого.
- **Не роби коміт і push без прохання**, не роби `push --force`, не переписуй історію.

---

## 8. Definition of Done для історії

1. Усі Gherkin-сценарії історії покриті тестами або перевірені вручну (вкажи як).
2. `go test`, `go vet`, `gofmt -l`, `npm run lint`, `npm run build` проходять.
3. `docs/api.md` і `docs/data-model.md` відповідають коду; позначка ⏳ у `api.md` змінена на ✅.
4. Звіт чесний: що зроблено, що не перевірено, що падає.

---

## 9. Код-рев'ю

Під час рев'ю Pull Request дотримуйся правил з [`.github/copilot-instructions.md`](.github/copilot-instructions.md).
