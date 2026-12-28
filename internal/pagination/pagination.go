package pagination

import (
	"math"
	"strconv"

	"github.com/labstack/echo/v5"
)

const (
	DefaultPage  = 1
	DefaultLimit = 20
	MaxLimit     = 100
)

type Params struct {
	Page   int `json:"page"`
	Limit  int `json:"limit"`
	Offset int `json:"-"`
}

type Result[T any] struct {
	Items      []T   `json:"items"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

func FromContext(c *echo.Context) Params {
	page := parsePositive(c.QueryParam("page"), DefaultPage)
	limit := parsePositive(c.QueryParam("limit"), DefaultLimit)
	if limit > MaxLimit {
		limit = MaxLimit
	}
	return Params{Page: page, Limit: limit, Offset: (page - 1) * limit}
}

func NewResult[T any](items []T, page, limit int, total int64) Result[T] {
	if items == nil {
		items = []T{}
	}
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages < 1 {
		totalPages = 1
	}
	return Result[T]{Items: items, Page: page, Limit: limit, Total: total, TotalPages: totalPages}
}

func parsePositive(v string, fallback int) int {
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return fallback
	}
	return n
}
