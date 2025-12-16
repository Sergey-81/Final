package api

import (
    "net/http"
    "time"
)

func NextDateHandler(w http.ResponseWriter, r *http.Request) {
    nowStr := r.FormValue("now")
    date := r.FormValue("date")
    repeat := r.FormValue("repeat")

    var now time.Time
    if nowStr == "" {
        now = time.Now()
    } else {
        var err error
        now, err = time.Parse("20060102", nowStr)
        if err != nil {
            http.Error(w, "неверный формат now", http.StatusBadRequest)
            return
        }
    }

    result, err := NextDate(now, date, repeat)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.Write([]byte(result))
}