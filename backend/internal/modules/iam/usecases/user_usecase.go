package usecases

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type UserUsecase struct {
	users  entities.UserRepository
	roles  entities.RoleRepository
	events entities.AuthEventRepository
	auth   AuthUsecase
}

func NewUserUsecase(users entities.UserRepository, roles entities.RoleRepository, events entities.AuthEventRepository, auth AuthUsecase) UserUsecase {
	return UserUsecase{users: users, roles: roles, events: events, auth: auth}
}

func (u UserUsecase) List(ctx context.Context, filter entities.UserListFilter) ([]entities.User, sharedmodel.PaginationMeta, error) {
	res, err := u.users.List(ctx, filter)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	out := make([]entities.User, 0, len(res.Records))
	for _, rec := range res.Records {
		user, err := u.auth.Me(ctx, rec.ID)
		if err != nil {
			return nil, sharedmodel.PaginationMeta{}, err
		}
		out = append(out, user)
	}
	return out, sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, res.Total, sharedmodel.MaxDeliverableRows), nil
}

func (u UserUsecase) Approve(ctx context.Context, actorID, userID uuid.UUID, roleIDs []uuid.UUID) (entities.User, error) {
	if len(roleIDs) == 0 {
		return entities.User{}, sharedentities.ErrValidation
	}
	for _, roleID := range roleIDs {
		if _, err := u.roles.FindByID(ctx, roleID); err != nil {
			return entities.User{}, err
		}
	}
	if err := u.users.ReplaceRoles(ctx, userID, roleIDs); err != nil {
		return entities.User{}, err
	}
	stamp := time.Now().UTC()
	if err := u.setStatus(ctx, userID, entities.UserStatusActive, &actorID, &stamp, ""); err != nil {
		return entities.User{}, err
	}
	u.event(ctx, &actorID, &userID, entities.AuthEventUserApproved)
	return u.auth.Me(ctx, userID)
}

func (u UserUsecase) Reject(ctx context.Context, actorID, userID uuid.UUID, reason string) (entities.User, error) {
	if err := u.ensureNotLastOwner(ctx, userID, nil); err != nil {
		return entities.User{}, err
	}
	if err := u.users.ReplaceRoles(ctx, userID, nil); err != nil {
		return entities.User{}, err
	}
	if err := u.setStatus(ctx, userID, entities.UserStatusRejected, &actorID, nil, reason); err != nil {
		return entities.User{}, err
	}
	u.event(ctx, &actorID, &userID, entities.AuthEventUserRejected)
	return u.auth.Me(ctx, userID)
}

func (u UserUsecase) AssignRoles(ctx context.Context, actorID, userID uuid.UUID, roleIDs []uuid.UUID) (entities.User, error) {
	for _, roleID := range roleIDs {
		if _, err := u.roles.FindByID(ctx, roleID); err != nil {
			return entities.User{}, err
		}
	}
	if err := u.ensureNotLastOwner(ctx, userID, roleIDs); err != nil {
		return entities.User{}, err
	}
	if err := u.users.ReplaceRoles(ctx, userID, roleIDs); err != nil {
		return entities.User{}, err
	}
	u.event(ctx, &actorID, &userID, entities.AuthEventRolesChanged)
	return u.auth.Me(ctx, userID)
}

// ensureNotLastOwner prevents an operation from removing the only owner, which
// would lock every user out of IAM administration.
func (u UserUsecase) ensureNotLastOwner(ctx context.Context, userID uuid.UUID, newRoleIDs []uuid.UUID) error {
	currentRoles, err := u.rolesForUser(ctx, userID)
	if err != nil {
		return err
	}
	isOwner := false
	for _, role := range currentRoles {
		if role.IsOwner {
			isOwner = true
			break
		}
	}
	if !isOwner {
		return nil
	}
	for _, roleID := range newRoleIDs {
		role, err := u.roles.FindByID(ctx, roleID)
		if err != nil {
			return err
		}
		if role.IsOwner {
			return nil
		}
	}
	owners, err := u.users.CountOwners(ctx)
	if err != nil {
		return err
	}
	if owners <= 1 {
		return sharedentities.ErrConflict
	}
	return nil
}

func (u UserUsecase) rolesForUser(ctx context.Context, userID uuid.UUID) ([]entities.RoleSummary, error) {
	return u.users.FindRoles(ctx, userID)
}

func (u UserUsecase) UpdateStatus(ctx context.Context, actorID, userID uuid.UUID, status entities.UserStatus) (entities.User, error) {
	if status != entities.UserStatusActive && status != entities.UserStatusSuspended {
		return entities.User{}, sharedentities.ErrValidation
	}
	if status == entities.UserStatusSuspended {
		if err := u.ensureNotLastOwner(ctx, userID, nil); err != nil {
			return entities.User{}, err
		}
		if err := u.users.ReplaceRoles(ctx, userID, nil); err != nil {
			return entities.User{}, err
		}
	}
	if err := u.setStatus(ctx, userID, status, nil, nil, ""); err != nil {
		return entities.User{}, err
	}
	event := entities.AuthEventUserSuspended
	if status == entities.UserStatusActive {
		event = entities.AuthEventUserReactivated
	}
	u.event(ctx, &actorID, &userID, event)
	return u.auth.Me(ctx, userID)
}

func (u UserUsecase) setStatus(ctx context.Context, userID uuid.UUID, status entities.UserStatus, approvedBy *uuid.UUID, approvedAt *time.Time, reason string) error {
	record, err := u.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	record.Status = status
	record.ApprovedBy = approvedBy
	record.ApprovedAt = approvedAt
	record.RejectionReason = reason
	record.UpdatedAt = time.Now().UTC()
	return u.users.Update(ctx, record)
}

func (u UserUsecase) event(ctx context.Context, actor, subject *uuid.UUID, event string) {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return
	}
	_ = u.events.Create(ctx, entities.AuthEvent{ID: id, ActorUserID: actor, SubjectUserID: subject, Event: event, CreatedAt: time.Now().UTC()})
}
