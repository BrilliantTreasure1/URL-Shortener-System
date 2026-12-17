package link

import (
	"context"
	"sync"
	"time"

	entities "url-shortener/entities/link"
	linkRepo "url-shortener/repository/link"
)

type mockLinkRepo struct {
	mu sync.Mutex

	createLink   *entities.Link
	createErr    error
	calledCreate bool

	createFromPoolLink      *entities.Link
	createFromPoolErr       error
	calledCreateFromPool    bool
	callCreateFromPoolUser  int
	callCreateFromPoolURL   string

	findByShortCodeLink   *entities.Link
	findByCode            map[string]*entities.Link
	findByShortCodeErr    error
	calledFindByShortCode bool
	findCount             int
	findDelay             time.Duration
	findInFlight          int
	findOverlap           bool

	disableLink          *entities.Link
	disableErr           error
	calledDisable        bool
	callDisableUserID    int
	callDisableShortCode string

	listLinks      []*entities.Link
	listTotal      int64
	listErr        error
	calledList     bool
	callListUserID int
	callListOffset int
	callListLimit  int
}

func (m *mockLinkRepo) Create(ctx context.Context, l *entities.Link) (*entities.Link, error) {
	m.calledCreate = true
	return m.createLink, m.createErr
}

func (m *mockLinkRepo) CreateFromPool(ctx context.Context, userID int, originalURL string) (*entities.Link, error) {
	m.calledCreateFromPool = true
	m.callCreateFromPoolUser = userID
	m.callCreateFromPoolURL = originalURL
	return m.createFromPoolLink, m.createFromPoolErr
}

func (m *mockLinkRepo) FindByShortCode(shortCode string) (*entities.Link, error) {
	m.mu.Lock()
	m.calledFindByShortCode = true
	m.findCount++
	m.findInFlight++
	if m.findInFlight > 1 {
		m.findOverlap = true
	}
	delay := m.findDelay
	err := m.findByShortCodeErr
	link := m.findByShortCodeLink
	if m.findByCode != nil {
		if found, ok := m.findByCode[shortCode]; ok {
			link = found
		}
	}
	m.mu.Unlock()

	if delay > 0 {
		time.Sleep(delay)
	}

	m.mu.Lock()
	m.findInFlight--
	m.mu.Unlock()

	return link, err
}

func (m *mockLinkRepo) overlappedFinds() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.findOverlap
}

func (m *mockLinkRepo) finds() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.findCount
}

func (m *mockLinkRepo) ListByUserID(userID int, offset int, limit int) ([]*entities.Link, int64, error) {
	m.calledList = true
	m.callListUserID = userID
	m.callListOffset = offset
	m.callListLimit = limit
	return m.listLinks, m.listTotal, m.listErr
}

func (m *mockLinkRepo) DisableLink(userID int, shortCode string) (*entities.Link, error) {
	m.calledDisable = true
	m.callDisableUserID = userID
	m.callDisableShortCode = shortCode
	return m.disableLink, m.disableErr
}

var _ linkRepo.LinkRepository = (*mockLinkRepo)(nil)
