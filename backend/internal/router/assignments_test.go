package router_test

import (
	"fmt"
	"testing"

	"golf-maintenance/backend/internal/testutil"
)

// Who is on a duty (operators, across the club) or on a hole (greenskeepers) is a standing list
// plus changes for a single day. The duty side and the hole side have the same shape, so every
// rule here is tested against both.
type assignmentKind struct {
	name          string
	parentTable   string
	parentColumn  string
	standingTable string
	overrideTable string
	peopleTable   string
	parentIDs     []string
}

type assignmentScenario struct {
	dutyIDs []string
	holeIDs []string
	userIDs []string
}

// Two duties, two holes, and three people, so a test can put one person on several of them or
// several people on one
func setUpAssignmentScenario(t *testing.T) assignmentScenario {
	t.Helper()
	testutil.SetupTestDB(t)

	courseID := insertCourse(t, "Prince Waikiki")
	layoutID := insertLayout(t, courseID, "Course C", pointerTo("C"), 3, nil)

	return assignmentScenario{
		dutyIDs: []string{
			mustAddDuty(t, "tees", "Tees", 1),
			mustAddDuty(t, "fairways", "Fairways", 2),
		},
		holeIDs: []string{
			insertHole(t, layoutID, 1, 4, nil),
			insertHole(t, layoutID, 2, 4, nil),
		},
		userIDs: []string{
			testutil.CreateUser(t, "luke@example.com", "password123", "staff"),
			testutil.CreateUser(t, "rey@example.com", "password123", "staff"),
			testutil.CreateUser(t, "finn@example.com", "password123", "staff"),
		},
	}
}

func assignmentKinds(scenario assignmentScenario) []assignmentKind {
	return []assignmentKind{
		{"duties", "duties", "duty_id", "duty_standing", "duty_day_overrides", "duty_day_override_people", scenario.dutyIDs},
		{"holes", "holes", "hole_id", "hole_standing", "hole_day_overrides", "hole_day_override_people", scenario.holeIDs},
	}
}

// The names of the rules in the migration, so a test can tell which one refused something
func (kind assignmentKind) standingRule() string { return kind.standingTable + "_pkey" }
func (kind assignmentKind) standingParentRule() string {
	return kind.standingTable + "_" + kind.parentColumn + "_fkey"
}
func (kind assignmentKind) standingUserRule() string { return kind.standingTable + "_user_id_fkey" }
func (kind assignmentKind) overrideDayRule() string {
	return kind.overrideTable + "_unique_per_day"
}
func (kind assignmentKind) overrideParentRule() string {
	return kind.overrideTable + "_" + kind.parentColumn + "_fkey"
}
func (kind assignmentKind) peopleRule() string { return kind.peopleTable + "_pkey" }
func (kind assignmentKind) peopleOverrideRule() string {
	return kind.peopleTable + "_override_id_fkey"
}
func (kind assignmentKind) peopleUserRule() string { return kind.peopleTable + "_user_id_fkey" }

// Actions
func (kind assignmentKind) addStanding(parentID, userID string) error {
	return execSQL(
		fmt.Sprintf(`INSERT INTO %s (%s, user_id) VALUES ($1, $2)`, kind.standingTable, kind.parentColumn),
		parentID, userID,
	)
}

func (kind assignmentKind) mustAddStanding(t *testing.T, parentID, userID string) {
	t.Helper()
	if err := kind.addStanding(parentID, userID); err != nil {
		t.Fatalf("could not add a standing assignment: %v", err)
	}
}

func (kind assignmentKind) addOverride(day, parentID string) error {
	return execSQL(
		fmt.Sprintf(`INSERT INTO %s (assign_date, %s) VALUES ($1::date, $2)`, kind.overrideTable, kind.parentColumn),
		day, parentID,
	)
}

func (kind assignmentKind) mustAddOverride(t *testing.T, day, parentID string) string {
	t.Helper()
	return insertedID(t,
		fmt.Sprintf(`INSERT INTO %s (assign_date, %s) VALUES ($1::date, $2) RETURNING id`, kind.overrideTable, kind.parentColumn),
		day, parentID,
	)
}

func (kind assignmentKind) addOverridePerson(overrideID, userID string) error {
	return execSQL(
		fmt.Sprintf(`INSERT INTO %s (override_id, user_id) VALUES ($1, $2)`, kind.peopleTable),
		overrideID, userID,
	)
}

func (kind assignmentKind) mustAddOverridePerson(t *testing.T, overrideID, userID string) {
	t.Helper()
	if err := kind.addOverridePerson(overrideID, userID); err != nil {
		t.Fatalf("could not add a person to a change: %v", err)
	}
}

func countAllRows(t *testing.T, table string) int {
	t.Helper()
	return countRows(t, fmt.Sprintf(`SELECT COUNT(*) FROM %s`, table))
}

func TestAssignments_APersonCanBeStandingOnADutyOrHoleOnlyOnce(t *testing.T) {
	scenario := setUpAssignmentScenario(t)

	for _, kind := range assignmentKinds(scenario) {
		t.Run(kind.name, func(t *testing.T) {
			kind.mustAddStanding(t, kind.parentIDs[0], scenario.userIDs[0])

			complaint := featureComplaint(t, kind.addStanding(kind.parentIDs[0], scenario.userIDs[0]))

			if complaint != kind.standingRule() {
				t.Errorf("expected %q to refuse it, got %q", kind.standingRule(), complaint)
			}
			if count := countAllRows(t, kind.standingTable); count != 1 {
				t.Errorf("a refused assignment must not be added, found %d", count)
			}
		})
	}
}

func TestAssignments_SeveralPeopleCanBeStandingOnTheSameDutyOrHole(t *testing.T) {
	scenario := setUpAssignmentScenario(t)

	for _, kind := range assignmentKinds(scenario) {
		t.Run(kind.name, func(t *testing.T) {
			kind.mustAddStanding(t, kind.parentIDs[0], scenario.userIDs[0])
			kind.mustAddStanding(t, kind.parentIDs[0], scenario.userIDs[1])

			if count := countAllRows(t, kind.standingTable); count != 2 {
				t.Errorf("expected two people on one %s, found %d", kind.name, count)
			}
		})
	}
}

func TestAssignments_OnePersonCanBeStandingOnSeveralDutiesOrHoles(t *testing.T) {
	scenario := setUpAssignmentScenario(t)

	for _, kind := range assignmentKinds(scenario) {
		t.Run(kind.name, func(t *testing.T) {
			kind.mustAddStanding(t, kind.parentIDs[0], scenario.userIDs[0])
			kind.mustAddStanding(t, kind.parentIDs[1], scenario.userIDs[0])

			if count := countAllRows(t, kind.standingTable); count != 2 {
				t.Errorf("expected one person on two %s, found %d", kind.name, count)
			}
		})
	}
}

func TestAssignments_StandingNeedsARealDutyOrHoleAndARealPerson(t *testing.T) {
	scenario := setUpAssignmentScenario(t)

	for _, kind := range assignmentKinds(scenario) {
		t.Run(kind.name, func(t *testing.T) {
			t.Run("a duty or hole that does not exist", func(t *testing.T) {
				complaint := featureComplaint(t, kind.addStanding(nonexistentID, scenario.userIDs[0]))

				if complaint != kind.standingParentRule() {
					t.Errorf("expected %q to refuse it, got %q", kind.standingParentRule(), complaint)
				}
			})

			t.Run("a person who does not exist", func(t *testing.T) {
				complaint := featureComplaint(t, kind.addStanding(kind.parentIDs[0], nonexistentID))

				if complaint != kind.standingUserRule() {
					t.Errorf("expected %q to refuse it, got %q", kind.standingUserRule(), complaint)
				}
			})
		})
	}
}

func TestAssignments_ADutyOrHoleHasOneChangePerDay(t *testing.T) {
	scenario := setUpAssignmentScenario(t)

	for _, kind := range assignmentKinds(scenario) {
		t.Run(kind.name, func(t *testing.T) {
			kind.mustAddOverride(t, "2026-12-10", kind.parentIDs[0])

			complaint := featureComplaint(t, kind.addOverride("2026-12-10", kind.parentIDs[0]))

			if complaint != kind.overrideDayRule() {
				t.Errorf("expected %q to refuse a second change for the same day, got %q", kind.overrideDayRule(), complaint)
			}
			if err := kind.addOverride("2026-12-11", kind.parentIDs[0]); err != nil {
				t.Errorf("the same one on another day should be allowed: %v", err)
			}
			if err := kind.addOverride("2026-12-10", kind.parentIDs[1]); err != nil {
				t.Errorf("another one on the same day should be allowed: %v", err)
			}
			if count := countAllRows(t, kind.overrideTable); count != 3 {
				t.Errorf("expected three changes, found %d", count)
			}
		})
	}
}

func TestAssignments_AChangeNeedsARealDutyOrHole(t *testing.T) {
	scenario := setUpAssignmentScenario(t)

	for _, kind := range assignmentKinds(scenario) {
		t.Run(kind.name, func(t *testing.T) {
			complaint := featureComplaint(t, kind.addOverride("2026-12-10", nonexistentID))

			if complaint != kind.overrideParentRule() {
				t.Errorf("expected %q to refuse it, got %q", kind.overrideParentRule(), complaint)
			}
		})
	}
}

// A change with nobody on it is how a day is set to "Not assigned" while the standing person stays
func TestAssignments_AChangeWithNoPeopleIsAllowedAndKeepsTheStandingPerson(t *testing.T) {
	scenario := setUpAssignmentScenario(t)

	for _, kind := range assignmentKinds(scenario) {
		t.Run(kind.name, func(t *testing.T) {
			kind.mustAddStanding(t, kind.parentIDs[0], scenario.userIDs[0])

			kind.mustAddOverride(t, "2026-12-10", kind.parentIDs[0])

			if count := countAllRows(t, kind.overrideTable); count != 1 {
				t.Errorf("expected the change to be stored, found %d", count)
			}
			if count := countAllRows(t, kind.peopleTable); count != 0 {
				t.Errorf("expected nobody on the change, found %d", count)
			}
			if count := countAllRows(t, kind.standingTable); count != 1 {
				t.Errorf("the standing person must stay, found %d", count)
			}
		})
	}
}

func TestAssignments_SeveralPeopleCanBeOnAChangeButEachOnlyOnce(t *testing.T) {
	scenario := setUpAssignmentScenario(t)

	for _, kind := range assignmentKinds(scenario) {
		t.Run(kind.name, func(t *testing.T) {
			overrideID := kind.mustAddOverride(t, "2026-12-10", kind.parentIDs[0])
			kind.mustAddOverridePerson(t, overrideID, scenario.userIDs[0])
			kind.mustAddOverridePerson(t, overrideID, scenario.userIDs[1])

			complaint := featureComplaint(t, kind.addOverridePerson(overrideID, scenario.userIDs[0]))

			if complaint != kind.peopleRule() {
				t.Errorf("expected %q to refuse a person twice on one change, got %q", kind.peopleRule(), complaint)
			}
			if count := countAllRows(t, kind.peopleTable); count != 2 {
				t.Errorf("expected two people on the change, found %d", count)
			}
		})
	}
}

func TestAssignments_OnePersonCanBeOnSeveralChangesOnTheSameDay(t *testing.T) {
	scenario := setUpAssignmentScenario(t)

	for _, kind := range assignmentKinds(scenario) {
		t.Run(kind.name, func(t *testing.T) {
			firstID := kind.mustAddOverride(t, "2026-12-10", kind.parentIDs[0])
			secondID := kind.mustAddOverride(t, "2026-12-10", kind.parentIDs[1])

			kind.mustAddOverridePerson(t, firstID, scenario.userIDs[0])
			kind.mustAddOverridePerson(t, secondID, scenario.userIDs[0])

			if count := countAllRows(t, kind.peopleTable); count != 2 {
				t.Errorf("expected one person on two changes, found %d", count)
			}
		})
	}
}

func TestAssignments_APersonOnAChangeNeedsARealChangeAndARealPerson(t *testing.T) {
	scenario := setUpAssignmentScenario(t)

	for _, kind := range assignmentKinds(scenario) {
		t.Run(kind.name, func(t *testing.T) {
			overrideID := kind.mustAddOverride(t, "2026-12-10", kind.parentIDs[0])

			t.Run("a change that does not exist", func(t *testing.T) {
				complaint := featureComplaint(t, kind.addOverridePerson(nonexistentID, scenario.userIDs[0]))

				if complaint != kind.peopleOverrideRule() {
					t.Errorf("expected %q to refuse it, got %q", kind.peopleOverrideRule(), complaint)
				}
			})

			t.Run("a person who does not exist", func(t *testing.T) {
				complaint := featureComplaint(t, kind.addOverridePerson(overrideID, nonexistentID))

				if complaint != kind.peopleUserRule() {
					t.Errorf("expected %q to refuse it, got %q", kind.peopleUserRule(), complaint)
				}
			})
		})
	}
}

func TestAssignments_DeletingADutyOrHoleRemovesItsStandingAndItsChanges(t *testing.T) {
	scenario := setUpAssignmentScenario(t)

	for _, kind := range assignmentKinds(scenario) {
		t.Run(kind.name, func(t *testing.T) {
			kind.mustAddStanding(t, kind.parentIDs[0], scenario.userIDs[0])
			kind.mustAddStanding(t, kind.parentIDs[1], scenario.userIDs[0])
			overrideID := kind.mustAddOverride(t, "2026-12-10", kind.parentIDs[0])
			kind.mustAddOverridePerson(t, overrideID, scenario.userIDs[1])
			otherOverrideID := kind.mustAddOverride(t, "2026-12-10", kind.parentIDs[1])
			kind.mustAddOverridePerson(t, otherOverrideID, scenario.userIDs[1])

			mustExec(t, fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, kind.parentTable), kind.parentIDs[0])

			if count := countAllRows(t, kind.standingTable); count != 1 {
				t.Errorf("expected only the other one's standing assignment to remain, found %d", count)
			}
			if count := countAllRows(t, kind.overrideTable); count != 1 {
				t.Errorf("expected only the other one's change to remain, found %d", count)
			}
			if count := countAllRows(t, kind.peopleTable); count != 1 {
				t.Errorf("expected only the other change's person to remain, found %d", count)
			}
		})
	}
}

// Nothing is kept about a person who is deleted, but a day's change stays, so a day set to
// "Not assigned" or to fewer people does not quietly go back to the standing person
func TestAssignments_DeletingAPersonRemovesThemButKeepsTheChange(t *testing.T) {
	// Deleting a person affects every kind, so each kind starts from a fresh database
	kindCount := len(assignmentKinds(assignmentScenario{}))

	for index := 0; index < kindCount; index++ {
		scenario := setUpAssignmentScenario(t)
		kind := assignmentKinds(scenario)[index]

		t.Run(kind.name, func(t *testing.T) {
			kind.mustAddStanding(t, kind.parentIDs[0], scenario.userIDs[0])
			kind.mustAddStanding(t, kind.parentIDs[0], scenario.userIDs[1])
			overrideID := kind.mustAddOverride(t, "2026-12-10", kind.parentIDs[0])
			kind.mustAddOverridePerson(t, overrideID, scenario.userIDs[0])
			kind.mustAddOverridePerson(t, overrideID, scenario.userIDs[1])

			mustExec(t, `DELETE FROM users WHERE id = $1`, scenario.userIDs[0])

			if count := countAllRows(t, kind.standingTable); count != 1 {
				t.Errorf("expected only the other person's standing assignment, found %d", count)
			}
			if count := countAllRows(t, kind.peopleTable); count != 1 {
				t.Errorf("expected only the other person on the change, found %d", count)
			}
			if count := countAllRows(t, kind.overrideTable); count != 1 {
				t.Errorf("the change itself must stay, found %d", count)
			}
		})
	}
}

func TestAssignments_DeletingAChangeRemovesItsPeople(t *testing.T) {
	scenario := setUpAssignmentScenario(t)

	for _, kind := range assignmentKinds(scenario) {
		t.Run(kind.name, func(t *testing.T) {
			overrideID := kind.mustAddOverride(t, "2026-12-10", kind.parentIDs[0])
			kind.mustAddOverridePerson(t, overrideID, scenario.userIDs[0])

			mustExec(t, fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, kind.overrideTable), overrideID)

			if count := countAllRows(t, kind.peopleTable); count != 0 {
				t.Errorf("expected nobody left on a deleted change, found %d", count)
			}
		})
	}
}

func TestSetupTestDB_ClearsTheAssignmentTables(t *testing.T) {
	scenario := setUpAssignmentScenario(t)
	for _, kind := range assignmentKinds(scenario) {
		kind.mustAddStanding(t, kind.parentIDs[0], scenario.userIDs[0])
		overrideID := kind.mustAddOverride(t, "2026-12-10", kind.parentIDs[0])
		kind.mustAddOverridePerson(t, overrideID, scenario.userIDs[0])
	}

	testutil.SetupTestDB(t)

	for _, kind := range assignmentKinds(scenario) {
		for _, table := range []string{kind.standingTable, kind.overrideTable, kind.peopleTable} {
			if count := countAllRows(t, table); count != 0 {
				t.Errorf("the test wipe should clear %s, found %d", table, count)
			}
		}
	}
}
