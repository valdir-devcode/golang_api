package main

import (
	"teste/src/router"
	"teste/src/server"
)

func main() {
	srv := server.NewServer()
	router.MountRoutersUsers(srv)
	srv.Listen(3000)
}
