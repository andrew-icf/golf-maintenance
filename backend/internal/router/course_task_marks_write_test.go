package router_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golf-maintenance/backend/internal/auth"
	"golf-maintenance/backend/internal/testutil"
)

// What a person is told when their job title is not on the task's list
const courseTaskRefusalText = "you are not allowed to check this task"

// Job titles on the default list, and some that are not
var (
	courseTaskAllowedTitles = []string{"landscaper", "greenskeeper"}
	courseTaskRefusedTitles = []string{"operator", "mechanic", "office_admin"}
)

type courseMarkScenario struct {
	signedIn // a clocked-in landscaper
	taskID   string
}

// Actions
func setUpCourseMarkScenario(t *testing.T) courseMarkScenario {
	t.Helper()
	staff := setUpClockedInStaff(t)
	setJobTitle(t, staff.id, "landscaper")
	courseID := insertCourse(t, "Course A")
	taskID := mustAddCourseTask(t, courseID, "mowing", "Mowing", courseTaskAllowedTitles, 1)
	return courseMarkScenario{signedIn: staff, taskID: taskID}
}

// Someone else on the clock, sharing the scenario's router
func newCourseCrew(t *testing.T, base signedIn, email, jobTitle string) signedIn {
	t.Helper()
	person := newPerson(t, email, "staff")
	setJobTitle(t, person.id, jobTitle)
	testutil.ClockIn(t, person.id)
	return signedIn{testPerson: person, handler: base.handler}
}

func putCourseTaskMark(person signedIn, taskID, status string) *httptest.ResponseRecorder {
	body := fmt.Sprintf(`{"status":%q}`, status)
	return sendRequest(person.handler, http.MethodPut, "/api/course-task-marks/"+taskID, body, person.cookie)
}

func deleteCourseTaskMark(person signedIn, taskID string) *httptest.ResponseRecorder {
	return sendRequest(person.handler, http.MethodDelete, "/api/course-task-marks/"+taskID, "", person.cookie)
}

func countCourseTaskMarks(t *testing.T) int {
	t.Helper()
	return countRows(t, `SELECT COUNT(*) FROM course_task_marks`)
}

func expectCourseTaskRefusal(t *testing.T, label string, recorder *httptest.ResponseRecorder) {
	t.Helper()
	body := strings.TrimSpace(recorder.Body.String())
	if recorder.Code != http.StatusForbidden || body != courseTaskRefusalText {
		t.Errorf("%s: expected 403 %q, got %d %q", label, courseTaskRefusalText, recorder.Code, body)
	}
	// The page brings up the clock-in screen when it sees that message, so it must never be this one
	if strings.Contains(body, auth.ClockInRequiredMessage) {
		t.Errorf("%s: a refusal must not use the clock-in message, got %q", label, body)
	}
}

// ---- Setting a mark ----

func TestCourseTaskMarksWrite_ALandscaperChecksATaskOff(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)

	recorder := putCourseTaskMark(scenario.signedIn, scenario.taskID, "done")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	body := decodeJSONObject(t, recorder.Body.Bytes())
	if body["task_id"] != scenario.taskID || body["status"] != "done" || body["user_id"] != scenario.id {
		t.Errorf("the answer does not say what was marked and by whom: %v", body)
	}
}

func TestCourseTaskMarksWrite_ATaskCanBeSetAside(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)

	recorder := putCourseTaskMark(scenario.signedIn, scenario.taskID, "not_today")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if status := decodeJSONObject(t, recorder.Body.Bytes())["status"]; status != "not_today" {
		t.Errorf("expected not_today, got %v", status)
	}
}

func TestCourseTaskMarksWrite_TheMarkIsForTheClubsDay(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)

	putCourseTaskMark(scenario.signedIn, scenario.taskID, "done")

	count := countRows(t,
		`SELECT COUNT(*) FROM course_task_marks WHERE mark_date = $1::text::date AND user_id = $2`,
		clubDate(t, 0), scenario.id,
	)
	if count != 1 {
		t.Errorf("expected one mark on the club's day by this person, found %d", count)
	}
}

func TestCourseTaskMarksWrite_ADayInTheRequestIsIgnored(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)

	recorder := sendRequest(scenario.handler, http.MethodPut, "/api/course-task-marks/"+scenario.taskID,
		`{"status":"done","date":"2020-01-01","mark_date":"2020-01-01"}`, scenario.cookie)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	if count := countRows(t, `SELECT COUNT(*) FROM course_task_marks WHERE mark_date = $1::text::date`, clubDate(t, 0)); count != 1 {
		t.Errorf("expected the mark to be on the club's day, found %d marks there", count)
	}
}

func TestCourseTaskMarksWrite_OtherDaysAreLeftAlone(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)
	mustAddCourseTaskMark(t, clubDate(t, -1), scenario.taskID, "done", scenario.id)

	putCourseTaskMark(scenario.signedIn, scenario.taskID, "not_today")

	if count := countCourseTaskMarks(t); count != 2 {
		t.Errorf("expected yesterday's mark to stay beside today's, found %d marks", count)
	}
}

func TestCourseTaskMarksWrite_AdminsMayCheckWithoutBeingClockedIn(t *testing.T) {
	admin := setUpAdmin(t)
	courseID := insertCourse(t, "Course A")
	taskID := mustAddCourseTask(t, courseID, "mowing", "Mowing", courseTaskAllowedTitles, 1)

	recorder := putCourseTaskMark(admin, taskID, "done")

	if recorder.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
}

// ---- Who may check ----

func TestCourseTaskMarksWrite_JobTitlesOnTheListMayCheck(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)

	for index, jobTitle := range courseTaskAllowedTitles {
		email := fmt.Sprintf("allowed%d@example.com", index)
		person := newCourseCrew(t, scenario.signedIn, email, jobTitle)
		if recorder := putCourseTaskMark(person, scenario.taskID, "done"); recorder.Code != http.StatusOK {
			t.Errorf("%s: expected 200, got %d", jobTitle, recorder.Code)
		}
	}
}

func TestCourseTaskMarksWrite_OtherJobTitlesAreRefused(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)

	for index, jobTitle := range courseTaskRefusedTitles {
		email := fmt.Sprintf("refused%d@example.com", index)
		person := newCourseCrew(t, scenario.signedIn, email, jobTitle)
		expectCourseTaskRefusal(t, jobTitle, putCourseTaskMark(person, scenario.taskID, "done"))
	}
	if count := countCourseTaskMarks(t); count != 0 {
		t.Errorf("expected nothing to be saved, found %d marks", count)
	}
}

func TestCourseTaskMarksWrite_ARefusedPersonCannotUndoEither(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)
	putCourseTaskMark(scenario.signedIn, scenario.taskID, "done")
	mechanic := newCourseCrew(t, scenario.signedIn, "mechanic@example.com", "mechanic")

	expectCourseTaskRefusal(t, "mechanic undoing", deleteCourseTaskMark(mechanic, scenario.taskID))

	if count := countCourseTaskMarks(t); count != 1 {
		t.Errorf("expected the mark to stay, found %d marks", count)
	}
}

// ---- First tap wins ----

func TestCourseTaskMarksWrite_TheSameStatusAgainChangesNothing(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)
	putCourseTaskMark(scenario.signedIn, scenario.taskID, "done")
	other := newCourseCrew(t, scenario.signedIn, "greenskeeper@example.com", "greenskeeper")

	recorder := putCourseTaskMark(other, scenario.taskID, "done")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	if userID := decodeJSONObject(t, recorder.Body.Bytes())["user_id"]; userID != scenario.id {
		t.Errorf("expected the first person to stay on record, got %v", userID)
	}
	if count := countCourseTaskMarks(t); count != 1 {
		t.Errorf("expected one mark, found %d", count)
	}
}

func TestCourseTaskMarksWrite_TheOtherStatusIsAConflictUntilUndone(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)
	putCourseTaskMark(scenario.signedIn, scenario.taskID, "done")
	other := newCourseCrew(t, scenario.signedIn, "greenskeeper@example.com", "greenskeeper")

	recorder := putCourseTaskMark(other, scenario.taskID, "not_today")

	if recorder.Code != http.StatusConflict || strings.TrimSpace(recorder.Body.String()) != "already marked, undo it first" {
		t.Errorf("expected 409 \"already marked, undo it first\", got %d %q", recorder.Code, recorder.Body.String())
	}
	if count := countRows(t, `SELECT COUNT(*) FROM course_task_marks WHERE status = 'done' AND user_id = $1`, scenario.id); count != 1 {
		t.Errorf("expected the first mark to stay as it was, found %d", count)
	}

	deleteCourseTaskMark(other, scenario.taskID)
	if recorder := putCourseTaskMark(other, scenario.taskID, "not_today"); recorder.Code != http.StatusOK {
		t.Errorf("expected the other status to be accepted after the undo, got %d", recorder.Code)
	}
}

// ---- Bad requests ----

func TestCourseTaskMarksWrite_ABadStatusIsABadRequest(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)

	for _, body := range []string{`{"status":"late"}`, `{"status":""}`, `{"status":"DONE"}`, `{}`, `not json`} {
		recorder := sendRequest(scenario.handler, http.MethodPut, "/api/course-task-marks/"+scenario.taskID, body, scenario.cookie)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("%q: expected 400, got %d", body, recorder.Code)
		}
	}
	if count := countCourseTaskMarks(t); count != 0 {
		t.Errorf("expected nothing to be saved, found %d marks", count)
	}
}

func TestCourseTaskMarksWrite_ABadTaskIDIsABadRequest(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)

	for _, badCase := range malformedHoleIDCases {
		if recorder := putCourseTaskMark(scenario.signedIn, badCase.id, "done"); recorder.Code != http.StatusBadRequest {
			t.Errorf("setting with %s: expected 400, got %d", badCase.name, recorder.Code)
		}
		if recorder := deleteCourseTaskMark(scenario.signedIn, badCase.id); recorder.Code != http.StatusBadRequest {
			t.Errorf("undoing with %s: expected 400, got %d", badCase.name, recorder.Code)
		}
	}
}

func TestCourseTaskMarksWrite_AnUnknownTaskIsNotFound(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)

	if recorder := putCourseTaskMark(scenario.signedIn, nonexistentID, "done"); recorder.Code != http.StatusNotFound {
		t.Errorf("setting: expected 404, got %d", recorder.Code)
	}
	if recorder := deleteCourseTaskMark(scenario.signedIn, nonexistentID); recorder.Code != http.StatusNotFound {
		t.Errorf("undoing: expected 404, got %d", recorder.Code)
	}
}

// ---- Undoing ----

func TestCourseTaskMarksWrite_AnyoneOnTheListMayUndoAMark(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)
	putCourseTaskMark(scenario.signedIn, scenario.taskID, "done")
	other := newCourseCrew(t, scenario.signedIn, "greenskeeper@example.com", "greenskeeper")

	recorder := deleteCourseTaskMark(other, scenario.taskID)

	if recorder.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", recorder.Code)
	}
	if count := countCourseTaskMarks(t); count != 0 {
		t.Errorf("expected the mark to be gone, found %d", count)
	}
}

func TestCourseTaskMarksWrite_UndoingAnUnmarkedTaskIsNotAnError(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)

	if recorder := deleteCourseTaskMark(scenario.signedIn, scenario.taskID); recorder.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", recorder.Code)
	}
}

func TestCourseTaskMarksWrite_UndoingLeavesOtherDaysAlone(t *testing.T) {
	scenario := setUpCourseMarkScenario(t)
	mustAddCourseTaskMark(t, clubDate(t, -1), scenario.taskID, "done", scenario.id)
	putCourseTaskMark(scenario.signedIn, scenario.taskID, "done")

	deleteCourseTaskMark(scenario.signedIn, scenario.taskID)

	if count := countRows(t, `SELECT COUNT(*) FROM course_task_marks WHERE mark_date = $1::text::date`, clubDate(t, -1)); count != 1 {
		t.Errorf("expected yesterday's mark to stay, found %d", count)
	}
	if count := countCourseTaskMarks(t); count != 1 {
		t.Errorf("expected only today's mark to be gone, found %d marks", count)
	}
}
