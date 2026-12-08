package auth

import (
	"time"

	"pos/internal/domain"
)

type RoleID int64

type User struct {
	ID             domain.UserID
	RoleID         RoleID
	RoleName       string
	DocumentNumber string
	FullName       string
	PinHash        string
}

type SessionSetting struct {
	IdleTimeoutMinutes int64
	LockOnSuspend      bool
}

type sessionSnapshot struct {
	user            User
	permissionCodes []string
	setting         SessionSetting
}

func (setting SessionSetting) idleTimeout() time.Duration {
	return time.Duration(setting.IdleTimeoutMinutes) * time.Minute
}
