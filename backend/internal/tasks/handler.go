package tasks

import (
	"assignment/taskflow/internal/utils"
	"database/sql"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	db *sql.DB
}

func NewTasksHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) CreateTask(c *gin.Context) {
	projectId := c.Param("id")
	userId := c.GetString("user_id")

	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	if req.Title == "" {
		c.JSON(400, gin.H{"error": "Title is required"})
		return
	}

	// only project owner can create task
	var ownerID string
	err := h.db.QueryRow(
		"SELECT owner_id FROM projects WHERE id=$1",
		projectId,
	).Scan(&ownerID)

	if err != nil {
		c.JSON(404, gin.H{"error": "project not found"})
		return
	}

	if ownerID != userId {
		c.JSON(403, gin.H{"error": "forbidden"})
		return
	}

	var id string
	err = h.db.QueryRow(`
		INSERT INTO tasks (title, description, status, priority, project_id, assignee_id, due_date)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id
	`, req.Title, req.Description, req.Status, req.Priority, projectId, req.AssigneeID, req.DueDate).Scan(&id)

	if err != nil {
		log.Println("error in creating task", err)
		c.JSON(500, gin.H{"error": "failed to create task"})
		return
	}

	c.JSON(201, gin.H{"id": id, "message": "task created"})
}

func (h *Handler) GetTasks(c *gin.Context) {
	projectId := c.Param("id")
	userId := c.GetString("user_id")

	var exists bool
	err := h.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM projects p
			LEFT JOIN tasks t ON p.id = t.project_id
			WHERE p.id = $1 AND (p.owner_id = $2 OR t.assignee_id = $2)
		)
	`, projectId, userId).Scan(&exists)
	if err != nil || !exists {
		c.JSON(403, gin.H{"error": "forbidden"})
		return
	}
	status := c.Query("status")
	assignee := c.Query("assignee")
	query := `
		SELECT id, title, status, priority
		FROM tasks
		WHERE project_id = $1
	`
	counter := 2
	args := []interface{}{projectId}

	if status != "" {
		query += fmt.Sprintf(" AND status = $%d", counter)
		args = append(args, status)
		counter++
	}

	if assignee != "" {
		query += fmt.Sprintf(" AND assignee_id = $%d", counter)
		args = append(args, assignee)
		counter++
	}
	limit, offset := utils.GetPagination(c)
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", counter, counter+1)
	args = append(args, limit, offset)

	rows, err := h.db.Query(query, args...)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to fetch tasks"})
		return
	}
	defer rows.Close()

	var tasks []gin.H

	for rows.Next() {
		var id, title, status, priority string
		rows.Scan(&id, &title, &status, &priority)

		tasks = append(tasks, gin.H{
			"id":       id,
			"title":    title,
			"status":   status,
			"priority": priority,
		})
	}
	c.JSON(200, gin.H{"data": tasks, "page": c.DefaultQuery("page", "1"), "limit": limit})
}

func (h *Handler) UpdateTask(c *gin.Context) {
	taskID := c.Param("id")
	userID := c.GetString("user_id")
	log.Printf("Updating task %s by user %s", taskID, userID)
	var req CreateTaskRequest
	c.ShouldBindJSON(&req)

	var ownerID string
	err := h.db.QueryRow(`
		SELECT p.owner_id
		FROM tasks t
		JOIN projects p ON t.project_id = p.id
		WHERE t.id = $1
	`, taskID).Scan(&ownerID)

	if err == sql.ErrNoRows {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}

	if ownerID != userID {
		c.JSON(403, gin.H{"error": "forbidden"})
		return
	}

	_, err = h.db.Exec(`
		UPDATE tasks
		SET title=$1, description=$2, status=$3, priority=$4, assignee_id=$5, due_date=$6, updated_at=NOW()
		WHERE id=$7
	`, req.Title, req.Description, req.Status, req.Priority, req.AssigneeID, req.DueDate, taskID)

	if err != nil {
		c.JSON(500, gin.H{"error": "update failed"})
		return
	}

	c.JSON(200, gin.H{"message": "updated"})
}

func (h *Handler) DeleteTask(c *gin.Context) {
	taskID := c.Param("id")
	userID := c.GetString("user_id")

	var ownerID string
	err := h.db.QueryRow(`
		SELECT p.owner_id
		FROM tasks t
		JOIN projects p ON t.project_id = p.id
		WHERE t.id = $1
	`, taskID).Scan(&ownerID)

	if err == sql.ErrNoRows {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}

	if ownerID != userID {
		c.JSON(403, gin.H{"error": "forbidden"})
		return
	}

	_, err = h.db.Exec("DELETE FROM tasks WHERE id=$1", taskID)

	if err != nil {
		c.JSON(500, gin.H{"error": "delete failed"})
		return
	}

	c.JSON(200, gin.H{"message": "deleted"})
}
