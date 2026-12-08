package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"golf-maintenance/backend/internal/db"
	"golf-maintenance/backend/internal/models"
)

const (
	assignmentDateLayout = "2006-01-02"
	maxAssignmentDays    = 62
)

// The tables for one kind of assignment. The names are fixed in the code and never come from a
// request.
type assignmentTables struct {
	parentColumn string
	standing     string
	changes      string
	changePeople string
}

var dutyAssignmentTables = assignmentTables{"duty_id", "duty_standing", "duty_day_overrides", "duty_day_override_people"}
var holeAssignmentTables = assignmentTables{"hole_id", "hole_standing", "hole_day_overrides", "hole_day_override_people"}

// GetAssignments sends who is on each duty and each hole for a range of days, with one-day changes
// already applied: a day's change replaces the standing people, and a change with nobody on it
// means "Not assigned". Without start and end it sends only the club's today, which is worked out
// from its timezone since the database runs in UTC. Every hole is sent, and so is every duty
// people can be assigned to. It is work information, so staff must be clocked in.
func GetAssignments(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	serverError := func(what string, err error) {
		log.Printf("error %s: %v", what, err)
		http.Error(w, "could not fetch assignments", http.StatusInternalServerError)
	}

	var courseID, clubDate string
	err := db.Pool.QueryRow(
		r.Context(),
		`SELECT id, (now() AT TIME ZONE timezone)::date::text FROM courses LIMIT 1`,
	).Scan(&courseID, &clubDate)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "course not found", http.StatusNotFound)
		return
	}
	if err != nil {
		serverError("finding the course", err)
		return
	}

	dates, message := assignmentDates(r.URL.Query().Get("start"), r.URL.Query().Get("end"), clubDate)
	if message != "" {
		http.Error(w, message, http.StatusBadRequest)
		return
	}

	duties, err := loadAssignableDuties(r.Context())
	if err != nil {
		serverError("fetching duties", err)
		return
	}
	holes, err := loadCourseHoles(r.Context(), courseID)
	if err != nil {
		serverError("fetching holes", err)
		return
	}

	dutyStanding, err := loadStandingPeople(r.Context(), dutyAssignmentTables)
	if err != nil {
		serverError("fetching standing duty assignments", err)
		return
	}
	dutyChanges, err := loadChanges(r.Context(), dutyAssignmentTables, dates[0], dates[len(dates)-1])
	if err != nil {
		serverError("fetching duty changes", err)
		return
	}
	holeStanding, err := loadStandingPeople(r.Context(), holeAssignmentTables)
	if err != nil {
		serverError("fetching standing hole assignments", err)
		return
	}
	holeChanges, err := loadChanges(r.Context(), holeAssignmentTables, dates[0], dates[len(dates)-1])
	if err != nil {
		serverError("fetching hole changes", err)
		return
	}

	for index := range duties {
		standing := standingOf(dutyStanding, duties[index].DutyID)
		duties[index].Standing = standing
		duties[index].Days = buildAssignmentDays(dates, standing, dutyChanges[duties[index].DutyID])
	}
	for index := range holes {
		standing := standingOf(holeStanding, holes[index].HoleID)
		holes[index].Standing = standing
		holes[index].Days = buildAssignmentDays(dates, standing, holeChanges[holes[index].HoleID])
	}

	json.NewEncoder(w).Encode(models.Assignments{Date: clubDate, Duties: duties, Holes: holes})
}

// The days asked for, as YYYY-MM-DD strings, or a message saying what is wrong with the request.
// Without either date it is the club's today.
func assignmentDates(startText, endText, clubDate string) ([]string, string) {
	if startText == "" && endText == "" {
		return []string{clubDate}, ""
	}
	if startText == "" || endText == "" {
		return nil, "start and end must be given together"
	}

	start, err := time.Parse(assignmentDateLayout, startText)
	if err != nil {
		return nil, "start must be a date like 2026-12-08"
	}
	end, err := time.Parse(assignmentDateLayout, endText)
	if err != nil {
		return nil, "end must be a date like 2026-12-08"
	}
	if end.Before(start) {
		return nil, "end must not be before start"
	}
	if int(end.Sub(start).Hours()/24)+1 > maxAssignmentDays {
		return nil, fmt.Sprintf("the range can be at most %d days", maxAssignmentDays)
	}

	dates := []string{}
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		dates = append(dates, day.Format(assignmentDateLayout))
	}
	return dates, ""
}

// The duties that people can be assigned to, in their order
func loadAssignableDuties(ctx context.Context) ([]models.DutyAssignments, error) {
	rows, err := db.Pool.Query(ctx, `SELECT id, code, name FROM duties WHERE assignable ORDER BY position, code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	duties := []models.DutyAssignments{}
	for rows.Next() {
		var duty models.DutyAssignments
		if err := rows.Scan(&duty.DutyID, &duty.Code, &duty.Name); err != nil {
			return nil, err
		}
		duties = append(duties, duty)
	}
	return duties, rows.Err()
}

// Every hole of the course, in the order the course page shows them
func loadCourseHoles(ctx context.Context, courseID string) ([]models.HoleAssignments, error) {
	rows, err := db.Pool.Query(
		ctx,
		`SELECT h.id
		 FROM holes h
		 JOIN layouts l ON l.id = h.layout_id
		 WHERE l.course_id = $1
		 ORDER BY l.position, h.hole_number`,
		courseID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	holes := []models.HoleAssignments{}
	for rows.Next() {
		var hole models.HoleAssignments
		if err := rows.Scan(&hole.HoleID); err != nil {
			return nil, err
		}
		holes = append(holes, hole)
	}
	return holes, rows.Err()
}

// The standing people for each duty or hole, in name order
func loadStandingPeople(ctx context.Context, tables assignmentTables) (map[string][]models.AssignedPerson, error) {
	rows, err := db.Pool.Query(
		ctx,
		fmt.Sprintf(
			`SELECT standing.%s, users.id, users.full_name
			 FROM %s standing
			 JOIN users ON users.id = standing.user_id
			 ORDER BY users.full_name, users.id`,
			tables.parentColumn, tables.standing,
		),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	standing := map[string][]models.AssignedPerson{}
	for rows.Next() {
		var parentID string
		var person models.AssignedPerson
		if err := rows.Scan(&parentID, &person.ID, &person.Name); err != nil {
			return nil, err
		}
		standing[parentID] = append(standing[parentID], person)
	}
	return standing, rows.Err()
}

// The one-day changes between two dates, by duty or hole and then by day. A change with nobody on
// it is kept, as an empty list, since that is how a day is set to "Not assigned".
func loadChanges(ctx context.Context, tables assignmentTables, firstDate, lastDate string) (map[string]map[string][]models.AssignedPerson, error) {
	rows, err := db.Pool.Query(
		ctx,
		fmt.Sprintf(
			`SELECT changes.%s, changes.assign_date::text, users.id, users.full_name
			 FROM %s changes
			 LEFT JOIN %s change_people ON change_people.override_id = changes.id
			 LEFT JOIN users ON users.id = change_people.user_id
			 WHERE changes.assign_date BETWEEN $1::date AND $2::date
			 ORDER BY changes.assign_date, users.full_name, users.id`,
			tables.parentColumn, tables.changes, tables.changePeople,
		),
		firstDate, lastDate,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	changes := map[string]map[string][]models.AssignedPerson{}
	for rows.Next() {
		var parentID, day string
		var userID, userName *string
		if err := rows.Scan(&parentID, &day, &userID, &userName); err != nil {
			return nil, err
		}

		if changes[parentID] == nil {
			changes[parentID] = map[string][]models.AssignedPerson{}
		}
		people, seen := changes[parentID][day]
		if !seen {
			people = []models.AssignedPerson{}
		}
		if userID != nil {
			people = append(people, models.AssignedPerson{ID: *userID, Name: *userName})
		}
		changes[parentID][day] = people
	}
	return changes, rows.Err()
}

func standingOf(standing map[string][]models.AssignedPerson, parentID string) []models.AssignedPerson {
	people := standing[parentID]
	if people == nil {
		return []models.AssignedPerson{}
	}
	return people
}

// A day's change replaces the standing people, even when the change has nobody on it
func buildAssignmentDays(dates []string, standing []models.AssignedPerson, changes map[string][]models.AssignedPerson) []models.AssignmentDay {
	days := make([]models.AssignmentDay, 0, len(dates))
	for _, date := range dates {
		if people, changed := changes[date]; changed {
			days = append(days, models.AssignmentDay{Date: date, Changed: true, People: people})
			continue
		}
		days = append(days, models.AssignmentDay{Date: date, Changed: false, People: standing})
	}
	return days
}
