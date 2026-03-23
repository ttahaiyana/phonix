package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Server struct {
	Router *gin.Engine
	Server *http.Server
}

func NewServer(addr string) *Server {
	r := gin.New()
	return &Server{
		Router: r,
		Server: &http.Server{
			Addr:    addr,
			Handler: r,
		},
	}
}
