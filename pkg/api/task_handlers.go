package api

import (
    "encoding/json"
    "final_project/pkg/db"
    "net/http"
	"time"
)

func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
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
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(task)
}

func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
    var task db.Task
    
    err := json.NewDecoder(r.Body).Decode(&task)
    if err != nil {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"error": "ошибка декодирования JSON"})
        return
    }
    
    if task.ID == "" {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"error": "не указан идентификатор"})
        return
    }
    
    if task.Title == "" {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"error": "не указан заголовок задачи"})
        return
    }
    
    if task.Date == "" {
        task.Date = time.Now().Format("20060102")
    }
    
    _, err = time.Parse("20060102", task.Date)
    if err != nil {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"error": "неверный формат даты"})
        return
    }
    
    taskTime, _ := time.Parse("20060102", task.Date)
    now := time.Now()
    
    taskTime = time.Date(taskTime.Year(), taskTime.Month(), taskTime.Day(), 0, 0, 0, 0, taskTime.Location())
    now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
    
    if taskTime.Before(now) {
        if task.Repeat == "" {
            task.Date = now.Format("20060102")
        } else {
            next, err := NextDate(now, task.Date, task.Repeat)
            if err != nil {
                w.WriteHeader(http.StatusBadRequest)
                json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
                return
            }
            task.Date = next
        }
    }
    
    err = db.UpdateTask(&task)
    if err != nil {
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{})
}