package api

import (
	"context"
	"net/http"
	"time"

	"github.com/andriilh/belajar-fiber/domain"
	"github.com/andriilh/belajar-fiber/dto"
	"github.com/andriilh/belajar-fiber/internal/util"
	"github.com/andriilh/belajar-fiber/internal/util/standard"
	"github.com/gofiber/fiber/v2"
)

type bookApi struct {
	bookService domain.BookService
}

func NewBook(
	app *fiber.App,
	bookService domain.BookService) {
	ba := bookApi{
		bookService: bookService,
	}

	app.Get("/books", ba.Index)
	app.Post("/books", ba.Create)
	app.Get("/books/:id", ba.Show)
	app.Put("/books/:id", ba.Update)
	app.Delete("/books/:id", ba.Delete)
}

func (ba bookApi) Index(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	filter := dto.FilterData{
		Search:   ctx.Query("search"),
		Sort:     ctx.Query("sort"),
		Page:     ctx.QueryInt("page", 1),
		PageSize: ctx.QueryInt("page_size", 10),
	}

	data, err := ba.bookService.Index(c, filter)

	if err != nil {
		return ctx.Status(http.StatusInternalServerError).
			JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.Status(http.StatusOK).
		JSON(dto.ResponseWithData("success", standard.Success, data))
}

func (ba bookApi) Create(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	var req dto.CreateBookRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.SendStatus(http.StatusUnprocessableEntity)
	}

	fails := util.Validate(req)
	if len(fails) > 0 {
		return ctx.Status(http.StatusBadRequest).JSON(dto.ResponseWithData("validation failed", standard.ValidationError, fails))
	}

	err := ba.bookService.Create(c, req)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.Status(http.StatusCreated).JSON(dto.ResponseWithoutData("success", standard.Success))
}

func (ba bookApi) Show(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	res, err := ba.bookService.Show(c, ctx.Params("id"))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).
			JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.Status(http.StatusOK).JSON(dto.ResponseWithData("success", standard.Success, res))
}

func (ba bookApi) Update(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	var req dto.UpdateBookRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.SendStatus(http.StatusUnprocessableEntity)
	}

	fails := util.Validate(req)
	if len(fails) > 0 {
		return ctx.Status(http.StatusBadRequest).JSON(dto.ResponseWithData("validation failed", standard.ValidationError, fails))
	}

	req.ID = ctx.Params("id")

	err := ba.bookService.Update(c, req)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.Status(http.StatusOK).JSON(dto.ResponseWithoutData("success", standard.Success))
}

func (ba bookApi) Delete(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	err := ba.bookService.Delete(c, ctx.Params("id"))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.SendStatus(http.StatusNoContent)
}
