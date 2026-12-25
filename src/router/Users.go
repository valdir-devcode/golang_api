package router

import (
	"fmt"
	"teste/src/handler"
	"teste/src/server"

	"github.com/gofiber/fiber/v3"
)

var routers = []Router{
	{
		method: server.Post,
		path:   "/users",
		handle: func(ctx fiber.Ctx) error {
			var p handler.InputPeople
			ctx.Bind().Body(&p)
			if handler.HandleCreate(p) {
				fmt.Println("pessoa criada: ", p)
				return ctx.Status(201).JSON(fiber.Map{"message": "criado com sucesso"})
			}
			return ctx.Status(403).JSON(fiber.Map{"message": "este usuario já existe"})
		},
	},
	{
		method: server.Get,
		path:   "/users",
		handle: func(ctx fiber.Ctx) error {
			return ctx.JSON(handler.HandleGetAll())
		},
	},
}

func createRouterUser(app server.Server) {
	for _, i := range routers {
		app.RegisterRouter(i.method, i.path, i.handle)
	}
}

func MountRoutersUsers(app server.Server) {
	createRouterUser(app)
}
