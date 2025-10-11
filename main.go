package main

import (
	"github.com/andriilh/belajar-fiber/internal/api"
	"github.com/andriilh/belajar-fiber/internal/config"
	"github.com/andriilh/belajar-fiber/internal/connection"
	"github.com/andriilh/belajar-fiber/internal/repository"
	"github.com/andriilh/belajar-fiber/internal/service"
	"github.com/gofiber/fiber/v2"
)

func main() {
	conf := config.Get()

	dbConnection := connection.GetDatabase(conf.Database)

	app := fiber.New()

	customerRepository := repository.NewCustomer(dbConnection)
	customerService := service.NewCustomer(customerRepository)

	api.NewCustomer(app, customerService)

	app.Listen(conf.Server.Host + ":" + conf.Server.Port)
}
