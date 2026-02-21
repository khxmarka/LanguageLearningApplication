package models

import (
	"time"
)

type Lesson struct {
	ID          int       `json:"id" db:"id"`
	CourseID    int       `json:"course_id" db:"course_id"`
	Title       string    `json:"title" db:"title"`
	Content     string    `json:"content" db:"content"`
	OrderNumber int       `json:"order_number" db:"order_number"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type LessonCreate struct {
	CourseID    int    `json:"course_id" binding:"required"`
	Title       string `json:"title" binding:"required,min=3,max=200"`
	Content     string `json:"content" binding:"required,min=10"`
	OrderNumber int    `json:"order_number" binding:"required,min=1"`
}

type LessonUpdate struct {
	Title       string `json:"title" binding:"omitempty,min=3,max=200"`
	Content     string `json:"content" binding:"omitempty,min=10"`
	OrderNumber int    `json:"order_number" binding:"omitempty,min=1"`
}

