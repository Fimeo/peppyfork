package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

const (
	TaskTodo = "todo"
	TaskDone = "done"
)

// Task is something for the team to do, given to someone or to whoever takes it, and maybe about
// a member. AutoKey marks the ones the box created on its own...
type Task struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description" db:",default"`
	DueOn       *date.Date `json:"due_on"`
	AssigneeID  *int64     `json:"assignee_id"`
	MemberID    *int64     `json:"member_id"`
	Status      string     `json:"status" db:",default"`
	DoneAt      *time.Time `json:"done_at"`
	DoneByID    *int64     `json:"done_by_id"`
	CreatedByID *int64     `json:"created_by_id"`
	AutoKey     *string    `json:"auto_key"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Assignee  *User `json:"assignee,omitzero" model:"belongs_to,foreign_key=assignee_id"`
	Member    *User `json:"member,omitzero" model:"belongs_to,foreign_key=member_id"`
	CreatedBy *User `json:"created_by,omitzero" model:"belongs_to,foreign_key=created_by_id"`
	DoneBy    *User `json:"done_by,omitzero" model:"belongs_to,foreign_key=done_by_id"`
}

func (Task) TableName() string { return "staff_tasks" }

func (t Task) AuditLabel() string { return "Tâche « " + t.Title + " »" }

// OpenTasksOf keeps the tasks still to do that user should see first: theirs, and for a manager
// the ones nobody was given (the box's own follow-ups)...
func OpenTasksOf(user *User) func(*model.Builder[Task]) *model.Builder[Task] {
	return func(q *model.Builder[Task]) *model.Builder[Task] {
		q = q.WhereEq("staff_tasks.status", TaskTodo)
		if user.IsAdmin() {
			return q.WhereRaw("(staff_tasks.assignee_id = ? or staff_tasks.assignee_id is null)", user.ID)
		}
		return q.WhereEq("staff_tasks.assignee_id", user.ID)
	}
}

// EditTask lets the person who wrote a task, the one it is given to, or a manager change or delete it...
func EditTask(task Task) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		mine := func(id *int64) bool { return id != nil && *id == user.ID }
		if user.IsAdmin() || mine(task.CreatedByID) || mine(task.AssigneeID) {
			return nil
		}
		return auth.Deny("Seuls son auteur, la personne à qui elle est confiée et les gérants peuvent modifier cette tâche.")
	}
}
