package auth

import (
	"slices"

	"pos/internal/domain"
)

type UserResource struct {
	ID       domain.UserID `json:"id"`
	FullName string        `json:"fullName"`
	Initials string        `json:"initials"`
	RoleName string        `json:"roleName"`
}

type SessionResource struct {
	User               UserResource `json:"user"`
	Permissions        []string     `json:"permissions"`
	IdleTimeoutMinutes int64        `json:"idleTimeoutMinutes"`
	LockOnSuspend      bool         `json:"lockOnSuspend"`
}

func toUserResource(user User) UserResource {
	return UserResource{
		ID:       user.ID,
		FullName: user.FullName,
		Initials: domain.InitialsOf(user.FullName),
		RoleName: user.RoleName,
	}
}

func toSessionResource(snapshot sessionSnapshot) SessionResource {
	return SessionResource{
		User:               toUserResource(snapshot.user),
		Permissions:        slices.Clone(snapshot.permissionCodes),
		IdleTimeoutMinutes: snapshot.setting.IdleTimeoutMinutes,
		LockOnSuspend:      snapshot.setting.LockOnSuspend,
	}
}
