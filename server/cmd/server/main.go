package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/EndlessNN/Webcassonne/server/internal/httpapi"
	"github.com/EndlessNN/Webcassonne/server/internal/room"
	"github.com/EndlessNN/Webcassonne/server/internal/store"
)

func main() {
	// .env читається до будь-якого os.Getenv; змінні оточення мають пріоритет (prompts/7.0, рішення команди 3).
	path, problems, err := loadEnvFile(envCandidates, os.LookupEnv, os.Setenv)
	for _, p := range problems {
		log.Printf("%s: %s", path, p)
	}
	switch {
	case err != nil:
		log.Fatalf("не вдалося прочитати %s: %v", path, err)
	case path != "":
		log.Printf("Змінні з %s (змінні оточення мають пріоритет)", path)
	}

	addr := ":" + env("PORT", "8090")
	webDir := env("WEB_DIR", "../web/dist")

	var static http.Handler
	if _, err := os.Stat(webDir); err == nil {
		files := http.FileServer(http.Dir(webDir))
		static = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/r/") { // посилання-запрошення відкриває SPA
				http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
				return
			}
			files.ServeHTTP(w, r)
		})
	} else {
		log.Printf("%s не знайдено: UI не роздається (зберіть web/ або запустіть npm run dev)", webDir)
	}

	s := store.NewMemory()
	rooms := room.NewService(s)
	log.Printf("Webcassonne: http://localhost%s", addr)
	if enabled, deckSize, warning := demoConfig(os.Getenv); enabled {
		if warning != "" {
			log.Print(warning)
		}
		code, err := rooms.CreateDemo(deckSize)
		if err != nil {
			log.Fatalf("демо-кімната: %v", err)
		}
		log.Printf("Демо-кімната: http://localhost%s/r/%s (стопка: %d тайлів)", addr, code, deckSize)
	}
	log.Fatal(http.ListenAndServe(addr, httpapi.NewRouter(s, rooms, static)))
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
