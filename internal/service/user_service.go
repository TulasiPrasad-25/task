package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/TulasiPrasad-25/go-user-age-api/db/sqlc"
	"github.com/TulasiPrasad-25/go-user-age-api/internal/models"
	"github.com/TulasiPrasad-25/go-user-age-api/internal/repository"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/zap"
)

var ErrDOBInFuture = errors.New("dob cannot be in the future")

type UserService struct {
	repo   repository.UserRepository
	logger *zap.Logger
	now    func() time.Time
}

func NewUserService(repo repository.UserRepository, logger *zap.Logger) *UserService {
	return &UserService{
		repo:   repo,
		logger: logger,
		now:    time.Now,
	}
}

func (s *UserService) Create(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	dob, err := parseDOB(req.Dob, s.now())
	if err != nil {
		return models.UserResponse{}, err
	}
	user, err := s.repo.Create(ctx, strings.TrimSpace(req.Name), toPGDate(dob))
	if err != nil {
		return models.UserResponse{}, err
	}
	s.logger.Info("user created", zap.Int32("user_id", user.ID))
	return toUserResponse(user), nil
}

func (s *UserService) GetByID(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserWithAgeResponse{}, err
	}
	return toUserWithAgeResponse(user, s.now()), nil
}

func (s *UserService) List(ctx context.Context, page, limit int32) ([]models.UserWithAgeResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit
	users, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	responses := make([]models.UserWithAgeResponse, 0, len(users))
	for _, user := range users {
		responses = append(responses, toUserWithAgeResponse(user, s.now()))
	}
	return responses, nil
}

func (s *UserService) Update(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	dob, err := parseDOB(req.Dob, s.now())
	if err != nil {
		return models.UserResponse{}, err
	}
	user, err := s.repo.Update(ctx, id, strings.TrimSpace(req.Name), toPGDate(dob))
	if err != nil {
		return models.UserResponse{}, err
	}
	s.logger.Info("user updated", zap.Int32("user_id", user.ID))
	return toUserResponse(user), nil
}

func (s *UserService) Delete(ctx context.Context, id int32) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.logger.Info("user deleted", zap.Int32("user_id", id))
	return nil
}

func parseDOB(value string, now time.Time) (time.Time, error) {
	dob, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return time.Time{}, err
	}
	today := truncateDate(now)
	if dob.After(today) {
		return time.Time{}, ErrDOBInFuture
	}
	return dob, nil
}

func toPGDate(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}

func toUserResponse(user sqlc.User) models.UserResponse {
	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  formatDOB(user.Dob),
	}
}

func toUserWithAgeResponse(user sqlc.User, now time.Time) models.UserWithAgeResponse {
	dob := user.Dob.Time
	return models.UserWithAgeResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  formatDOB(user.Dob),
		Age:  CalculateAge(dob, now),
	}
}

func formatDOB(dob pgtype.Date) string {
	if !dob.Valid {
		return ""
	}
	return dob.Time.Format(time.DateOnly)
}

func truncateDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func CalculateAge(dob, now time.Time) int {
	years := now.Year() - dob.Year()
	birthdayThisYear := time.Date(now.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, now.Location())
	if truncateDate(now).Before(birthdayThisYear) {
		years--
	}
	return years
}
