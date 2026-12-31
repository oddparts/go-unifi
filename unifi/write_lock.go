package unifi

import (
	"context"
	"net/url"
	"path"
)

// writeLock is held from the read a write is based on until its answer.
type writeLock struct {
	turn  chan struct{} // holds one token while the lock is taken
	users int           // holder and waiters; writesMu guards it
}

// lockWrite waits for its turn to write to target, a path or a whole URL. Only
// calls in progress keep an entry in c.writes.
func (c *ApiClient) lockWrite(ctx context.Context, target string) (unlock func(), err error) {
	u, err := url.Parse(target)
	if err == nil && !u.IsAbs() { // DoFresh has resolved its path
		if target, err = c.resolve(target); err == nil {
			u, err = url.Parse(target)
		}
	}
	if err != nil {
		return nil, errBadURL
	}
	key := path.Clean(u.Path) // a query or a fragment names no other object

	c.writesMu.Lock()
	l := c.writes[key]
	if l == nil {
		l = &writeLock{turn: make(chan struct{}, 1)}
		if c.writes == nil {
			c.writes = map[string]*writeLock{}
		}
		c.writes[key] = l
	}
	l.users++
	c.writesMu.Unlock()

	leave := func() {
		c.writesMu.Lock()
		defer c.writesMu.Unlock()
		if l.users--; l.users == 0 {
			delete(c.writes, key)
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
