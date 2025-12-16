package api

import (
    "encoding/json"
    "final_project/pkg/db"
    "net/http"
    "time"
)

func TaskDoneHandler(w http.ResponseWriter, r *http.Request) {
    id := r.FormValue("id")
    if id == "" {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"error": "не указан идентификатор"})
        return
    }
    
    task, err := db.GetTask(id)
    if err != nil {
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode(map[string]string{"error": "задача не найдена"})
        return
    }
    
    if task.Repeat == "" {

        err = db.DeleteTask(id)
        if err != nil {
            w.WriteHeader(http.StatusInternalServerError)
            json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
            return
        }
    } else {

        now := time.Now()
        next, err := NextDate(now, task.Date, task.Repeat)
        if err != nil {
            w.WriteHeader(http.StatusInternalServerError)
            json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
            return
        }
        
        err = db.UpdateTaskDate(id, next)
        if err != nil {
            w.WriteHeader(http.StatusInternalServerError)
            json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
            return
        }
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{})
}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
    id := r.FormValue("id")
    if id == "" {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"error": "не указан идентификатор"})
        return
    }
    
    err := db.DeleteTask(id)
    if err != nil {
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{})
}