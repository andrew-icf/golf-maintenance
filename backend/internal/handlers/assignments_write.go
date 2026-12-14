package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"golf-maintenance/backend/internal/db"
)

const (
	maxAssignmentEntries   = 500
	maxAssignmentDaysAhead = 14
	assignmentKindDuty     = "duty"
	assignmentKindHole     = "hole"
)

// The job title each kind of assignment takes: operators hold duties, and greenskeepers are
// assigned to holes
var assignmentJobTitles = map[string]string{
	assignmentKindDuty: "operator",
	assignmentKindHole: "greenskeeper",
}

var assignmentTablesByKind = map[string]assignmentTables{
	assignmentKindDuty: dutyAssignmentTables,
	assignmentKindHole: holeAssignmentTables,
}

// One change to who is on a duty or a hole. Without a date it sets the standing people. With a date
// it sets that day's change, where an empty list means "Not assigned", or with use_standing it takes
// the day's change away so the day goes back to the standing people.
type assignmentEntry struct {
	Kind        string    `json:"kind"`
	ID          string    `json:"id"`
	Date        *string   `json:"date"`
	UserIDs     *[]string `json:"user_ids"`
	UseStanding bool      `json:"use_standing"`
}

// SetAssignments applies a list of changes to who is on each duty and hole, all or nothing. Only the
// superintendent and the assistant superintendent reach it (the route says so). Days before the
// club's today cannot be changed, and neither can days more than two weeks ahead. The club's day is
// worked out from its timezone, since the database runs in UTC.
func SetAssignments(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Entries []assignmentEntry `json:"entries"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if len(body.Entries) == 0 {
		http.Error(w, "entries needs at least one entry", http.StatusBadRequest)
		return
	}
	if len(body.Entries) > maxAssignmentEntries {
		http.Error(w, fmt.Sprintf("entries can have at most %d entries", maxAssignmentEntries), http.StatusBadRequest)
		return
	}
	if message := checkAssignmentEntries(body.Entries); message != "" {
		http.Error(w, message, http.StatusBadRequest)
		return
	}

	var clubDate string
	err := db.Pool.QueryRow(
		r.Context(),
		`SELECT (now() AT TIME ZONE timezone)::date::text FROM courses LIMIT 1`,
	).Scan(&clubDate)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "course not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("error finding the course: %v", err)
		http.Error(w, "could not save the assignments", http.StatusInternalServerError)
		return
	}
	today, err := time.Parse(assignmentDateLayout, clubDate)
	if err != nil {
		log.Printf("error reading the club's date %q: %v", clubDate, err)
		http.Error(w, "could not save the assignments", http.StatusInternalServerError)
		return
	}
	if message := checkAssignmentDates(body.Entries, today); message != "" {
		http.Error(w, message, http.StatusBadRequest)
		return
	}

	status, message, err := checkAssignmentTargets(r.Context(), body.Entries)
	if err != nil {
		log.Printf("error checking the assignments: %v", err)
		http.Error(w, "could not save the assignments", http.StatusInternalServerError)
		return
	}
	if message != "" {
		http.Error(w, message, status)
		return
	}

	if err := applyAssignmentEntries(r.Context(), body.Entries); err != nil {
		log.Printf("error saving the assignments: %v", err)
		http.Error(w, "could not save the assignments", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func entryLabel(index int) string {
	return fmt.Sprintf("entry %d", index+1)
}

// Checks what can be checked without the database, and tidies the lists of people so each person
// is in a list once. It returns what is wrong, or nothing.
func checkAssignmentEntries(entries []assignmentEntry) string {
	listed := map[string]bool{}

	for index := range entries {
		entry := &entries[index]
		label := entryLabel(index)

		if _, known := assignmentTablesByKind[entry.Kind]; !known {
			return label + ": kind must be duty or hole"
		}
		entry.ID = strings.ToLower(entry.ID)
		if !isValidID(entry.ID) {
			return label + ": invalid id"
		}

		day := "standing"
		if entry.Date != nil {
			if _, err := time.Parse(assignmentDateLayout, *entry.Date); err != nil {
				return label + ": date must be a date like 2026-12-08, or null"
			}
			day = *entry.Date
		}

		if entry.UseStanding {
			if entry.Date == nil {
				return label + ": use_standing needs a date"
			}
			if entry.UserIDs != nil {
				return label + ": use_standing cannot be given with user_ids"
			}
		} else {
			if entry.UserIDs == nil {
				return label + ": user_ids is required"
			}
			people := []string{}
			already := map[string]bool{}
			for _, personID := range *entry.UserIDs {
				personID = strings.ToLower(personID)
				if !isValidID(personID) {
					return label + ": invalid person id"
				}
				if !already[personID] {
					already[personID] = true
					people = append(people, personID)
				}
			}
			entry.UserIDs = &people
		}

		key := entry.Kind + "|" + entry.ID + "|" + day
		if listed[key] {
			return label + ": the same duty or hole and day is listed more than once"
		}
		listed[key] = true
	}
	return ""
}

// Past days are locked, and a change can be made up to two weeks ahead. The standing people have no
// date and are always allowed.
func checkAssignmentDates(entries []assignmentEntry, today time.Time) string {
	for index, entry := range entries {
		if entry.Date == nil {
			continue
		}
		date, err := time.Parse(assignmentDateLayout, *entry.Date)
		if err != nil {
			return entryLabel(index) + ": date must be a date like 2026-12-08, or null"
		}
		daysAhead := int(date.Sub(today).Hours() / 24)
		if daysAhead < 0 {
			return entryLabel(index) + ": past days cannot be changed"
		}
		if daysAhead > maxAssignmentDaysAhead {
			return fmt.Sprintf("%s: a day can be changed at most %d days ahead", entryLabel(index), maxAssignmentDaysAhead)
		}
	}
	return ""
}

// Checks against the database that every duty, hole, and person exists, that nobody can be assigned
// to a duty that is not assignable, and that each person's job title fits: operators on duties and
// greenskeepers on holes. It returns the status and message to send, or an error for the server's log.
func checkAssignmentTargets(ctx context.Context, entries []assignmentEntry) (int, string, error) {
	checked := map[string]bool{}
	for index, entry := range entries {
		key := entry.Kind + "|" + entry.ID
		if checked[key] {
			continue
		}
		checked[key] = true

		if entry.Kind == assignmentKindDuty {
			var assignable bool
			err := db.Pool.QueryRow(ctx, `SELECT assignable FROM duties WHERE id = $1`, entry.ID).Scan(&assignable)
			if errors.Is(err, pgx.ErrNoRows) {
				return http.StatusNotFound, entryLabel(index) + ": duty not found", nil
			}
			if err != nil {
				return 0, "", err
			}
			if !assignable {
				return http.StatusBadRequest, entryLabel(index) + ": nobody can be assigned to that duty", nil
			}
			continue
		}

		var exists bool
		err := db.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM holes WHERE id = $1)`, entry.ID).Scan(&exists)
		if err != nil {
			return 0, "", err
		}
		if !exists {
			return http.StatusNotFound, entryLabel(index) + ": hole not found", nil
		}
	}

	wanted := []string{}
	listed := map[string]bool{}
	for _, entry := range entries {
		if entry.UserIDs == nil {
			continue
		}
		for _, personID := range *entry.UserIDs {
			if !listed[personID] {
				listed[personID] = true
				wanted = append(wanted, personID)
			}
		}
	}
	if len(wanted) == 0 {
		return 0, "", nil
	}

	rows, err := db.Pool.Query(
		ctx,
		`SELECT id::text, COALESCE(job_title::text, '') FROM users WHERE id::text = ANY($1::text[])`,
		wanted,
	)
	if err != nil {
		return 0, "", err
	}
	defer rows.Close()

	jobTitleByPerson := map[string]string{}
	for rows.Next() {
		var personID, jobTitle string
		if err := rows.Scan(&personID, &jobTitle); err != nil {
			return 0, "", err
		}
		jobTitleByPerson[personID] = jobTitle
	}
	if err := rows.Err(); err != nil {
		return 0, "", err
	}

	for index, entry := range entries {
		if entry.UserIDs == nil {
			continue
		}
		for _, personID := range *entry.UserIDs {
			jobTitle, found := jobTitleByPerson[personID]
			if !found {
				return http.StatusNotFound, entryLabel(index) + ": person not found", nil
			}
			if required := assignmentJobTitles[entry.Kind]; jobTitle != required {
				return http.StatusBadRequest, fmt.Sprintf("%s: only %ss can be assigned to a %s", entryLabel(index), required, entry.Kind), nil
			}
		}
	}
	return 0, "", nil
}

// Saves every entry in one transaction, so a failure leaves nothing changed
func applyAssignmentEntries(ctx context.Context, entries []assignmentEntry) error {
	transaction, err := db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer transaction.Rollback(ctx)

	for _, entry := range entries {
		if err := applyAssignmentEntry(ctx, transaction, entry); err != nil {
			return err
		}
	}
	return transaction.Commit(ctx)
}

func applyAssignmentEntry(ctx context.Context, transaction pgx.Tx, entry assignmentEntry) error {
	tables := assignmentTablesByKind[entry.Kind]

	if entry.Date == nil {
		_, err := transaction.Exec(
			ctx,
			fmt.Sprintf(`DELETE FROM %s WHERE %s = $1`, tables.standing, tables.parentColumn),
			entry.ID,
		)
		if err != nil {
			return err
		}
		for _, personID := range *entry.UserIDs {
			_, err := transaction.Exec(
				ctx,
				fmt.Sprintf(`INSERT INTO %s (%s, user_id) VALUES ($1, $2)`, tables.standing, tables.parentColumn),
				entry.ID, personID,
			)
			if err != nil {
				return err
			}
		}
		return nil
	}

	// Deleting the old change takes its people with it
	_, err := transaction.Exec(
		ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE assign_date = $1::date AND %s = $2`, tables.changes, tables.parentColumn),
		*entry.Date, entry.ID,
	)
	if err != nil {
		return err
	}
	if entry.UseStanding {
		return nil
	}

	var changeID string
	err = transaction.QueryRow(
		ctx,
		fmt.Sprintf(`INSERT INTO %s (assign_date, %s) VALUES ($1::date, $2) RETURNING id`, tables.changes, tables.parentColumn),
		*entry.Date, entry.ID,
	).Scan(&changeID)
	if err != nil {
		return err
	}
	for _, personID := range *entry.UserIDs {
		_, err := transaction.Exec(
			ctx,
			fmt.Sprintf(`INSERT INTO %s (override_id, user_id) VALUES ($1, $2)`, tables.changePeople),
			changeID, personID,
		)
		if err != nil {
			return err
		}
	}
	return nil
}
