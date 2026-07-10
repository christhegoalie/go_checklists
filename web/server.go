package web

import (
	"html/template"
	"net/http"

	"github.com/christhegoalie/go_checklists/db"
)

type Server struct {
	db        *db.DB
	templates *template.Template
}

func NewServer(database *db.DB) *Server {
	return &Server{
		db: database,
		templates: template.Must(
			template.ParseGlob("templates/*.html"),
		),
	}
}

func (s *Server) Start(addr string) error {
	return http.ListenAndServe(addr, s.routes())
}
