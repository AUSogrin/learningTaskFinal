package api

import (
	"net/http"
	"time"

	"github.com/AUSogrin/learningTaskFinal/pkg/api/services"
	"github.com/AUSogrin/learningTaskFinal/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "ID not specified", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		if err.Error() == "task not found" {
			writeJSONError(w, "task not found", http.StatusNotFound)
		} else {
			writeJSONError(w, "internal error", http.StatusInternalServerError)
		}
		return
	}

	if task.Repeat == "" {

		if err := db.DeleteTask(id); err != nil {
			writeJSONError(w, "internal error", http.StatusInternalServerError)
			return
		}
	} else {

		now := time.Now()
		next, err := services.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := db.UpdateDate(id, next); err != nil {
			writeJSONError(w, "internal error", http.StatusInternalServerError)
			return
		}
	}

	writeJSON(w, map[string]interface{}{}, http.StatusOK)
}
