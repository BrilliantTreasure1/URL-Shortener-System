package link

import (
	"context"
	"errors"

	entities "url-shortener/entities/link"
)

var ErrLinkAlreadyDisabled = errors.New("link is already disabled")

type LinkRepository interface {
	Create(ctx context.Context, link *entities.Link) (*entities.Link, error)
	NextCodeValue(ctx context.Context) (int64, error)
	FindByShortCode(shortCode string) (*entities.Link, error)
	ListByUserID(userID int, offset int, limit int) ([]*entities.Link, int64, error)
	DisableLink(userID int, shortCode string) (*entities.Link, error)
}