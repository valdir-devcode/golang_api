package router

import (
	"teste/src/server"

	"github.com/gofiber/fiber/v3"
)

func createRouterUser() {
	server := server.NewServer()
	server.RegisterRouter("GET", "/", func(ctx fiber.Ctx) error {
		return ctx.JSON(fiber.Map{"message": true})
	})
}

func mountRoutersUsers() {
	createRouterUser()
}
