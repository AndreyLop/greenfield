package data

import "greenlight.andrii.com/internal/validator"

type Filters struct {
	Page     int
	PageSize int
	Sort     string
	SortSafeList []string
}

func ValidateFilters(v *validator.Validator, f *Filters) {
	v.Check(f.Page >= 1, "page", "must be greater than zero")
	v.Check(f.PageSize >= 1, "page_size", "must be greater than zero")
	v.Check(f.PageSize <= 100, "page_size", "must be less than 100")
	v.Check(v.In(f.Sort, f.SortSafeList...), "sort", "invalid sort value")
}