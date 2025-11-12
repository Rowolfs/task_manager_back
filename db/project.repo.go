package db

import (
	"buildtask_manager/models"
)

func GetProjects() ([]models.Project, error) {
	rows, err := DB.Query("SELECT id, title, deadline, status, priority FROM projects ORDER BY created_at DESC NULLS LAST")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var p models.Project
		rows.Scan(&p.ID, &p.Title, &p.Deadline, &p.Status, &p.Priority)
		projects = append(projects, p)
	}
	return projects, nil
}

func CreateProject(p *models.Project) error {
	return DB.QueryRow(
		"INSERT INTO projects (title, deadline, status, priority) VALUES ($1,$2,$3,$4) RETURNING id",
		p.Title, p.Deadline, p.Status, p.Priority,
	).Scan(&p.ID)
}
