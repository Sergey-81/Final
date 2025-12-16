package main

import (
    "final_project/pkg/api"  
    "final_project/pkg/db"
    "log"
    "net/http"
    "os"
)

func main() {
    err := db.Init("scheduler.db")
    if err != nil {
        log.Fatal(err)
    }

    api.Init()

    port := os.Getenv("TODO_PORT")
    if port == "" {
        port = "7540"
    }

    fs := http.FileServer(http.Dir("./web"))
    http.Handle("/", fs)

    log.Printf("Сервер запущен на порту %s", port)
    log.Fatal(http.ListenAndServe(":"+port, nil))
}