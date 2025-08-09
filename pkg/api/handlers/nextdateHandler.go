package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/AUSogrin/learningTaskFinal/pkg/api/services"
)

const dateFormat = "20060102"

func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(dateFormat, nowStr)
		if err != nil {
			http.Error(w, "incorrect now format", http.StatusBadRequest)
			return
		}
	}
	result, err := services.NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	if _, err := w.Write([]byte(result)); err != nil {
		log.Printf("Failed to write response: %v", err)
	}
}
