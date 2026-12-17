package link

import (
	"context"
	"errors"
	"testing"
	"time"

	entities "url-shortener/entities/link"
	linkRepo "url-shortener/repository/link"
)

func TestCreateShortLink(t *testing.T) {
	repoErr := errors.New("repository failed")

	tests := []struct {
		name string

		userID int
		url    string

		createFromPoolLink *entities.Link
		createFromPoolErr  error

		wantErr               string
		wantShortCode         string
		wantOrigURL           string
		wantCreateFromPool    bool
		wantCreateFromPoolUID int
		wantCreateFromPoolURL string
	}{
		{
			name:   "successfully creates link",
			userID: 1,
			url:    "https://example.com",
			createFromPoolLink: mustLink(
				10, 1, "https://example.com", "abc123",
			),
			wantErr:               "",
			wantShortCode:         "abc123",
			wantOrigURL:           "https://example.com",
			wantCreateFromPool:    true,
			wantCreateFromPoolUID: 1,
			wantCreateFromPoolURL: "https://example.com",
		},
		{
			name:                  "pool exhausted",
			userID:                1,
			url:                   "https://example.com",
			createFromPoolErr:     linkRepo.ErrPoolExhausted,
			wantErr:               "short code pool exhausted",
			wantCreateFromPool:    true,
			wantCreateFromPoolUID: 1,
			wantCreateFromPoolURL: "https://example.com",
		},
		{
			name:                  "repository error",
			userID:                1,
			url:                   "https://example.com",
			createFromPoolErr:     repoErr,
			wantErr:               "repository failed",
			wantCreateFromPool:    true,
			wantCreateFromPoolUID: 1,
			wantCreateFromPoolURL: "https://example.com",
		},
		{
			name:               "invalid user id",
			userID:             0,
			url:                "https://example.com",
			wantErr:            "invalid user id",
			wantCreateFromPool: false,
		},
		{
			name:               "empty original url",
			userID:             1,
			url:                "",
			wantErr:            "original url cannot be empty",
			wantCreateFromPool: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockLinkRepo{
				createFromPoolLink: tt.createFromPoolLink,
				createFromPoolErr:  tt.createFromPoolErr,
			}
			uc := NewCreateShortLinkUseCase(repo)

			link, err := uc.CreateShortLink(context.Background(), tt.userID, tt.url)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				if link == nil {
					t.Fatal("expected a link, got nil")
				}
				if got := link.ShortCode(); got != tt.wantShortCode {
					t.Errorf("expected short code %q, got %q", tt.wantShortCode, got)
				}
				if got := link.OriginalURL(); got != tt.wantOrigURL {
					t.Errorf("expected original url %q, got %q", tt.wantOrigURL, got)
				}
			} else {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Fatalf("expected error %q, got %q", tt.wantErr, err.Error())
				}
			}

			if repo.calledCreateFromPool != tt.wantCreateFromPool {
				t.Errorf("expected repo.CreateFromPool called = %v, got %v", tt.wantCreateFromPool, repo.calledCreateFromPool)
			}
			if tt.wantCreateFromPool {
				if repo.callCreateFromPoolUser != tt.wantCreateFromPoolUID {
					t.Errorf("expected CreateFromPool userID %d, got %d", tt.wantCreateFromPoolUID, repo.callCreateFromPoolUser)
				}
				if repo.callCreateFromPoolURL != tt.wantCreateFromPoolURL {
					t.Errorf("expected CreateFromPool originalURL %q, got %q", tt.wantCreateFromPoolURL, repo.callCreateFromPoolURL)
				}
			}
		})
	}
}

func mustLink(id int, userID int, originalURL string, shortCode string) *entities.Link {
	link, err := entities.NewLinkWithState(
		&id,
		userID,
		originalURL,
		shortCode,
		time.Now(),
		nil,
		true,
	)
	if err != nil {
		panic(err)
	}
	return link
}
