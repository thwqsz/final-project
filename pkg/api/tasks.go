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
	if r.Method == http.MethodGet {
		if srch == "" {
			tasks, err := db.Tasks(50)
			if err != nil {
				writeJSON(w, 500, errResponse{
					Error: err.Error(),
				})
				return
			}
			writeJSON(w, 200, TasksResp{
				Tasks: tasks,
			})
			return
		} else {
			t, err := time.Parse("02.01.2006", srch)
			if err != nil {
				tasks, err := db.TasksByText(srch, 50)
				if err != nil {
					writeJSON(w, 500, errResponse{
						Error: err.Error(),
					})
					return
				}
				writeJSON(w, 200, TasksResp{
					Tasks: tasks,
				})
			} else {
				timeFormat := t.Format("20060102")
				tasks, err := db.TasksByTime(timeFormat, 50)
				if err != nil {
					writeJSON(w, 500, errResponse{
						Error: err.Error(),
					})
					return
				}
				writeJSON(w, 200, TasksResp{
					Tasks: tasks,
				})
			}
		}
	} else {
		writeJSON(w, 405, errResponse{
			Error: "method is not allowed",
		})
	}

}
