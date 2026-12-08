package models

import "uuid"

type User struct {
	ID   uuid.UUID
	Name string
}
