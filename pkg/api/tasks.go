package api

import (
    "encoding/json"
    "final_project/pkg/db"
    "net/http"
)

type TasksResponse struct {
    Tasks []db.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
    tasks, err := db.GetTasks(50)
    if err != nil {
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
        return
    }
    
    if tasks == nil {
        tasks = []db.Task{}
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(TasksResponse{Tasks: tasks})
}