package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/thwqsz/final-project/pkg/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	var id int64

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJSON(w, 400, errResponse{Error: err.Error()})
		return
	}
	if task.Title == "" {
		writeJSON(w, 400, errResponse{Error: "Не указан заголовок"})
		return
	}
	err = checkDate(&task)
	if err != nil {

		writeJSON(w, 400, errResponse{Error: err.Error()})
		return
	}
	id, err = db.AddTask(&task)
	if err != nil {

		writeJSON(w, 400, errResponse{Error: err.Error()})
		return
	}

	writeJSON(w, 200, idResponse{ID: fmt.Sprint(id)})
}

type errResponse struct {
	Error string `json:"error"`
}

type idResponse struct {
	ID string `json:"id"`
}

func writeJSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		fmt.Println(err.Error())
	}
}

func checkDate(t *db.Task) error {
	date := t.Date
	now := time.Now()
	repeat := t.Repeat
	if date == "" {
		t.Date = now.Format("20060102")
		return nil
	} else {
		tm, err := time.Parse("20060102", date)
		if err != nil {
			return err
		}
		if afterNow(now, tm) {
			if repeat == "" {
				t.Date = now.Format("20060102")
				return nil
			} else {
				neededTime, err := NextDate(now, date, repeat)
				if err != nil {
					return err
				}
				t.Date = neededTime
				return nil
			}
		}
		if repeat != "" {
			_, err = NextDate(now, date, repeat)
			if err != nil {
				return err
			}
		}
		return nil
	}

}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:

	case http.MethodPut:
	}
}
