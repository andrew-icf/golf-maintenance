package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"golf-maintenance/backend/internal/auth"
	"golf-maintenance/backend/internal/db"
	"golf-maintenance/backend/internal/models"
)

// What a request to change a course task mark is about, once it has been checked
type courseTaskTarget struct {
	userID   string
	taskID   string
	clubDate string
}

// checkCourseTaskTarget finds the task a request names and says whether this person may change its
// mark. When it cannot, it has already told the person why and the caller stops. The order is the
// same as for hole tasks: a bad id is a 400, a task that is not there is a 404, and only then is the
// person's own right to check it looked at.
func checkCourseTaskTarget(w http.ResponseWriter, r *http.Request) (courseTaskTarget, bool) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "not authenticated", http.StatusUnauthorized)
		return courseTaskTarget{}, false
	}

	taskID := chi.URLParam(r, "taskId")
	if !isValidID(taskID) {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return courseTaskTarget{}, false
	}

	// The task's own club decides what day it is
	var clubDate string
	var allowedJobTitles []string
	err := db.Pool.QueryRow(
		r.Context(),
		`SELECT (now() AT TIME ZONE courses.timezone)::date::text, course_tasks.allowed_job_titles::text[]
		 FROM course_tasks
		 JOIN courses ON courses.id = course_tasks.course_id
		 WHERE course_tasks.id = $1`,
		taskID,
	).Scan(&clubDate, &allowedJobTitles)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "task not found", http.StatusNotFound)
		return courseTaskTarget{}, false
	}
	if err != nil {
		log.Printf("error finding the course task: %v", err)
		http.Error(w, "could not check the task", http.StatusInternalServerError)
		return courseTaskTarget{}, false
	}

	var role, jobTitle string
	err = db.Pool.QueryRow(
		r.Context(),
		`SELECT role, COALESCE(job_title::text, '') FROM users WHERE id = $1`,
		userID,
	).Scan(&role, &jobTitle)
	if err != nil {
		log.Printf("error finding the person: %v", err)
		http.Error(w, "could not check the task", http.StatusInternalServerError)
		return courseTaskTarget{}, false
	}

	// This message must never be the clock-in one, since the page brings up the clock-in screen
	// when it sees that
	if !canCheckTask(role, jobTitle, allowedJobTitles) {
		http.Error(w, "you are not allowed to check this task", http.StatusForbidden)
		return courseTaskTarget{}, false
	}

	return courseTaskTarget{userID: userID, taskID: taskID, clubDate: clubDate}, true
}

// SetCourseTaskMark checks a course task off or sets it aside for the club's day, with the same
// rules as a hole task: the first person to mark it stays on record, the same status again changes
// nothing, and the other status is refused until someone undoes the mark. The day is never taken
// from the request, so nothing can be marked for another day.
func SetCourseTaskMark(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if body.Status != markStatusDone && body.Status != markStatusNotToday {
		http.Error(w, "status must be done or not_today", http.StatusBadRequest)
		return
	}

	target, ok := checkCourseTaskTarget(w, r)
	if !ok {
		return
	}

	// When the task is already marked, the update changes nothing and sends back the mark that is
	// there, so the person is told who has it
	var mark models.CourseTaskMark
	err := db.Pool.QueryRow(
		r.Context(),
		`INSERT INTO course_task_marks (mark_date, course_task_id, status, user_id)
		 VALUES ($1::text::date, $2, $3::text::task_mark_status, $4)
		 ON CONFLICT (mark_date, course_task_id)
		 DO UPDATE SET status = course_task_marks.status
		 RETURNING course_task_id, status::text, user_id,
		           (SELECT users.full_name FROM users WHERE users.id = course_task_marks.user_id), marked_at`,
		target.clubDate, target.taskID, body.Status, target.userID,
	).Scan(&mark.TaskID, &mark.Status, &mark.UserID, &mark.UserName, &mark.MarkedAt)
	if err != nil {
		log.Printf("error setting the course task mark: %v", err)
		http.Error(w, "could not save the mark", http.StatusInternalServerError)
		return
	}

	if mark.Status != body.Status {
		http.Error(w, markConflictMessage, http.StatusConflict)
		return
	}

	json.NewEncoder(w).Encode(mark)
}

// ClearCourseTaskMark undoes a mark for the club's day. Anyone who may check the task may undo it,
// whoever made the mark. Undoing a task nobody marked is not an error, since the page may be a moment
// behind.
func ClearCourseTaskMark(w http.ResponseWriter, r *http.Request) {
	target, ok := checkCourseTaskTarget(w, r)
	if !ok {
		return
	}

	_, err := db.Pool.Exec(
		r.Context(),
		`DELETE FROM course_task_marks
		 WHERE mark_date = $1::text::date AND course_task_id = $2`,
		target.clubDate, target.taskID,
	)
	if err != nil {
		log.Printf("error clearing the course task mark: %v", err)
		http.Error(w, "could not undo the mark", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
