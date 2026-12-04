package main

import (
	"fmt"
	"strconv"
	"strings"
)

// defaultDemoDeckSize — розмір короткої стопки демо-кімнати, якщо DEMO_DECK_SIZE не задано або некоректне (ADR-0008).
const defaultDemoDeckSize = 12

// demoConfig читає DEMO_ROOM і DEMO_DECK_SIZE (docs/api.md «Демо-кімната»). Демо вмикає лише DEMO_ROOM=1.
// Некоректний DEMO_DECK_SIZE (не ціле або поза 1…71) дає розмір за замовчуванням і текст попередження для логу.
func demoConfig(getenv func(string) string) (enabled bool, deckSize int, warning string) {
	if strings.TrimSpace(getenv("DEMO_ROOM")) != "1" {
		return false, 0, ""
	}
	raw := strings.TrimSpace(getenv("DEMO_DECK_SIZE"))
	if raw == "" {
		return true, defaultDemoDeckSize, ""
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 71 {
		return true, defaultDemoDeckSize, fmt.Sprintf("DEMO_DECK_SIZE=%q некоректне (потрібне ціле від 1 до 71), беремо %d", raw, defaultDemoDeckSize)
	}
	return true, n, ""
}
