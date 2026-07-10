package web

import "net/http"

func (s *Server) routes() http.Handler {

	mux := http.NewServeMux()

	// Pages
	mux.HandleFunc("/", s.index)
	mux.HandleFunc("/list", s.list)

	// Lists
	mux.HandleFunc("/lists/create", s.createList)
	mux.HandleFunc("/lists/delete", s.deleteList)

	// Items
	mux.HandleFunc("/items/create", s.createItem)
	mux.HandleFunc("/items/delete", s.deleteItem)
	mux.HandleFunc("/items/check", s.updateItemChecked)

	// Static
	mux.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir("static")),
		),
	)

	return mux
}
