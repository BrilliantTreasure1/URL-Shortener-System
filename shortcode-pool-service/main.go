package main

import (
	"context"
	"database/sql"
	"log"
	"os/signal"
	"syscall"
	"time"

	"shortcode-pool-service/application"
	"shortcode-pool-service/config"
	"shortcode-pool-service/database"
	"shortcode-pool-service/repository"
	"shortcode-pool-service/service"
)

func main() {
	cfg := config.Load()

	db, err := database.NewDatabase(cfg.DSN())
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}
	defer db.Close()

	switch cfg.Mode {
	case "generate":
		runGenerate(cfg, db)
	case "sweep":
		runSweep(cfg, db)
	default:
		log.Fatalf("unknown mode %q (expected: generate|sweep)", cfg.Mode)
	}
}

func runGenerate(cfg config.Config, db *sql.DB) {
	generator := service.NewCodeGenerator()
	repo := repository.NewPoolRepository(db)
	uc := application.NewGeneratePoolUseCase(generator, repo)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	log.Printf("pool generate start: count=%d length=%d batch=%d", cfg.Count, cfg.Length, cfg.Batch)

	var (
		result *application.GeneratePoolResult
		err    error
	)
	for attempt := 1; attempt <= 30; attempt++ {
		result, err = uc.Generate(ctx, cfg.Count, cfg.Length, cfg.Batch)
		if err == nil {
			break
		}
		log.Printf("generate attempt %d/30 failed: %v", attempt, err)
		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
			log.Fatal("generate failed:", ctx.Err())
		}
	}
	if err != nil {
		log.Fatal("generate failed:", err)
	}

	available, err := repo.CountAvailable(ctx)
	if err != nil {
		log.Fatal("count available codes failed:", err)
	}

	log.Printf(
		"pool generate done: requested=%d generated=%d inserted=%d skipped=%d batches=%d duration=%s available_now=%d",
		result.Requested,
		result.Generated,
		result.Inserted,
		result.Skipped,
		result.Batches,
		result.Duration.Round(time.Millisecond),
		available,
	)
}

func runSweep(cfg config.Config, db *sql.DB) {
	if cfg.Interval <= 0 {
		log.Fatal("sweep interval must be positive")
	}
	if cfg.Cooldown < 0 {
		log.Fatal("sweep cooldown cannot be negative")
	}

	repo := repository.NewPoolRepository(db)
	uc := application.NewSweepPoolUseCase(repo)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("pool sweep start: interval=%s cooldown=%s", cfg.Interval, cfg.Cooldown)

	runOnce := func() {
		result, err := uc.Sweep(ctx, cfg.Cooldown)
		if err != nil {
			log.Printf("pool sweep failed: %v", err)
			return
		}
		log.Printf(
			"pool sweep done: expired=%d released=%d duration=%s",
			result.Expired,
			result.Released,
			result.Duration.Round(time.Millisecond),
		)
	}

	runOnce()

	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("pool sweep stopped")
			return
		case <-ticker.C:
			runOnce()
		}
	}
}
