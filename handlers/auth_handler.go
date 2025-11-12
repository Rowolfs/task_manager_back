package handlers

import (
	"buildtask_manager/db"
	"buildtask_manager/models"
	"buildtask_manager/utils"
	"encoding/json"
	"net/http"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	var u models.User
	err := db.DB.QueryRow("SELECT id, login, password_hash, role FROM users WHERE login=$1", req.Login).
		Scan(&u.ID, &u.Login, &u.PasswordHash, &u.Role)
	if err != nil {
		http.Error(w, "Пользователь не найден", 404)
		return
	}
	if req.Password != u.PasswordHash {
		http.Error(w, "Неверный пароль", 401)
		return
	}

	token, _ := utils.GenerateJWT(u.Login, u.Role)
	resp := map[string]any{
		"login":       u.Login,
		"accessToken": token,
		"type":        u.Role,
	}
	json.NewEncoder(w).Encode(resp)
}
