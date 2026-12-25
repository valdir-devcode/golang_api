package main

import (
	"fmt"
	"log"
	"teste/src/server"

	"github.com/gofiber/fiber/v3"
)

type user struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	srv := server.NewServer()
	var sla user

	router.mountRoutersUsers()

	srv.RegisterRouter(server.Post, "/users", func(ctx fiber.Ctx) error {
		ctx.Bind().Body(&sla)
		fmt.Println(sla.Email)
		return ctx.Status(201).JSON(fiber.Map{"ok": true})
	})

	if err, ok := srv.Listen(3000).(error); ok && err != nil {
		log.Fatal(err)
	}
}
