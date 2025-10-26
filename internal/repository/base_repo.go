package repository

import (
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type Filter struct {
	Search   string
	Sort     string
	Page     int
	PageSize int
}

type Pagination struct {
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalPages int   `json:"total_pages"`
}

type baseRepositoryContracts interface {
	GetBaseDataset() *goqu.SelectDataset
	WithFilter(ctx context.Context, filter Filter, searchFields []string) (*goqu.SelectDataset, int64, error)
	WithPaginate(dataset *goqu.SelectDataset, filter Filter) *goqu.SelectDataset
	GetTotal(ctx context.Context, dataset *goqu.SelectDataset) (int64, error)
}

type baseRepository struct {
	db    *goqu.Database
	table string
}

func NewBaseRepository(con *sql.DB, table string) baseRepositoryContracts {
	return &baseRepository{
		db:    goqu.New("default", con),
		table: table,
	}
}

func (br *baseRepository) GetBaseDataset() *goqu.SelectDataset {
	return br.db.From(br.table).
		Where(goqu.C("deleted_at").IsNull())
}

// GetTotal counts the total records in a dataset
func (br *baseRepository) GetTotal(ctx context.Context, dataset *goqu.SelectDataset) (int64, error) {
	countDataset := dataset.Select(goqu.COUNT("*").As("count"))
	var countResult struct {
		Count int64 `db:"count"`
	}
	if _, err := countDataset.ScanStructContext(ctx, &countResult); err != nil {
		return 0, err
	}
	return countResult.Count, nil
}

// WithFilter applies search and sorting filters to the dataset
func (br *baseRepository) WithFilter(ctx context.Context, filter Filter, searchFields []string) (*goqu.SelectDataset, int64, error) {
	dataset := br.GetBaseDataset()

	// Apply search filter
	if filter.Search != "" && len(searchFields) > 0 {
		searchPattern := "%" + filter.Search + "%"
		conditions := make([]goqu.Expression, len(searchFields))

		for i, field := range searchFields {
			conditions[i] = goqu.C(field).ILike(searchPattern)
		}

		dataset = dataset.Where(goqu.Or(conditions...))
	}

	// Count total records before pagination
	total, err := br.GetTotal(ctx, dataset)
	if err != nil {
		return nil, 0, err
	}

	// Apply sorting
	if filter.Sort != "" {
		descending := false
		sortField := filter.Sort

		if len(sortField) > 0 && string(sortField[0]) == "-" {
			descending = true
			sortField = sortField[1:]
		}

		if descending {
			dataset = dataset.Order(goqu.C(sortField).Desc())
		} else {
			dataset = dataset.Order(goqu.C(sortField).Asc())
		}
	}

	return dataset, total, nil
}

// WithPaginate applies pagination to the dataset
func (br *baseRepository) WithPaginate(dataset *goqu.SelectDataset, filter Filter) *goqu.SelectDataset {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 10
	}

	offset := (filter.Page - 1) * filter.PageSize
	return dataset.Offset(uint(offset)).Limit(uint(filter.PageSize))
}

func CalculatePagination(total int64, page, pageSize int) Pagination {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return Pagination{
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}
}
