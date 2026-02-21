package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"language-learning-app/database"
	"language-learning-app/models"
)

func EnrollInCourse(c *gin.Context) {
	courseID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	userID, _ := c.Get("user_id")

	// Check if course exists
	var courseExists bool
	err = database.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM courses WHERE id = $1)", courseID).Scan(&courseExists)
	if err != nil || !courseExists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}

	// Check if already enrolled
	var existingID int
	err = database.DB.QueryRow("SELECT id FROM user_courses WHERE user_id = $1 AND course_id = $2", userID, courseID).Scan(&existingID)
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Already enrolled in this course"})
		return
	}

	// Enroll
	_, err = database.DB.Exec("INSERT INTO user_courses (user_id, course_id) VALUES ($1, $2)", userID, courseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to enroll in course"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully enrolled in course"})
}

func GetMyCourses(c *gin.Context) {
	userID, _ := c.Get("user_id")

	rows, err := database.DB.Query(`
		SELECT c.id, c.title, c.description, c.language, c.level, c.created_by, c.created_at, c.updated_at
		FROM courses c
		INNER JOIN user_courses uc ON c.id = uc.course_id
		WHERE uc.user_id = $1
		ORDER BY uc.enrolled_at DESC
	`, userID)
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

func MarkLessonComplete(c *gin.Context) {
	lessonID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid lesson ID"})
		return
	}

	userID, _ := c.Get("user_id")

	// Get course_id from lesson
	var courseID int
	err = database.DB.QueryRow("SELECT course_id FROM lessons WHERE id = $1", lessonID).Scan(&courseID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch lesson"})
		}
		return
	}

	// Check if user is enrolled
	var enrolled bool
	err = database.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM user_courses WHERE user_id = $1 AND course_id = $2)", userID, courseID).Scan(&enrolled)
	if err != nil || !enrolled {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not enrolled in this course"})
		return
	}

	// Mark as complete
	now := time.Now()
	_, err = database.DB.Exec(`
		INSERT INTO user_progress (user_id, course_id, lesson_id, completed, completed_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, lesson_id) 
		DO UPDATE SET completed = $4, completed_at = $5, updated_at = CURRENT_TIMESTAMP
	`, userID, courseID, lessonID, true, now)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update progress"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Lesson marked as complete"})
}

func GetProgress(c *gin.Context) {
	userID, _ := c.Get("user_id")
	courseID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	// Get total lessons
	var totalLessons int
	err = database.DB.QueryRow("SELECT COUNT(*) FROM lessons WHERE course_id = $1", courseID).Scan(&totalLessons)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch course data"})
		return
	}

	// Get completed lessons
	var completedLessons int
	err = database.DB.QueryRow(`
		SELECT COUNT(*) FROM user_progress 
		WHERE user_id = $1 AND course_id = $2 AND completed = true
	`, userID, courseID).Scan(&completedLessons)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch progress"})
		return
	}

	var progress float64
	if totalLessons > 0 {
		progress = float64(completedLessons) / float64(totalLessons) * 100
	}

	progressData := models.CourseProgress{
		CourseID:        courseID,
		TotalLessons:    totalLessons,
		CompletedLessons: completedLessons,
		Progress:        progress,
	}

	c.JSON(http.StatusOK, progressData)
}

func GetAllProgress(c *gin.Context) {
	userID, _ := c.Get("user_id")

	rows, err := database.DB.Query(`
		SELECT 
			c.id,
			COUNT(DISTINCT l.id) as total_lessons,
			COUNT(DISTINCT CASE WHEN up.completed = true THEN up.lesson_id END) as completed_lessons
		FROM user_courses uc
		INNER JOIN courses c ON uc.course_id = c.id
		LEFT JOIN lessons l ON c.id = l.course_id
		LEFT JOIN user_progress up ON l.id = up.lesson_id AND up.user_id = $1
		WHERE uc.user_id = $1
		GROUP BY c.id
	`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch progress"})
		return
	}
	defer rows.Close()

	var progressList []models.CourseProgress
	for rows.Next() {
		var cp models.CourseProgress
		var total, completed int
		err := rows.Scan(&cp.CourseID, &total, &completed)
		if err != nil {
			continue
		}
		cp.TotalLessons = total
		cp.CompletedLessons = completed
		if total > 0 {
			cp.Progress = float64(completed) / float64(total) * 100
		}
		progressList = append(progressList, cp)
	}

	c.JSON(http.StatusOK, progressList)
}

