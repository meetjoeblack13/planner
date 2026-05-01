package api

import (
	"net/http"
	"time"

	"planner/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeError(w, "не указан идентификатор")
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, "задача не найдена")
		return
	}

	if task.Repeat == "" {
		// одноразовая — удаляем
		if err := db.DeleteTask(id); err != nil {
			writeError(w, err.Error())
			return
		}
	} else {
		// периодическая — обновляем дату
		next, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			writeError(w, err.Error())
			return
		}
		if err := db.UpdateDate(next, id); err != nil {
			writeError(w, err.Error())
			return
		}
	}

	writeJson(w, struct{}{})
}
