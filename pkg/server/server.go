package server

import (
	"net/http"
	"os"
	"planner/pkg/api"
)

func Start() {
	var TODO_PORT string
	port := os.Getenv(TODO_PORT)
	if port == "" {
		port = "7540"
	}

	api.Init()
	http.Handle("/", http.FileServer(http.Dir("./web")))
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		panic(err)
	}
}
