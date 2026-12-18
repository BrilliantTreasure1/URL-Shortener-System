package link

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	linkDTO "url-shortener/application/link/dto"
	entities "url-shortener/entities/link"
	messagequeue "url-shortener/message-queue"
	linkCache "url-shortener/repository/cache"
	linkRepo "url-shortener/repository/link"
)

type ResolveShortLinkUseCase struct {
	linkRepo  linkRepo.LinkRepository
	cache     linkCache.LinkCache
	queue     messagequeue.Rabbitmq
	coalescer Coalescer
}

func NewResolveShortLinkUseCase(linkRepo linkRepo.LinkRepository, cache linkCache.LinkCache, queue messagequeue.Rabbitmq, coalescer Coalescer) *ResolveShortLinkUseCase {
	if coalescer == nil {
		coalescer = NewSingleFlightCoalescer()
	}

	return &ResolveShortLinkUseCase{
		linkRepo:  linkRepo,
		cache:     cache,
		queue:     queue,
		coalescer: coalescer,
	}
}

func (r *ResolveShortLinkUseCase) ResolveShortLink(ctx context.Context, shortCode string) (*entities.Link, error) {

	if shortCode == "" {
		return nil, errors.New("short code cannot be empty")
	}

	tracer := otel.Tracer("resolve")

	ucctx, span := tracer.Start(ctx, "usecase.resolve")
	defer span.End()

	span.SetAttributes(attribute.String("short_code", shortCode))

	if cached := r.lookupAvailableCache(ucctx, tracer, shortCode); cached != nil {
		r.publishClickEvent(ucctx, cached)
		return cached, nil
	}

	_, coalSpan := tracer.Start(ucctx, "coalesce.do")
	link, err, shared := r.coalescer.Do(shortCode, func() (*entities.Link, error) {
		return r.loadFromOrigin(ucctx, tracer, shortCode)
	})
	coalSpan.SetAttributes(attribute.Bool("coalesce.shared", shared))
	coalSpan.End()

	if err != nil {
		return nil, err
	}

	if link == nil {
		return nil, errors.New("link not found")
	}

	if !link.IsAvailable(time.Now()) {
		return nil, errors.New("link is not available")
	}

	r.publishClickEvent(ucctx, link)

	return link, nil
}

func (r *ResolveShortLinkUseCase) lookupAvailableCache(ctx context.Context, tracer trace.Tracer, shortCode string) *entities.Link {
	if r.cache == nil {
		return nil
	}

	_, cacheSpan := tracer.Start(ctx, "cache.get")
	cachedLink, found, err := r.cache.Get(shortCode)
	cacheSpan.SetAttributes(attribute.Bool("cache.hit", err == nil && found))
	cacheSpan.End()

	if err == nil && found && cachedLink.IsAvailable(time.Now()) {
		return cachedLink
	}

	return nil
}

func (r *ResolveShortLinkUseCase) loadFromOrigin(ctx context.Context, tracer trace.Tracer, shortCode string) (*entities.Link, error) {
	if cached := r.lookupAvailableCache(ctx, tracer, shortCode); cached != nil {
		return cached, nil
	}

	_, dbSpan := tracer.Start(ctx, "repo.find-by-short-code")
	link, err := r.linkRepo.FindByShortCode(shortCode)
	dbSpan.End()

	if err != nil {
		return nil, err
	}

	if link == nil {
		return nil, nil
	}

	if !link.IsAvailable(time.Now()) {
		return link, nil
	}

	if r.cache != nil {
		_, setSpan := tracer.Start(ctx, "cache.set")
		_ = r.cache.Set(link)
		setSpan.End()
	}

	return link, nil
}

func (r *ResolveShortLinkUseCase) publishClickEvent(ctx context.Context, link *entities.Link) {
	if r.queue == nil {
		return
	}

	_, span := otel.Tracer("resolve").Start(ctx, "queue.publish")
	defer span.End()

	payload, err := json.Marshal(linkDTO.LinkClickedEvent{
		EventID:     uuid.NewString(),
		LinkID:      link.Id(),
		UserID:      link.UserID(),
		ShortCode:   link.ShortCode(),
		OriginalURL: link.OriginalURL(),
		ClickedAt:   time.Now(),
	})
	if err != nil {
		return
	}

	_ = r.queue.Publish(messagequeue.RoutingKeyLinkClicked, payload)
}
