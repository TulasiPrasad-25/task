package repository

import (
	"context"
	"errors"

	"github.com/TulasiPrasad-25/go-user-age-api/db/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	Create(ctx context.Context, name string, dob pgtype.Date) (sqlc.User, error)
	GetByID(ctx context.Context, id int32) (sqlc.User, error)
	List(ctx context.Context, limit, offset int32) ([]sqlc.User, error)
	Update(ctx context.Context, id int32, name string, dob pgtype.Date) (sqlc.User, error)
	Delete(ctx context.Context, id int32) error
}

type SQLCUserRepository struct {
	queries *sqlc.Queries
}

func NewUserRepository(queries *sqlc.Queries) *SQLCUserRepository {
	return &SQLCUserRepository{queries: queries}
}

func (r *SQLCUserRepository) Create(ctx context.Context, name string, dob pgtype.Date) (sqlc.User, error) {
	return r.queries.CreateUser(ctx, sqlc.CreateUserParams{Name: name, Dob: dob})
}

func (r *SQLCUserRepository) GetByID(ctx context.Context, id int32) (sqlc.User, error) {
	user, err := r.queries.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.User{}, ErrUserNotFound
	}
	return user, err
}

func (r *SQLCUserRepository) List(ctx context.Context, limit, offset int32) ([]sqlc.User, error) {
	return r.queries.ListUsers(ctx, sqlc.ListUsersParams{Limit: limit, Offset: offset})
}

func (r *SQLCUserRepository) Update(ctx context.Context, id int32, name string, dob pgtype.Date) (sqlc.User, error) {
	user, err := r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{ID: id, Name: name, Dob: dob})
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.User{}, ErrUserNotFound
	}
	return user, err
}

func (r *SQLCUserRepository) Delete(ctx context.Context, id int32) error {
	if _, err := r.GetByID(ctx, id); err != nil {
		return err
	}
	return r.queries.DeleteUser(ctx, id)
}
