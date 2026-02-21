package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"language-learning-app/database"
	"language-learning-app/models"
)

func GetCourses(c *gin.Context) {
	rows, err := database.DB.Query(`
		SELECT c.id, c.title, c.description, c.language, c.level, c.created_by, c.created_at, c.updated_at
		FROM courses c
		ORDER BY c.created_at DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch courses"})
		return
	}
	defer rows.Close()

	var courses []models.Course
	for rows.Next() {
		var course models.Course
		err := rows.Scan(&course.ID, &course.Title, &course.Description, &course.Language, &course.Level, &course.CreatedBy, &course.CreatedAt, &course.UpdatedAt)
		if err != nil {
			continue
		}
		courses = append(courses, course)
	}

	c.JSON(http.StatusOK, courses)
}

func GetCourse(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	var course models.Course
	err = database.DB.QueryRow(`
		SELECT id, title, description, language, level, created_by, created_at, updated_at
		FROM courses WHERE id = $1
	`, id).Scan(&course.ID, &course.Title, &course.Description, &course.Language, &course.Level, &course.CreatedBy, &course.CreatedAt, &course.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch course"})
		}
		return
	}

	// Get lessons
	lessonRows, err := database.DB.Query(`
		SELECT id, course_id, title, content, order_number, created_at, updated_at
		FROM lessons WHERE course_id = $1 ORDER BY order_number
	`, id)
	if err == nil {
		defer lessonRows.Close()
		for lessonRows.Next() {
			var lesson models.Lesson
			lessonRows.Scan(&lesson.ID, &lesson.CourseID, &lesson.Title, &lesson.Content, &lesson.OrderNumber, &lesson.CreatedAt, &lesson.UpdatedAt)
			course.Lessons = append(course.Lessons, lesson)
		}
	}

	c.JSON(http.StatusOK, course)
}

func CreateCourse(c *gin.Context) {
	var input models.CourseCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")

	var courseID int
	err := database.DB.QueryRow(`
		INSERT INTO courses (title, description, language, level, created_by)
		VALUES ($1, $2, $3, $4, $5) RETURNING id
	`, input.Title, input.Description, input.Language, input.Level, userID).Scan(&courseID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create course"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Course created successfully", "course_id": courseID})
}

func UpdateCourse(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	var input models.CourseUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Build update query dynamically
	query := "UPDATE courses SET updated_at = CURRENT_TIMESTAMP"
	args := []interface{}{}
	argPos := 1

	if input.Title != "" {
		query += ", title = $" + strconv.Itoa(argPos)
		args = append(args, input.Title)
		argPos++
	}
	if input.Description != "" {
		query += ", description = $" + strconv.Itoa(argPos)
		args = append(args, input.Description)
		argPos++
	}
	if input.Language != "" {
		query += ", language = $" + strconv.Itoa(argPos)
		args = append(args, input.Language)
		argPos++
	}
	if input.Level != "" {
		query += ", level = $" + strconv.Itoa(argPos)
		args = append(args, input.Level)
		argPos++
	}

	query += " WHERE id = $" + strconv.Itoa(argPos)
	args = append(args, id)

	result, err := database.DB.Exec(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update course"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Course updated successfully"})
}

func DeleteCourse(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	result, err := database.DB.Exec("DELETE FROM courses WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete course"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Course deleted successfully"})
}

