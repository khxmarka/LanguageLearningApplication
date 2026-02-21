package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"language-learning-app/database"
	"language-learning-app/models"
)

func GetLessons(c *gin.Context) {
	courseID, err := strconv.Atoi(c.Query("course_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course_id parameter"})
		return
	}

	rows, err := database.DB.Query(`
		SELECT id, course_id, title, content, order_number, created_at, updated_at
		FROM lessons WHERE course_id = $1 ORDER BY order_number
	`, courseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch lessons"})
		return
	}
	defer rows.Close()

	var lessons []models.Lesson
	for rows.Next() {
		var lesson models.Lesson
		err := rows.Scan(&lesson.ID, &lesson.CourseID, &lesson.Title, &lesson.Content, &lesson.OrderNumber, &lesson.CreatedAt, &lesson.UpdatedAt)
		if err != nil {
			continue
		}
		lessons = append(lessons, lesson)
	}

	c.JSON(http.StatusOK, lessons)
}

func GetLesson(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid lesson ID"})
		return
	}

	var lesson models.Lesson
	err = database.DB.QueryRow(`
		SELECT id, course_id, title, content, order_number, created_at, updated_at
		FROM lessons WHERE id = $1
	`, id).Scan(&lesson.ID, &lesson.CourseID, &lesson.Title, &lesson.Content, &lesson.OrderNumber, &lesson.CreatedAt, &lesson.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch lesson"})
		}
		return
	}

	c.JSON(http.StatusOK, lesson)
}

func CreateLesson(c *gin.Context) {
	var input models.LessonCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify course exists
	var courseExists bool
	err := database.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM courses WHERE id = $1)", input.CourseID).Scan(&courseExists)
	if err != nil || !courseExists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Course not found"})
		return
	}

	var lessonID int
	err = database.DB.QueryRow(`
		INSERT INTO lessons (course_id, title, content, order_number)
		VALUES ($1, $2, $3, $4) RETURNING id
	`, input.CourseID, input.Title, input.Content, input.OrderNumber).Scan(&lessonID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create lesson"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Lesson created successfully", "lesson_id": lessonID})
}

func UpdateLesson(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid lesson ID"})
		return
	}

	var input models.LessonUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Build update query dynamically
	query := "UPDATE lessons SET updated_at = CURRENT_TIMESTAMP"
	args := []interface{}{}
	argPos := 1

	if input.Title != "" {
		query += ", title = $" + strconv.Itoa(argPos)
		args = append(args, input.Title)
		argPos++
	}
	if input.Content != "" {
		query += ", content = $" + strconv.Itoa(argPos)
		args = append(args, input.Content)
		argPos++
	}
	if input.OrderNumber > 0 {
		query += ", order_number = $" + strconv.Itoa(argPos)
		args = append(args, input.OrderNumber)
		argPos++
	}

	query += " WHERE id = $" + strconv.Itoa(argPos)
	args = append(args, id)

	result, err := database.DB.Exec(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update lesson"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Lesson updated successfully"})
}

func DeleteLesson(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid lesson ID"})
		return
	}

	result, err := database.DB.Exec("DELETE FROM lessons WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete lesson"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Lesson deleted successfully"})
}

