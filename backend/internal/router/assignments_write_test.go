package router_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// Two operators for the duties, three greenskeepers for the holes, and the superintendent who
// makes the changes
type assignmentWriteScenario struct {
	admin   signedIn
	dutyIDs []string
	holeIDs []string
	han     testPerson
	lando   testPerson
	luke    testPerson
	rey     testPerson
	finn    testPerson
}

func setUpAssignmentWriteScenario(t *testing.T) assignmentWriteScenario {
	t.Helper()
	admin := setUpAdmin(t)
	setJobTitle(t, admin.id, "superintendent")
	courseID := insertCourse(t, "Course A")
	layoutID := insertLayout(t, courseID, "Course C", pointerTo("C"), 1, nil)

	newCrewMember := func(email, fullName, jobTitle string) testPerson {
		crewMember := newNamedPerson(t, email, "staff", fullName)
		setJobTitle(t, crewMember.id, jobTitle)
		return crewMember
	}

	return assignmentWriteScenario{
		admin: admin,
		dutyIDs: []string{
			mustAddDuty(t, "tees", "Tees", 1),
			mustAddDuty(t, "fairways", "Fairways", 2),
		},
		holeIDs: []string{
			insertHole(t, layoutID, 1, 4, nil),
			insertHole(t, layoutID, 2, 4, nil),
		},
		han:   newCrewMember("han.solo@example.com", "Han Solo", "operator"),
		lando: newCrewMember("lando.calrissian@example.com", "Lando Calrissian", "operator"),
		luke:  newCrewMember("luke.skywalker@example.com", "Luke Skywalker", "greenskeeper"),
		rey:   newCrewMember("rey.niima@example.com", "Rey Niima", "greenskeeper"),
		finn:  newCrewMember("finn.trooper@example.com", "Finn Trooper", "greenskeeper"),
	}
}

// Requests. An empty date means no date, which sets the standing people.
func entryJSON(kind, id, date string, personIDs ...string) string {
	if personIDs == nil {
		personIDs = []string{}
	}
	people, _ := json.Marshal(personIDs)
	dateJSON := "null"
	if date != "" {
		dateJSON = fmt.Sprintf("%q", date)
	}
	return fmt.Sprintf(`{"kind":%q,"id":%q,"date":%s,"user_ids":%s}`, kind, id, dateJSON, people)
}

func useStandingJSON(kind, id, date string) string {
	return fmt.Sprintf(`{"kind":%q,"id":%q,"date":%q,"use_standing":true}`, kind, id, date)
}

func assignmentsBody(entries ...string) string {
	return `{"entries":[` + strings.Join(entries, ",") + `]}`
}

func putAssignments(person signedIn, body string) *httptest.ResponseRecorder {
	return sendRequest(person.handler, http.MethodPut, "/api/assignments", body, person.cookie)
}

func mustSaveAssignments(t *testing.T, person signedIn, body string) {
	t.Helper()
	recorder := putAssignments(person, body)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", recorder.Code, recorder.Body.String())
	}
}

// What is stored, to show that a refused request changed nothing
func totalAssignmentRows(t *testing.T) int {
	t.Helper()
	total := 0
	for _, kind := range assignmentKinds(assignmentScenario{}) {
		for _, table := range []string{kind.standingTable, kind.overrideTable, kind.peopleTable} {
			total += countAllRows(t, table)
		}
	}
	return total
}

// The next few days, so a test can look at a change and the days around it
func comingDaysQuery(t *testing.T) string {
	t.Helper()
	return "?start=" + clubDate(t, 0) + "&end=" + clubDate(t, 3)
}

func assignedEntry(t *testing.T, body map[string]any, kind, id string) map[string]any {
	t.Helper()
	if kind == "duty" {
		return entryWith(t, objectsIn(t, body["duties"]), "duty_id", id)
	}
	return entryWith(t, objectsIn(t, body["holes"]), "hole_id", id)
}

// The names on a day, and whether a change decided them
func assignedDay(t *testing.T, body map[string]any, kind, id string, index int) ([]string, bool) {
	t.Helper()
	day := dayAt(t, assignedEntry(t, body, kind, id), index)
	return namesOf(t, day["people"]), day["changed"] == true
}

func TestAssignmentsWrite_SetsTheStandingPeopleAndReplacesWhatWasThere(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)
	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", scenario.han.id)))

	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", scenario.lando.id)))

	body := getAssignments(t, scenario.admin, "")
	standing := namesOf(t, assignedEntry(t, body, "duty", scenario.dutyIDs[0])["standing"])
	if !reflect.DeepEqual(standing, []string{"Lando Calrissian"}) {
		t.Errorf("expected only Lando to be standing, got %v", standing)
	}
}

func TestAssignmentsWrite_SeveralPeopleCanStandOnADuty(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)

	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", scenario.lando.id, scenario.han.id)))

	body := getAssignments(t, scenario.admin, "")
	standing := namesOf(t, assignedEntry(t, body, "duty", scenario.dutyIDs[0])["standing"])
	if !reflect.DeepEqual(standing, []string{"Han Solo", "Lando Calrissian"}) {
		t.Errorf("expected Han and Lando, got %v", standing)
	}
}

func TestAssignmentsWrite_OnePersonCanBeOnSeveralDuties(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)

	mustSaveAssignments(t, scenario.admin, assignmentsBody(
		entryJSON("duty", scenario.dutyIDs[0], "", scenario.han.id),
		entryJSON("duty", scenario.dutyIDs[1], "", scenario.han.id),
	))

	body := getAssignments(t, scenario.admin, "")
	for _, dutyID := range scenario.dutyIDs {
		if names, _ := assignedDay(t, body, "duty", dutyID, 0); !reflect.DeepEqual(names, []string{"Han Solo"}) {
			t.Errorf("expected Han on every duty, got %v", names)
		}
	}
}

func TestAssignmentsWrite_AnEmptyListClearsTheStandingPeople(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)
	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", scenario.han.id)))

	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "")))

	body := getAssignments(t, scenario.admin, "")
	if standing := objectsIn(t, assignedEntry(t, body, "duty", scenario.dutyIDs[0])["standing"]); len(standing) != 0 {
		t.Errorf("expected nobody standing, got %v", standing)
	}
}

func TestAssignmentsWrite_AChangeReplacesTheStandingPeopleForThatDayOnly(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)
	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", scenario.han.id)))

	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], clubDate(t, 1), scenario.lando.id)))

	body := getAssignments(t, scenario.admin, comingDaysQuery(t))
	expectations := []struct {
		day     int
		names   []string
		changed bool
	}{
		{0, []string{"Han Solo"}, false},
		{1, []string{"Lando Calrissian"}, true},
		{2, []string{"Han Solo"}, false},
	}
	for _, expected := range expectations {
		names, changed := assignedDay(t, body, "duty", scenario.dutyIDs[0], expected.day)
		if !reflect.DeepEqual(names, expected.names) || changed != expected.changed {
			t.Errorf("day %d: expected %v (changed %v), got %v (changed %v)", expected.day, expected.names, expected.changed, names, changed)
		}
	}
}

func TestAssignmentsWrite_ANewChangeReplacesTheOldOneForThatDay(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)
	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], clubDate(t, 1), scenario.han.id)))

	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], clubDate(t, 1), scenario.lando.id)))

	body := getAssignments(t, scenario.admin, comingDaysQuery(t))
	if names, _ := assignedDay(t, body, "duty", scenario.dutyIDs[0], 1); !reflect.DeepEqual(names, []string{"Lando Calrissian"}) {
		t.Errorf("expected only Lando on the day, got %v", names)
	}
	if count := countAllRows(t, "duty_day_overrides"); count != 1 {
		t.Errorf("expected one change for the day, found %d", count)
	}
}

func TestAssignmentsWrite_AnEmptyListForADayMeansNotAssigned(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)
	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", scenario.han.id)))

	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], clubDate(t, 1))))

	body := getAssignments(t, scenario.admin, comingDaysQuery(t))
	names, changed := assignedDay(t, body, "duty", scenario.dutyIDs[0], 1)
	if len(names) != 0 || !changed {
		t.Errorf("expected nobody on a changed day, got %v (changed %v)", names, changed)
	}
	if standing := namesOf(t, assignedEntry(t, body, "duty", scenario.dutyIDs[0])["standing"]); !reflect.DeepEqual(standing, []string{"Han Solo"}) {
		t.Errorf("the standing person must stay, got %v", standing)
	}
}

func TestAssignmentsWrite_UseStandingTakesTheChangeAway(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)
	mustSaveAssignments(t, scenario.admin, assignmentsBody(
		entryJSON("duty", scenario.dutyIDs[0], "", scenario.han.id),
		entryJSON("duty", scenario.dutyIDs[0], clubDate(t, 1), scenario.lando.id),
	))

	mustSaveAssignments(t, scenario.admin, assignmentsBody(useStandingJSON("duty", scenario.dutyIDs[0], clubDate(t, 1))))

	body := getAssignments(t, scenario.admin, comingDaysQuery(t))
	names, changed := assignedDay(t, body, "duty", scenario.dutyIDs[0], 1)
	if !reflect.DeepEqual(names, []string{"Han Solo"}) || changed {
		t.Errorf("expected the day to be back to Han, got %v (changed %v)", names, changed)
	}
	if count := countAllRows(t, "duty_day_override_people"); count != 0 {
		t.Errorf("the change's people should be gone, found %d", count)
	}
}

func TestAssignmentsWrite_UseStandingOnADayWithNoChangeIsNotAnError(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)

	mustSaveAssignments(t, scenario.admin, assignmentsBody(useStandingJSON("duty", scenario.dutyIDs[0], clubDate(t, 1))))
}

func TestAssignmentsWrite_HolesWorkTheSameWay(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)

	mustSaveAssignments(t, scenario.admin, assignmentsBody(
		entryJSON("hole", scenario.holeIDs[0], "", scenario.luke.id),
		entryJSON("hole", scenario.holeIDs[0], clubDate(t, 1), scenario.rey.id, scenario.finn.id),
	))

	body := getAssignments(t, scenario.admin, comingDaysQuery(t))
	if names, changed := assignedDay(t, body, "hole", scenario.holeIDs[0], 0); !reflect.DeepEqual(names, []string{"Luke Skywalker"}) || changed {
		t.Errorf("expected Luke today, got %v (changed %v)", names, changed)
	}
	if names, changed := assignedDay(t, body, "hole", scenario.holeIDs[0], 1); !reflect.DeepEqual(names, []string{"Finn Trooper", "Rey Niima"}) || !changed {
		t.Errorf("expected Finn and Rey tomorrow, got %v (changed %v)", names, changed)
	}
}

// Luke is out, so his holes go to Rey and Finn for the day, in one request
func TestAssignmentsWrite_SeveralEntriesAreSavedTogether(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)
	mustSaveAssignments(t, scenario.admin, assignmentsBody(
		entryJSON("hole", scenario.holeIDs[0], "", scenario.luke.id),
		entryJSON("hole", scenario.holeIDs[1], "", scenario.luke.id),
	))

	mustSaveAssignments(t, scenario.admin, assignmentsBody(
		entryJSON("hole", scenario.holeIDs[0], clubDate(t, 0), scenario.rey.id),
		entryJSON("hole", scenario.holeIDs[1], clubDate(t, 0), scenario.finn.id),
	))

	body := getAssignments(t, scenario.admin, "")
	if names, _ := assignedDay(t, body, "hole", scenario.holeIDs[0], 0); !reflect.DeepEqual(names, []string{"Rey Niima"}) {
		t.Errorf("expected Rey on the first hole, got %v", names)
	}
	if names, _ := assignedDay(t, body, "hole", scenario.holeIDs[1], 0); !reflect.DeepEqual(names, []string{"Finn Trooper"}) {
		t.Errorf("expected Finn on the second hole, got %v", names)
	}
}

func TestAssignmentsWrite_APersonListedTwiceIsSavedOnce(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)

	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", scenario.han.id, scenario.han.id)))

	if count := countAllRows(t, "duty_standing"); count != 1 {
		t.Errorf("expected Han once, found %d rows", count)
	}
}

func TestAssignmentsWrite_AnythingWrongChangesNothing(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)

	recorder := putAssignments(scenario.admin, assignmentsBody(
		entryJSON("duty", scenario.dutyIDs[0], "", scenario.han.id),
		entryJSON("hole", scenario.holeIDs[0], "", scenario.han.id),
	))

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if total := totalAssignmentRows(t); total != 0 {
		t.Errorf("a refused request must not change anything, found %d rows", total)
	}
}

func TestAssignmentsWrite_OnlyTheSuperintendentAndTheirAssistantMayChangeAssignments(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)
	body := assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", scenario.han.id))

	t.Run("the assistant superintendent", func(t *testing.T) {
		assistant := newCourseCrew(t, scenario.admin, "assistant@example.com", "assistant_superintendent")

		if recorder := putAssignments(assistant, body); recorder.Code != http.StatusNoContent {
			t.Errorf("expected 204, got %d: %s", recorder.Code, recorder.Body.String())
		}
	})

	refused := []string{"master_mechanic", "operator", "greenskeeper", "landscaper", "mechanic", "office_admin"}
	for _, jobTitle := range refused {
		t.Run(jobTitle, func(t *testing.T) {
			mustExec(t, `DELETE FROM duty_standing`)
			person := newCourseCrew(t, scenario.admin, jobTitle+"@example.com", jobTitle)

			recorder := putAssignments(person, body)

			if recorder.Code != http.StatusForbidden {
				t.Errorf("expected 403, got %d", recorder.Code)
			}
			if strings.Contains(recorder.Body.String(), "clock in required") {
				t.Errorf("the refusal must not be the clock-in message, got %q", recorder.Body.String())
			}
			if total := totalAssignmentRows(t); total != 0 {
				t.Errorf("a refused request must not change anything, found %d rows", total)
			}
		})
	}
}

func TestAssignmentsWrite_NeedsASession(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)

	recorder := sendRequest(scenario.admin.handler, http.MethodPut, "/api/assignments",
		assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", scenario.han.id)), nil)

	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", recorder.Code)
	}
}

func TestAssignmentsWrite_AChangeCanBeMadeFromTodayUpToTwoWeeksAhead(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)

	cases := []struct {
		name     string
		daysAway int
		expected int
	}{
		{"yesterday", -1, http.StatusBadRequest},
		{"today", 0, http.StatusNoContent},
		{"fourteen days ahead", 14, http.StatusNoContent},
		{"fifteen days ahead", 15, http.StatusBadRequest},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			recorder := putAssignments(scenario.admin, assignmentsBody(
				entryJSON("duty", scenario.dutyIDs[0], clubDate(t, testCase.daysAway), scenario.han.id),
			))

			if recorder.Code != testCase.expected {
				t.Errorf("expected %d, got %d: %s", testCase.expected, recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestAssignmentsWrite_ThePastIsLockedForTheClubsOwnDay(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)
	mustExec(t, `UPDATE courses SET timezone = $1`, farEastTimezone)
	body := func(daysAway int) string {
		return assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], clubDate(t, daysAway), scenario.han.id))
	}

	if recorder := putAssignments(scenario.admin, body(0)); recorder.Code != http.StatusNoContent {
		t.Errorf("the club's today should be allowed, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if recorder := putAssignments(scenario.admin, body(-1)); recorder.Code != http.StatusBadRequest {
		t.Errorf("the club's yesterday should be refused, got %d", recorder.Code)
	}
}

func TestAssignmentsWrite_StandingPeopleHaveNoDateLimit(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)

	mustSaveAssignments(t, scenario.admin, assignmentsBody(entryJSON("hole", scenario.holeIDs[0], "", scenario.luke.id)))
}

func TestAssignmentsWrite_OnlyOperatorsGoOnDutiesAndOnlyGreenskeepersGoOnHoles(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)

	cases := []struct {
		name string
		body string
	}{
		{"a greenskeeper on a duty", assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", scenario.luke.id))},
		{"an operator on a hole", assignmentsBody(entryJSON("hole", scenario.holeIDs[0], "", scenario.han.id))},
		{"the superintendent on a duty", assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", scenario.admin.id))},
		{"a greenskeeper on a duty for a day", assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], clubDate(t, 1), scenario.luke.id))},
		{"an operator beside a greenskeeper on a hole", assignmentsBody(entryJSON("hole", scenario.holeIDs[0], "", scenario.luke.id, scenario.han.id))},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			recorder := putAssignments(scenario.admin, testCase.body)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected 400, got %d: %s", recorder.Code, recorder.Body.String())
			}
			if total := totalAssignmentRows(t); total != 0 {
				t.Errorf("a refused request must not change anything, found %d rows", total)
			}
		})
	}
}

func TestAssignmentsWrite_RefusesWhatDoesNotExist(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)

	cases := []struct {
		name string
		body string
	}{
		{"a duty that does not exist", assignmentsBody(entryJSON("duty", nonexistentID, "", scenario.han.id))},
		{"a hole that does not exist", assignmentsBody(entryJSON("hole", nonexistentID, "", scenario.luke.id))},
		{"a person who does not exist", assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", nonexistentID))},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			recorder := putAssignments(scenario.admin, testCase.body)

			if recorder.Code != http.StatusNotFound {
				t.Errorf("expected 404, got %d: %s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestAssignmentsWrite_NobodyCanBeAssignedToADutyThatIsNotAssignable(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)
	mustExec(t, `UPDATE duties SET assignable = false WHERE id = $1`, scenario.dutyIDs[0])

	recorder := putAssignments(scenario.admin, assignmentsBody(entryJSON("duty", scenario.dutyIDs[0], "", scenario.han.id)))

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if total := totalAssignmentRows(t); total != 0 {
		t.Errorf("a refused request must not change anything, found %d rows", total)
	}
}

func TestAssignmentsWrite_RefusesABadRequest(t *testing.T) {
	scenario := setUpAssignmentWriteScenario(t)
	duty := scenario.dutyIDs[0]
	han := scenario.han.id
	tooMany := []string{}
	for count := 0; count < 501; count++ {
		tooMany = append(tooMany, entryJSON("duty", duty, "", han))
	}

	cases := []struct {
		name string
		body string
	}{
		{"a body that is not JSON", `banana`},
		{"no entries", `{"entries":[]}`},
		{"entries missing", `{}`},
		{"more than 500 entries", assignmentsBody(tooMany...)},
		{"a kind that is not duty or hole", assignmentsBody(entryJSON("course", duty, "", han))},
		{"an id that is not an id", assignmentsBody(entryJSON("duty", "banana", "", han))},
		{"a person id that is not an id", assignmentsBody(entryJSON("duty", duty, "", "banana"))},
		{"a date that is not a date", assignmentsBody(entryJSON("duty", duty, "banana", han))},
		{"a date that does not exist", assignmentsBody(entryJSON("duty", duty, "2026-02-30", han))},
		{"no list of people", fmt.Sprintf(`{"entries":[{"kind":"duty","id":%q,"date":null}]}`, duty)},
		{"use_standing without a date", fmt.Sprintf(`{"entries":[{"kind":"duty","id":%q,"date":null,"use_standing":true}]}`, duty)},
		{"use_standing with a list of people", fmt.Sprintf(`{"entries":[{"kind":"duty","id":%q,"date":%q,"use_standing":true,"user_ids":[%q]}]}`, duty, clubDate(t, 1), han)},
		{"the same duty and day twice", assignmentsBody(entryJSON("duty", duty, clubDate(t, 1), han), entryJSON("duty", duty, clubDate(t, 1)))},
		{"the standing people of one duty twice", assignmentsBody(entryJSON("duty", duty, "", han), entryJSON("duty", duty, ""))},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			recorder := putAssignments(scenario.admin, testCase.body)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected 400, got %d: %s", recorder.Code, recorder.Body.String())
			}
			if total := totalAssignmentRows(t); total != 0 {
				t.Errorf("a refused request must not change anything, found %d rows", total)
			}
		})
	}
}

func TestAssignmentsWrite_IsNotFoundWhenThereIsNoCourse(t *testing.T) {
	admin := setUpAdmin(t)
	setJobTitle(t, admin.id, "superintendent")

	recorder := putAssignments(admin, assignmentsBody(useStandingJSON("duty", nonexistentID, "2026-12-20")))

	if recorder.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", recorder.Code)
	}
}
