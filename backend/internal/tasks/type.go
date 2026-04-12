package tasks

const (
	StatusTodo       = "todo"
	StatusInProgress = "in_progress"
	StatusDone       = "done"

	PriorityLow    = "low"
	PriorityMedium = "medium"
	PriorityHigh   = "high"
)

type CreateTaskRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Status      string `json:"status" binding:"required,oneof=todo in_progress done"`
	Priority    string `json:"priority" binding:"required,oneof=low medium high"`
	AssigneeID  string `json:"assignee_id"`
	DueDate     string `json:"due_date"`
}
