package web

// internal/ui/web

import (
	"fmt"
	"net/http"
	"time"
)

type Server struct {
	ServerAddr string
	Router     http.Handler
}

func NewServer(server_addr string, router http.Handler) *Server {
	fmt.Printf("\nNewServer()")
	return &Server{
		ServerAddr: server_addr,
		Router:     router,
	}
}

func (s *Server) Start() error {
	fmt.Printf("\nStart() ServerAddr = %s", s.ServerAddr)
	srv := &http.Server{
		Addr:              s.ServerAddr,
		Handler:           s.Router,
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	err := srv.ListenAndServe()
	//err := http.ListenAndServe(s.ServerAddr, s.Router)
	return err
}
