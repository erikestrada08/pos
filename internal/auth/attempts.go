package auth

import (
	"errors"
	"sync"
	"time"
)

const (
	maxFailedAttempts = 5
	lockoutDuration   = 5 * time.Minute
)

type failedAttempts struct {
	count         int
	lastFailureAt time.Time
	lockedUntil   time.Time
}

type LoginThrottle struct {
	mutex                          sync.Mutex
	failedAttemptsByDocumentNumber map[string]failedAttempts
	clock                          Clock
}

func NewLoginThrottle(clock Clock) *LoginThrottle {
	return &LoginThrottle{failedAttemptsByDocumentNumber: map[string]failedAttempts{}, clock: clock}
}

func (throttle *LoginThrottle) ensureNotLocked(documentNumber string) error {
	throttle.mutex.Lock()
	defer throttle.mutex.Unlock()
	if throttle.clock.Now().Before(throttle.failedAttemptsByDocumentNumber[documentNumber].lockedUntil) {
		return ErrTooManyAttempts
	}
	return nil
}

func (throttle *LoginThrottle) record(documentNumber string, authenticationError error) {
	if authenticationError == nil {
		throttle.reset(documentNumber)
		return
	}
	if errors.Is(authenticationError, ErrInvalidCredentials) {
		throttle.recordFailure(documentNumber)
	}
}

func (throttle *LoginThrottle) reset(documentNumber string) {
	throttle.mutex.Lock()
	defer throttle.mutex.Unlock()
	delete(throttle.failedAttemptsByDocumentNumber, documentNumber)
}

func (throttle *LoginThrottle) recordFailure(documentNumber string) {
	throttle.mutex.Lock()
	defer throttle.mutex.Unlock()
	now := throttle.clock.Now()
	throttle.deleteExpiredAttemptsWhileLocked(now)
	attempts := throttle.failedAttemptsByDocumentNumber[documentNumber]
	throttle.failedAttemptsByDocumentNumber[documentNumber] = withFailureAt(attempts, now)
}

func withFailureAt(attempts failedAttempts, now time.Time) failedAttempts {
	attempts.count++
	attempts.lastFailureAt = now
	if attempts.count < maxFailedAttempts {
		return attempts
	}
	return failedAttempts{lastFailureAt: now, lockedUntil: now.Add(lockoutDuration)}
}

func (throttle *LoginThrottle) deleteExpiredAttemptsWhileLocked(now time.Time) {
	for documentNumber, attempts := range throttle.failedAttemptsByDocumentNumber {
		if !attempts.hasExpired(now) {
			continue
		}
		delete(throttle.failedAttemptsByDocumentNumber, documentNumber)
	}
}

func (attempts failedAttempts) hasExpired(now time.Time) bool {
	return !now.Before(attempts.lockedUntil) && now.Sub(attempts.lastFailureAt) >= lockoutDuration
}
