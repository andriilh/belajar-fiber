package domain

import (
	"context"
	"database/sql"
)

type BookStock struct {
	BookID     string         `db:"book_id"`
	Code       string         `db:"code"`
	Status     string         `db:"status"`
	BorrowerId sql.NullString `bd:"borrower_id"`
	BorrowedAt sql.NullTime   `bd:"borrowed_at"`
}

type BookStockRepository interface {
	FindByBookId(ctx context.Context, bookId string) ([]BookStock, error)
	FindByBookIdAndCode(ctx context.Context, bookId string, code string) (BookStock, error)
	Save(ctx context.Context, data []BookStock) error
	Update(ctx context.Context, stock *BookStock) error
	DeleteByBookId(ctx context.Context, bookId string) error
	DeleteByCodes(ctx context.Context, codes []string) error
}
