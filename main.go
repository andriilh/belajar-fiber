package main

import (
	"github.com/andriilh/belajar-fiber/internal/api"
	"github.com/andriilh/belajar-fiber/internal/config"
	"github.com/andriilh/belajar-fiber/internal/connection"
	"github.com/andriilh/belajar-fiber/internal/repository"
	"github.com/andriilh/belajar-fiber/internal/service"
	"github.com/gofiber/fiber/v2"

	jwtMiddleware "github.com/gofiber/contrib/jwt"
)

func main() {
	conf := config.Get()

	dbConnection := connection.GetDatabase(conf.Database)

	app := fiber.New()

	jwtMiddleware := jwtMiddleware.New(jwtMiddleware.Config{
		SigningKey: jwtMiddleware.SigningKey{Key: conf.Jwt.Key},
	})

	userRepository := repository.NewUser(dbConnection)
	customerRepository := repository.NewCustomer(dbConnection)

	authService := service.NewAuth(conf, userRepository)
	userService := service.NewUser(userRepository)
	customerService := service.NewCustomer(customerRepository)

	api.NewAuth(app, authService)
	api.NewUser(app, userService)
	api.NewCustomer(app, customerService, jwtMiddleware)

	app.Listen(conf.Server.Host + ":" + conf.Server.Port)
}
