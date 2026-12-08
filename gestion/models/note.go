package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	NoteForTeam     = "team"     // every coach reads it
	NoteForManagers = "managers" // the managers, and its author
)

// MemberNote is a word the team keeps on a member's file: an injury, a goal, a talk at the desk...
type MemberNote struct {
	ID         int64     `json:"id"`
	MemberID   int64     `json:"member_id"`
	AuthorID   *int64    `json:"author_id"`
	Body       string    `json:"body"`
	Pinned     bool      `json:"pinned" db:",default"`
	Visibility string    `json:"visibility" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Author *User `json:"author,omitzero" model:"belongs_to,foreign_key=author_id"`
	Member *User `json:"member,omitzero" model:"belongs_to,foreign_key=member_id"`
}

func (n MemberNote) AuditLabel() string {
	if n.Member != nil {
		return "Note sur " + n.Member.Name()
	}
	return "Note sur un adhérent"
}

// NotesVisibleTo keeps the notes user may read: all of them for a manager, otherwise the team's
// notes and their own...
func NotesVisibleTo(user *User) func(*model.Builder[MemberNote]) *model.Builder[MemberNote] {
	return func(q *model.Builder[MemberNote]) *model.Builder[MemberNote] {
		if user.IsAdmin() {
			return q
		}
		return q.WhereRaw("(member_notes.visibility = ? or member_notes.author_id = ?)", NoteForTeam, user.ID)
	}
}

// EditMemberNote lets a note's author or a manager change or delete it...
func EditMemberNote(note MemberNote) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.IsAdmin() || note.AuthorID != nil && *note.AuthorID == user.ID {
			return nil
		}
		return auth.Deny("Seuls l'auteur de la note et les gérants peuvent la modifier.")
	}
}
