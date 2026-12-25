package router

import "teste/src/server"

type Router struct {
	method server.MethodHttp
	path   string
	handle server.Handle
}
