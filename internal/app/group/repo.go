package group

import (
	"context"
	"database/sql"

	apperrors "github.com/harshit.sidhwa/SettleX/pkg/errors"
)

var (
	ErrGroupNotFound = apperrors.New("GROUP_NOT_FOUND", "group not found")
)

// Repository defines the interface for group data operations
type Repository interface {
	Create(ctx context.Context, group *Group, members []*GroupMember) error
	GetByID(ctx context.Context, id string) (*GroupWithMembers, error)
	ListByUserID(ctx context.Context, userID string) ([]*Group, error)
	AddMember(ctx context.Context, member *GroupMember) error
	GetMembers(ctx context.Context, groupID string) ([]*GroupMember, error)
	IsMember(ctx context.Context, groupID, userID string) (bool, error)
}

type repository struct {
	db *sql.DB
}

// NewRepository creates a new group repository
func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, group *Group, members []*GroupMember) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to begin transaction")
	}
	defer tx.Rollback()

	// Insert group
	groupQuery := `
		INSERT INTO ` + "`groups`" + ` (id, name, description, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err = tx.ExecContext(ctx, groupQuery,
		group.ID,
		group.Name,
		group.Description,
		group.CreatedBy,
		group.CreatedAt,
		group.UpdatedAt,
	)

	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to create group")
	}

	// Insert members
	memberQuery := `
		INSERT INTO group_members (id, group_id, user_id, role, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	for _, member := range members {
		_, err = tx.ExecContext(ctx, memberQuery,
			member.ID,
			member.GroupID,
			member.UserID,
			member.Role,
			member.CreatedAt,
			member.UpdatedAt,
		)

		if err != nil {
			return apperrors.Wrap(err, "DB_ERROR", "failed to add group member")
		}
	}

	if err := tx.Commit(); err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to commit transaction")
	}

	return nil
}

func (r *repository) GetByID(ctx context.Context, id string) (*GroupWithMembers, error) {
	groupQuery := `
		SELECT id, name, description, created_by, created_at, updated_at
		FROM ` + "`groups`" + `
		WHERE id = ?
	`

	var group Group
	err := r.db.QueryRowContext(ctx, groupQuery, id).Scan(
		&group.ID,
		&group.Name,
		&group.Description,
		&group.CreatedBy,
		&group.CreatedAt,
		&group.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrGroupNotFound
	}

	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get group")
	}

	members, err := r.GetMembers(ctx, id)
	if err != nil {
		return nil, err
	}

	return &GroupWithMembers{
		Group:   &group,
		Members: members,
	}, nil
}

func (r *repository) ListByUserID(ctx context.Context, userID string) ([]*Group, error) {
	query := `
		SELECT DISTINCT g.id, g.name, g.description, g.created_by, g.created_at, g.updated_at
		FROM ` + "`groups`" + ` g
		INNER JOIN group_members gm ON g.id = gm.group_id
		WHERE gm.user_id = ?
		ORDER BY g.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to list groups")
	}
	defer rows.Close()

	groups := make([]*Group, 0)
	for rows.Next() {
		var group Group
		if err := rows.Scan(
			&group.ID,
			&group.Name,
			&group.Description,
			&group.CreatedBy,
			&group.CreatedAt,
			&group.UpdatedAt,
		); err != nil {
			return nil, apperrors.Wrap(err, "DB_ERROR", "failed to scan group")
		}
		groups = append(groups, &group)
	}

	return groups, nil
}

func (r *repository) AddMember(ctx context.Context, member *GroupMember) error {
	query := `
		INSERT INTO group_members (id, group_id, user_id, role, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(ctx, query,
		member.ID,
		member.GroupID,
		member.UserID,
		member.Role,
		member.CreatedAt,
		member.UpdatedAt,
	)

	if err != nil {
		return apperrors.Wrap(err, "DB_ERROR", "failed to add member")
	}

	return nil
}

func (r *repository) GetMembers(ctx context.Context, groupID string) ([]*GroupMember, error) {
	query := `
		SELECT id, group_id, user_id, role, created_at, updated_at
		FROM group_members
		WHERE group_id = ?
		ORDER BY created_at
	`

	rows, err := r.db.QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, apperrors.Wrap(err, "DB_ERROR", "failed to get members")
	}
	defer rows.Close()

	members := make([]*GroupMember, 0)
	for rows.Next() {
		var member GroupMember
		if err := rows.Scan(
			&member.ID,
			&member.GroupID,
			&member.UserID,
			&member.Role,
			&member.CreatedAt,
			&member.UpdatedAt,
		); err != nil {
			return nil, apperrors.Wrap(err, "DB_ERROR", "failed to scan member")
		}
		members = append(members, &member)
	}

	return members, nil
}

func (r *repository) IsMember(ctx context.Context, groupID, userID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ?)`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, groupID, userID).Scan(&exists)
	if err != nil {
		return false, apperrors.Wrap(err, "DB_ERROR", "failed to check membership")
	}

	return exists, nil
}
