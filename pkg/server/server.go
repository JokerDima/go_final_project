package server

import (
	"fmt"
	"net/http"

	"go_final_project/pkg/api"
)

type Server struct {
	host string
	port string
}

func New(host, port string) *Server {
	return &Server{
		host: host,
		port: port,
	}
}

func (s *Server) Run() error {
	api.Init()

	webDir := "./web"
	fs := http.FileServer(http.Dir(webDir))
	http.Handle("/", fs)

	addr := fmt.Sprintf("%s:%s", s.host, s.port)
	return http.ListenAndServe(addr, nil)
}
