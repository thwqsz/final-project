package api

import (
	"database/sql"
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
		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	if task.Title == "" {
		writeJSON(w, http.StatusBadRequest, errResponse{Error: "Не указан заголовок"})
		return
	}
	err = checkDate(&task)
	if err != nil {

		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}
	id, err = db.AddTask(&task)
	if err != nil {

		writeJSON(w, http.StatusBadRequest, errResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, idResponse{ID: fmt.Sprint(id)})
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
		t.Date = now.Format(DateMask)
		return nil
	} else {
		tm, err := time.Parse(DateMask, date)
		if err != nil {
			return err
		}
		if afterNow(now, tm) {
			if repeat == "" {
				t.Date = now.Format(DateMask)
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

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, errResponse{
			Error: "Не указан идентификатор",
		})
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusBadRequest, errResponse{Error: "Задача не найдена"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, errResponse{
			Error: err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	task := db.Task{}
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{
			Error: err.Error(),
		})
		return
	}
	if task.ID == "" {
		writeJSON(w, http.StatusBadRequest, errResponse{
			Error: "Не указан идентификатор",
		})
		return
	}

	if task.Title == "" {
		writeJSON(w, http.StatusBadRequest, errResponse{
			Error: "Не указан заголовок",
		})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{
			Error: err.Error(),
		})
		return
	}

	err = db.UpdateTask(&task)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{
			Error: err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, errResponse{
			Error: "Не указан идентификатор",
		})
		return
	}
	if err := db.DeleteTask(id); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{
			Error: err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errResponse{Error: "Метод не разрешен"})
		return
	}

	now := time.Now()
	var err error
	task := &db.Task{}
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, errResponse{
			Error: "Не указан идентификатор",
		})
		return
	}
	task, err = db.GetTask(id)
	if err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusBadRequest, errResponse{Error: "Задача не найдена"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, errResponse{
			Error: err.Error(),
		})
		return
	}
	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJSON(w, http.StatusBadRequest, errResponse{
				Error: err.Error(),
			})
			return
		}
		writeJSON(w, http.StatusOK, struct{}{})
		return
	}

	newDate, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{
			Error: err.Error(),
		})
		return
	}
	if err := db.UpdateDate(id, newDate); err != nil {
		writeJSON(w, http.StatusBadRequest, errResponse{
			Error: err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, errResponse{Error: "Метод не разрешен"})
	}
}
