package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// envVar — рядок KEY=VALUE з файлу .env; Line — номер рядка для повідомлень.
type envVar struct {
	Key, Value string
	Line       int
}

// envCandidates — де шукати .env: у поточній теці й на рівень вище. `npm start` і `go -C server run ./cmd/server`
// запускають сервер з теки server/, тож .env з кореня репозиторію знаходиться як ../.env; бінарник, запущений
// з кореня, знаходить ./.env. Береться перший наявний файл.
var envCandidates = []string{".env", "../.env"}

// loadEnvFile читає перший наявний файл з candidates і задає змінні, яких ще немає в оточенні: змінні, задані
// в оточенні (навіть порожніми), мають пріоритет. Повертає шлях прочитаного файлу ("" — файлу немає, це не помилка)
// і повідомлення про некоректні рядки.
func loadEnvFile(candidates []string, lookup func(string) (string, bool), set func(string, string) error) (string, []string, error) {
	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return path, nil, err
		}
		vars, problems := parseEnv(string(data))
		for _, v := range vars {
			if _, exists := lookup(v.Key); exists {
				continue
			}
			if err := set(v.Key, v.Value); err != nil {
				return path, problems, err
			}
		}
		return path, problems, nil
	}
	return "", nil, nil
}

// parseEnv розбирає вміст .env: KEY=VALUE по рядку, порожні рядки й рядки з # пропускаються, пробіли навколо ключа
// й значення обрізаються, парні лапки навколо значення знімаються. Некоректний рядок (без =, порожній ключ або ключ
// з пробілами) пропускається з повідомленням; решта файлу читається.
func parseEnv(content string) ([]envVar, []string) {
	var vars []envVar
	var problems []string
	for i, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if !ok || key == "" || strings.ContainsAny(key, " \t") {
			problems = append(problems, fmt.Sprintf("рядок %d: очікується KEY=VALUE, отримано %q", i+1, line))
			continue
		}
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		vars = append(vars, envVar{Key: key, Value: value, Line: i + 1})
	}
	return vars, problems
}
