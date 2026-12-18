package application

import (
	"context"
	"fmt"
	"time"
)

type SweepPoolRepository interface {
	ExpireLinks(ctx context.Context) (int64, error)
	ReleaseCooldownCodes(ctx context.Context, cooldown time.Duration) (int64, error)
}

type SweepPoolUseCase struct {
	repo SweepPoolRepository
}

type SweepPoolResult struct {
	Expired  int64
	Released int64
	Duration time.Duration
}

func NewSweepPoolUseCase(repo SweepPoolRepository) *SweepPoolUseCase {
	return &SweepPoolUseCase{repo: repo}
}

func (u *SweepPoolUseCase) Sweep(ctx context.Context, cooldown time.Duration) (*SweepPoolResult, error) {
	if cooldown < 0 {
		return nil, fmt.Errorf("cooldown cannot be negative")
	}

	start := time.Now()

	expired, err := u.repo.ExpireLinks(ctx)
	if err != nil {
		return nil, fmt.Errorf("expire links: %w", err)
	}

	released, err := u.repo.ReleaseCooldownCodes(ctx, cooldown)
	if err != nil {
		return nil, fmt.Errorf("release cooldown codes: %w", err)
	}

	return &SweepPoolResult{
		Expired:  expired,
		Released: released,
		Duration: time.Since(start),
	}, nil
}
