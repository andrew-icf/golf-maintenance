package router_test

import (
	"context"
	"reflect"
	"testing"

	"golf-maintenance/backend/internal/db"
	"golf-maintenance/backend/internal/testutil"
)

// The codes of the duties that nobody can be assigned to, in code order
func unassignableDutyCodes(t *testing.T) []string {
	t.Helper()
	rows, err := db.Pool.Query(context.Background(), `SELECT code FROM duties WHERE NOT assignable ORDER BY code`)
	if err != nil {
		t.Fatalf("could not read duties: %v", err)
	}
	defer rows.Close()

	codes := []string{}
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			t.Fatalf("could not read a duty: %v", err)
		}
		codes = append(codes, code)
	}
	return codes
}

func TestDuties_ANewDutyCanBeAssignedTo(t *testing.T) {
	testutil.SetupTestDB(t)

	mustAddDuty(t, "tees", "Tees", 1)

	if count := countRows(t, `SELECT COUNT(*) FROM duties WHERE assignable`); count != 1 {
		t.Errorf("expected a new duty to be assignable, found %d", count)
	}
}

func TestDuties_AssignableCannotBeLeftEmpty(t *testing.T) {
	testutil.SetupTestDB(t)

	code := databaseErrorCode(t, execSQL(
		`INSERT INTO duties (code, name, position, assignable) VALUES ('tees', 'Tees', 1, NULL)`,
	))

	if code != leftEmptyErrorCode {
		t.Errorf("expected error code %q, got %q", leftEmptyErrorCode, code)
	}
}

func TestDefaultTasksSeed_OnlyGreenskeeperTasksCannotBeAssignedTo(t *testing.T) {
	testutil.SetupTestDB(t)

	runDefaultTasksSeed(t)

	if actual := unassignableDutyCodes(t); !reflect.DeepEqual(actual, []string{"greenskeeper"}) {
		t.Errorf("expected only greenskeeper to be unassignable, got %v", actual)
	}
	if count := countRows(t, `SELECT COUNT(*) FROM duties WHERE assignable`); count != 8 {
		t.Errorf("expected the other eight duties to be assignable, found %d", count)
	}
}

func TestDefaultTasksSeed_PutsAssignableBackToTheDefaults(t *testing.T) {
	testutil.SetupTestDB(t)
	runDefaultTasksSeed(t)
	mustExec(t, `UPDATE duties SET assignable = true WHERE code = 'greenskeeper'`)
	mustExec(t, `UPDATE duties SET assignable = false WHERE code = 'bunkers'`)

	runDefaultTasksSeed(t)

	if actual := unassignableDutyCodes(t); !reflect.DeepEqual(actual, []string{"greenskeeper"}) {
		t.Errorf("expected only greenskeeper to be unassignable, got %v", actual)
	}
}
