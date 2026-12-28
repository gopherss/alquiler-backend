package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"alquilerbackend/internal/models"
	"alquilerbackend/internal/pagination"

	"gorm.io/gorm"
)

var (
	ErrNotFound   = errors.New("usuario no encontrado")
	ErrValidation = errors.New("datos inválidos")
)

type UserResponse struct {
	ID             uint       `json:"id"`
	Name           string     `json:"name"`
	Email          string     `json:"email"`
	Role           string     `json:"role"`
	Status         string     `json:"status"`
	DisabledAt     *time.Time `json:"disabled_at,omitempty"`
	DisabledReason string     `json:"disabled_reason,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type StatusRequest struct {
	Status string  `json:"status"`
	Reason *string `json:"reason"`
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

type ContactResponse struct {
	Email string `json:"email"`
}

func (s *Service) GetContactEmail(ctx context.Context) (ContactResponse, error) {
	var u models.User
	err := s.db.WithContext(ctx).
		Where("role = ? AND status = ?", models.UserRoleAdmin, models.UserStatusActive).
		Order("id ASC").First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ContactResponse{}, ErrNotFound
		}
		return ContactResponse{}, fmt.Errorf("buscar contacto admin: %w", err)
	}
	return ContactResponse{Email: u.Email}, nil
}

func (s *Service) ListUsers(ctx context.Context, p pagination.Params) (pagination.Result[UserResponse], error) {
	base := s.db.WithContext(ctx).Model(&models.User{})
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return pagination.Result[UserResponse]{}, fmt.Errorf("contar usuarios: %w", err)
	}
	var users []models.User
	if err := base.Order("id DESC").Limit(p.Limit).Offset(p.Offset).Find(&users).Error; err != nil {
		return pagination.Result[UserResponse]{}, fmt.Errorf("listar usuarios: %w", err)
	}
	res := make([]UserResponse, 0, len(users))
	for _, u := range users {
		res = append(res, toResponse(u))
	}
	return pagination.NewResult(res, p.Page, p.Limit, total), nil
}

func (s *Service) UpdateStatus(ctx context.Context, userID uint, req StatusRequest) (UserResponse, error) {
	status := strings.TrimSpace(req.Status)
	if status != models.UserStatusActive && status != models.UserStatusDisabled {
		return UserResponse{}, fmt.Errorf("%w: status debe ser active o disabled", ErrValidation)
	}

	var user models.User
	if err := s.db.WithContext(ctx).First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return UserResponse{}, ErrNotFound
		}
		return UserResponse{}, fmt.Errorf("buscar usuario: %w", err)
	}

	if user.Role == models.UserRoleAdmin && status == models.UserStatusDisabled {
		return UserResponse{}, fmt.Errorf("%w: no se puede deshabilitar un admin", ErrValidation)
	}

	user.Status = status
	if status == models.UserStatusDisabled {
		now := time.Now().UTC()
		user.DisabledAt = &now
		if req.Reason != nil {
			user.DisabledReason = strings.TrimSpace(*req.Reason)
		}
	} else {
		user.DisabledAt = nil
		user.DisabledReason = ""
	}

	if err := s.db.WithContext(ctx).Save(&user).Error; err != nil {
		return UserResponse{}, fmt.Errorf("actualizar estado: %w", err)
	}
	return toResponse(user), nil
}

func toResponse(u models.User) UserResponse {
	return UserResponse{
		ID: u.ID, Name: u.Name, Email: u.Email, Role: u.Role, Status: u.Status,
		DisabledAt: u.DisabledAt, DisabledReason: u.DisabledReason, CreatedAt: u.CreatedAt,
	}
}
