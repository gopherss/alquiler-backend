package listings

import (
	"regexp"
	"context"
	"encoding/json"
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
	ErrNotFound   = errors.New("publicación no encontrada")
	ErrForbidden  = errors.New("acceso denegado")
)

type CreateRequest struct {
	OperationType string   `json:"operation_type"`
	PropertyType  string   `json:"property_type"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Price         float64  `json:"price"`
	Currency      string   `json:"currency"`
	Region        string   `json:"region"`
	Province      string   `json:"province"`
	District      string   `json:"district"`
	Address       string   `json:"address"`
	Bedrooms      int      `json:"bedrooms"`
	Bathrooms     int      `json:"bathrooms"`
	AreaM2        *float64 `json:"area_m2"`
	Amenities     []string `json:"amenities"`
	Images        []string `json:"images"`
	Status        string   `json:"status"`
}

type UpdateRequest struct {
	OperationType *string   `json:"operation_type"`
	PropertyType  *string   `json:"property_type"`
	Title         *string   `json:"title"`
	Description   *string   `json:"description"`
	Price         *float64  `json:"price"`
	Currency      *string   `json:"currency"`
	Region        *string   `json:"region"`
	Province      *string   `json:"province"`
	District      *string   `json:"district"`
	Address       *string   `json:"address"`
	Bedrooms      *int      `json:"bedrooms"`
	Bathrooms     *int      `json:"bathrooms"`
	AreaM2        *float64  `json:"area_m2"`
	Amenities     *[]string `json:"amenities"`
	Images        *[]string `json:"images"`
	Status        *string   `json:"status"`
}

type Response struct {
	ID            uint     `json:"id"`
	OwnerID       uint     `json:"owner_id"`
	OwnerName     string   `json:"owner_name,omitempty"`
	OwnerPhone    string   `json:"owner_phone,omitempty"`
	WhatsappURL   string   `json:"whatsapp_url,omitempty"`
	OperationType string   `json:"operation_type"`
	PropertyType  string   `json:"property_type"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Price         float64  `json:"price"`
	Currency      string   `json:"currency"`
	Region        string   `json:"region"`
	Province      string   `json:"province"`
	District      string   `json:"district"`
	Address       string   `json:"address"`
	Bedrooms      int      `json:"bedrooms"`
	Bathrooms     int      `json:"bathrooms"`
	AreaM2        *float64 `json:"area_m2,omitempty"`
	Amenities     []string `json:"amenities"`
	Images        []string `json:"images"`
	Status        string   `json:"status"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
}

var listingPhonePattern = regexp.MustCompile(`^\d{9}$`)

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) Create(ctx context.Context, ownerID uint, req CreateRequest) (Response, error) {
	listing, err := buildListing(ownerID, req)
	if err != nil {
		return Response{}, err
	}
	if err := s.db.WithContext(ctx).Create(&listing).Error; err != nil {
		return Response{}, fmt.Errorf("crear publicación: %w", err)
	}
	res := toResponse(listing)
	return s.withOwners(ctx, []Response{res})[0], nil
}

type ListFilter struct {
	OperationType string
	PropertyType  string
	Region        string
	Province      string
	District      string
	Query         string
	StartDate     string
	EndDate       string
	MinPrice      float64
	MaxPrice      float64
	Bedrooms      int
	Bathrooms     int
}

func (s *Service) ListPublic(ctx context.Context, f ListFilter, p pagination.Params) (pagination.Result[Response], error) {
	q := s.db.WithContext(ctx).Model(&models.Listing{}).Where("status = ?", models.ListingStatusPublished)
	if f.OperationType != "" {
		if f.OperationType != models.ListingOperationRent && f.OperationType != models.ListingOperationSale {
			return pagination.Result[Response]{}, fmt.Errorf("%w: operation_type inválido", ErrValidation)
		}
		q = q.Where("operation_type = ?", f.OperationType)
	}
	if f.PropertyType != "" {
		q = q.Where("LOWER(property_type) = LOWER(?)", f.PropertyType)
	}
	if f.Region != "" {
		q = q.Where("region = ?", f.Region)
	}
	if f.Province != "" {
		q = q.Where("province = ?", f.Province)
	}
	if f.District != "" {
		q = q.Where("district = ?", f.District)
	}
	if f.MinPrice > 0 {
		q = q.Where("price >= ?", f.MinPrice)
	}
	if f.MaxPrice > 0 {
		q = q.Where("price <= ?", f.MaxPrice)
	}
	if f.Bedrooms > 0 {
		q = q.Where("bedrooms >= ?", f.Bedrooms)
	}
	if f.Bathrooms > 0 {
		q = q.Where("bathrooms >= ?", f.Bathrooms)
	}
	if f.Query != "" {
		like := "%" + strings.ToLower(f.Query) + "%"
		q = q.Where("(LOWER(title) LIKE ? OR LOWER(address) LIKE ? OR LOWER(district) LIKE ? OR LOWER(province) LIKE ? OR LOWER(region) LIKE ?)", like, like, like, like, like)
	}
	start, startErr := time.Parse("2006-01-02", strings.TrimSpace(f.StartDate))
	end, endErr := time.Parse("2006-01-02", strings.TrimSpace(f.EndDate))
	if (f.StartDate != "" && startErr != nil) || (f.EndDate != "" && endErr != nil) {
		return pagination.Result[Response]{}, fmt.Errorf("%w: fechas deben tener formato YYYY-MM-DD", ErrValidation)
	}
	if f.StartDate != "" || f.EndDate != "" {
		if startErr != nil {
			start = end
		}
		if endErr != nil {
			end = start
		}
		if end.Before(start) {
			return pagination.Result[Response]{}, fmt.Errorf("%w: end_date debe ser mayor o igual a start_date", ErrValidation)
		}
		q = q.Where("NOT EXISTS (SELECT 1 FROM bookings b WHERE b.listing_id = listings.id AND b.status IN ? AND NOT (b.end_date < ? OR b.start_date > ?))",
			[]string{models.BookingStatusPending, models.BookingStatusApproved}, start.Format("2006-01-02"), end.Format("2006-01-02"))
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return pagination.Result[Response]{}, fmt.Errorf("contar publicaciones: %w", err)
	}
	var items []models.Listing
	if err := q.Order("id DESC").Limit(p.Limit).Offset(p.Offset).Find(&items).Error; err != nil {
		return pagination.Result[Response]{}, fmt.Errorf("listar publicaciones: %w", err)
	}
	return pagination.NewResult(s.withOwners(ctx, mapResponses(items)), p.Page, p.Limit, total), nil
}

func (s *Service) ListMine(ctx context.Context, ownerID uint, p pagination.Params) (pagination.Result[Response], error) {
	q := s.db.WithContext(ctx).Model(&models.Listing{}).Where("owner_id = ?", ownerID)
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return pagination.Result[Response]{}, fmt.Errorf("contar publicaciones: %w", err)
	}
	var items []models.Listing
	if err := q.Order("id DESC").Limit(p.Limit).Offset(p.Offset).Find(&items).Error; err != nil {
		return pagination.Result[Response]{}, fmt.Errorf("listar mis publicaciones: %w", err)
	}
	return pagination.NewResult(s.withOwners(ctx, mapResponses(items)), p.Page, p.Limit, total), nil
}

func (s *Service) GetByID(ctx context.Context, id uint) (Response, error) {
	listing, err := s.findByID(ctx, id)
	if err != nil {
		return Response{}, err
	}
	res := toResponse(listing)
	return s.withOwners(ctx, []Response{res})[0], nil
}

func (s *Service) Update(ctx context.Context, id, userID uint, isAdmin bool, req UpdateRequest) (Response, error) {
	listing, err := s.findByID(ctx, id)
	if err != nil {
		return Response{}, err
	}
	if !isAdmin && listing.OwnerID != userID {
		return Response{}, ErrForbidden
	}
	if err := applyUpdate(&listing, req); err != nil {
		return Response{}, err
	}
	if err := validateListing(listing); err != nil {
		return Response{}, err
	}
	if err := s.db.WithContext(ctx).Save(&listing).Error; err != nil {
		return Response{}, fmt.Errorf("actualizar publicación: %w", err)
	}
	res := toResponse(listing)
	return s.withOwners(ctx, []Response{res})[0], nil
}

func (s *Service) AddImages(ctx context.Context, id, userID uint, isAdmin bool, urls []string) (Response, error) {
	listing, err := s.findByID(ctx, id)
	if err != nil {
		return Response{}, err
	}
	if !isAdmin && listing.OwnerID != userID {
		return Response{}, ErrForbidden
	}
	current := parseJSONStrings(listing.Images)
	for _, u := range urls {
		if !validImageURL(u) {
			return Response{}, fmt.Errorf("%w: imagen inválida", ErrValidation)
		}
		if !containsString(current, u) {
			current = append(current, u)
		}
	}
	if len(current) > 10 {
		return Response{}, fmt.Errorf("%w: máximo 10 imágenes por publicación", ErrValidation)
	}
	encoded, err := marshalJSONStrings(current)
	if err != nil {
		return Response{}, err
	}
	listing.Images = encoded
	if err := s.db.WithContext(ctx).Save(&listing).Error; err != nil {
		return Response{}, fmt.Errorf("guardar imágenes: %w", err)
	}
	res := toResponse(listing)
	return s.withOwners(ctx, []Response{res})[0], nil
}

func (s *Service) Delete(ctx context.Context, id, userID uint, isAdmin bool) error {
	listing, err := s.findByID(ctx, id)
	if err != nil {
		return err
	}
	if !isAdmin && listing.OwnerID != userID {
		return ErrForbidden
	}
	if err := s.db.WithContext(ctx).Delete(&listing).Error; err != nil {
		return fmt.Errorf("eliminar publicación: %w", err)
	}
	return nil
}

func (s *Service) findByID(ctx context.Context, id uint) (models.Listing, error) {
	var listing models.Listing
	if err := s.db.WithContext(ctx).First(&listing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.Listing{}, ErrNotFound
		}
		return models.Listing{}, fmt.Errorf("buscar publicación: %w", err)
	}
	return listing, nil
}

func buildListing(ownerID uint, req CreateRequest) (models.Listing, error) {
	l := models.Listing{
		OwnerID:       ownerID,
		OperationType: strings.TrimSpace(req.OperationType),
		PropertyType:  normalize(req.PropertyType),
		Title:         normalize(req.Title),
		Description:   strings.TrimSpace(req.Description),
		Price:         req.Price,
		Currency:      strings.ToUpper(strings.TrimSpace(req.Currency)),
		Region:        normalize(req.Region),
		Province:      normalize(req.Province),
		District:      normalize(req.District),
		Address:       normalize(req.Address),
		Bedrooms:      req.Bedrooms,
		Bathrooms:     req.Bathrooms,
		AreaM2:        req.AreaM2,
		Status:        strings.TrimSpace(req.Status),
	}
	if l.Currency == "" {
		l.Currency = "PEN"
	}
	if l.Status == "" {
		l.Status = models.ListingStatusDraft
	}
	amenities, err := marshalAmenities(req.Amenities)
	if err != nil {
		return models.Listing{}, err
	}
	l.Amenities = amenities
	images, err := marshalJSONStrings(req.Images)
	if err != nil {
		return models.Listing{}, err
	}
	l.Images = images
	if err := validateListing(l); err != nil {
		return models.Listing{}, err
	}
	return l, nil
}

func applyUpdate(l *models.Listing, req UpdateRequest) error {
	if req.OperationType != nil {
		l.OperationType = strings.TrimSpace(*req.OperationType)
	}
	if req.PropertyType != nil {
		l.PropertyType = normalize(*req.PropertyType)
	}
	if req.Title != nil {
		l.Title = normalize(*req.Title)
	}
	if req.Description != nil {
		l.Description = strings.TrimSpace(*req.Description)
	}
	if req.Price != nil {
		l.Price = *req.Price
	}
	if req.Currency != nil {
		l.Currency = strings.ToUpper(strings.TrimSpace(*req.Currency))
	}
	if req.Region != nil {
		l.Region = normalize(*req.Region)
	}
	if req.Province != nil {
		l.Province = normalize(*req.Province)
	}
	if req.District != nil {
		l.District = normalize(*req.District)
	}
	if req.Address != nil {
		l.Address = normalize(*req.Address)
	}
	if req.Bedrooms != nil {
		l.Bedrooms = *req.Bedrooms
	}
	if req.Bathrooms != nil {
		l.Bathrooms = *req.Bathrooms
	}
	if req.AreaM2 != nil {
		l.AreaM2 = req.AreaM2
	}
	if req.Status != nil {
		l.Status = strings.TrimSpace(*req.Status)
	}
	if req.Amenities != nil {
		b, err := marshalAmenities(*req.Amenities)
		if err != nil {
			return err
		}
		l.Amenities = b
	}
	if req.Images != nil {
		b, err := marshalJSONStrings(*req.Images)
		if err != nil {
			return err
		}
		l.Images = b
	}
	return nil
}

func validateListing(l models.Listing) error {
	if l.OperationType != models.ListingOperationRent && l.OperationType != models.ListingOperationSale {
		return fmt.Errorf("%w: operation_type debe ser rent o sale", ErrValidation)
	}
	if l.PropertyType == "" || len(l.PropertyType) > 40 {
		return fmt.Errorf("%w: property_type inválido", ErrValidation)
	}
	if len(l.Title) < 5 || len(l.Title) > 150 {
		return fmt.Errorf("%w: title debe tener entre 5 y 150 caracteres", ErrValidation)
	}
	if l.Price <= 0 {
		return fmt.Errorf("%w: price debe ser mayor a 0", ErrValidation)
	}
	if l.Currency != "PEN" && l.Currency != "USD" {
		return fmt.Errorf("%w: currency debe ser PEN o USD", ErrValidation)
	}
	if l.Region == "" || l.Province == "" || l.District == "" {
		return fmt.Errorf("%w: region/province/district son requeridos", ErrValidation)
	}
	if len(l.Address) < 5 || len(l.Address) > 255 {
		return fmt.Errorf("%w: address debe tener entre 5 y 255 caracteres", ErrValidation)
	}
	if l.Bedrooms < 0 || l.Bedrooms > 50 || l.Bathrooms < 0 || l.Bathrooms > 50 {
		return fmt.Errorf("%w: bedrooms/bathrooms inválidos", ErrValidation)
	}
	if l.AreaM2 != nil && *l.AreaM2 <= 0 {
		return fmt.Errorf("%w: area_m2 debe ser mayor a 0", ErrValidation)
	}
	switch l.Status {
	case models.ListingStatusDraft, models.ListingStatusPublished, models.ListingStatusPaused:
	default:
		return fmt.Errorf("%w: status inválido", ErrValidation)
	}
	return nil
}

func marshalAmenities(items []string) (string, error) {
	clean := make([]string, 0, len(items))
	for _, it := range items {
		it = normalize(it)
		if it != "" {
			clean = append(clean, it)
		}
	}
	b, err := json.Marshal(clean)
	if err != nil {
		return "", fmt.Errorf("%w: amenities inválidos", ErrValidation)
	}
	return string(b), nil
}

func unmarshalAmenities(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var items []string
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return []string{}
	}
	return items
}

func normalize(v string) string { return strings.Join(strings.Fields(strings.TrimSpace(v)), " ") }

func validImageURL(u string) bool {
	return strings.HasPrefix(u, "/uploads/") || strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")
}

func containsString(items []string, v string) bool {
	for _, it := range items {
		if it == v {
			return true
		}
	}
	return false
}

func marshalJSONStrings(items []string) (string, error) {
	if items == nil {
		items = []string{}
	}
	if len(items) > 10 {
		return "", fmt.Errorf("%w: máximo 10 imágenes", ErrValidation)
	}
	for _, u := range items {
		if !validImageURL(u) {
			return "", fmt.Errorf("%w: imagen inválida", ErrValidation)
		}
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "", fmt.Errorf("serializar imágenes: %w", err)
	}
	return string(b), nil
}

func parseJSONStrings(raw string) []string {
	var items []string
	if err := json.Unmarshal([]byte(raw), &items); err != nil || items == nil {
		return []string{}
	}
	return items
}

func toResponse(l models.Listing) Response {
	return Response{
		ID: l.ID, OwnerID: l.OwnerID, OperationType: l.OperationType, PropertyType: l.PropertyType,
		Title: l.Title, Description: l.Description, Price: l.Price, Currency: l.Currency,
		Region: l.Region, Province: l.Province, District: l.District, Address: l.Address,
		Bedrooms: l.Bedrooms, Bathrooms: l.Bathrooms, AreaM2: l.AreaM2,
		Amenities: unmarshalAmenities(l.Amenities),
		Images:        parseJSONStrings(l.Images), Status: l.Status,
		CreatedAt: l.CreatedAt.Format(time.RFC3339), UpdatedAt: l.UpdatedAt.Format(time.RFC3339),
	}
}

func mapResponses(items []models.Listing) []Response {
	out := make([]Response, 0, len(items))
	for _, it := range items {
		out = append(out, toResponse(it))
	}
	return out
}

type ownerContactRow struct {
	ID              uint
	Name            string
	Phone           string
	ContactWhatsapp bool
}

func (s *Service) withOwners(ctx context.Context, responses []Response) []Response {
	if len(responses) == 0 {
		return responses
	}
	ids := make([]uint, 0, len(responses))
	for _, r := range responses {
		ids = append(ids, r.OwnerID)
	}
	var rows []ownerContactRow
	if err := s.db.WithContext(ctx).Table("users").
		Select("users.id, users.name, user_profiles.phone, user_profiles.contact_whatsapp").
		Joins("JOIN user_profiles ON user_profiles.user_id = users.id").
		Where("users.id IN ?", ids).
		Scan(&rows).Error; err != nil {
		return responses
	}
	byID := make(map[uint]ownerContactRow, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	for i := range responses {
		row, ok := byID[responses[i].OwnerID]
		if !ok {
			continue
		}
		responses[i].OwnerName = row.Name
		responses[i].OwnerPhone = row.Phone
		if row.ContactWhatsapp && listingPhonePattern.MatchString(row.Phone) {
			responses[i].WhatsappURL = "https://wa.me/51" + row.Phone
		}
	}
	return responses
}
