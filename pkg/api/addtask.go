package api

import (
    "encoding/json"
    "final_project/pkg/db"
    "net/http"
    "strconv"
    "strings"
    "time"
)

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
    var task db.Task
    
    err := json.NewDecoder(r.Body).Decode(&task)
    if err != nil {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"error": "ошибка декодирования JSON"})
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

    if task.Repeat != "" {
        parts := strings.Fields(task.Repeat)
        if len(parts) == 0 {
            w.WriteHeader(http.StatusBadRequest)
            json.NewEncoder(w).Encode(map[string]string{"error": "неверный формат правила"})
            return
        }
        
        rule := parts[0]
        if rule != "d" && rule != "y" {
            w.WriteHeader(http.StatusBadRequest)
            json.NewEncoder(w).Encode(map[string]string{"error": "неподдерживаемое правило"})
            return
        }
        
        if rule == "d" {
            if len(parts) != 2 {
                w.WriteHeader(http.StatusBadRequest)
                json.NewEncoder(w).Encode(map[string]string{"error": "неверный формат для правила d"})
                return
            }
            days, err := strconv.Atoi(parts[1])
            if err != nil || days <= 0 || days > 400 {
                w.WriteHeader(http.StatusBadRequest)
                json.NewEncoder(w).Encode(map[string]string{"error": "интервал должен быть от 1 до 400 дней"})
                return
            }
        }
    }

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
    
    id, err := db.AddTask(&task)
    if err != nil {
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"id": strconv.FormatInt(id, 10)})
}