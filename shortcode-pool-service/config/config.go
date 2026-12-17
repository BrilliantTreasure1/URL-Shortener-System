package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	Mode     string
	Count    int
	Length   int
	Batch    int
	Interval time.Duration
	Cooldown time.Duration
}

func Load() Config {
	cfg := Config{}

	flag.StringVar(&cfg.Mode, "mode", getEnv("POOL_MODE", "generate"), "worker mode: generate | sweep")
	flag.IntVar(&cfg.Count, "count", getEnvInt("POOL_GENERATE_COUNT", 1000000), "number of codes to generate")
	flag.IntVar(&cfg.Length, "length", getEnvInt("POOL_CODE_LENGTH", 6), "short code length")
	flag.IntVar(&cfg.Batch, "batch", getEnvInt("POOL_BATCH_SIZE", 10000), "insert batch size")
	flag.DurationVar(&cfg.Interval, "interval", getEnvDuration("POOL_SWEEP_INTERVAL", 5*time.Minute), "sweep interval")
	flag.DurationVar(&cfg.Cooldown, "cooldown", getEnvDuration("POOL_RELEASE_COOLDOWN", 168*time.Hour), "cooldown before releasing disabled/expired codes")

	flag.Parse()

	cfg.DBHost = getEnv("PGHOST", "localhost")
	cfg.DBPort = getEnv("PGPORT", "5432")
	cfg.DBUser = getEnv("PGUSER", "postgres")
	cfg.DBPassword = getEnv("PGPASSWORD", "postgres")
	cfg.DBName = getEnv("PGDATABASE", "test_api")
	cfg.DBSSLMode = getEnv("PGSSLMODE", "disable")

	return cfg
}

func (c Config) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
		c.DBSSLMode,
	)
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return n
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return d
}
