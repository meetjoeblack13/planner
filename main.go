package main

import (
    "planner/pkg/db"
    "planner/pkg/server"
)

func main() {
    err := db.Init("scheduler.db")
    if err != nil {
        panic(err)
    }
    defer db.DB.Close()

    server.Start()
}
