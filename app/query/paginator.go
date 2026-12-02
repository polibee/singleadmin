package query

import (
	"math"
	"strings"

	"gorm.io/gorm"
)

// PageRequest captures standard pagination, sorting, and search parameters.
type PageRequest struct {
	Page     int    `json:"page"`
	PerPage  int    `json:"per_page"`
	SortBy   string `json:"sort_by"`
	SortDir  string `json:"sort_dir"`
	Search   string `json:"search"`
}

// PageMeta holds pagination metadata returned to Inertia data tables.
type PageMeta struct {
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PerPage  int   `json:"per_page"`
	LastPage int   `json:"last_page"`
}

// PageResult is the standard paginated payload sent to frontend DataTable components.
type PageResult[R any] struct {
	Data []R      `json:"data"`
	Meta PageMeta `json:"meta"`
}

// Options configures safe sorting and keyword search behavior.
type Options struct {
	AllowedSorts map[string]string // frontend key -> safe SQL column
	DefaultSort  string            // e.g. "id desc"
	SearchCols   []string          // safe SQL columns for LIKE search
	MaxPerPage   int
}

// Paginate executes a safe paginated GORM query and transforms models into DTO resources.
func Paginate[M any, R any](
	db *gorm.DB,
	req PageRequest,
	opts Options,
	transform func(M) R,
) (PageResult[R], error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	maxPerPage := opts.MaxPerPage
	if maxPerPage <= 0 {
		maxPerPage = 100
	}
	perPage := req.PerPage
	if perPage < 1 {
		perPage = 15
	}
	if perPage > maxPerPage {
		perPage = maxPerPage
	}

	scoped := db.Session(&gorm.Session{})

	if kw := strings.TrimSpace(req.Search); kw != "" && len(opts.SearchCols) > 0 {
		pattern := "%" + kw + "%"
		clauses := make([]string, 0, len(opts.SearchCols))
		args := make([]any, 0, len(opts.SearchCols))
		for _, col := range opts.SearchCols {
			clauses = append(clauses, col+" LIKE ?")
			args = append(args, pattern)
		}
		scoped = scoped.Where("("+strings.Join(clauses, " OR ")+")", args...)
	}

	var total int64
	var model M
	if err := scoped.Model(&model).Count(&total).Error; err != nil {
		return PageResult[R]{}, err
	}

	orderClause := opts.DefaultSort
	if orderClause == "" {
		orderClause = "id desc"
	}
	if col, ok := opts.AllowedSorts[req.SortBy]; ok && col != "" {
		dir := "asc"
		if strings.EqualFold(req.SortDir, "desc") {
			dir = "desc"
		}
		orderClause = col + " " + dir
	}

	var items []M
	offset := (page - 1) * perPage
	if err := scoped.Order(orderClause).Limit(perPage).Offset(offset).Find(&items).Error; err != nil {
		return PageResult[R]{}, err
	}

	resources := make([]R, 0, len(items))
	for _, item := range items {
		resources = append(resources, transform(item))
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}

	return PageResult[R]{
		Data: resources,
		Meta: PageMeta{
			Total:    total,
			Page:     page,
			PerPage:  perPage,
			LastPage: lastPage,
		},
	}, nil
}
