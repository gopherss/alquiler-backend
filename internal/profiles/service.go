package profiles

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"alquilerbackend/internal/models"

	"gorm.io/gorm"
)

var (
	ErrValidation = errors.New("datos inválidos")
	ErrNotFound   = errors.New("perfil no encontrado")
	ErrDNIInUse   = errors.New("el DNI ya está registrado")
)

var dniPattern = regexp.MustCompile(`^\d{8}$`)
var namePattern = regexp.MustCompile(`^[\p{L}][\p{L}'’.\- ]*$`)
var phonePattern = regexp.MustCompile(`^\d{9}$`)

type SaveRequest struct {
	FirstName        *string `json:"first_name"`
	PaternalLastName *string `json:"paternal_last_name"`
	MaternalLastName *string `json:"maternal_last_name"`
	DNI              *string `json:"dni"`
	BirthDate        *string `json:"birth_date"`
	Phone            *string `json:"phone"`
	Address          *string `json:"address"`
	IsTenant         *bool   `json:"is_tenant"`
	IsOwner          *bool   `json:"is_owner"`
	Occupants        *int    `json:"occupants"`
	HasPets          *bool   `json:"has_pets"`
	IsSmoker         *bool   `json:"is_smoker"`
	ContactWhatsapp  *bool   `json:"contact_whatsapp"`
}

type NewProfileInput struct {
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
	ContactWhatsapp  *bool  `json:"contact_whatsapp"`
}

type Response struct {
	UserID           uint       `json:"user_id"`
	FirstName        string     `json:"first_name"`
	PaternalLastName string     `json:"paternal_last_name"`
	MaternalLastName string     `json:"maternal_last_name"`
	DNI              string     `json:"dni"`
	BirthDate        string     `json:"birth_date"`
	Phone            string     `json:"phone"`
	ContactWhatsapp  bool       `json:"contact_whatsapp"`
	Address          string     `json:"address"`
	IsTenant         bool       `json:"is_tenant"`
	IsOwner          bool       `json:"is_owner"`
	Occupants        int        `json:"occupants"`
	HasPets          bool       `json:"has_pets"`
	IsSmoker         bool       `json:"is_smoker"`
	Status           string     `json:"status"`
	CompletedAt      *time.Time `json:"completed_at"`
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Get(ctx context.Context, userID uint) (Response, error) {
	var profile models.UserProfile
	if err := s.db.WithContext(ctx).First(&profile, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Response{}, ErrNotFound
		}
		return Response{}, fmt.Errorf("buscar perfil: %w", err)
	}

	return toResponse(profile), nil
}

func BuildProfile(input NewProfileInput) (models.UserProfile, error) {
	profile := models.UserProfile{
		FirstName:        normalizeText(input.FirstName),
		PaternalLastName: normalizeText(input.PaternalLastName),
		MaternalLastName: normalizeText(input.MaternalLastName),
		DNI:              normalizeText(input.DNI),
		Phone:            normalizeText(input.Phone),
		Address:          normalizeText(input.Address),
		Occupants:        1,
		ContactWhatsapp:  true,
		Status:           models.ProfileStatusIncomplete,
	}

	if strings.TrimSpace(input.BirthDate) == "" {
		return models.UserProfile{}, fmt.Errorf("%w: birth_date es requerido", ErrValidation)
	}
	birthDate, err := time.Parse("2006-01-02", strings.TrimSpace(input.BirthDate))
	if err != nil {
		return models.UserProfile{}, fmt.Errorf("%w: birth_date debe tener formato YYYY-MM-DD", ErrValidation)
	}
	profile.BirthDate = birthDate

	if input.IsTenant != nil {
		profile.IsTenant = *input.IsTenant
	}
	if input.IsOwner != nil {
		profile.IsOwner = *input.IsOwner
	}
	if input.Occupants != nil {
		profile.Occupants = *input.Occupants
	}
	if input.HasPets != nil {
		profile.HasPets = *input.HasPets
	}
	if input.IsSmoker != nil {
		profile.IsSmoker = *input.IsSmoker
	}
	if input.ContactWhatsapp != nil {
		profile.ContactWhatsapp = *input.ContactWhatsapp
	}

	if err := validateProfile(profile); err != nil {
		return models.UserProfile{}, err
	}

	now := time.Now().UTC()
	profile.Status = models.ProfileStatusComplete
	profile.CompletedAt = &now
	return profile, nil
}

func (s *Service) Upsert(ctx context.Context, userID uint, req SaveRequest) (Response, error) {
	if userID == 0 {
		return Response{}, ErrValidation
	}

	var profile models.UserProfile
	err := s.db.WithContext(ctx).First(&profile, userID).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return Response{}, fmt.Errorf("buscar perfil: %w", err)
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		profile = models.UserProfile{
			UserID:    userID,
			Occupants:       1,
			ContactWhatsapp: true,
			Status:          models.ProfileStatusIncomplete,
		}
	}

	applyString(req.FirstName, &profile.FirstName)
	applyString(req.PaternalLastName, &profile.PaternalLastName)
	applyString(req.MaternalLastName, &profile.MaternalLastName)
	applyString(req.DNI, &profile.DNI)
	applyString(req.Phone, &profile.Phone)
	applyString(req.Address, &profile.Address)

	if req.BirthDate != nil {
		birthDate, err := time.Parse("2006-01-02", strings.TrimSpace(*req.BirthDate))
		if err != nil {
			return Response{}, fmt.Errorf("%w: birth_date debe tener formato YYYY-MM-DD", ErrValidation)
		}
		profile.BirthDate = birthDate
	}
	if req.IsTenant != nil {
		profile.IsTenant = *req.IsTenant
	}
	if req.IsOwner != nil {
		profile.IsOwner = *req.IsOwner
	}
	if req.Occupants != nil {
		profile.Occupants = *req.Occupants
	}
	if req.HasPets != nil {
		profile.HasPets = *req.HasPets
	}
	if req.IsSmoker != nil {
		profile.IsSmoker = *req.IsSmoker
	}
	if req.ContactWhatsapp != nil {
		profile.ContactWhatsapp = *req.ContactWhatsapp
	}

	if err := validateProfile(profile); err != nil {
		return Response{}, err
	}

	var count int64
	if err := s.db.WithContext(ctx).Model(&models.UserProfile{}).
		Where("dni = ? AND user_id <> ?", profile.DNI, userID).
		Count(&count).Error; err != nil {
		return Response{}, fmt.Errorf("verificar DNI: %w", err)
	}
	if count > 0 {
		return Response{}, ErrDNIInUse
	}

	if profile.Status != models.ProfileStatusComplete {
		now := time.Now().UTC()
		profile.Status = models.ProfileStatusComplete
		profile.CompletedAt = &now
	}

	if err := s.db.WithContext(ctx).Save(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return Response{}, ErrDNIInUse
		}
		return Response{}, fmt.Errorf("guardar perfil: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).Update("name", FullName(profile)).Error; err != nil {
		return Response{}, fmt.Errorf("actualizar nombre de usuario: %w", err)
	}

	return toResponse(profile), nil
}

func validateProfile(profile models.UserProfile) error {
	if !validName(profile.FirstName) {
		return fmt.Errorf("%w: first_name inválido", ErrValidation)
	}
	if !validName(profile.PaternalLastName) {
		return fmt.Errorf("%w: paternal_last_name inválido", ErrValidation)
	}
	if !validName(profile.MaternalLastName) {
		return fmt.Errorf("%w: maternal_last_name inválido", ErrValidation)
	}
	if !dniPattern.MatchString(profile.DNI) {
		return fmt.Errorf("%w: dni debe tener 8 dígitos numéricos", ErrValidation)
	}
	if profile.BirthDate.IsZero() {
		return fmt.Errorf("%w: birth_date es requerido", ErrValidation)
	}
	age, err := calculateAge(profile.BirthDate)
	if err != nil {
		return err
	}
	if age < 18 {
		return fmt.Errorf("%w: debes ser mayor de 18 años", ErrValidation)
	}
	if !phonePattern.MatchString(profile.Phone) {
		return fmt.Errorf("%w: phone debe tener 9 dígitos numéricos", ErrValidation)
	}
	if len(profile.Address) < 5 || len(profile.Address) > 255 {
		return fmt.Errorf("%w: address debe tener entre 5 y 255 caracteres", ErrValidation)
	}
	if profile.Occupants < 1 || profile.Occupants > 20 {
		return fmt.Errorf("%w: occupants debe estar entre 1 y 20", ErrValidation)
	}

	return nil
}

func validName(value string) bool {
	if len(value) < 2 || len(value) > 80 {
		return false
	}
	return namePattern.MatchString(value)
}

func calculateAge(birthDate time.Time) (int, error) {
	now := time.Now().UTC()
	if birthDate.After(now) {
		return 0, fmt.Errorf("%w: birth_date no puede ser futuro", ErrValidation)
	}

	age := now.Year() - birthDate.Year()
	if now.Month() < birthDate.Month() || (now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		age--
	}

	return age, nil
}

func applyString(value *string, target *string) {
	if value != nil {
		*target = normalizeText(*value)
	}
}

func normalizeText(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

func ToResponse(profile models.UserProfile) Response {
	return toResponse(profile)
}

func FullName(profile models.UserProfile) string {
	return strings.TrimSpace(strings.Join([]string{profile.FirstName, profile.PaternalLastName, profile.MaternalLastName}, " "))
}

func toResponse(profile models.UserProfile) Response {
	return Response{
		UserID:           profile.UserID,
		FirstName:        profile.FirstName,
		PaternalLastName: profile.PaternalLastName,
		MaternalLastName: profile.MaternalLastName,
		DNI:              profile.DNI,
		BirthDate:        profile.BirthDate.Format("2006-01-02"),
		Phone:            profile.Phone,
		ContactWhatsapp:  profile.ContactWhatsapp,
		Address:          profile.Address,
		IsTenant:         profile.IsTenant,
		IsOwner:          profile.IsOwner,
		Occupants:        profile.Occupants,
		HasPets:          profile.HasPets,
		IsSmoker:         profile.IsSmoker,
		Status:           profile.Status,
		CompletedAt:      profile.CompletedAt,
	}
}
