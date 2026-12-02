package gateway

import (
	"crypto/sha256"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/rayakame/plsremind/hub/internal/auth"
	"github.com/rayakame/plsremind/hub/internal/delivery"
)

type sequenced struct {
	seq   int64
	frame []byte
}

// Session is what a client identified as. It outlives its connection for a
// while so that the client can come back and continue where it left off.
type Session struct {
	id        string
	hub       *Hub
	principal auth.Principal
	intents   []string
	// token and cookie are kept to check again later whether the client may still be here.
	token  string
	cookie string

	sendMu sync.Mutex

	mu          sync.Mutex
	conn        *conn
	seq         int64
	buffer      []sequenced
	bufferBytes int
	// released is set once the hub forgot the session and took its buffer off the budget.
	released   bool
	detachedAt time.Time
	createdAt  time.Time
	// handed holds the deliveries the client got since it last identified or
	// resumed. epoch counts those occasions: a delivery that was on its way to
	// the client when it resumed belongs to the past and is sent afresh instead.
	handed map[uuid.UUID]time.Time
	epoch  int

	box  *mailbox
	stop chan struct{}
	once sync.Once
	// initial and cursors belong to the session's goroutine. cursors holds, for
	// every user the session follows, the last event of theirs that it sent.
	initial []uuid.UUID
	cursors map[uuid.UUID]int64
	// seen remembers what the client was last told about each user, so that it
	// is only told again when something it can see has changed.
	seen map[uuid.UUID][sha256.Size]byte
}

// halt stops the session's goroutine.
func (s *Session) halt() {
	s.once.Do(func() { close(s.stop) })
}

func (s *Session) wants(intent string) bool {
	for _, have := range s.intents {
		if have == intent {
			return true
		}
	}
	return false
}

// release takes the session's buffer off the hub's budget for good.
func (s *Session) release() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hub.buffered.Add(-int64(s.bufferBytes))
	s.buffer, s.bufferBytes, s.released = nil, 0, true
}

// emit sends a dispatch. Numbered ones get the next number and are kept for resuming.
//
// Two locks are involved. sendMu keeps frames of one session in order on the
// wire and may be held for as long as a slow client takes. mu guards the
// session's state and is never held while writing, so that nothing else in the
// hub ever waits for a client.
func (s *Session) emit(event string, numbered bool, data any) {
	s.sendMu.Lock()
	defer s.sendMu.Unlock()

	s.mu.Lock()
	var seq *int64
	if numbered {
		s.seq++
		n := s.seq
		seq = &n
	}
	frame := encode(OpDispatch, data, seq, &event)
	s.hub.d.Metrics.Dispatch(event)
	if numbered && !s.released {
		s.buffer = append(s.buffer, sequenced{seq: s.seq, frame: frame})
		s.bufferBytes += len(frame)
		s.hub.buffered.Add(int64(len(frame)))
		// Dropping even the newest frame is safe: a resume that would need it is refused,
		// and the client starts over with a fresh sync.
		g := s.hub.d.Gateway
		for len(s.buffer) > 0 && (len(s.buffer) > g.BufferSize || s.bufferBytes > g.SessionBufferBytes || s.hub.buffered.Load() > int64(g.BufferBudget)) {
			s.bufferBytes -= len(s.buffer[0].frame)
			s.hub.buffered.Add(-int64(len(s.buffer[0].frame)))
			// The backing array would otherwise keep the frame alive after the budget let it go.
			s.buffer[0] = sequenced{}
			s.buffer = s.buffer[1:]
		}
	}
	c := s.conn
	s.mu.Unlock()

	if c != nil {
		c.send(frame)
	}
}

// claim reports whether the client still has to get a delivery, and notes that
// it now does. A delivery reaches a session by two ways, the login and the
// signal that it is new, and must go out only once.
func (s *Session) claim(id uuid.UUID) (epoch int, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.handed[id]; ok {
		return s.epoch, false
	}
	now := time.Now()
	if len(s.handed) >= 1024 {
		for old, at := range s.handed {
			if now.Sub(at) > delivery.Lifetime {
				delete(s.handed, old)
			}
		}
	}
	s.handed[id] = now
	return s.epoch, true
}

func (s *Session) unclaim(id uuid.UUID, epoch int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.epoch == epoch {
		delete(s.handed, id)
	}
}

// deliver sends a delivery that was made for the given epoch. If the client
// has resumed since, or is gone, the frame is dropped: the delivery is still
// open and is handed out with the next login.
func (s *Session) deliver(epoch int, id uuid.UUID, data any) {
	s.sendMu.Lock()
	defer s.sendMu.Unlock()

	s.mu.Lock()
	c := s.conn
	current := s.epoch == epoch
	if current && c == nil {
		delete(s.handed, id)
	}
	s.mu.Unlock()
	if !current || c == nil {
		return
	}
	event := "delivery.created"
	c.send(encode(OpDispatch, data, nil, &event))
	s.hub.d.Metrics.Dispatch(event)
}

func (s *Session) currentEpoch() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.epoch
}

// attached reports whether a client is currently connected.
func (s *Session) attached() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn != nil
}

// detach is called when the connection ends. The session stays for SessionTTL.
func (s *Session) detach(c *conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn == c {
		s.conn = nil
		s.detachedAt = time.Now()
	}
}

// expired reports whether the session has been without a connection for too long.
func (s *Session) expired(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn == nil && now.Sub(s.detachedAt) > s.hub.d.Gateway.SessionTTL
}

// end closes the session's connection, if any, with the given code.
func (s *Session) end(code int, reason string) {
	s.mu.Lock()
	c := s.conn
	s.conn = nil
	s.detachedAt = time.Time{}
	s.mu.Unlock()
	if c != nil {
		c.close(code, reason)
	}
}
