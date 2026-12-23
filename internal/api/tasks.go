package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"pdf-design/internal/task"
)

type TaskAPI struct {
	Store    *task.Store
	OnChange func() // optional: reload scheduler after save/delete
}

func (a *TaskAPI) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/tasks", a.collection)
	mux.HandleFunc("/api/tasks/", a.item)
}

func (a *TaskAPI) collection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := a.Store.List(r.Context())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		if list == nil {
			list = []task.Record{}
		}
		writeJSON(w, http.StatusOK, list)
	case http.MethodPost:
		var rec task.Record
		if err := json.NewDecoder(r.Body).Decode(&rec); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if err := a.Store.Upsert(r.Context(), rec); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if a.OnChange != nil {
			a.OnChange()
		}
		writeJSON(w, http.StatusOK, rec)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *TaskAPI) item(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		rec, err := a.Store.Get(r.Context(), id)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		if rec == nil {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, rec)
	case http.MethodPut:
		var rec task.Record
		if err := json.NewDecoder(r.Body).Decode(&rec); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		rec.ID = id
		if err := a.Store.Upsert(r.Context(), rec); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if a.OnChange != nil {
			a.OnChange()
		}
		writeJSON(w, http.StatusOK, rec)
	case http.MethodDelete:
		if err := a.Store.Delete(r.Context(), id); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		if a.OnChange != nil {
			a.OnChange()
		}
		writeJSON(w, http.StatusOK, map[string]string{"ok": "deleted"})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
