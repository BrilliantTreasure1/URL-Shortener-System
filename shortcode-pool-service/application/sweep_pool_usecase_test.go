package application

import (
	"context"
	"errors"
	"testing"
	"time"
)

type mockSweepRepo struct {
	expired         int64
	expireErr       error
	released        int64
	releaseErr      error
	calledExpire    bool
	calledRelease   bool
	releaseCooldown time.Duration
}

func (m *mockSweepRepo) ExpireLinks(ctx context.Context) (int64, error) {
	m.calledExpire = true
	return m.expired, m.expireErr
}

func (m *mockSweepRepo) ReleaseCooldownCodes(ctx context.Context, cooldown time.Duration) (int64, error) {
	m.calledRelease = true
	m.releaseCooldown = cooldown
	return m.released, m.releaseErr
}

func TestSweepPoolUseCaseSweep(t *testing.T) {
	expireErr := errors.New("expire failed")
	releaseErr := errors.New("release failed")
	cooldown := 168 * time.Hour

	tests := []struct {
		name string

		cooldown time.Duration
		repo     *mockSweepRepo

		wantErr      string
		wantExpired  int64
		wantReleased int64
		wantExpire   bool
		wantRelease  bool
	}{
		{
			name:     "success",
			cooldown: cooldown,
			repo: &mockSweepRepo{
				expired:  3,
				released: 5,
			},
			wantExpired:  3,
			wantReleased: 5,
			wantExpire:   true,
			wantRelease:  true,
		},
		{
			name:     "expire error",
			cooldown: cooldown,
			repo: &mockSweepRepo{
				expireErr: expireErr,
			},
			wantErr:    "expire links: expire failed",
			wantExpire: true,
		},
		{
			name:     "release error",
			cooldown: cooldown,
			repo: &mockSweepRepo{
				expired:    2,
				releaseErr: releaseErr,
			},
			wantErr:     "release cooldown codes: release failed",
			wantExpired: 2,
			wantExpire:  true,
			wantRelease: true,
		},
		{
			name:     "negative cooldown",
			cooldown: -time.Hour,
			repo:     &mockSweepRepo{},
			wantErr:  "cooldown cannot be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewSweepPoolUseCase(tt.repo)

			result, err := uc.Sweep(context.Background(), tt.cooldown)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				if result == nil {
					t.Fatal("expected result, got nil")
				}
				if result.Expired != tt.wantExpired {
					t.Errorf("expected expired %d, got %d", tt.wantExpired, result.Expired)
				}
				if result.Released != tt.wantReleased {
					t.Errorf("expected released %d, got %d", tt.wantReleased, result.Released)
				}
			} else {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Fatalf("expected error %q, got %q", tt.wantErr, err.Error())
				}
			}

			if tt.repo.calledExpire != tt.wantExpire {
				t.Errorf("expected ExpireLinks called = %v, got %v", tt.wantExpire, tt.repo.calledExpire)
			}
			if tt.repo.calledRelease != tt.wantRelease {
				t.Errorf("expected ReleaseCooldownCodes called = %v, got %v", tt.wantRelease, tt.repo.calledRelease)
			}
			if tt.wantRelease && tt.repo.releaseCooldown != tt.cooldown {
				t.Errorf("expected cooldown %s, got %s", tt.cooldown, tt.repo.releaseCooldown)
			}
		})
	}
}
