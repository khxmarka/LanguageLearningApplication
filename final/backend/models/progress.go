package models

import (
	"time"
)

type UserProgress struct {
	ID         int       `json:"id" db:"id"`
	UserID     int       `json:"user_id" db:"user_id"`
	CourseID   int       `json:"course_id" db:"course_id"`
	LessonID   int       `json:"lesson_id" db:"lesson_id"`
	Completed  bool      `json:"completed" db:"completed"`
	CompletedAt *time.Time `json:"completed_at" db:"completed_at"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type CourseProgress struct {
	CourseID      int    `json:"course_id"`
	TotalLessons  int    `json:"total_lessons"`
	CompletedLessons int `json:"completed_lessons"`
	Progress      float64 `json:"progress"`
}

type Enrollment struct {
	ID        int       `json:"id" db:"id"`
	UserID    int       `json:"user_id" db:"user_id"`
	CourseID  int       `json:"course_id" db:"course_id"`
	EnrolledAt time.Time `json:"enrolled_at" db:"enrolled_at"`
}

