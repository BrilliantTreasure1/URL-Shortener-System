package link

import (
	"context"
	"errors"

	entities "url-shortener/entities/link"
	linkRepo "url-shortener/repository/link"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

type CreateShortLinkUseCase struct {
	linkRepo linkRepo.LinkRepository
}

func NewCreateShortLinkUseCase(linkRepo linkRepo.LinkRepository) *CreateShortLinkUseCase {
	return &CreateShortLinkUseCase{
		linkRepo: linkRepo,
	}
}

func (c *CreateShortLinkUseCase) CreateShortLink(
	ctx context.Context,
	userID int,
	originalURL string,
) (*entities.Link, error) {

	if userID <= 0 {
		return nil, errors.New("invalid user id")
	}

	if originalURL == "" {
		return nil, errors.New("original url cannot be empty")
	}

	tracer := otel.Tracer("url-shortener/link")

	ctx, span := tracer.Start(ctx, "db.claim_code_and_create_link")
	createdLink, err := c.linkRepo.CreateFromPool(ctx, userID, originalURL)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		span.End()
		return nil, err
	}
	span.End()

	return createdLink, nil
}



