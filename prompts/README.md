# Промпти курсу

Промпти, якими команда отримувала артефакти й код Webcassonne на кожній практиці курсу. Номер файлу — номер практики і кроку. Кожен файл містить фінальну версію промпту (а для етапів 5–7 — послідовність промптів для Claude Code) і пояснення, чому він саме такий.

| Файл | Етап курсу | Що отримали | Де результат |
|---|---|---|---|
| [2.1_audience_analysis.md](2.1_audience_analysis.md) | 2. Дослідження | Чотири кандидатні профілі, вибір профілю для MVP, анти-персона | [docs/discovery.md](../docs/discovery.md#цільовий-користувач) |
| [2.2_vpc.md](2.2_vpc.md) | 2. Дослідження | Value Proposition Canvas: jobs, pains, gains для кожного профілю | [docs/discovery.md](../docs/discovery.md#ціннісна-пропозиція) |
| [2.3_critical_analysis.md](2.3_critical_analysis.md) | 2. Дослідження | Критичне рев'ю ідеї: неузгодженості, ризики, свідомо не розглянуті питання | [docs/discovery.md](../docs/discovery.md#аналіз-ризиків-та-план-виправлень) |
| [3.1_user_journey.md](3.1_user_journey.md) | 3. Вимоги | Головний шлях користувача (happy path) | [docs/requirements.md](../docs/requirements.md) §1 |
| [3.2_story_drafts.md](3.2_story_drafts.md) | 3. Вимоги | Пул драфтів користувацьких історій | [docs/requirements.md](../docs/requirements.md) §2–3 |
| [3.3_story_mapping_scope.md](3.3_story_mapping_scope.md) | 3. Вимоги | Карта історій, межа MVP / Post / Won't | [docs/requirements.md](../docs/requirements.md) §2 |
| [3.4_story_refinement_decomposition.md](3.4_story_refinement_decomposition.md) | 3. Вимоги | Історії MVP за INVEST, декомпозиція, фінальний список US-01…US-23 | [docs/requirements.md](../docs/requirements.md) §3 |
| [3.5_acceptance_criteria.md](3.5_acceptance_criteria.md) | 3. Вимоги | Критерії приймання в Gherkin | [docs/requirements.md](../docs/requirements.md) §4 |
| [4.1_requirements_digest.md](4.1_requirements_digest.md) | 4. Проєктування | Сутності, життєві цикли, заборони, припущення, прогалини | [docs/technical-analysis.md](../docs/technical-analysis.md) |
| [4.2_adr_generation.md](4.2_adr_generation.md) | 4. Проєктування | Архітектурні рішення: структура, UI, бекенд, сховище, ідентифікація | [docs/adr/0001…0005](../docs/adr/) |
| [4.3_technical_contracts.md](4.3_technical_contracts.md) | 4. Проєктування | Модель даних, REST і WebSocket, коди помилок | [docs/data-model.md](../docs/data-model.md), [docs/api.md](../docs/api.md) |
| [4.4_scaffolding_skeleton.md](4.4_scaffolding_skeleton.md) | 4. Проєктування | Walking skeleton (health check, роздача UI) та інструкції для ШІ | [server/](../server/), [web/](../web/), [AGENTS.md](../AGENTS.md) |
| [5.1_code_generation.md](5.1_code_generation.md) | 5. Реалізація | Лобі: створення кімнати, запрошення, вхід, живий список гравців (US-01–US-04) | `server/internal/room`, `server/internal/httpapi`, `web/src/pages` |
| [5.2_fixing_and_refactoring.md](5.2_fixing_and_refactoring.md) | 5. Реалізація | Виправлення реальних помилок після 5.1 (CRLF і gofmt, узгодження з контрактом) | Коміти практики 5 |
| [5.3_ai_code_review.md](5.3_ai_code_review.md) | 5. Реалізація | AI-рев'ю Pull Request у GitHub Copilot | [.github/copilot-instructions.md](../.github/copilot-instructions.md) |
| [6.0_mvp_increment.md](6.0_mvp_increment.md) | 6. Інкремент і тестування | Хід без міплів (US-05–US-12, US-14–US-16), каталог 72 тайлів | `server/internal/game`, [docs/tiles.md](../docs/tiles.md), `web/src/pages/Game.tsx`, `Board.tsx` |
| [6.1_testing_strategy.md](6.1_testing_strategy.md) | 6. Інкремент і тестування | Тестова стратегія і стек тестів | [docs/testing-strategy.md](../docs/testing-strategy.md), [ADR-0006](../docs/adr/0006-testing-stack.md) |
| [6.2_test_generation.md](6.2_test_generation.md) | 6. Інкремент і тестування | Тести з критеріїв приймання (Go і Vitest), прийом «зламай код навмисно» | [.claude/skills/tests-from-ac](../.claude/skills/tests-from-ac/SKILL.md), `*_test.go`, `web/src/game/*.test.ts` |
| [6.3_qa_audit_and_debugging.md](6.3_qa_audit_and_debugging.md) | 6. Інкремент і тестування | Аудит якості тестів, виправлення багів з регресійними тестами | [docs/testing-report.md](../docs/testing-report.md) |
| [7.0_final_product_readiness.md](7.0_final_product_readiness.md) | 7. Фінальне завдання | Репозиторій як готовий продукт: README-вітрина, демо-кімната, запуск з нуля, `.env` | [README.md](../README.md), [docs/discovery.md](../docs/discovery.md) |
| [7.0a_e2e_browser_tests.md](7.0a_e2e_browser_tests.md) | 7. Фінальне завдання | Автоматичні тести інтерфейсу в браузері (Playwright), ручний чекліст переведено на E2E, CI для E2E | `web/e2e/`, [ADR-0009](../docs/adr/0009-e2e-browser-tests.md), [.github/workflows/ci.yml](../.github/workflows/ci.yml) |
| [7.1_final_polish.md](7.1_final_polish.md) | 7. Фінальне завдання | Полірування UI, CI, фінальний звіт з тестування, скриншоти | Після виконання |

## Що робилося не через файли промптів

US-13 (міпли) і весь підрахунок очок US-18–US-23 планувалися й реалізовувалися як зміни OpenSpec ([ADR-0007](../docs/adr/0007-openspec-workflow.md)), а не окремими файлами в цій теці. Промптом там є сама зміна: `proposal.md`, `design.md`, `specs/`, `tasks.md` у [openspec/changes/](../openspec/changes/) (після архівації — [openspec/changes/archive/](../openspec/changes/archive/), поточна поведінка — [openspec/specs/](../openspec/specs/)):

| Зміна OpenSpec | Історії |
|---|---|
| `add-meeple-placement` | US-13 |
| `score-completed-features` | US-18, US-19, US-20 |
| `final-scoring` | US-21, US-22, US-23 |
