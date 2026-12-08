package auth

import (
	"sync"
	"time"
)

const maxSessionDuration = 12 * time.Hour

type Clock interface {
	Now() time.Time
}

type WallClock struct{}

type ActiveSession struct {
	mutex          sync.Mutex
	snapshot       *sessionSnapshot
	startedAt      time.Time
	lastActivityAt time.Time
	clock          Clock
}

func (clock WallClock) Now() time.Time {
	return time.Now().Round(0)
}

func NewActiveSession(clock Clock) *ActiveSession {
	return &ActiveSession{clock: clock}
}

func (session *ActiveSession) start(snapshot sessionSnapshot) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	session.snapshot = &snapshot
	session.startedAt = session.clock.Now()
	session.lastActivityAt = session.startedAt
}

func (session *ActiveSession) current() (sessionSnapshot, error) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	return session.currentWhileLocked()
}

func (session *ActiveSession) currentWhileLocked() (sessionSnapshot, error) {
	if session.snapshot == nil {
		return sessionSnapshot{}, ErrSessionRequired
	}
	if session.isExpired(session.clock.Now()) {
		session.snapshot = nil
		return sessionSnapshot{}, ErrSessionRequired
	}
	return *session.snapshot, nil
}

func (session *ActiveSession) isExpired(now time.Time) bool {
	isIdleTooLong := now.Sub(session.lastActivityAt) >= session.snapshot.setting.idleTimeout()
	return isIdleTooLong || now.Sub(session.startedAt) >= maxSessionDuration
}

func (session *ActiveSession) touch() (sessionSnapshot, error) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	snapshot, err := session.currentWhileLocked()
	if err != nil {
		return sessionSnapshot{}, err
	}
	session.lastActivityAt = session.clock.Now()
	return snapshot, nil
}

func (session *ActiveSession) end() {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	session.snapshot = nil
}

func (session *ActiveSession) endIfLocksOnSuspend() bool {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	if session.snapshot == nil || !session.snapshot.setting.LockOnSuspend {
		return false
	}
	session.snapshot = nil
	return true
}
