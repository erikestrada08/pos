package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const (
	sessionSettingID = 1

	selectActiveUserByDocumentNumber = `
		SELECT user.id, user.role_id, role.name, user.document_number, user.full_name, user.pin_hash
		FROM user
		JOIN role ON role.id = user.role_id
		WHERE user.document_number = ?
			AND user.is_active = 1
			AND user.deleted_at IS NULL
			AND role.deleted_at IS NULL`

	selectPermissionCodesByRoleID = `
		SELECT DISTINCT permission.code
		FROM role_permission
		JOIN permission ON permission.id = role_permission.permission_id
		WHERE role_permission.role_id = ?
		ORDER BY permission.id`

	selectSessionSetting = `
		SELECT idle_timeout_minutes, lock_on_suspend
		FROM session_setting
		WHERE id = ?`
)

type Store struct {
	database *sql.DB
}

func NewStore(database *sql.DB) *Store {
	return &Store{database: database}
}

func (store *Store) FindActiveUserByDocumentNumber(ctx context.Context, documentNumber string) (User, error) {
	var user User
	err := store.database.QueryRowContext(ctx, selectActiveUserByDocumentNumber, documentNumber).
		Scan(&user.ID, &user.RoleID, &user.RoleName, &user.DocumentNumber, &user.FullName, &user.PinHash)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrInvalidCredentials
	}
	return user, wrapError("find active user by document number", err)
}

func (store *Store) FindPermissionCodesByRoleID(ctx context.Context, roleID RoleID) ([]string, error) {
	rows, err := store.database.QueryContext(ctx, selectPermissionCodesByRoleID, roleID)
	if err != nil {
		return nil, fmt.Errorf("find permission codes by role id: %w", err)
	}
	defer rows.Close()
	return scanPermissionCodes(rows)
}

func (store *Store) FindSessionSetting(ctx context.Context) (SessionSetting, error) {
	var setting SessionSetting
	err := store.database.QueryRowContext(ctx, selectSessionSetting, sessionSettingID).
		Scan(&setting.IdleTimeoutMinutes, &setting.LockOnSuspend)
	return setting, wrapError("find session setting", err)
}

func scanPermissionCodes(rows *sql.Rows) ([]string, error) {
	permissionCodes := []string{}
	for rows.Next() {
		var permissionCode string
		if err := rows.Scan(&permissionCode); err != nil {
			return nil, fmt.Errorf("scan permission code: %w", err)
		}
		permissionCodes = append(permissionCodes, permissionCode)
	}
	return permissionCodes, rows.Err()
}

func wrapError(action string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", action, err)
}
