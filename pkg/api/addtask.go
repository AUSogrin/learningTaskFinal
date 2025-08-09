package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/AUSogrin/learningTaskFinal/pkg/api/services"
	"github.com/AUSogrin/learningTaskFinal/pkg/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	now := time.Now()

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSONError(w, "JSON parsing error", http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJSONError(w, "The task title is not specified", http.StatusBadRequest)
		return
	}

	var t time.Time
	var err error
	if task.Date != "" {
		t, err = time.Parse("20060102", task.Date)
		if err != nil {
			writeJSONError(w, "incorrect date format", http.StatusBadRequest)
			return
		}
	}

	if task.Date == "" {
		task.Date = now.Format("20060102")
		t = now
	}

	if task.Repeat != "" {

		if afterNow(now, t) {
			next, err := services.NextDate(now, task.Date, task.Repeat)
			if err != nil {
				writeJSONError(w, err.Error(), http.StatusBadRequest)
				return
			}
			task.Date = next
		} else {

			_, err = services.NextDate(now, task.Date, task.Repeat)
			if err != nil {
				writeJSONError(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
	} else if afterNow(now, t) {

		task.Date = now.Format("20060102")
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSONError(w, "Error adding task", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"id": id}, http.StatusOK)
}

func afterNow(date, now time.Time) bool {
	return date.Format("20060102") > now.Format("20060102")
}

func writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode JSON response", http.StatusInternalServerError)
	}
}

func writeJSONError(w http.ResponseWriter, message string, statusCode int) {
	writeJSON(w, map[string]string{"error": message}, statusCode)
}
