package web

import (
	"net/http"
	"strconv"

	"github.com/christhegoalie/go_checklists/db/dto"
)

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	s.renderIndex(w, nil)
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(
		r.URL.Query().Get("id"),
	)

	if err != nil {
		http.Error(w, "bad id", 400)
		return
	}
	s.renderIndex(w, &id)
}

func (s *Server) renderIndex(w http.ResponseWriter, listID *int) {
	type IndexPage struct {
		Lists       []dto.List
		CurrentList *dto.List
	}

	lists, err := s.db.GetListMetadata()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	page := IndexPage{Lists: lists}

	if listID == nil && len(lists) > 0 {
		listID = &lists[0].ID
	}

	if listID != nil {
		list, err := s.db.ListById(*listID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		page.CurrentList = &list
	}

	if err = s.templates.ExecuteTemplate(w, "index.html", page); err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func (s *Server) createList(
	w http.ResponseWriter,
	r *http.Request,
) {

	name := r.FormValue("name")

	if name == "" {
		http.Error(w, "missing name", 400)
		return
	}

	err := s.db.AddList(name)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(
		w,
		r,
		"/",
		http.StatusSeeOther,
	)
}
func (s *Server) deleteList(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(
		r.FormValue("id"),
	)

	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}

	err = s.db.DeleteList(id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(
		w,
		r,
		"/",
		http.StatusSeeOther,
	)
}
func (s *Server) createItem(
	w http.ResponseWriter,
	r *http.Request,
) {

	listID, _ := strconv.Atoi(
		r.FormValue("list_id"),
	)

	title := r.FormValue("title")

	err := s.db.AddItemToList(
		title,
		-1,
		listID,
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(
		w,
		r,
		"/list?id="+strconv.Itoa(listID),
		http.StatusSeeOther,
	)
}
func (s *Server) updateItemChecked(
	w http.ResponseWriter,
	r *http.Request,
) {

	id, _ := strconv.Atoi(
		r.FormValue("id"),
	)

	checked := r.FormValue("checked") == "true"

	err := s.db.UpdateItemChecked(
		id,
		checked,
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deleteItem(
	w http.ResponseWriter,
	r *http.Request,
) {

	id, _ := strconv.Atoi(
		r.FormValue("id"),
	)

	listID, _ := strconv.Atoi(
		r.FormValue("list_id"),
	)

	err := s.db.RemoveItemFromList(
		id,
		listID,
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(
		w,
		r,
		"/list?id="+strconv.Itoa(listID),
		http.StatusSeeOther,
	)
}
