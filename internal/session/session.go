package session

import (
	"sync"
	"time"

	"github.com/eiker/eiker-tapi/internal/deepseek"
)

const (
	MaxHistoryMessages = 10
	SessionTimeout     = 30 * time.Minute
)

type Session struct {
	ID        string
	History   []deepseek.Message
	CreatedAt time.Time
	UpdatedAt time.Time
	mu        sync.RWMutex
}

type Manager struct {
	sessions sync.Map
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) GetOrCreate(sessionID string) *Session {
	if sessionID == "" {
		sessionID = generateSessionID()
	}

	existing, ok := m.sessions.Load(sessionID)
	if ok {
		sess := existing.(*Session)
		sess.mu.Lock()
		sess.UpdatedAt = time.Now()
		sess.mu.Unlock()
		return sess
	}

	sess := &Session{
		ID:        sessionID,
		History:   make([]deepseek.Message, 0, MaxHistoryMessages),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	m.sessions.Store(sessionID, sess)
	return sess
}

func (s *Session) AddMessage(msg deepseek.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.History = append(s.History, msg)
	s.UpdatedAt = time.Now()

	if len(s.History) > MaxHistoryMessages {
		s.History = s.History[len(s.History)-MaxHistoryMessages:]
	}
}

func (s *Session) GetHistory() []deepseek.Message {
	s.mu.RLock()
	defer s.mu.RUnlock()

	history := make([]deepseek.Message, len(s.History))
	copy(history, s.History)
	return history
}

func (s *Session) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.History = s.History[:0]
	s.UpdatedAt = time.Now()
}

func (m *Manager) CleanupExpired() {
	m.sessions.Range(func(key, value interface{}) bool {
		sess := value.(*Session)
		sess.mu.RLock()
		expired := time.Since(sess.UpdatedAt) > SessionTimeout
		sess.mu.RUnlock()

		if expired {
			m.sessions.Delete(key)
		}
		return true
	})
}

func generateSessionID() string {
	return "sess_" + time.Now().Format("20060102150405") + "_" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
		time.Sleep(1 * time.Nanosecond)
	}
	return string(b)
}
