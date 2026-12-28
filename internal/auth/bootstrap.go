package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"alquilerbackend/internal/config"
	"alquilerbackend/internal/models"
	"alquilerbackend/internal/profiles"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func EnsureAdmin(ctx context.Context, db *gorm.DB, cfg config.Config) error {
	email := strings.ToLower(strings.TrimSpace(cfg.AdminEmail))
	password := cfg.AdminPassword
	if email == "" && password == "" {
		return nil
	}
	if email == "" || password == "" {
		return fmt.Errorf("ADMIN_EMAIL y ADMIN_PASSWORD deben configurarse juntos")
	}
	if err := validatePassword(password); err != nil {
		return fmt.Errorf("admin password: %w", err)
	}

	profile, err := profiles.BuildProfile(profiles.NewProfileInput{
		FirstName:        cfg.AdminFirstName,
		PaternalLastName: cfg.AdminPaternalLastName,
		MaternalLastName: cfg.AdminMaternalLastName,
		DNI:              cfg.AdminDNI,
		BirthDate:        cfg.AdminBirthDate,
		Phone:            cfg.AdminPhone,
		Address:          cfg.AdminAddress,
		IsTenant:         boolPtr(false),
		IsOwner:          boolPtr(false),
		Occupants:        intPtr(1),
	})
	if err != nil {
		return fmt.Errorf("admin profile: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user models.User
		err := tx.Where("LOWER(email) = ?", email).First(&user).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			user = models.User{
				Name:         profiles.FullName(profile),
				Email:        email,
				PasswordHash: string(hash),
				Role:         models.UserRoleAdmin,
				Status:       models.UserStatusActive,
			}
			if err := tx.Create(&user).Error; err != nil {
				return fmt.Errorf("crear admin: %w", err)
			}
		case err != nil:
			return fmt.Errorf("buscar admin: %w", err)
		default:
			user.Name = profiles.FullName(profile)
			user.PasswordHash = string(hash)
			user.Role = models.UserRoleAdmin
			user.Status = models.UserStatusActive
			user.DisabledAt = nil
			user.DisabledReason = ""
			if err := tx.Save(&user).Error; err != nil {
				return fmt.Errorf("actualizar admin: %w", err)
			}
		}

		profile.UserID = user.ID
		var existing models.UserProfile
		err = tx.First(&existing, user.ID).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			if err := tx.Create(&profile).Error; err != nil {
				return fmt.Errorf("crear perfil admin: %w", err)
			}
		case err != nil:
			return fmt.Errorf("buscar perfil admin: %w", err)
		default:
			profile.CreatedAt = existing.CreatedAt
			if err := tx.Save(&profile).Error; err != nil {
				return fmt.Errorf("actualizar perfil admin: %w", err)
			}
		}
		return nil
	})
}

func boolPtr(v bool) *bool { return &v }
func intPtr(v int) *int    { return &v }
