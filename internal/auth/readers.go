package auth

import (
	"context"
	"slices"

	"pos/internal/domain"
)

type ActingUserReader struct {
	activeSession *ActiveSession
}

func NewActingUserReader(activeSession *ActiveSession) *ActingUserReader {
	return &ActingUserReader{activeSession: activeSession}
}

func (reader *ActingUserReader) FindActingUserWith(ctx context.Context, permission domain.PermissionCode) (domain.UserID, error) {
	snapshot, err := reader.activeSession.touch()
	if err != nil {
		return 0, err
	}
	if !slices.Contains(snapshot.permissionCodes, string(permission)) {
		return 0, ErrPermissionDenied
	}
	return snapshot.user.ID, nil
}
