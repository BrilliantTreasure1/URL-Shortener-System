package link

import (
	entities "url-shortener/entities/link"

	"golang.org/x/sync/singleflight"
)

type Coalescer interface {
	Do(key string, fn func() (*entities.Link, error)) (*entities.Link, error, bool)
}

type SingleFlightCoalescer struct {
	group singleflight.Group
}

func NewSingleFlightCoalescer() *SingleFlightCoalescer {
	return &SingleFlightCoalescer{}
}

func (c *SingleFlightCoalescer) Do(key string, fn func() (*entities.Link, error)) (*entities.Link, error, bool) {
	v, err, shared := c.group.Do(key, func() (any, error) {
		return fn()
	})
	if err != nil {
		return nil, err, shared
	}
	if v == nil {
		return nil, nil, shared
	}

	link, ok := v.(*entities.Link)
	if !ok {
		return nil, nil, shared
	}

	return link, nil, shared
}
