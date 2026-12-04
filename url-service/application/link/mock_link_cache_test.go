package link

import (
	"sync"

	entities "url-shortener/entities/link"
	messagequeue "url-shortener/message-queue"
	linkCache "url-shortener/repository/cache"
)

type mockLinkCache struct {
	mu sync.Mutex

	hitLink   *entities.Link
	hitFound  bool
	hitErr    error
	calledGet bool
	getCount  int

	setErr    error
	calledSet bool
	setCount  int
	setLink   *entities.Link
	remember  bool

	deleteErr    error
	calledDelete bool
	deleteCode   string
}

func (m *mockLinkCache) Get(shortCode string) (*entities.Link, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.calledGet = true
	m.getCount++
	return m.hitLink, m.hitFound, m.hitErr
}

func (m *mockLinkCache) Set(link *entities.Link) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.calledSet = true
	m.setCount++
	m.setLink = link
	if m.remember && m.setErr == nil {
		m.hitLink = link
		m.hitFound = true
		m.hitErr = nil
	}
	return m.setErr
}

func (m *mockLinkCache) Delete(shortCode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.calledDelete = true
	m.deleteCode = shortCode
	return m.deleteErr
}

func (m *mockLinkCache) gets() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.getCount
}

func (m *mockLinkCache) sets() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.setCount
}

type mockQueue struct {
	mu sync.Mutex

	publishErr error

	calledPublish bool
	publishCount  int
	routingKey    string
	payload       []byte
	payloads      [][]byte
}

func (m *mockQueue) Publish(routingKey string, payload []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.calledPublish = true
	m.publishCount++
	m.routingKey = routingKey
	m.payload = payload
	m.payloads = append(m.payloads, append([]byte(nil), payload...))
	return m.publishErr
}

func (m *mockQueue) publishes() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.publishCount
}

var _ linkCache.LinkCache = (*mockLinkCache)(nil)
var _ messagequeue.Rabbitmq = (*mockQueue)(nil)
