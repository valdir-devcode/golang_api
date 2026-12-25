package server

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
)

type MethodHttp string

const (
	Get    MethodHttp = "GET"
	Post   MethodHttp = "POST"
	Put    MethodHttp = "PUT"
	Delete MethodHttp = "DELETE"
)

type Handle func(ctx fiber.Ctx) error

type CreateRouter func(method MethodHttp, path string, handler Handle) any

func NewRouter(app *fiber.App) CreateRouter {
	return func(method MethodHttp, path string, handler Handle) any {
		return app.Add([]string{string(method)}, path, func(c fiber.Ctx) error {
			return handler(c)
		})
	}
}

type Server struct {
	Listen         func(port int) any
	RegisterRouter CreateRouter
}

func NewServer() Server {
	app := fiber.New()
	router := NewRouter(app)

	return Server{
		Listen: func(port int) any {
			return app.Listen(fmt.Sprintf(":%d", port))
		},
		RegisterRouter: router,
	}
}
