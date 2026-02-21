package models

import (
	"time"
)

type Course struct {
	ID          int       `json:"id" db:"id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	Language    string    `json:"language" db:"language"`
	Level       string    `json:"level" db:"level"`
	CreatedBy   *int      `json:"created_by" db:"created_by"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	Lessons     []Lesson  `json:"lessons,omitempty"`
}

type CourseCreate struct {
	Title       string `json:"title" binding:"required,min=3,max=200"`
	Description string `json:"description" binding:"max=1000"`
	Language    string `json:"language" binding:"required,min=2,max=50"`
	Level       string `json:"level" binding:"required,oneof=beginner intermediate advanced"`
}

type CourseUpdate struct {
	Title       string `json:"title" binding:"omitempty,min=3,max=200"`
	Description string `json:"description" binding:"omitempty,max=1000"`
	Language    string `json:"language" binding:"omitempty,min=2,max=50"`
	Level       string `json:"level" binding:"omitempty,oneof=beginner intermediate advanced"`
}

