package handlers

import (
	"io"
	"log"
	"net/http"
	"time"
)

func VersionHandler(w http.ResponseWriter, r *http.Request) {
	select {
	case <-time.After(50 * time.Millisecond):
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Version 1.0"))
	case <-r.Context().Done():
		log.Println("version request cancelled")
	}
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	io.WriteString(w, "OK")
}
