package api

import (
	"net/http"

	"planner/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeError(w, "не указан идентификатор", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, "задача не найдена", http.StatusNotFound)
		return
	}

	writeJson(w, task, http.StatusOK)
}
