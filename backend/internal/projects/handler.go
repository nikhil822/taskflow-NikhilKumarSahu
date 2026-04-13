package projects

import (
	"assignment/taskflow/internal/utils"
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	db *sql.DB
}

func NewProjectsHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) CreateProject(c *gin.Context) {
	var req createProjectRequest

	if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" {
		c.JSON(400, gin.H{"error": "validation failed"})
		return
	}

	userId := c.GetString("user_id")

	var projectId uuid.UUID
	err := h.db.QueryRow("INSERT INTO projects (name, description, owner_id) VALUES ($1, $2, $3) RETURNING id",
		req.Name, req.Description, userId).Scan(&projectId)
	if err != nil {
		log.Println("error", err)
		c.JSON(500, gin.H{"error": "failed to create project"})
		return
	}

	c.JSON(201, gin.H{"message": "Successfully created project", "project_id": projectId})

}

func (h *Handler) GetProjects(c *gin.Context) {
	userId := c.GetString("user_id")

	limit, offset := utils.GetPagination(c)

	rows, err := h.db.Query(`
		SELECT p.id, p.name, p.description
		FROM projects p
		WHERE p.owner_id = $1
		   OR EXISTS (
				SELECT 1
				FROM tasks t
				WHERE t.project_id = p.id AND t.assignee_id = $1
		   )
		ORDER BY p.created_at DESC
		LIMIT $2 OFFSET $3
	`, userId, limit, offset)
	if err != nil {
		log.Println("error", err)
		c.JSON(500, gin.H{"error": "failed to fetch projects"})
		return
	}
	defer rows.Close()

	var projects []gin.H
	for rows.Next() {
		var id uuid.UUID
		var name, description string
		rows.Scan(&id, &name, &description)
		projects = append(projects, gin.H{"id": id, "name": name, "description": description})
	}

	c.JSON(200, gin.H{"data": projects, "page": c.DefaultQuery("page", "1"), "limit": limit})
}

func (h *Handler) GetProjectById(c *gin.Context) {
	id := c.Param("id")
	userId := c.GetString("user_id")

	// Check if project exists and user has access to it
	var exists bool
	err := h.db.QueryRow(`
	SELECT EXISTS (
		SELECT p.id, p.name, p.description
		FROM projects p
		LEFT JOIN tasks t ON p.id = t.project_id
		WHERE (p.owner_id = $1 OR t.assignee_id = $1) AND p.id = $2)
	`, userId, id).Scan(&exists)

	if err != nil {
		log.Println("error", err)
		c.JSON(500, gin.H{"error": "failed to fetch project"})
		return
	}

	if !exists {
		c.JSON(404, gin.H{"error": "project not found"})
		return
	}

	var name, description string
	err = h.db.QueryRow("SELECT name, description FROM projects WHERE id = $1", id).Scan(&name, &description)
	if err != nil {
		log.Println("error", err)
		c.JSON(500, gin.H{"error": "failed to fetch project details"})
		return
	}

	c.JSON(200, gin.H{"id": id, "name": name, "description": description})
}

func (h *Handler) UpdateProject(c *gin.Context) {
	id := c.Param("id")
	userId := c.GetString("user_id")

	// only owner can update project details
	var req createProjectRequest

	if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" {
		c.JSON(400, gin.H{"error": "validation failed"})
		return
	}

	var ownerId string
	err := h.db.QueryRow("SELECT owner_id FROM projects WHERE id = $1", id).Scan(&ownerId)
	if err != nil {
		log.Println("error", err)
		c.JSON(500, gin.H{"error": "failed to fetch project"})
		return
	}
	if err == sql.ErrNoRows {
		c.JSON(404, gin.H{"error": "project not found"})
		return
	}
	
	if ownerId != userId {
		c.JSON(403, gin.H{"error": "only project owner can update project details"})
		return
	}

	_, err = h.db.Exec("UPDATE projects SET name = $1, description = $2 WHERE id = $3", req.Name, req.Description, id)
	if err != nil {
		log.Println("error", err)
		c.JSON(500, gin.H{"error": "failed to update project"})
		return
	}
	
	c.JSON(200, gin.H{"message": "Successfully updated project details" })
}

func (h *Handler) DeleteProject(c *gin.Context) {
	// only owner can delete project
	id := c.Param("id")
	userId := c.GetString("user_id")

	var ownerId string
	err := h.db.QueryRow("SELECT owner_id FROM projects WHERE id = $1", id).Scan(&ownerId)
	if err != nil {
		log.Println("error", err)
		c.JSON(500, gin.H{"error": "failed to fetch project"})
		return
	}
	if err == sql.ErrNoRows {
		c.JSON(404, gin.H{"error": "project not found"})
		return
	}
	
	if ownerId != userId {
		c.JSON(403, gin.H{"error": "only project owner can delete project"})
		return
	}

	_, err = h.db.Exec("DELETE FROM projects WHERE id = $1", id)
	if err != nil {
		log.Println("error", err)
		c.JSON(500, gin.H{"error": "failed to delete project"})
		return
	}
	
	c.JSON(200, gin.H{"message": "Successfully deleted project" })
}
