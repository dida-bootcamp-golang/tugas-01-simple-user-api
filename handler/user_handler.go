package handler

import (
	"encoding/json"
	"net/http"

	"simple-user-api/model"
	"simple-user-api/service"
)

type Response struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, res Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(res)
}

func Hello(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, Response{Message: "Hello Backend"})
}

// GET /users -> semua user
// GET /users?name=budi -> cari user berdasarkan nama
// POST /users -> tambah user
func Users(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		name := r.URL.Query().Get("name")
		if name == "" {
			writeJSON(w, http.StatusOK, Response{Message: "success", Data: service.GetUsers()})
			return
		}

		user, err := service.FindUser(name)
		if err != nil {
			writeJSON(w, http.StatusNotFound, Response{Message: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, Response{Message: "success", Data: user})

	case http.MethodPost:
		var input model.User
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeJSON(w, http.StatusBadRequest, Response{Message: "format json salah"})
			return
		}

		user, err := service.CreateUser(input)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, Response{Message: err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, Response{Message: "user berhasil dibuat", Data: user})

	default:
		writeJSON(w, http.StatusMethodNotAllowed, Response{Message: "method not allowed"})
	}
}
