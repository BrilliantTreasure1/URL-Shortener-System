package link

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	linkDTO "url-shortener/application/link/dto"
	entities "url-shortener/entities/link"
	linkCache "url-shortener/repository/cache"

	"go.opentelemetry.io/otel"
)

func TestResolveShortLinkCoalescesCacheMiss(t *testing.T) {
	const q = 16
	link := mustLink(10, 1, "https://example.com", "abc123")
	repo := &mockLinkRepo{
		findByShortCodeLink: link,
		findDelay:           40 * time.Millisecond,
	}
	cache := &mockLinkCache{}
	queue := &mockQueue{}
	uc := NewResolveShortLinkUseCase(repo, cache, queue, NewSingleFlightCoalescer())

	results := resolveConcurrent(t, uc, "abc123", q)

	for i, res := range results {
		if res.err != nil {
			t.Fatalf("request %d: unexpected error %v", i, res.err)
		}
		if res.link.OriginalURL() != "https://example.com" {
			t.Fatalf("request %d: unexpected url %q", i, res.link.OriginalURL())
		}
	}

	if got := repo.finds(); got != 1 {
		t.Fatalf("expected 1 FindByShortCode, got %d", got)
	}
	if got := cache.sets(); got != 1 {
		t.Fatalf("expected 1 cache.Set, got %d", got)
	}
	if got := cache.gets(); got != q+1 {
		t.Fatalf("expected %d cache.Get, got %d", q+1, got)
	}
	if got := queue.publishes(); got != q {
		t.Fatalf("expected %d click events, got %d", q, got)
	}
	assertUniqueClickEvents(t, queue, q)
}

func TestResolveShortLinkFollowUpHitsCache(t *testing.T) {
	link := mustLink(10, 1, "https://example.com", "abc123")
	repo := &mockLinkRepo{findByShortCodeLink: link}
	cache := &mockLinkCache{remember: true}
	queue := &mockQueue{}
	uc := NewResolveShortLinkUseCase(repo, cache, queue, NewSingleFlightCoalescer())

	if _, err := uc.ResolveShortLink(context.Background(), "abc123"); err != nil {
		t.Fatalf("first resolve: %v", err)
	}

	if _, err := uc.ResolveShortLink(context.Background(), "abc123"); err != nil {
		t.Fatalf("second resolve: %v", err)
	}

	if got := repo.finds(); got != 1 {
		t.Fatalf("expected 1 FindByShortCode, got %d", got)
	}
	if got := cache.sets(); got != 1 {
		t.Fatalf("expected 1 cache.Set, got %d", got)
	}
	if got := queue.publishes(); got != 2 {
		t.Fatalf("expected 2 click events, got %d", got)
	}
}

func TestLoadFromOriginDoubleCheckAvoidsDB(t *testing.T) {
	link := mustLink(10, 1, "https://example.com", "abc123")
	repo := &mockLinkRepo{findByShortCodeLink: link}
	cache := &mockLinkCache{
		hitLink:  link,
		hitFound: true,
	}
	uc := NewResolveShortLinkUseCase(repo, cache, nil, NewSingleFlightCoalescer())

	got, err := uc.loadFromOrigin(context.Background(), otel.Tracer("resolve"), "abc123")
	if err != nil {
		t.Fatalf("loadFromOrigin: %v", err)
	}
	if got.OriginalURL() != "https://example.com" {
		t.Fatalf("unexpected url %q", got.OriginalURL())
	}
	if repo.finds() != 0 {
		t.Fatalf("expected no DB call on double-check hit, got %d", repo.finds())
	}
	if cache.sets() != 0 {
		t.Fatalf("expected no cache.Set on double-check hit, got %d", cache.sets())
	}
}

func TestResolveShortLinkIndependentKeys(t *testing.T) {
	const perKey = 8
	delay := 40 * time.Millisecond
	repo := &mockLinkRepo{
		findByCode: map[string]*entities.Link{
			"aaa111": mustLink(1, 1, "https://a.example.com", "aaa111"),
			"bbb222": mustLink(2, 1, "https://b.example.com", "bbb222"),
		},
		findDelay: delay,
	}
	cache := &mockLinkCache{}
	queue := &mockQueue{}
	uc := NewResolveShortLinkUseCase(repo, cache, queue, NewSingleFlightCoalescer())

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		resolveConcurrent(t, uc, "aaa111", perKey)
	}()
	go func() {
		defer wg.Done()
		resolveConcurrent(t, uc, "bbb222", perKey)
	}()
	wg.Wait()

	if got := repo.finds(); got != 2 {
		t.Fatalf("expected 2 FindByShortCode, got %d", got)
	}
	if !repo.overlappedFinds() {
		t.Fatal("expected independent keys to query the repository concurrently")
	}
	if got := queue.publishes(); got != perKey*2 {
		t.Fatalf("expected %d click events, got %d", perKey*2, got)
	}
}

func TestResolveShortLinkNotFoundCoalesced(t *testing.T) {
	const q = 8
	repo := &mockLinkRepo{findDelay: 20 * time.Millisecond}
	cache := &mockLinkCache{}
	uc := NewResolveShortLinkUseCase(repo, cache, &mockQueue{}, NewSingleFlightCoalescer())

	results := resolveConcurrent(t, uc, "missing", q)
	for i, res := range results {
		if res.err == nil || res.err.Error() != "link not found" {
			t.Fatalf("request %d: expected link not found, got %v", i, res.err)
		}
	}
	if repo.finds() != 1 {
		t.Fatalf("expected 1 FindByShortCode, got %d", repo.finds())
	}
	if cache.sets() != 0 {
		t.Fatalf("expected no cache.Set, got %d", cache.sets())
	}

	if _, err := uc.ResolveShortLink(context.Background(), "missing"); err == nil {
		t.Fatal("expected follow-up miss to hit DB")
	}
	if repo.finds() != 2 {
		t.Fatalf("expected follow-up FindByShortCode, got %d", repo.finds())
	}
}

func TestResolveShortLinkUnavailableNotCached(t *testing.T) {
	const q = 8
	repo := &mockLinkRepo{
		findByShortCodeLink: newLinkWithState(10, 1, "https://example.com", "abc123", false, nil),
		findDelay:           20 * time.Millisecond,
	}
	cache := &mockLinkCache{}
	uc := NewResolveShortLinkUseCase(repo, cache, &mockQueue{}, NewSingleFlightCoalescer())

	results := resolveConcurrent(t, uc, "abc123", q)
	for i, res := range results {
		if res.err == nil || res.err.Error() != "link is not available" {
			t.Fatalf("request %d: expected not available, got %v", i, res.err)
		}
	}
	if repo.finds() != 1 {
		t.Fatalf("expected 1 FindByShortCode, got %d", repo.finds())
	}
	if cache.sets() != 0 {
		t.Fatalf("expected no cache.Set, got %d", cache.sets())
	}
}

func TestResolveShortLinkCachedUnavailableFallbackCoalesced(t *testing.T) {
	const q = 8
	repo := &mockLinkRepo{
		findByShortCodeLink: newLinkWithState(10, 1, "https://example.com", "abc123", false, nil),
		findDelay:           20 * time.Millisecond,
	}
	cache := &mockLinkCache{
		hitLink:  newLinkWithState(10, 1, "https://cached.example.com", "abc123", false, nil),
		hitFound: true,
	}
	uc := NewResolveShortLinkUseCase(repo, cache, &mockQueue{}, NewSingleFlightCoalescer())

	results := resolveConcurrent(t, uc, "abc123", q)
	for i, res := range results {
		if res.err == nil || res.err.Error() != "link is not available" {
			t.Fatalf("request %d: expected not available, got %v", i, res.err)
		}
	}
	if repo.finds() != 1 {
		t.Fatalf("expected 1 FindByShortCode, got %d", repo.finds())
	}
	if cache.sets() != 0 {
		t.Fatalf("expected no cache.Set, got %d", cache.sets())
	}
}

func TestResolveShortLinkSharedRepositoryError(t *testing.T) {
	const q = 8
	repoErr := errors.New("repository failed")
	repo := &mockLinkRepo{
		findByShortCodeErr: repoErr,
		findDelay:          20 * time.Millisecond,
	}
	cache := &mockLinkCache{}
	uc := NewResolveShortLinkUseCase(repo, cache, &mockQueue{}, NewSingleFlightCoalescer())

	results := resolveConcurrent(t, uc, "abc123", q)
	for i, res := range results {
		if res.err == nil || res.err.Error() != "repository failed" {
			t.Fatalf("request %d: expected repository failed, got %v", i, res.err)
		}
	}
	if repo.finds() != 1 {
		t.Fatalf("expected 1 FindByShortCode, got %d", repo.finds())
	}
	if cache.sets() != 0 {
		t.Fatalf("expected no cache.Set, got %d", cache.sets())
	}

	repo.findByShortCodeErr = nil
	repo.findByShortCodeLink = mustLink(10, 1, "https://example.com", "abc123")
	if _, err := uc.ResolveShortLink(context.Background(), "abc123"); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if repo.finds() != 2 {
		t.Fatalf("expected new flight after error, got %d finds", repo.finds())
	}
}

func TestResolveShortLinkWhenCacheUnavailable(t *testing.T) {
	const q = 12
	repo := &mockLinkRepo{
		findByShortCodeLink: mustLink(10, 1, "https://example.com", "abc123"),
		findDelay:           20 * time.Millisecond,
	}
	cache := &mockLinkCache{
		hitErr: linkCache.ErrCacheUnavailable,
		setErr: linkCache.ErrCacheUnavailable,
	}
	queue := &mockQueue{}
	uc := NewResolveShortLinkUseCase(repo, cache, queue, NewSingleFlightCoalescer())

	results := resolveConcurrent(t, uc, "abc123", q)
	for i, res := range results {
		if res.err != nil {
			t.Fatalf("request %d: %v", i, res.err)
		}
	}
	if repo.finds() != 1 {
		t.Fatalf("expected 1 FindByShortCode, got %d", repo.finds())
	}
	if queue.publishes() != q {
		t.Fatalf("expected %d click events, got %d", q, queue.publishes())
	}
}

func TestResolveShortLinkSetFailureIgnored(t *testing.T) {
	const q = 8
	repo := &mockLinkRepo{
		findByShortCodeLink: mustLink(10, 1, "https://example.com", "abc123"),
		findDelay:           20 * time.Millisecond,
	}
	cache := &mockLinkCache{setErr: errors.New("cache set failed")}
	queue := &mockQueue{}
	uc := NewResolveShortLinkUseCase(repo, cache, queue, NewSingleFlightCoalescer())

	results := resolveConcurrent(t, uc, "abc123", q)
	for i, res := range results {
		if res.err != nil {
			t.Fatalf("request %d: %v", i, res.err)
		}
	}
	if repo.finds() != 1 {
		t.Fatalf("expected 1 FindByShortCode, got %d", repo.finds())
	}
	if cache.sets() != 1 {
		t.Fatalf("expected 1 cache.Set attempt, got %d", cache.sets())
	}
	if queue.publishes() != q {
		t.Fatalf("expected %d click events, got %d", q, queue.publishes())
	}

	if _, err := uc.ResolveShortLink(context.Background(), "abc123"); err != nil {
		t.Fatalf("follow-up: %v", err)
	}
	if repo.finds() != 2 {
		t.Fatalf("expected DB retry after failed SET, got %d", repo.finds())
	}
}

func TestResolveShortLinkCacheHitSkipsCoalesce(t *testing.T) {
	const q = 10
	repo := &mockLinkRepo{}
	cache := &mockLinkCache{
		hitLink:  mustLink(10, 1, "https://cached.example.com", "abc123"),
		hitFound: true,
	}
	queue := &mockQueue{}
	uc := NewResolveShortLinkUseCase(repo, cache, queue, NewSingleFlightCoalescer())

	results := resolveConcurrent(t, uc, "abc123", q)
	for i, res := range results {
		if res.err != nil {
			t.Fatalf("request %d: %v", i, res.err)
		}
	}
	if repo.finds() != 0 {
		t.Fatalf("expected no DB on cache hit, got %d", repo.finds())
	}
	if cache.gets() != q {
		t.Fatalf("expected %d cache.Get on hit path, got %d", q, cache.gets())
	}
	if cache.sets() != 0 {
		t.Fatalf("expected no cache.Set on hit path, got %d", cache.sets())
	}
	if queue.publishes() != q {
		t.Fatalf("expected %d click events, got %d", q, queue.publishes())
	}
}

func TestSingleFlightCoalescerPanic(t *testing.T) {
	c := NewSingleFlightCoalescer()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic to propagate")
		}
	}()
	_, _, _ = c.Do("abc123", func() (*entities.Link, error) {
		panic("leader failed")
	})
}

type resolveResult struct {
	link *entities.Link
	err  error
}

func resolveConcurrent(t *testing.T, uc *ResolveShortLinkUseCase, shortCode string, q int) []resolveResult {
	t.Helper()

	start := make(chan struct{})
	results := make([]resolveResult, q)
	var wg sync.WaitGroup
	wg.Add(q)
	for i := 0; i < q; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			link, err := uc.ResolveShortLink(context.Background(), shortCode)
			results[i] = resolveResult{link: link, err: err}
		}(i)
	}
	close(start)
	wg.Wait()
	return results
}

func assertUniqueClickEvents(t *testing.T, q *mockQueue, want int) {
	t.Helper()

	q.mu.Lock()
	payloads := append([][]byte(nil), q.payloads...)
	q.mu.Unlock()

	if len(payloads) != want {
		t.Fatalf("expected %d payloads, got %d", want, len(payloads))
	}

	seen := make(map[string]struct{}, want)
	for _, raw := range payloads {
		var event linkDTO.LinkClickedEvent
		if err := json.Unmarshal(raw, &event); err != nil {
			t.Fatalf("invalid click payload: %v", err)
		}
		if event.EventID == "" {
			t.Fatal("expected event_id to be set")
		}
		if _, ok := seen[event.EventID]; ok {
			t.Fatalf("duplicate event_id %q", event.EventID)
		}
		seen[event.EventID] = struct{}{}
	}
}
