package controllers

import (
	"beholder/app/internal/service"
	"net/http"
)

func ListenServicePing(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("Missing id"))
		return
	}

	serv, ok := service.Services.Load(id)

	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("Service not found"))
		return
	}

	serv.Refresh()

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}
