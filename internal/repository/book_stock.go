package repository

import (
	"context"
	"database/sql"

	"github.com/andriilh/belajar-fiber/domain"
	"github.com/doug-martin/goqu/v9"
)

type bookStockRepository struct {
	db    *goqu.Database
	table string
}

func NewBookStock(con *sql.DB) domain.BookStockRepository {
	return &bookStockRepository{
		db:    goqu.New("default", con),
		table: "book_stocks",
	}
}

func (b bookStockRepository) FindByBookId(ctx context.Context, bookId string) (result []domain.BookStock, err error) {
	dataset := b.db.From(b.table).Where(goqu.C("book_id").Eq(bookId))
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (b bookStockRepository) FindByBookIdAndCode(ctx context.Context, bookId string, code string) (result domain.BookStock, err error) {
	dataset := b.db.From(b.table).
		Where(goqu.C("book_id").Eq(bookId)).
		Where(goqu.C("code").Eq(code))

	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (b bookStockRepository) Save(ctx context.Context, data []domain.BookStock) error {
	executor := b.db.Insert(b.table).Rows(data).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (b bookStockRepository) Update(ctx context.Context, stock *domain.BookStock) error {
	executor := b.db.Update(b.table).
		Where(goqu.C("code").Eq(stock.Code)).
		Set(stock).
		Executor()

	_, err := executor.ExecContext(ctx)
	return err
}

func (b bookStockRepository) DeleteByBookId(ctx context.Context, bookId string) error {
	executor := b.db.Delete(b.table).
		Where(goqu.C("book_id").Eq(bookId)).
		Executor()

	_, err := executor.ExecContext(ctx)
	return err
}

func (b bookStockRepository) DeleteByCodes(ctx context.Context, codes []string) error {
	executor := b.db.Delete(b.table).
		Where(goqu.C("book_id").In(codes)).
		Executor()

	_, err := executor.ExecContext(ctx)
	return err
}
