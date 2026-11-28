package config

import (
	"bufio"
	"os"
	"strings"
)

// Config holds runtime configuration loaded from environment variables and an optional .env file.
type Config struct {
	RouterURL      string
	RouterUser     string
	RouterPassword string
	CachePath      string
	Port           string
}

// Load reads configuration from .env (if present) and environment variables.
// Existing environment variables take precedence over .env values.
func Load(envPath string) Config {
	envMap := loadDotEnv(envPath)

	get := func(key, fallback string) string {
		if v, ok := os.LookupEnv(key); ok {
			return v
		}
		if v, ok := envMap[key]; ok {
			return v
		}
		return fallback
	}

	return Config{
		RouterURL:      strings.TrimRight(get("ROUTER_URL", "http://192.168.0.1"), "/"),
		RouterUser:     get("ROUTER_USER", "admin"),
		RouterPassword: get("ROUTER_PASSWORD", ""),
		CachePath:      get("CACHE_PATH", "/app/data/cache.json"),
		Port:           get("PORT", "8765"),
	}
}

func loadDotEnv(path string) map[string]string {
	values := make(map[string]string)
	if path == "" {
		return values
	}

	f, err := os.Open(path)
	if err != nil {
		return values
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		val = strings.Trim(val, `"'`)
		values[key] = val
	}
	return values
}
