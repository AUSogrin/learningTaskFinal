package api

import (
	"net/http"
	"strconv"

	"github.com/AUSogrin/learningTaskFinal/pkg/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "ID not specified", http.StatusBadRequest)
		return
	}
	if _, err := strconv.Atoi(id); err != nil {
		writeJSONError(w, "Invalid task ID", http.StatusBadRequest)
		return
	}
	if err := db.DeleteTask(id); err != nil {
		if err.Error() == "task not found" {
			writeJSONError(w, "task not found", http.StatusNotFound)
		} else {
			writeJSONError(w, "internal error", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, map[string]interface{}{}, http.StatusOK)
}
