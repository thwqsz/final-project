package api

import (
	"net/http"
	"time"

	"github.com/thwqsz/final-project/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	srch := r.URL.Query().Get("search")
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, errResponse{
			Error: "method is not allowed",
		})
	}
	if srch == "" {
		tasks, err := db.Tasks(50)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, errResponse{
				Error: err.Error(),
			})
			return
		}
		writeJSON(w, http.StatusOK, TasksResp{
			Tasks: tasks,
		})
		return
	} else {
		t, err := time.Parse("02.01.2006", srch)
		if err != nil {
			tasks, err := db.TasksByText(srch, 50)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, errResponse{
					Error: err.Error(),
				})
				return
			}
			writeJSON(w, http.StatusOK, TasksResp{
				Tasks: tasks,
			})
		} else {
			timeFormat := t.Format(DateMask)
			tasks, err := db.TasksByTime(timeFormat, 50)
			if err != nil {
				writeJSON(w, 500, errResponse{
					Error: err.Error(),
				})
				return
			}
			writeJSON(w, http.StatusOK, TasksResp{
				Tasks: tasks,
			})
		}
	}

}
