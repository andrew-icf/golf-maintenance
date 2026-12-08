package router_test

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// The fields the page reads. They must not change by accident, so they are written out here.
var (
	expectedAssignmentsFields   = []string{"date", "duties", "holes"}
	expectedAssignedDutyFields  = []string{"code", "days", "duty_id", "name", "standing"}
	expectedAssignedHoleFields  = []string{"days", "hole_id", "standing"}
	expectedAssignmentDayFields = []string{"changed", "date", "people"}
	expectedAssignedPersonField = []string{"id", "name"}

	dutyAssignmentKind = assignmentKinds(assignmentScenario{})[0]
	holeAssignmentKind = assignmentKinds(assignmentScenario{})[1]
)

type assignmentListScenario struct {
	staff   signedIn
	dutyIDs []string
	holeIDs []string
	luke    testPerson
	rey     testPerson
	finn    testPerson
}

// Two duties, two holes, and three people, with nobody assigned yet
func setUpAssignmentListScenario(t *testing.T) assignmentListScenario {
	t.Helper()
	staff := setUpClockedInStaff(t)
	courseID := insertCourse(t, "Course A")
	layoutID := insertLayout(t, courseID, "Course C", pointerTo("C"), 1, nil)

	return assignmentListScenario{
		staff: staff,
		dutyIDs: []string{
			mustAddDuty(t, "tees", "Tees", 1),
			mustAddDuty(t, "fairways", "Fairways", 2),
		},
		holeIDs: []string{
			insertHole(t, layoutID, 1, 4, nil),
			insertHole(t, layoutID, 2, 4, nil),
		},
		luke: newNamedPerson(t, "luke.skywalker@example.com", "staff", "Luke Skywalker"),
		rey:  newNamedPerson(t, "rey.niima@example.com", "staff", "Rey Niima"),
		finn: newNamedPerson(t, "finn.trooper@example.com", "staff", "Finn Trooper"),
	}
}

// Actions
func requestAssignments(person signedIn, query string) *httptest.ResponseRecorder {
	return sendRequest(person.handler, http.MethodGet, "/api/assignments"+query, "", person.cookie)
}

func getAssignments(t *testing.T, person signedIn, query string) map[string]any {
	t.Helper()
	recorder := requestAssignments(person, query)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	return decodeJSONObject(t, recorder.Body.Bytes())
}

func entryWith(t *testing.T, entries []map[string]any, key, value string) map[string]any {
	t.Helper()
	for _, entry := range entries {
		if entry[key] == value {
			return entry
		}
	}
	t.Fatalf("no entry with %s %q in %v", key, value, entries)
	return nil
}

func namesOf(t *testing.T, people any) []string {
	t.Helper()
	names := []string{}
	for _, person := range objectsIn(t, people) {
		names = append(names, person["name"].(string))
	}
	return names
}

func dayAt(t *testing.T, entry map[string]any, index int) map[string]any {
	t.Helper()
	days := objectsIn(t, entry["days"])
	if index >= len(days) {
		t.Fatalf("expected at least %d days, got %d", index+1, len(days))
	}
	return days[index]
}

func TestAssignmentsList_SendsOnlyTodayWhenNoDatesAreGiven(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)

	body := getAssignments(t, scenario.staff, "")

	today := clubDate(t, 0)
	if body["date"] != today {
		t.Errorf("expected the club's date %q, got %v", today, body["date"])
	}
	duty := entryWith(t, objectsIn(t, body["duties"]), "duty_id", scenario.dutyIDs[0])
	days := objectsIn(t, duty["days"])
	if len(days) != 1 || days[0]["date"] != today {
		t.Errorf("expected only today, got %v", days)
	}
}

func TestAssignmentsList_UsesTheStandingPeopleWhenThereIsNoChange(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)
	dutyAssignmentKind.mustAddStanding(t, scenario.dutyIDs[0], scenario.luke.id)

	body := getAssignments(t, scenario.staff, "")

	duty := entryWith(t, objectsIn(t, body["duties"]), "duty_id", scenario.dutyIDs[0])
	if names := namesOf(t, duty["standing"]); !reflect.DeepEqual(names, []string{"Luke Skywalker"}) {
		t.Errorf("expected Luke as the standing person, got %v", names)
	}
	day := dayAt(t, duty, 0)
	if names := namesOf(t, day["people"]); !reflect.DeepEqual(names, []string{"Luke Skywalker"}) {
		t.Errorf("expected Luke today, got %v", names)
	}
	if day["changed"] != false {
		t.Errorf("expected no change today, got %v", day["changed"])
	}
}

func TestAssignmentsList_AChangeReplacesTheStandingPeopleForThatDayOnly(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)
	dutyAssignmentKind.mustAddStanding(t, scenario.dutyIDs[0], scenario.luke.id)
	changeID := dutyAssignmentKind.mustAddOverride(t, clubDate(t, 0), scenario.dutyIDs[0])
	dutyAssignmentKind.mustAddOverridePerson(t, changeID, scenario.rey.id)

	body := getAssignments(t, scenario.staff, "?start="+clubDate(t, 0)+"&end="+clubDate(t, 1))

	duty := entryWith(t, objectsIn(t, body["duties"]), "duty_id", scenario.dutyIDs[0])
	today := dayAt(t, duty, 0)
	if names := namesOf(t, today["people"]); !reflect.DeepEqual(names, []string{"Rey Niima"}) || today["changed"] != true {
		t.Errorf("expected only Rey today, marked as changed, got %v", today)
	}
	tomorrow := dayAt(t, duty, 1)
	if names := namesOf(t, tomorrow["people"]); !reflect.DeepEqual(names, []string{"Luke Skywalker"}) || tomorrow["changed"] != false {
		t.Errorf("expected Luke tomorrow, unchanged, got %v", tomorrow)
	}
	if names := namesOf(t, duty["standing"]); !reflect.DeepEqual(names, []string{"Luke Skywalker"}) {
		t.Errorf("the standing person must not change, got %v", names)
	}
}

func TestAssignmentsList_AChangeWithNobodyOnItMeansNotAssigned(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)
	dutyAssignmentKind.mustAddStanding(t, scenario.dutyIDs[0], scenario.luke.id)
	dutyAssignmentKind.mustAddOverride(t, clubDate(t, 0), scenario.dutyIDs[0])

	body := getAssignments(t, scenario.staff, "")

	duty := entryWith(t, objectsIn(t, body["duties"]), "duty_id", scenario.dutyIDs[0])
	day := dayAt(t, duty, 0)
	if people := objectsIn(t, day["people"]); len(people) != 0 || day["changed"] != true {
		t.Errorf("expected nobody, marked as changed, got %v", day)
	}
	if names := namesOf(t, duty["standing"]); !reflect.DeepEqual(names, []string{"Luke Skywalker"}) {
		t.Errorf("the standing person must stay, got %v", names)
	}
}

func TestAssignmentsList_SeveralPeopleOnADutyAreInNameOrder(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)
	dutyAssignmentKind.mustAddStanding(t, scenario.dutyIDs[0], scenario.rey.id)
	dutyAssignmentKind.mustAddStanding(t, scenario.dutyIDs[0], scenario.finn.id)
	dutyAssignmentKind.mustAddStanding(t, scenario.dutyIDs[0], scenario.luke.id)

	body := getAssignments(t, scenario.staff, "")

	duty := entryWith(t, objectsIn(t, body["duties"]), "duty_id", scenario.dutyIDs[0])
	expected := []string{"Finn Trooper", "Luke Skywalker", "Rey Niima"}
	if names := namesOf(t, duty["standing"]); !reflect.DeepEqual(names, expected) {
		t.Errorf("expected %v, got %v", expected, names)
	}
}

func TestAssignmentsList_OnePersonCanBeOnSeveralDuties(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)
	dutyAssignmentKind.mustAddStanding(t, scenario.dutyIDs[0], scenario.luke.id)
	dutyAssignmentKind.mustAddStanding(t, scenario.dutyIDs[1], scenario.luke.id)

	body := getAssignments(t, scenario.staff, "")

	for _, dutyID := range scenario.dutyIDs {
		duty := entryWith(t, objectsIn(t, body["duties"]), "duty_id", dutyID)
		if names := namesOf(t, dayAt(t, duty, 0)["people"]); !reflect.DeepEqual(names, []string{"Luke Skywalker"}) {
			t.Errorf("expected Luke on every duty, got %v on %v", names, duty["code"])
		}
	}
}

func TestAssignmentsList_LeavesOutDutiesNobodyCanBeAssignedTo(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)
	mustExec(t, `UPDATE duties SET assignable = false WHERE id = $1`, scenario.dutyIDs[1])

	body := getAssignments(t, scenario.staff, "")

	duties := objectsIn(t, body["duties"])
	if len(duties) != 1 || duties[0]["duty_id"] != scenario.dutyIDs[0] {
		t.Errorf("expected only the duty people can be assigned to, got %v", duties)
	}
}

func TestAssignmentsList_DutiesAreInTheirOrder(t *testing.T) {
	staff := setUpClockedInStaff(t)
	insertCourse(t, "Course A")
	mustAddDuty(t, "second", "Second", 2)
	mustAddDuty(t, "first", "First", 1)

	body := getAssignments(t, staff, "")

	codes := []string{}
	for _, duty := range objectsIn(t, body["duties"]) {
		codes = append(codes, duty["code"].(string))
	}
	if !reflect.DeepEqual(codes, []string{"first", "second"}) {
		t.Errorf("the duties are out of order: %v", codes)
	}
}

func TestAssignmentsList_SendsEveryHoleEvenWithNobodyAssigned(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)

	body := getAssignments(t, scenario.staff, "")

	holes := objectsIn(t, body["holes"])
	if len(holes) != 2 {
		t.Fatalf("expected both holes, got %v", holes)
	}
	for _, hole := range holes {
		if standing := objectsIn(t, hole["standing"]); len(standing) != 0 {
			t.Errorf("expected nobody standing on %v, got %v", hole["hole_id"], standing)
		}
		if people := objectsIn(t, dayAt(t, hole, 0)["people"]); len(people) != 0 {
			t.Errorf("expected nobody today on %v, got %v", hole["hole_id"], people)
		}
	}
}

func TestAssignmentsList_HolesAreInTheCourseOrder(t *testing.T) {
	staff := setUpClockedInStaff(t)
	courseID := insertCourse(t, "Course A")
	layoutID := insertLayout(t, courseID, "Course C", pointerTo("C"), 1, nil)
	hole3 := insertHole(t, layoutID, 3, 4, nil)
	hole1 := insertHole(t, layoutID, 1, 4, nil)
	hole2 := insertHole(t, layoutID, 2, 4, nil)

	body := getAssignments(t, staff, "")

	ids := []string{}
	for _, hole := range objectsIn(t, body["holes"]) {
		ids = append(ids, hole["hole_id"].(string))
	}
	if !reflect.DeepEqual(ids, []string{hole1, hole2, hole3}) {
		t.Errorf("the holes are out of order: %v", ids)
	}
}

func TestAssignmentsList_HolesWorkTheSameWayAsDuties(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)
	holeAssignmentKind.mustAddStanding(t, scenario.holeIDs[0], scenario.luke.id)
	holeAssignmentKind.mustAddStanding(t, scenario.holeIDs[1], scenario.luke.id)
	changeID := holeAssignmentKind.mustAddOverride(t, clubDate(t, 0), scenario.holeIDs[1])
	holeAssignmentKind.mustAddOverridePerson(t, changeID, scenario.finn.id)

	body := getAssignments(t, scenario.staff, "")

	holes := objectsIn(t, body["holes"])
	usual := dayAt(t, entryWith(t, holes, "hole_id", scenario.holeIDs[0]), 0)
	if names := namesOf(t, usual["people"]); !reflect.DeepEqual(names, []string{"Luke Skywalker"}) || usual["changed"] != false {
		t.Errorf("expected Luke on the first hole, unchanged, got %v", usual)
	}
	covered := dayAt(t, entryWith(t, holes, "hole_id", scenario.holeIDs[1]), 0)
	if names := namesOf(t, covered["people"]); !reflect.DeepEqual(names, []string{"Finn Trooper"}) || covered["changed"] != true {
		t.Errorf("expected Finn covering the second hole, got %v", covered)
	}
}

func TestAssignmentsList_ChangesOutsideTheRangeAreLeftOut(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)
	dutyAssignmentKind.mustAddStanding(t, scenario.dutyIDs[0], scenario.luke.id)
	for _, offset := range []int{-1, 2} {
		changeID := dutyAssignmentKind.mustAddOverride(t, clubDate(t, offset), scenario.dutyIDs[0])
		dutyAssignmentKind.mustAddOverridePerson(t, changeID, scenario.rey.id)
	}

	body := getAssignments(t, scenario.staff, "?start="+clubDate(t, 0)+"&end="+clubDate(t, 1))

	duty := entryWith(t, objectsIn(t, body["duties"]), "duty_id", scenario.dutyIDs[0])
	for index, day := range objectsIn(t, duty["days"]) {
		if day["changed"] != false || !reflect.DeepEqual(namesOf(t, day["people"]), []string{"Luke Skywalker"}) {
			t.Errorf("day %d should use the standing person, got %v", index, day)
		}
	}
}

func TestAssignmentsList_SendsEveryDayOfTheRangeInOrder(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)

	body := getAssignments(t, scenario.staff, "?start="+clubDate(t, 0)+"&end="+clubDate(t, 6))

	duty := entryWith(t, objectsIn(t, body["duties"]), "duty_id", scenario.dutyIDs[0])
	dates := []string{}
	for _, day := range objectsIn(t, duty["days"]) {
		dates = append(dates, day["date"].(string))
	}
	expected := []string{}
	for offset := 0; offset <= 6; offset++ {
		expected = append(expected, clubDate(t, offset))
	}
	if !reflect.DeepEqual(dates, expected) {
		t.Errorf("expected %v, got %v", expected, dates)
	}
}

func TestAssignmentsList_TheDayFollowsTheClubsTimezone(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)

	mustExec(t, `UPDATE courses SET timezone = $1`, farEastTimezone)
	eastDate := clubDate(t, 0)
	eastBody := getAssignments(t, scenario.staff, "")

	mustExec(t, `UPDATE courses SET timezone = $1`, farWestTimezone)
	westDate := clubDate(t, 0)
	westBody := getAssignments(t, scenario.staff, "")

	if eastDate == westDate {
		t.Fatalf("the two time zones should be on different days, both gave %s", eastDate)
	}
	if eastBody["date"] != eastDate || westBody["date"] != westDate {
		t.Errorf("expected the dates %s and %s, got %v and %v", eastDate, westDate, eastBody["date"], westBody["date"])
	}
	duty := entryWith(t, objectsIn(t, westBody["duties"]), "duty_id", scenario.dutyIDs[0])
	if day := dayAt(t, duty, 0); day["date"] != westDate {
		t.Errorf("expected the first day to be the club's today, %s, got %v", westDate, day["date"])
	}
}

func TestAssignmentsList_EveryoneSeesEveryAssignment(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)
	setJobTitle(t, scenario.staff.id, "mechanic")
	dutyAssignmentKind.mustAddStanding(t, scenario.dutyIDs[0], scenario.luke.id)

	body := getAssignments(t, scenario.staff, "")

	duty := entryWith(t, objectsIn(t, body["duties"]), "duty_id", scenario.dutyIDs[0])
	if names := namesOf(t, dayAt(t, duty, 0)["people"]); !reflect.DeepEqual(names, []string{"Luke Skywalker"}) {
		t.Errorf("a mechanic should still see who is assigned, got %v", names)
	}
}

func TestAssignmentsList_AcceptsTheLongestRangeAndRefusesAnythingLonger(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)

	body := getAssignments(t, scenario.staff, "?start="+clubDate(t, 0)+"&end="+clubDate(t, 61))
	duty := entryWith(t, objectsIn(t, body["duties"]), "duty_id", scenario.dutyIDs[0])
	if days := objectsIn(t, duty["days"]); len(days) != 62 {
		t.Errorf("expected 62 days, got %d", len(days))
	}

	recorder := requestAssignments(scenario.staff, "?start="+clubDate(t, 0)+"&end="+clubDate(t, 62))
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for 63 days, got %d", recorder.Code)
	}
}

func TestAssignmentsList_RefusesABadRange(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)

	cases := []struct {
		name  string
		query string
	}{
		{"only a start", "?start=2026-12-08"},
		{"only an end", "?end=2026-12-08"},
		{"a start that is not a date", "?start=banana&end=2026-12-08"},
		{"an end that is not a date", "?start=2026-12-08&end=banana"},
		{"a date that does not exist", "?start=2026-02-30&end=2026-03-02"},
		{"a date in the wrong shape", "?start=12/08/2026&end=12/09/2026"},
		{"an end before the start", "?start=2026-12-09&end=2026-12-08"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			recorder := requestAssignments(scenario.staff, testCase.query)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected 400, got %d: %s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestAssignmentsList_SendsTheFieldsThePageReads(t *testing.T) {
	scenario := setUpAssignmentListScenario(t)
	dutyAssignmentKind.mustAddStanding(t, scenario.dutyIDs[0], scenario.luke.id)
	holeAssignmentKind.mustAddStanding(t, scenario.holeIDs[0], scenario.luke.id)

	body := getAssignments(t, scenario.staff, "")

	if actual := sortedKeysOf(body); !reflect.DeepEqual(actual, expectedAssignmentsFields) {
		t.Errorf("expected the fields %v, got %v", expectedAssignmentsFields, actual)
	}
	duty := entryWith(t, objectsIn(t, body["duties"]), "duty_id", scenario.dutyIDs[0])
	if actual := sortedKeysOf(duty); !reflect.DeepEqual(actual, expectedAssignedDutyFields) {
		t.Errorf("expected the duty fields %v, got %v", expectedAssignedDutyFields, actual)
	}
	hole := entryWith(t, objectsIn(t, body["holes"]), "hole_id", scenario.holeIDs[0])
	if actual := sortedKeysOf(hole); !reflect.DeepEqual(actual, expectedAssignedHoleFields) {
		t.Errorf("expected the hole fields %v, got %v", expectedAssignedHoleFields, actual)
	}
	day := dayAt(t, duty, 0)
	if actual := sortedKeysOf(day); !reflect.DeepEqual(actual, expectedAssignmentDayFields) {
		t.Errorf("expected the day fields %v, got %v", expectedAssignmentDayFields, actual)
	}
	person := objectsIn(t, day["people"])[0]
	if actual := sortedKeysOf(person); !reflect.DeepEqual(actual, expectedAssignedPersonField) {
		t.Errorf("expected the person fields %v, got %v", expectedAssignedPersonField, actual)
	}
}

func TestAssignmentsList_IsNotFoundWhenThereIsNoCourse(t *testing.T) {
	staff := setUpClockedInStaff(t)

	recorder := requestAssignments(staff, "")

	if recorder.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", recorder.Code)
	}
}
