package domain

import (
	"context"
	"database/sql"

	"github.com/andriilh/belajar-fiber/dto"
)

type Book struct {
	ID          string       `db:"id"`
	Title       string       `db:"title"`
	Description string       `db:"description"`
	ISBN        string       `db:"isbn"`
	CreatedAt   sql.NullTime `db:"created_at"`
	UpdatedAt   sql.NullTime `db:"updated_at"`
	DeletedAt   sql.NullTime `db:"deleted_at"`
}

type BookRepository interface {
	FindAll(ctx context.Context) (books []Book, err error)
	FindAllWithFilter(ctx context.Context, filter dto.FilterData) (books []Book, total int64, err error)
	FindById(ctx context.Context, id string) (Book, error)
	Save(ctx context.Context, b *Book) error
	Update(ctx context.Context, b *Book) error
	Delete(ctx context.Context, id string) error
}

type BookService interface {
	Index(ctx context.Context, filter dto.FilterData) (dto.PaginatedData[dto.BookData], error)
	Create(ctx context.Context, req dto.CreateBookRequest) error
	Show(ctx context.Context, id string) (dto.BookData, error)
	Update(ctx context.Context, req dto.UpdateBookRequest) error
	Delete(ctx context.Context, id string) error
}
