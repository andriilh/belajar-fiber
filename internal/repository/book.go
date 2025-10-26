package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/andriilh/belajar-fiber/domain"
	"github.com/andriilh/belajar-fiber/dto"
	"github.com/doug-martin/goqu/v9"
)

type bookRepository struct {
	*baseRepository
}

func NewBook(con *sql.DB) domain.BookRepository {
	return &bookRepository{
		baseRepository: &baseRepository{
			db:    goqu.New("default", con),
			table: "books",
		},
	}
}

func (br *bookRepository) FindAll(ctx context.Context) (result []domain.Book, err error) {
	dataset := br.GetBaseDataset()
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

// FindAllWithFilter uses the base repository's filter and pagination
func (br *bookRepository) FindAllWithFilter(ctx context.Context, filter dto.FilterData) (books []domain.Book, total int64, err error) {
	// Define searchable fields for books
	searchFields := []string{"title", "isbn", "description"}

	// Convert dto.FilterData to repository. Filter
	repoFilter := Filter{
		Search:   filter.Search,
		Sort:     filter.Sort,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}

	// Apply filter and get count
	dataset, total, err := br.WithFilter(ctx, repoFilter, searchFields)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination
	dataset = br.WithPaginate(dataset, repoFilter)

	err = dataset.ScanStructsContext(ctx, &books)
	return
}

func (br *bookRepository) FindById(ctx context.Context, id string) (result domain.Book, err error) {
	dataset := br.GetBaseDataset().
		Where(goqu.C("id").Eq(id))

	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (br *bookRepository) Save(ctx context.Context, b *domain.Book) error {
	executor := br.db.Insert(br.table).Rows(b).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (br *bookRepository) Update(ctx context.Context, b *domain.Book) error {
	executor := br.db.Update(br.table).Where(goqu.C("id").Eq(b.ID)).Set(b).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (br *bookRepository) Delete(ctx context.Context, id string) error {
	executor := br.db.Update(br.table).
		Where(goqu.C("id").Eq(id)).
		Set(goqu.Record{"deleted_at": sql.NullTime{Valid: true, Time: time.Now()}}).
		Executor()

	_, err := executor.ExecContext(ctx)
	return err
}
