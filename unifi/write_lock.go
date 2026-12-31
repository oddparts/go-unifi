package unifi

import (
	"context"
	"net/url"
)

// writeLock is held from the read a write is based on until its answer.
type writeLock struct {
	turn  chan struct{} // holds one token while the lock is taken
	users int           // holder and waiters; writesMu guards it
}

// lockWrite waits for its turn to write to path. Only calls in progress keep an
// entry in c.writes.
func (c *ApiClient) lockWrite(ctx context.Context, path string) (unlock func(), err error) {
	target, err := url.Parse(path)
	if err != nil {
		return nil, errBadURL
	}
	if !target.IsAbs() { // DoFresh passes a whole URL
		if path, err = c.resolve(path); err != nil {
			return nil, err
		}
	}

	c.writesMu.Lock()
	l := c.writes[path]
	if l == nil {
		l = &writeLock{turn: make(chan struct{}, 1)}
		if c.writes == nil {
			c.writes = map[string]*writeLock{}
		}
		c.writes[path] = l
	}
	l.users++
	c.writesMu.Unlock()

	leave := func() {
		c.writesMu.Lock()
		defer c.writesMu.Unlock()
		if l.users--; l.users == 0 {
			delete(c.writes, path)
		}
	}
	select {
	case l.turn <- struct{}{}:
		return func() { <-l.turn; leave() }, nil
	case <-ctx.Done():
		leave()
		return nil, ctx.Err()
	}
}
