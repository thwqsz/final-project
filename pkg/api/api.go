package api

import (
	"net/http"
)

func Init(pass string) {
	http.HandleFunc("/api/nextdate", nextDayHandler)
	http.HandleFunc("/api/task", auth(taskHandler, pass))
	http.HandleFunc("/api/tasks", auth(tasksHandler, pass))
	http.HandleFunc("/api/task/done", auth(doneTaskHandler, pass))
	http.HandleFunc("/api/signin", signinHandler(pass))
}
