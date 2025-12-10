package group

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/harshit.sidhwa/SettleX/pkg/errors"
)

// Service defines the group business logic interface
type Service interface {
	CreateGroup(ctx context.Context, req *CreateGroupRequest) (*GroupWithMembers, error)
	GetGroup(ctx context.Context, id string) (*GroupWithMembers, error)
	ListUserGroups(ctx context.Context, userID string) ([]*Group, error)
	AddMember(ctx context.Context, req *AddMemberRequest) error
	GetMembers(ctx context.Context, groupID string) ([]*GroupMember, error)
}

type service struct {
	repo Repository
}

// NewService creates a new group service
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateGroup(ctx context.Context, req *CreateGroupRequest) (*GroupWithMembers, error) {
	if err := s.validateCreateGroupRequest(req); err != nil {
		return nil, err
	}

	now := time.Now().UnixMilli()
	group := &Group{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   req.CreatedBy,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// Create members list - creator is always admin
	members := make([]*GroupMember, 0)

	// Add creator as admin
	creatorMember := &GroupMember{
		ID:        uuid.New().String(),
		GroupID:   group.ID,
		UserID:    req.CreatedBy,
		Role:      "admin",
		CreatedAt: now,
		UpdatedAt: now,
	}
	members = append(members, creatorMember)

	// Add other members
	for _, userID := range req.MemberIDs {
		if userID == req.CreatedBy {
			continue // Skip creator (already added as admin)
		}

		member := &GroupMember{
			ID:        uuid.New().String(),
			GroupID:   group.ID,
			UserID:    userID,
			Role:      "member",
			CreatedAt: now,
			UpdatedAt: now,
		}
		members = append(members, member)
	}

	if err := s.repo.Create(ctx, group, members); err != nil {
		return nil, err
	}

	return &GroupWithMembers{
		Group:   group,
		Members: members,
	}, nil
}

func (s *service) GetGroup(ctx context.Context, id string) (*GroupWithMembers, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) ListUserGroups(ctx context.Context, userID string) ([]*Group, error) {
	return s.repo.ListByUserID(ctx, userID)
}

func (s *service) AddMember(ctx context.Context, req *AddMemberRequest) error {
	if err := s.validateAddMemberRequest(req); err != nil {
		return err
	}

	// Check if group exists
	_, err := s.repo.GetByID(ctx, req.GroupID)
	if err != nil {
		return err
	}

	// Check if user is already a member
	isMember, err := s.repo.IsMember(ctx, req.GroupID, req.UserID)
	if err != nil {
		return err
	}

	if isMember {
		return apperrors.New("ALREADY_MEMBER", "user is already a member of this group")
	}

	now := time.Now().UnixMilli()
	member := &GroupMember{
		ID:        uuid.New().String(),
		GroupID:   req.GroupID,
		UserID:    req.UserID,
		Role:      req.Role,
		CreatedAt: now,
		UpdatedAt: now,
	}

	return s.repo.AddMember(ctx, member)
}

func (s *service) GetMembers(ctx context.Context, groupID string) ([]*GroupMember, error) {
	return s.repo.GetMembers(ctx, groupID)
}

func (s *service) validateCreateGroupRequest(req *CreateGroupRequest) error {
	if req.Name == "" {
		return fmt.Errorf("%w: group name is required", apperrors.ErrInvalidInput)
	}

	if req.CreatedBy == "" {
		return fmt.Errorf("%w: created_by is required", apperrors.ErrInvalidInput)
	}

	return nil
}

func (s *service) validateAddMemberRequest(req *AddMemberRequest) error {
	if req.GroupID == "" {
		return fmt.Errorf("%w: group_id is required", apperrors.ErrInvalidInput)
	}

	if req.UserID == "" {
		return fmt.Errorf("%w: user_id is required", apperrors.ErrInvalidInput)
	}

	if req.Role != "admin" && req.Role != "member" {
		return fmt.Errorf("%w: role must be 'admin' or 'member'", apperrors.ErrInvalidInput)
	}

	return nil
}
