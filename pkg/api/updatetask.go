package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/AUSogrin/learningTaskFinal/pkg/api/services"
	"github.com/AUSogrin/learningTaskFinal/pkg/db"
)

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {

	var task db.Task
	now := time.Now()

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSONError(w, "JSON parsing error", http.StatusBadRequest)
		return
	}

	if task.ID == "" {
		writeJSONError(w, "Task ID not specified", http.StatusBadRequest)
		return
	}

	if _, err := strconv.Atoi(task.ID); err != nil {
		writeJSONError(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJSONError(w, "Task title is required", http.StatusBadRequest)
		return
	}

	var t time.Time
	var err error

	if task.Date != "" {
		t, err = time.Parse("20060102", task.Date)
		if err != nil {
			writeJSONError(w, "Invalid date format", http.StatusBadRequest)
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

	if err := db.UpdateTask(&task); err != nil {
		if err.Error() == "task not found" {
			writeJSONError(w, "task not found", http.StatusNotFound)
		} else {
			writeJSONError(w, err.Error(), http.StatusBadRequest)
		}
		return
	}
	writeJSON(w, map[string]interface{}{}, http.StatusOK)
}
