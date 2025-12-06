package pool

import (
	"errors"
	"net/http"
	"time"
)

var ErrPoolClosed = errors.New("connection pool is closed")

// Item represents a reusable HTTP client.
type Item struct {
	Client *http.Client
}

// Pool represents a simple connection pool.
type Pool struct {
	items chan *Item
	close chan struct{}
}

// NewPool creates a pool of size n.
func NewPool(size int, timeout time.Duration) *Pool {
	items := make(chan *Item, size)

	// Pre-create n HTTP clients
	for i := 0; i < size; i++ {
		tr := &http.Transport{
			MaxIdleConns:        1,
			MaxIdleConnsPerHost: 1,
			IdleConnTimeout:     timeout,
		}

		client := &http.Client{
			Transport: tr,
			Timeout:   3 * time.Second,
		}

		items <- &Item{Client: client}
	}

	return &Pool{
		items: items,
		close: make(chan struct{}),
	}
}

// Borrow fetches one client from the pool.
func (p *Pool) Borrow() (*Item, error) {
	select {
	case <-p.close:
		return nil, ErrPoolClosed
	case it := <-p.items:
		return it, nil
	}
}

// Return puts the client back into the pool.
func (p *Pool) Return(it *Item) error {
	select {
	case <-p.close:
		return ErrPoolClosed
	case p.items <- it:
		return nil
	}
}

// Close shuts down the pool.
func (p *Pool) Close() {
	close(p.close)
	close(p.items)
}
