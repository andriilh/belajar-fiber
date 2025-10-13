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

type userApi struct {
	userService domain.UserService
}

func NewUser(app *fiber.App, userService domain.UserService) {
	ua := userApi{
		userService: userService,
	}

	app.Get("/users", ua.Index)
	app.Post("/users", ua.Create)
	app.Get("/users/:id", ua.Show)
	app.Put("/users/:id", ua.Update)
	app.Delete("/users/:id", ua.Delete)
}

func (ua userApi) Index(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	res, err := ua.userService.Index(c)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).
			JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.JSON(dto.ResponseWithData("success", standard.Success, res))
}

func (ua userApi) Create(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	var req dto.CreateUserRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.SendStatus(http.StatusUnprocessableEntity)
	}

	fails := util.Validate(req)
	if len(fails) > 0 {
		return ctx.Status(http.StatusBadRequest).JSON(dto.ResponseWithData("validation failed", standard.ValidationError, fails))
	}

	err := ua.userService.Create(c, req)
	if err != nil {
		if err.Error() == "email" {
			return ctx.Status(http.StatusBadRequest).JSON(dto.ResponseWithData("validation failed", standard.ValidationError,
				map[string]string{"Email": "The email has already been taken."}))
		}

		return ctx.Status(http.StatusInternalServerError).JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.Status(http.StatusCreated).JSON(dto.ResponseWithoutData("success", standard.Created))
}

func (ua userApi) Show(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	res, err := ua.userService.Show(c, ctx.Params("id"))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).
			JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.Status(http.StatusOK).JSON(dto.ResponseWithData("success", standard.Success, res))
}

func (ua userApi) Update(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	var req dto.UpdateUserRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.SendStatus(http.StatusUnprocessableEntity)
	}

	fails := util.Validate(req)
	if len(fails) > 0 {
		return ctx.Status(http.StatusBadRequest).JSON(dto.ResponseWithData("validation failed", standard.ValidationError, fails))
	}

	req.ID = ctx.Params("id")

	err := ua.userService.Update(c, req)

	if err != nil {
		if err.Error() == "email" {
			return ctx.Status(http.StatusBadRequest).JSON(dto.ResponseWithData("validation failed", standard.ValidationError,
				map[string]string{"Email": "The email has already been taken."}))
		}

		return ctx.Status(http.StatusInternalServerError).JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.Status(http.StatusOK).JSON(dto.ResponseWithoutData("success", standard.Success))
}

func (ua userApi) Delete(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	err := ua.userService.Delete(c, ctx.Params("id"))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).
			JSON(dto.ResponseWithoutData(err.Error(), standard.ServerError))
	}

	return ctx.SendStatus(http.StatusNoContent)
}
