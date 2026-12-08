package auth

import (
	"context"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	suspendCheckInterval      = 5 * time.Second
	suspendDetectionThreshold = 30 * time.Second
	sessionLockedEvent        = "session:locked"
	lockReasonSuspend         = "suspend"
)

type SessionLockNotifier interface {
	NotifySessionLocked(ctx context.Context, reason string)
}

type RuntimeLockNotifier struct{}

type SuspendWatcher struct {
	activeSession  *ActiveSession
	clock          Clock
	notifier       SessionLockNotifier
	previousTickAt time.Time
}

func (notifier RuntimeLockNotifier) NotifySessionLocked(ctx context.Context, reason string) {
	runtime.EventsEmit(ctx, sessionLockedEvent, reason)
}

func NewSuspendWatcher(activeSession *ActiveSession, clock Clock, notifier SessionLockNotifier) *SuspendWatcher {
	return &SuspendWatcher{activeSession: activeSession, clock: clock, notifier: notifier, previousTickAt: clock.Now()}
}

func (watcher *SuspendWatcher) Start(ctx context.Context) {
	watcher.previousTickAt = watcher.clock.Now()
	go watcher.watch(ctx)
}

func (watcher *SuspendWatcher) watch(ctx context.Context) {
	ticker := time.NewTicker(suspendCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			watcher.checkTick(ctx)
		}
	}
}

func (watcher *SuspendWatcher) checkTick(ctx context.Context) {
	now := watcher.clock.Now()
	hasSuspended := detectSuspend(watcher.previousTickAt, now)
	watcher.previousTickAt = now
	if !hasSuspended {
		return
	}
	watcher.lockAfterSuspend(ctx)
}

func detectSuspend(previousTickAt time.Time, now time.Time) bool {
	return now.Sub(previousTickAt) > suspendDetectionThreshold
}

func (watcher *SuspendWatcher) lockAfterSuspend(ctx context.Context) {
	if !watcher.activeSession.endIfLocksOnSuspend() {
		return
	}
	watcher.notifier.NotifySessionLocked(ctx, lockReasonSuspend)
}
