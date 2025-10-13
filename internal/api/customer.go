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

type customerApi struct {
	customerService domain.CustomerService
}

func NewCustomer(
	app *fiber.App,
	customerService domain.CustomerService,
	authMiddleware fiber.Handler) {
	ca := customerApi{
		customerService: customerService,
	}

	app.Get("/customers", authMiddleware, ca.Index)
	app.Post("/customers", authMiddleware, ca.Create)
	app.Get("/customers/:id", authMiddleware, ca.Show)
	app.Put("/customers/:id", authMiddleware, ca.Update)
	app.Delete("/customers/:id", authMiddleware, ca.Delete)
}

func (ca customerApi) Index(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	res, err := ca.customerService.Index(c)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).
			JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.Status(http.StatusOK).JSON(dto.ResponseWithData("success", standard.Success, res))
}

func (ca customerApi) Create(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	var req dto.CreateCustomerRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.SendStatus(http.StatusUnprocessableEntity)
	}

	fails := util.Validate(req)
	if len(fails) > 0 {
		return ctx.Status(http.StatusBadRequest).JSON(dto.ResponseWithData("validation failed", standard.ValidationError, fails))
	}

	err := ca.customerService.Create(c, req)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.Status(http.StatusCreated).JSON(dto.ResponseWithoutData("success", standard.Success))
}

func (ca customerApi) Show(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	res, err := ca.customerService.Show(c, ctx.Params("id"))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).
			JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.Status(http.StatusOK).JSON(dto.ResponseWithData("success", standard.Success, res))
}

func (ca customerApi) Update(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	var req dto.UpdateCustomerRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.SendStatus(http.StatusUnprocessableEntity)
	}

	fails := util.Validate(req)
	if len(fails) > 0 {
		return ctx.Status(http.StatusBadRequest).JSON(dto.ResponseWithData("validation failed", standard.ValidationError, fails))
	}

	req.ID = ctx.Params("id")

	err := ca.customerService.Update(c, req)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.Status(http.StatusOK).JSON(dto.ResponseWithoutData("success", standard.Success))
}

func (ca customerApi) Delete(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	id := ctx.Params("id")
	err := ca.customerService.Delete(c, id)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.SendStatus(http.StatusNoContent)
}
