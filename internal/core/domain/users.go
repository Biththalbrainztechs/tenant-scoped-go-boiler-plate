package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                  uuid.UUID `json:"id"`
	UserName            string    `json:"user_name"`
	Password            string    `json:"password"`
	RoleId              uuid.UUID `json:"role_id"`
	InstructorProfileId uuid.UUID `json:"instructor_profile_id"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	DeletedAt           time.Time `json:"deleted_at"`
	Role                *Role     `json:"role"`
}
