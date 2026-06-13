package config

import (
	"log"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// LoadDotenv loads .env from common working directories (repo root, server root, cmd/*).
func LoadDotenv() {
	candidates := []string{
		".env",
		"../.env",
		"../../.env",
		"maison-adrar-server/.env",
	}

	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, ".env"),
			filepath.Join(dir, "..", ".env"),
			filepath.Join(dir, "..", "..", ".env"),
		)
	}

	loaded := false
	seen := map[string]struct{}{}
	for _, p := range candidates {
		abs, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		if _, ok := seen[abs]; ok {
			continue
		}
		seen[abs] = struct{}{}
		if _, err := os.Stat(abs); err != nil {
			continue
		}
		if err := godotenv.Load(abs); err != nil {
			log.Printf("config: skip .env %s: %v", abs, err)
			continue
		}
		log.Printf("config: loaded .env from %s", abs)
		loaded = true
	}
	if !loaded {
		log.Printf("config: no .env file found — using process environment only")
	}
}
