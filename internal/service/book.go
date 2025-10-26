package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/andriilh/belajar-fiber/domain"
	"github.com/andriilh/belajar-fiber/dto"
	"github.com/google/uuid"
)

type bookService struct {
	bookRepository      domain.BookRepository
	bookStockRepository domain.BookStockRepository
}

func NewBook(bookRepository domain.BookRepository,
	bookStockRepository domain.BookStockRepository) domain.BookService {
	return &bookService{
		bookRepository:      bookRepository,
		bookStockRepository: bookStockRepository,
	}
}

func (b bookService) Index(ctx context.Context, filter dto.FilterData) (dto.PaginatedData[dto.BookData], error) {
	books, total, err := b.bookRepository.FindAllWithFilter(ctx, filter)
	if err != nil {
		return dto.PaginatedData[dto.BookData]{}, err
	}

	var data []dto.BookData
	for _, v := range books {
		data = append(data, dto.BookData{
			ID:          v.ID,
			Title:       v.Title,
			ISBN:        v.ISBN,
			Description: v.Description,
		})
	}

	totalPages := int((total + int64(filter.PageSize) - 1) / int64(filter.PageSize))

	return dto.PaginatedData[dto.BookData]{
		Data:       data,
		Total:      total,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (b bookService) Create(ctx context.Context, req dto.CreateBookRequest) error {
	book := domain.Book{
		ID:          uuid.NewString(),
		Title:       req.Title,
		ISBN:        req.ISBN,
		Description: req.Description,
		CreatedAt:   sql.NullTime{Valid: true, Time: time.Now()},
	}

	return b.bookRepository.Save(ctx, &book)
}

func (b bookService) Show(ctx context.Context, id string) (dto.BookData, error) {
	data, err := b.bookRepository.FindById(ctx, id)
	if err != nil {
		return dto.BookData{}, err
	}

	if data.ID == "" {
		return dto.BookData{}, errors.New("book not found")
	}

	return dto.BookData{
		ID:          data.ID,
		ISBN:        data.ISBN,
		Title:       data.Title,
		Description: data.Description,
	}, nil
}

func (b bookService) Update(ctx context.Context, req dto.UpdateBookRequest) error {
	persisted, err := b.bookRepository.FindById(ctx, req.ID)
	if err != nil {
		return err
	}

	if persisted.ID == "" {
		return errors.New("book not found")
	}

	persisted.Title = req.Title
	persisted.ISBN = req.ISBN
	persisted.Description = req.Description
	persisted.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}

	return b.bookRepository.Update(ctx, &persisted)
}

func (b bookService) Delete(ctx context.Context, id string) error {
	persisted, err := b.bookRepository.FindById(ctx, id)
	if err != nil {
		return err
	}

	if persisted.ID == "" {
		return errors.New("book not found")
	}

	err = b.bookStockRepository.DeleteByBookId(ctx, persisted.ID)
	if err != nil {
		return err
	}

	return b.bookRepository.Delete(ctx, id)
}
