package db

import (
	"buildtask_manager/models"
	"database/sql" 
)

func GetDefects(projectID string) ([]models.Defect, error) {
	var rows *sql.Rows
	var err error

	if projectID != "" {
		rows, err = DB.Query("SELECT id, project_id, title, description, status, priority, created_at FROM defects WHERE project_id=$1", projectID)
	} else {
		rows, err = DB.Query("SELECT id, project_id, title, description, status, priority, created_at FROM defects")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Defect
	for rows.Next() {
		var d models.Defect
		rows.Scan(&d.ID, &d.ProjectID, &d.Title, &d.Description, &d.Status, &d.Priority, &d.CreatedAt)
		list = append(list, d)
	}
	return list, nil
}

func CreateDefect(d *models.Defect) error {
	return DB.QueryRow(
		"INSERT INTO defects (project_id, title, description, status, priority) VALUES ($1,$2,$3,$4,$5) RETURNING id",
		d.ProjectID, d.Title, d.Description, d.Status, d.Priority,
	).Scan(&d.ID)
}
