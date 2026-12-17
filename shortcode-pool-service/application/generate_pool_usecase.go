package application

import (
	"context"
	"fmt"
	"log"
	"time"
)

type CodeGenerator interface {
	Generate(count int, length int) ([]string, error)
}

type PoolRepository interface {
	InsertAvailableBatch(ctx context.Context, codes []string) (int64, error)
	CountAvailable(ctx context.Context) (int64, error)
}

type GeneratePoolUseCase struct {
	generator CodeGenerator
	repo      PoolRepository
}

type GeneratePoolResult struct {
	Requested int
	Generated int
	Inserted  int64
	Skipped   int64
	Batches   int
	Duration  time.Duration
}

func NewGeneratePoolUseCase(generator CodeGenerator, repo PoolRepository) *GeneratePoolUseCase {
	return &GeneratePoolUseCase{generator: generator, repo: repo}
}

func (u *GeneratePoolUseCase) Generate(ctx context.Context, count int, length int, batchSize int) (*GeneratePoolResult, error) {
	if count < 0 {
		return nil, fmt.Errorf("count cannot be negative")
	}
	if length <= 0 {
		return nil, fmt.Errorf("length must be positive")
	}
	if batchSize <= 0 {
		return nil, fmt.Errorf("batch size must be positive")
	}

	start := time.Now()
	result := &GeneratePoolResult{Requested: count}

	remaining := count
	for remaining > 0 {
		n := batchSize
		if remaining < n {
			n = remaining
		}

		codes, err := u.generator.Generate(n, length)
		if err != nil {
			return nil, fmt.Errorf("generate codes: %w", err)
		}
		result.Generated += len(codes)

		inserted, err := u.repo.InsertAvailableBatch(ctx, codes)
		if err != nil {
			return nil, fmt.Errorf("insert batch: %w", err)
		}
		result.Inserted += inserted
		result.Skipped += int64(len(codes)) - inserted
		result.Batches++
		remaining -= n

		log.Printf("pool generate progress: generated=%d inserted=%d skipped=%d remaining=%d", result.Generated, result.Inserted, result.Skipped, remaining)
	}

	result.Duration = time.Since(start)
	return result, nil
}
