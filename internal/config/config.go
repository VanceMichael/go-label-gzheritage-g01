package config

import (
	"os"
	"time"
)

type Config struct {
	Addr, Database                         string
	WorkerInterval, SessionTTL, BusTimeout time.Duration
}

func Load(get func(string) string) Config {
	return Config{Addr: value(get, "GZHERITAGE_ADDR", ":8080"), Database: value(get, "GZHERITAGE_DB", "./gzheritage.db"), WorkerInterval: duration(get, "GZHERITAGE_WORKER_INTERVAL", 2*time.Second), SessionTTL: duration(get, "GZHERITAGE_SESSION_TTL", 8*time.Hour), BusTimeout: duration(get, "GZHERITAGE_BUS_TIMEOUT", 3*time.Second)}
}
func FromEnv() Config { return Load(os.Getenv) }
func value(get func(string) string, key, def string) string {
	if v := get(key); v != "" {
		return v
	}
	return def
}
func duration(get func(string) string, key string, def time.Duration) time.Duration {
	if v := get(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
	}
	return def
}
