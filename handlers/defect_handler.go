package handlers

import (
	"buildtask_manager/db"
	"buildtask_manager/models"
	"encoding/json"
	"net/http"
	"database/sql" 
)

func DefectsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		projectID := r.URL.Query().Get("projectId")
		var rows *sql.Rows
		var err error

		if projectID != "" {
			rows, err = db.DB.Query("SELECT id, project_id, title, description, status, priority, created_at FROM defects WHERE project_id=$1", projectID)
		} else {
			rows, err = db.DB.Query("SELECT id, project_id, title, description, status, priority, created_at FROM defects")
		}
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		var list []models.Defect
		for rows.Next() {
			var d models.Defect
			rows.Scan(&d.ID, &d.ProjectID, &d.Title, &d.Description, &d.Status, &d.Priority, &d.CreatedAt)
			list = append(list, d)
		}
		json.NewEncoder(w).Encode(list)
	}
}
