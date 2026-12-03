package main

import "testing"

// ADR-0008, docs/api.md «Демо-кімната»: DEMO_ROOM=1 вмикає демо-кімнату; DEMO_DECK_SIZE — 1…71, інакше 12 і
// повідомлення в лог; без DEMO_ROOM поведінка не змінюється.
func TestDemoConfig(t *testing.T) {
	tests := []struct {
		name        string
		env         map[string]string
		wantEnabled bool
		wantSize    int
		wantWarning bool
	}{
		{"вимкнено без змінних", map[string]string{}, false, 0, false},
		{"вимкнено, якщо DEMO_ROOM не 1", map[string]string{"DEMO_ROOM": "true", "DEMO_DECK_SIZE": "6"}, false, 0, false},
		{"увімкнено, розмір за замовчуванням", map[string]string{"DEMO_ROOM": "1"}, true, 12, false},
		{"увімкнено з розміром", map[string]string{"DEMO_ROOM": "1", "DEMO_DECK_SIZE": "6"}, true, 6, false},
		{"межа 1", map[string]string{"DEMO_ROOM": "1", "DEMO_DECK_SIZE": "1"}, true, 1, false},
		{"межа 71", map[string]string{"DEMO_ROOM": "1", "DEMO_DECK_SIZE": "71"}, true, 71, false},
		{"пробіли навколо числа", map[string]string{"DEMO_ROOM": "1", "DEMO_DECK_SIZE": " 8 "}, true, 8, false},
		{"0 — некоректно", map[string]string{"DEMO_ROOM": "1", "DEMO_DECK_SIZE": "0"}, true, 12, true},
		{"72 — некоректно", map[string]string{"DEMO_ROOM": "1", "DEMO_DECK_SIZE": "72"}, true, 12, true},
		{"не число", map[string]string{"DEMO_ROOM": "1", "DEMO_DECK_SIZE": "дванадцять"}, true, 12, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			enabled, size, warning := demoConfig(func(k string) string { return tt.env[k] })
			if enabled != tt.wantEnabled || size != tt.wantSize || (warning != "") != tt.wantWarning {
				t.Fatalf("demoConfig = %t, %d, %q; want %t, %d, попередження %t", enabled, size, warning, tt.wantEnabled, tt.wantSize, tt.wantWarning)
			}
		})
	}
}
