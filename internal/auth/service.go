package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"alquilerbackend/internal/models"
	"alquilerbackend/internal/profiles"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type RegisterRequest struct {
	Email            string `json:"email"`
	Password         string `json:"password"`
	FirstName        string `json:"first_name"`
	PaternalLastName string `json:"paternal_last_name"`
	MaternalLastName string `json:"maternal_last_name"`
	DNI              string `json:"dni"`
	BirthDate        string `json:"birth_date"`
	Phone            string `json:"phone"`
	Address          string `json:"address"`
	IsTenant         *bool  `json:"is_tenant"`
	IsOwner          *bool  `json:"is_owner"`
	Occupants        *int   `json:"occupants"`
	HasPets          *bool  `json:"has_pets"`
	IsSmoker         *bool  `json:"is_smoker"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type UserResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type AuthResponse struct {
	Token        string            `json:"token"`
	RefreshToken string            `json:"refresh_token"`
	TokenType string            `json:"token_type"`
	ExpiresAt time.Time         `json:"expires_at"`
	User      UserResponse      `json:"user"`
	Profile   profiles.Response `json:"profile"`
}

type Service struct {
	db         *gorm.DB
	jwtSecret  string
	tokenTTL   time.Duration
	refreshTTL time.Duration
}

func NewService(db *gorm.DB, jwtSecret string, tokenTTL, refreshTTL time.Duration) *Service {
	return &Service{db: db, jwtSecret: jwtSecret, tokenTTL: tokenTTL, refreshTTL: refreshTTL}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (AuthResponse, error) {
	email, err := normalizeEmail(req.Email)
	if err != nil {
		return AuthResponse{}, err
	}
	if err := validatePassword(req.Password); err != nil {
		return AuthResponse{}, err
	}

	profile, err := profiles.BuildProfile(profiles.NewProfileInput{
		FirstName:        req.FirstName,
		PaternalLastName: req.PaternalLastName,
		MaternalLastName: req.MaternalLastName,
		DNI:              req.DNI,
		BirthDate:        req.BirthDate,
		Phone:            req.Phone,
		Address:          req.Address,
		IsTenant:         req.IsTenant,
		IsOwner:          req.IsOwner,
		Occupants:        req.Occupants,
		HasPets:          req.HasPets,
		IsSmoker:         req.IsSmoker,
	})
	if err != nil {
		return AuthResponse{}, err
	}

	var existingEmail int64
	if err := s.db.WithContext(ctx).Model(&models.User{}).Where("LOWER(email) = ?", email).Count(&existingEmail).Error; err != nil {
		return AuthResponse{}, fmt.Errorf("verificar correo: %w", err)
	}
	if existingEmail > 0 {
		return AuthResponse{}, ErrEmailInUse
	}

	var existingDNI int64
	if err := s.db.WithContext(ctx).Model(&models.UserProfile{}).Where("dni = ?", profile.DNI).Count(&existingDNI).Error; err != nil {
		return AuthResponse{}, fmt.Errorf("verificar DNI: %w", err)
	}
	if existingDNI > 0 {
		return AuthResponse{}, profiles.ErrDNIInUse
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResponse{}, fmt.Errorf("hash de contraseña: %w", err)
	}

	user := models.User{
		Name:         profiles.FullName(profile),
		Email:        email,
		PasswordHash: string(passwordHash),
		Role:         models.UserRoleUser,
		Status:       models.UserStatusActive,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrEmailInUse
			}
			return fmt.Errorf("crear usuario: %w", err)
		}

		profile.UserID = user.ID
		if err := tx.Create(&profile).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return profiles.ErrDNIInUse
			}
			return fmt.Errorf("crear perfil: %w", err)
		}

		return nil
	})
	if err != nil {
		return AuthResponse{}, err
	}

	return s.newAuthResponse(ctx, user, profile)
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (AuthResponse, error) {
	email, err := normalizeEmail(req.Email)
	if err != nil {
		return AuthResponse{}, ErrInvalidCredentials
	}
	if req.Password == "" {
		return AuthResponse{}, ErrInvalidCredentials
	}

	var user models.User
	if err := s.db.WithContext(ctx).Where("LOWER(email) = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return AuthResponse{}, ErrInvalidCredentials
		}
		return AuthResponse{}, fmt.Errorf("buscar usuario: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return AuthResponse{}, ErrInvalidCredentials
	}
	if user.Status != models.UserStatusActive {
		return AuthResponse{}, ErrUserDisabled
	}

	profile, err := s.getProfile(ctx, user.ID)
	if err != nil {
		return AuthResponse{}, err
	}

	return s.newAuthResponse(ctx, user, profile)
}

func (s *Service) GetByID(ctx context.Context, userID uint) (UserResponse, error) {
	var user models.User
	if err := s.db.WithContext(ctx).First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return UserResponse{}, ErrInvalidCredentials
		}
		return UserResponse{}, fmt.Errorf("buscar usuario: %w", err)
	}
	if user.Status != models.UserStatusActive {
		return UserResponse{}, ErrUserDisabled
	}

	return toUserResponse(user), nil
}

func (s *Service) ChangePassword(ctx context.Context, userID uint, req ChangePasswordRequest) error {
	if strings.TrimSpace(req.CurrentPassword) == "" || strings.TrimSpace(req.NewPassword) == "" {
		return fmt.Errorf("%w: current_password y new_password son requeridos", ErrValidation)
	}
	if err := validatePassword(req.NewPassword); err != nil {
		return err
	}
	if req.CurrentPassword == req.NewPassword {
		return fmt.Errorf("%w: la nueva contraseña debe ser diferente", ErrValidation)
	}

	var user models.User
	if err := s.db.WithContext(ctx).First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrInvalidCredentials
		}
		return fmt.Errorf("buscar usuario: %w", err)
	}
	if user.Status != models.UserStatusActive {
		return ErrUserDisabled
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		return ErrInvalidCredentials
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash de contraseña: %w", err)
	}
	if err := s.db.WithContext(ctx).Model(&user).Update("password_hash", string(hash)).Error; err != nil {
		return fmt.Errorf("actualizar contraseña: %w", err)
	}
	if err := s.db.WithContext(ctx).Model(&models.RefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", time.Now().UTC()).Error; err != nil {
		return fmt.Errorf("revocar sesiones: %w", err)
	}
	return nil
}

func (s *Service) getProfile(ctx context.Context, userID uint) (models.UserProfile, error) {
	var profile models.UserProfile
	if err := s.db.WithContext(ctx).First(&profile, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.UserProfile{}, profiles.ErrNotFound
		}
		return models.UserProfile{}, fmt.Errorf("buscar perfil: %w", err)
	}
	return profile, nil
}

func (s *Service) newAuthResponse(ctx context.Context, user models.User, profile models.UserProfile) (AuthResponse, error) {
	token, expiresAt, err := generateToken(user.ID, s.jwtSecret, s.tokenTTL)
	if err != nil {
		return AuthResponse{}, err
	}
	refreshToken, err := s.issueRefreshToken(ctx, user.ID)
	if err != nil {
		return AuthResponse{}, err
	}

	return AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresAt:    expiresAt,
		User:         toUserResponse(user),
		Profile:      profiles.ToResponse(profile),
	}, nil
}

func hashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (s *Service) issueRefreshToken(ctx context.Context, userID uint) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generar refresh token: %w", err)
	}
	raw := hex.EncodeToString(buf)
	record := models.RefreshToken{
		UserID:    userID,
		TokenHash: hashRefreshToken(raw),
		ExpiresAt: time.Now().UTC().Add(s.refreshTTL),
	}
	if err := s.db.WithContext(ctx).Create(&record).Error; err != nil {
		return "", fmt.Errorf("guardar refresh token: %w", err)
	}
	return raw, nil
}

func (s *Service) Refresh(ctx context.Context, raw string) (AuthResponse, error) {
	if strings.TrimSpace(raw) == "" {
		return AuthResponse{}, ErrInvalidCredentials
	}
	var record models.RefreshToken
	if err := s.db.WithContext(ctx).First(&record, "token_hash = ?", hashRefreshToken(raw)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return AuthResponse{}, ErrInvalidCredentials
		}
		return AuthResponse{}, fmt.Errorf("buscar refresh token: %w", err)
	}
	now := time.Now().UTC()
	if record.RevokedAt != nil || record.ExpiresAt.Before(now) {
		return AuthResponse{}, ErrInvalidCredentials
	}

	var user models.User
	if err := s.db.WithContext(ctx).First(&user, record.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return AuthResponse{}, ErrInvalidCredentials
		}
		return AuthResponse{}, fmt.Errorf("buscar usuario: %w", err)
	}
	if user.Status != models.UserStatusActive {
		return AuthResponse{}, ErrUserDisabled
	}
	profile, err := s.getProfile(ctx, user.ID)
	if err != nil {
		return AuthResponse{}, err
	}

	if err := s.db.WithContext(ctx).Model(&models.RefreshToken{}).
		Where("id = ? AND revoked_at IS NULL", record.ID).
		Update("revoked_at", now).Error; err != nil {
		return AuthResponse{}, fmt.Errorf("revocar refresh token: %w", err)
	}
	return s.newAuthResponse(ctx, user, profile)
}

func (s *Service) Logout(ctx context.Context, raw string) error {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return s.db.WithContext(ctx).Model(&models.RefreshToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", hashRefreshToken(raw)).
		Update("revoked_at", time.Now().UTC()).Error
}

func toUserResponse(user models.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}
}

func normalizeEmail(value string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(email)
	if err != nil || !strings.EqualFold(address.Address, email) {
		return "", fmt.Errorf("%w: correo inválido", ErrValidation)
	}

	parts := strings.SplitN(address.Address, "@", 2)
	if len(parts) != 2 || parts[0] == "" {
		return "", fmt.Errorf("%w: correo inválido", ErrValidation)
	}

	domain := parts[1]
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") || strings.Contains(domain, "..") {
		return "", fmt.Errorf("%w: correo inválido", ErrValidation)
	}

	return address.Address, nil
}

func validatePassword(password string) error {
	if len(password) < 8 || len(password) > 128 {
		return fmt.Errorf("%w: la contraseña debe tener entre 8 y 128 caracteres", ErrValidation)
	}
	return nil
}
