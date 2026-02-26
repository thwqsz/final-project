package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/thwqsz/final-project/pkg/api"
	"github.com/thwqsz/final-project/pkg/db"
)

func serverAddr() string {
	port := 7540

	if env := os.Getenv("TODO_PORT"); env != "" {
		if p, err := strconv.Atoi(env); err == nil && p > 0 {
			port = p
		}
	}
	return fmt.Sprintf(":%d", port)
}

func main() {
	err := db.Initdb()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()
	webDir := "./web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))
	pass := os.Getenv("TODO_PASSWORD")
	api.Init(pass)

	if err := http.ListenAndServe(serverAddr(), nil); err != nil {
		fmt.Printf("Start server error: %v", err)
		return
	}
}
