package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// prompts/7.0, промпт 5: сервер сам читає .env — KEY=VALUE, порожні рядки й # коментарі; змінні, уже задані
// в оточенні, не перезаписуються; файлу немає — без помилки; некоректний рядок — зрозуміле повідомлення.
func TestParseEnv(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		want         []envVar
		wantProblems int
	}{
		{"порожній файл", "", nil, 0},
		{"коментарі й порожні рядки", "# коментар\n\n   \n  # з відступом\nPORT=8090\n", []envVar{{"PORT", "8090", 5}}, 0},
		{"пробіли навколо ключа й значення", "  PORT =  9000  \n", []envVar{{"PORT", "9000", 1}}, 0},
		{"значення в лапках", "A=\"../web/dist\"\nB='x y'\n", []envVar{{"A", "../web/dist", 1}, {"B", "x y", 2}}, 0},
		{"порожнє значення", "WEB_DIR=\n", []envVar{{"WEB_DIR", "", 1}}, 0},
		{"знак = у значенні", "A=b=c\n", []envVar{{"A", "b=c", 1}}, 0},
		{"Windows CRLF", "PORT=8090\r\nDEMO_ROOM=1\r\n", []envVar{{"PORT", "8090", 1}, {"DEMO_ROOM", "1", 2}}, 0},
		{"рядок без = — повідомлення, решта читається", "PORT=1\nhello\nDEMO_ROOM=1\n", []envVar{{"PORT", "1", 1}, {"DEMO_ROOM", "1", 3}}, 1},
		{"порожній ключ", "=1\n", nil, 1},
		{"ключ з пробілом", "MY KEY=1\n", nil, 1},
		{"export на початку — некоректно", "export PORT=1\n", nil, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, problems := parseEnv(tt.content)
			if !slices.Equal(got, tt.want) || len(problems) != tt.wantProblems {
				t.Fatalf("parseEnv = %+v, problems %q; want %+v, %d повідомлень", got, problems, tt.want, tt.wantProblems)
			}
		})
	}
}

func TestLoadEnvFile(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, ".env")
	if err := os.WriteFile(root, []byte("PORT=9000\nDEMO_ROOM=1\nWEB_DIR=../web/dist\nbad line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "server", ".env")

	t.Run("оточення має пріоритет, перший наявний файл", func(t *testing.T) {
		env := map[string]string{"PORT": "7000", "WEB_DIR": ""} // WEB_DIR задано порожнім — теж не чіпаємо
		lookup := func(k string) (string, bool) { v, ok := env[k]; return v, ok }
		set := func(k, v string) error { env[k] = v; return nil }
		path, problems, err := loadEnvFile([]string{missing, root}, lookup, set)
		if err != nil || path != root || len(problems) != 1 {
			t.Fatalf("path = %q, problems = %q, err = %v", path, problems, err)
		}
		want := map[string]string{"PORT": "7000", "WEB_DIR": "", "DEMO_ROOM": "1"}
		if !maps.Equal(env, want) {
			t.Fatalf("env = %v, want %v", env, want)
		}
	})

	t.Run("файлу немає — без помилки й без змін", func(t *testing.T) {
		env := map[string]string{}
		path, problems, err := loadEnvFile([]string{missing}, func(k string) (string, bool) { v, ok := env[k]; return v, ok },
			func(k, v string) error { env[k] = v; return nil })
		if err != nil || path != "" || len(problems) != 0 || len(env) != 0 {
			t.Fatalf("path = %q, problems = %q, err = %v, env = %v", path, problems, err, env)
		}
	})
}
