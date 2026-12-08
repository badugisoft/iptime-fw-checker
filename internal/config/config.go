package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// Config holds runtime configuration loaded from environment variables and an optional .env file.
type Config struct {
	RouterHost       string
	RouterURL        string
	RouterUser       string
	RouterPassword   string
	SNMPPort         int
	SNMPVersion      string
	SNMPCommunity    string
	SNMPUser         string
	SNMPAuthProtocol string
	SNMPAuthPassword string
	SNMPPrivProtocol string
	SNMPPrivPassword string
	CachePath        string
	Port             string
}

// UseSNMP reports whether SNMP credentials are configured.
func (c Config) UseSNMP() bool {
	return strings.TrimSpace(c.SNMPCommunity) != "" || strings.TrimSpace(c.SNMPUser) != ""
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

	snmpPort := 161
	if rawPort := strings.TrimSpace(get("ROUTER_SNMP_PORT", "")); rawPort != "" {
		if parsed, err := strconv.Atoi(rawPort); err == nil && parsed > 0 && parsed <= 65535 {
			snmpPort = parsed
		}
	}

	routerHost := strings.TrimSpace(get("ROUTER_HOST", ""))
	routerURL := strings.TrimRight(strings.TrimSpace(get("ROUTER_URL", "")), "/")
	if routerURL == "" {
		if routerHost != "" {
			if strings.Contains(routerHost, "://") {
				routerURL = strings.TrimRight(routerHost, "/")
			} else {
				routerURL = "http://" + routerHost
			}
		} else {
			routerURL = "http://192.168.0.1"
		}
	}

	return Config{
		RouterHost:       routerHost,
		RouterURL:        routerURL,
		RouterUser:       get("ROUTER_USER", "admin"),
		RouterPassword:   get("ROUTER_PASSWORD", ""),
		SNMPPort:         snmpPort,
		SNMPVersion:      strings.TrimSpace(get("ROUTER_SNMP_VERSION", "")),
		SNMPCommunity:    strings.TrimSpace(get("ROUTER_SNMP_COMMUNITY", "")),
		SNMPUser:         strings.TrimSpace(get("ROUTER_SNMP_USER", "")),
		SNMPAuthProtocol: strings.TrimSpace(get("ROUTER_SNMP_AUTH_PROTOCOL", "")),
		SNMPAuthPassword: get("ROUTER_SNMP_AUTH_PASSWORD", ""),
		SNMPPrivProtocol: strings.TrimSpace(get("ROUTER_SNMP_PRIV_PROTOCOL", "")),
		SNMPPrivPassword: get("ROUTER_SNMP_PRIV_PASSWORD", ""),
		CachePath:        get("CACHE_PATH", "/app/data/cache.json"),
		Port:             get("PORT", "8765"),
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
