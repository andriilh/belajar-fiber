package main

import (
	"net/http"

	"github.com/andriilh/belajar-fiber/dto"
	"github.com/andriilh/belajar-fiber/internal/api"
	"github.com/andriilh/belajar-fiber/internal/config"
	"github.com/andriilh/belajar-fiber/internal/connection"
	"github.com/andriilh/belajar-fiber/internal/repository"
	"github.com/andriilh/belajar-fiber/internal/service"
	"github.com/andriilh/belajar-fiber/internal/util/standard"
	"github.com/gofiber/fiber/v2"

	jwtMiddleware "github.com/gofiber/contrib/jwt"
)

func main() {
	conf := config.Get()

	dbConnection := connection.GetDatabase(conf.Database)

	app := fiber.New()

	jwtMid := jwtMiddleware.New(jwtMiddleware.Config{
		SigningKey: jwtMiddleware.SigningKey{Key: []byte(conf.Jwt.Key)},
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			return ctx.Status(http.StatusUnauthorized).JSON(dto.ResponseWithoutData("unauthorized", standard.Unauthorized))
		},
	})

	userRepository := repository.NewUser(dbConnection)
	customerRepository := repository.NewCustomer(dbConnection)
	bookRepository := repository.NewBook(dbConnection)
	bookStockRepo := repository.NewBookStock(dbConnection)

	authService := service.NewAuth(conf, userRepository)
	userService := service.NewUser(userRepository)
	customerService := service.NewCustomer(customerRepository)
	bookService := service.NewBook(bookRepository, bookStockRepo)

	api.NewAuth(app, authService)
	api.NewUser(app, userService)
	api.NewCustomer(app, customerService, jwtMid)
	api.NewBook(app, bookService)

	app.Listen(conf.Server.Host + ":" + conf.Server.Port)
}
