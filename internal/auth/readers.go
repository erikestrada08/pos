package auth

import (
	"context"

	"pos/internal/domain"
)

type ActingUserReader struct {
	activeSession *ActiveSession
}

func NewActingUserReader(activeSession *ActiveSession) *ActingUserReader {
	return &ActingUserReader{activeSession: activeSession}
}

func (reader *ActingUserReader) FindActingUserID(ctx context.Context) (domain.UserID, error) {
	snapshot, err := reader.activeSession.touch()
	if err != nil {
		return 0, err
	}
	return snapshot.user.ID, nil
}
