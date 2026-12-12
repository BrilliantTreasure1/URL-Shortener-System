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
	shortCodeGenerator ShortCodeGenerator
	linkRepo           linkRepo.LinkRepository
}

func NewCreateShortLinkUseCase(

	shortCodeGenerator ShortCodeGenerator,
	linkRepo linkRepo.LinkRepository,

) *CreateShortLinkUseCase {
	return &CreateShortLinkUseCase{
		shortCodeGenerator: shortCodeGenerator,
		linkRepo:           linkRepo,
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

	ctx, dbSeqSpan := tracer.Start(ctx, "db.next_code_value")
	codeValue, err := c.linkRepo.NextCodeValue(ctx)
	if err != nil {
		dbSeqSpan.RecordError(err)
		dbSeqSpan.SetStatus(codes.Error, err.Error())
		dbSeqSpan.End()
		return nil, err
	}
	dbSeqSpan.End()

	_, genSpan := tracer.Start(ctx, "shortcode.generate")
	shortCode, err := c.shortCodeGenerator.GenerateUnique(codeValue, 5)
	if err != nil {
		genSpan.RecordError(err)
		genSpan.SetStatus(codes.Error, err.Error())
		genSpan.End()
		return nil, err
	}
	genSpan.End()

	link, err := entities.NewLink(nil, userID, originalURL, shortCode)
	if err != nil {
		return nil, err
	}

	ctx, dbCreateSpan := tracer.Start(ctx, "db.create_link")
	createdLink, err := c.linkRepo.Create(ctx, link)
	if err != nil {
		dbCreateSpan.RecordError(err)
		dbCreateSpan.SetStatus(codes.Error, err.Error())
		dbCreateSpan.End()
		return nil, err
	}
	dbCreateSpan.End()

	return createdLink, nil
}



