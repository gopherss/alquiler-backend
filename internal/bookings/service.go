package bookings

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
	ErrValidation = errors.New("datos inválidos")
	ErrNotFound   = errors.New("reserva no encontrada")
	ErrForbidden  = errors.New("acceso denegado")
	ErrConflict   = errors.New("ya existe una reserva en ese rango")
)

type CreateRequest struct {
	ListingID uint   `json:"listing_id"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Guests    int    `json:"guests"`
}

type StatusRequest struct {
	Status string `json:"status"`
}

type Response struct {
	ID               uint   `json:"id"`
	ListingID        uint   `json:"listing_id"`
	ListingTitle     string `json:"listing_title,omitempty"`
	RenterID         uint   `json:"renter_id"`
	RenterName       string `json:"renter_name,omitempty"`
	RenterEmail      string `json:"renter_email,omitempty"`
	RenterPhone      string `json:"renter_phone,omitempty"`
	OwnerName        string `json:"owner_name,omitempty"`
	OwnerPhone       string `json:"owner_phone,omitempty"`
	OwnerWhatsappURL string `json:"owner_whatsapp_url,omitempty"`
	StartDate        string `json:"start_date"`
	EndDate          string `json:"end_date"`
	Guests           int    `json:"guests"`
	Status           string `json:"status"`
	CreatedAt        string `json:"created_at"`
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) Create(ctx context.Context, renterID uint, req CreateRequest) (Response, error) {
	if req.ListingID == 0 {
		return Response{}, fmt.Errorf("%w: listing_id es requerido", ErrValidation)
	}
	start, err := parseDate(req.StartDate)
	if err != nil {
		return Response{}, fmt.Errorf("%w: start_date debe tener formato YYYY-MM-DD", ErrValidation)
	}
	end, err := parseDate(req.EndDate)
	if err != nil {
		return Response{}, fmt.Errorf("%w: end_date debe tener formato YYYY-MM-DD", ErrValidation)
	}
	if end.Before(start) {
		return Response{}, fmt.Errorf("%w: end_date debe ser mayor o igual a start_date", ErrValidation)
	}
	if req.Guests < 1 || req.Guests > 50 {
		return Response{}, fmt.Errorf("%w: guests debe estar entre 1 y 50", ErrValidation)
	}

	var listing models.Listing
	if err := s.db.WithContext(ctx).First(&listing, req.ListingID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Response{}, fmt.Errorf("%w: publicación no encontrada", ErrValidation)
		}
		return Response{}, fmt.Errorf("buscar publicación: %w", err)
	}
	if listing.OperationType != models.ListingOperationRent {
		return Response{}, fmt.Errorf("%w: solo se puede reservar publicaciones de alquiler", ErrValidation)
	}
	if listing.Status != models.ListingStatusPublished {
		return Response{}, fmt.Errorf("%w: la publicación no está disponible", ErrValidation)
	}
	if listing.OwnerID == renterID {
		return Response{}, fmt.Errorf("%w: no puedes reservar tu propia publicación", ErrValidation)
	}

	booking := models.Booking{
		ListingID: req.ListingID, RenterID: renterID, StartDate: start, EndDate: end,
		Guests: req.Guests, Status: models.BookingStatusPending,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&models.Booking{}).
			Where("listing_id = ? AND status IN ?", req.ListingID, []string{models.BookingStatusPending, models.BookingStatusApproved}).
			Where("NOT (end_date < ? OR start_date > ?)", start, end).
			Count(&count).Error; err != nil {
			return fmt.Errorf("verificar disponibilidad: %w", err)
		}
		if count > 0 {
			return ErrConflict
		}
		if err := tx.Create(&booking).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(err.Error(), "bookings_no_overlap") {
				return ErrConflict
			}
			return fmt.Errorf("crear reserva: %w", err)
		}
		return nil
	})
	if err != nil {
		return Response{}, err
	}
	return s.getByID(ctx, booking.ID)
}

type bookingRow struct {
	models.Booking
	ListingTitle        string `gorm:"column:listing_title"`
	RenterName          string `gorm:"column:renter_name"`
	RenterEmail         string `gorm:"column:renter_email"`
	RenterPhone         string `gorm:"column:renter_phone"`
	OwnerName           string `gorm:"column:owner_name"`
	OwnerPhone          string `gorm:"column:owner_phone"`
	OwnerContactWhatsapp bool  `gorm:"column:owner_contact_whatsapp"`
}

func (s *Service) ListMine(ctx context.Context, renterID uint, p pagination.Params) (pagination.Result[Response], error) {
	base := s.db.WithContext(ctx).Model(&models.Booking{}).
		Joins("JOIN listings ON listings.id = bookings.listing_id").
		Joins("JOIN users ON users.id = bookings.renter_id").
		Joins("LEFT JOIN user_profiles ON user_profiles.user_id = bookings.renter_id").
		Joins("JOIN users owner_user ON owner_user.id = listings.owner_id").
		Joins("LEFT JOIN user_profiles owner_profile ON owner_profile.user_id = listings.owner_id").
		Where("bookings.renter_id = ?", renterID)
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return pagination.Result[Response]{}, fmt.Errorf("contar reservas: %w", err)
	}
	var rows []bookingRow
	err := base.Select("bookings.*, listings.title as listing_title, users.name as renter_name, users.email as renter_email, COALESCE(user_profiles.phone, '') as renter_phone, owner_user.name as owner_name, COALESCE(owner_profile.phone, '') as owner_phone, COALESCE(owner_profile.contact_whatsapp, false) as owner_contact_whatsapp").
		Order("bookings.id DESC").Limit(p.Limit).Offset(p.Offset).Find(&rows).Error
	if err != nil {
		return pagination.Result[Response]{}, fmt.Errorf("listar reservas: %w", err)
	}
	return pagination.NewResult(mapRowResponses(rows), p.Page, p.Limit, total), nil
}

func (s *Service) ListForOwner(ctx context.Context, ownerID uint, p pagination.Params) (pagination.Result[Response], error) {
	base := s.db.WithContext(ctx).Model(&models.Booking{}).
		Joins("JOIN listings ON listings.id = bookings.listing_id").
		Joins("JOIN users ON users.id = bookings.renter_id").
		Joins("LEFT JOIN user_profiles ON user_profiles.user_id = bookings.renter_id").
		Joins("JOIN users owner_user ON owner_user.id = listings.owner_id").
		Joins("LEFT JOIN user_profiles owner_profile ON owner_profile.user_id = listings.owner_id").
		Where("listings.owner_id = ?", ownerID)
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return pagination.Result[Response]{}, fmt.Errorf("contar reservas: %w", err)
	}
	var rows []bookingRow
	err := base.Select("bookings.*, listings.title as listing_title, users.name as renter_name, users.email as renter_email, COALESCE(user_profiles.phone, '') as renter_phone, owner_user.name as owner_name, COALESCE(owner_profile.phone, '') as owner_phone, COALESCE(owner_profile.contact_whatsapp, false) as owner_contact_whatsapp").
		Order("bookings.id DESC").Limit(p.Limit).Offset(p.Offset).Find(&rows).Error
	if err != nil {
		return pagination.Result[Response]{}, fmt.Errorf("listar reservas recibidas: %w", err)
	}
	return pagination.NewResult(mapRowResponses(rows), p.Page, p.Limit, total), nil
}

func (s *Service) getByID(ctx context.Context, id uint) (Response, error) {
	var row bookingRow
	err := s.db.WithContext(ctx).
		Model(&models.Booking{}).
		Select("bookings.*, listings.title as listing_title, users.name as renter_name, users.email as renter_email, COALESCE(user_profiles.phone, '') as renter_phone, owner_user.name as owner_name, COALESCE(owner_profile.phone, '') as owner_phone, COALESCE(owner_profile.contact_whatsapp, false) as owner_contact_whatsapp").
		Joins("JOIN listings ON listings.id = bookings.listing_id").
		Joins("JOIN users ON users.id = bookings.renter_id").
		Joins("LEFT JOIN user_profiles ON user_profiles.user_id = bookings.renter_id").
		Joins("JOIN users owner_user ON owner_user.id = listings.owner_id").
		Joins("LEFT JOIN user_profiles owner_profile ON owner_profile.user_id = listings.owner_id").
		Where("bookings.id = ?", id).
		First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Response{}, ErrNotFound
		}
		return Response{}, fmt.Errorf("obtener reserva: %w", err)
	}
	return toRowResponse(row), nil
}

func (s *Service) UpdateStatus(ctx context.Context, bookingID, userID uint, isAdmin bool, req StatusRequest) (Response, error) {
	status := strings.TrimSpace(req.Status)
	switch status {
	case models.BookingStatusApproved, models.BookingStatusRejected, models.BookingStatusCancelled:
	default:
		return Response{}, fmt.Errorf("%w: status inválido", ErrValidation)
	}

	var booking models.Booking
	if err := s.db.WithContext(ctx).First(&booking, bookingID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Response{}, ErrNotFound
		}
		return Response{}, fmt.Errorf("buscar reserva: %w", err)
	}
	var listing models.Listing
	if err := s.db.WithContext(ctx).First(&listing, booking.ListingID).Error; err != nil {
		return Response{}, fmt.Errorf("buscar publicación: %w", err)
	}

	isOwner := listing.OwnerID == userID
	isRenter := booking.RenterID == userID
	if !isAdmin {
		if status == models.BookingStatusCancelled && !isRenter && !isOwner {
			return Response{}, ErrForbidden
		}
		if (status == models.BookingStatusApproved || status == models.BookingStatusRejected) && !isOwner {
			return Response{}, ErrForbidden
		}
	}

	booking.Status = status
	if err := s.db.WithContext(ctx).Save(&booking).Error; err != nil {
		return Response{}, fmt.Errorf("actualizar reserva: %w", err)
	}
	return s.getByID(ctx, booking.ID)
}

func parseDate(v string) (time.Time, error) { return time.Parse("2006-01-02", strings.TrimSpace(v)) }
func toResponse(b models.Booking) Response {
	return Response{ID: b.ID, ListingID: b.ListingID, RenterID: b.RenterID, StartDate: b.StartDate.Format("2006-01-02"), EndDate: b.EndDate.Format("2006-01-02"), Guests: b.Guests, Status: b.Status, CreatedAt: b.CreatedAt.Format(time.RFC3339)}
}
func toRowResponse(r bookingRow) Response {
	res := toResponse(r.Booking)
	res.ListingTitle = r.ListingTitle
	res.RenterName = r.RenterName
	res.RenterEmail = r.RenterEmail
	res.RenterPhone = r.RenterPhone
	if r.Booking.Status == models.BookingStatusApproved {
		res.OwnerName = r.OwnerName
		res.OwnerPhone = r.OwnerPhone
		if r.OwnerContactWhatsapp && regexpMatchPhone(r.OwnerPhone) {
			res.OwnerWhatsappURL = "https://wa.me/51" + r.OwnerPhone
		}
	}
	return res
}

func regexpMatchPhone(phone string) bool {
	if len(phone) != 9 { return false }
	for _, c := range phone { if c < '0' || c > '9' { return false } }
	return true
}
func mapResponses(items []models.Booking) []Response {
	out := make([]Response, 0, len(items))
	for _, it := range items {
		out = append(out, toResponse(it))
	}
	return out
}
func mapRowResponses(items []bookingRow) []Response {
	out := make([]Response, 0, len(items))
	for _, it := range items {
		out = append(out, toRowResponse(it))
	}
	return out
}
