package api

import "net/http"

func Init() {

    http.HandleFunc("/api/nextdate", NextDateHandler)
    http.HandleFunc("/api/signin", SignInHandler)

    http.HandleFunc("/api/task", AuthMiddleware(TaskHandler))
    http.HandleFunc("/api/tasks", AuthMiddleware(TasksHandler))
    http.HandleFunc("/api/task/done", AuthMiddleware(TaskDoneHandler))
}

func TaskHandler(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodPost:
        AddTaskHandler(w, r)
    case http.MethodGet:
        GetTaskHandler(w, r)
    case http.MethodPut:
        UpdateTaskHandler(w, r)
    case http.MethodDelete:
        DeleteTaskHandler(w, r)
    default:
        http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
    }
}