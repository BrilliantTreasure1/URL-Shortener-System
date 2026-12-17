package link

import (
	"context"
	"errors"

	entities "url-shortener/entities/link"
)

var ErrLinkAlreadyDisabled = errors.New("link is already disabled")
var ErrPoolExhausted = errors.New("short code pool exhausted")

type LinkRepository interface {
	Create(ctx context.Context, link *entities.Link) (*entities.Link, error)
	CreateFromPool(ctx context.Context, userID int, originalURL string) (*entities.Link, error)
	FindByShortCode(shortCode string) (*entities.Link, error)
	ListByUserID(userID int, offset int, limit int) ([]*entities.Link, int64, error)
	DisableLink(userID int, shortCode string) (*entities.Link, error)
}