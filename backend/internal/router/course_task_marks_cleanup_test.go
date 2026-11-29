package router_test

import (
	"context"
	"reflect"
	"testing"

	"golf-maintenance/backend/internal/jobs"
)

func TestDeleteOldCourseTaskMarks_KeepsMarksForFourteenDays(t *testing.T) {
	scenario := setUpCourseTaskScenario(t)
	dates := map[int]string{}
	var expectedDeleted int64
	for _, testCase := range markAgeCases {
		dates[testCase.daysOld] = clubDate(t, -testCase.daysOld)
		mustAddCourseTaskMark(t, dates[testCase.daysOld], scenario.taskID, "done", scenario.userID)
		if !testCase.kept {
			expectedDeleted++
		}
	}

	deleted, err := jobs.DeleteOldCourseTaskMarks(context.Background())

	if err != nil {
		t.Fatalf("could not delete old course task marks: %v", err)
	}
	if deleted != expectedDeleted {
		t.Errorf("expected %d marks to be deleted, got %d", expectedDeleted, deleted)
	}
	for _, testCase := range markAgeCases {
		t.Run(testCase.label, func(t *testing.T) {
			remaining := countRows(t, `SELECT COUNT(*) FROM course_task_marks WHERE mark_date = $1::text::date`, dates[testCase.daysOld])

			expected := 0
			if testCase.kept {
				expected = 1
			}
			if remaining != expected {
				t.Errorf("expected %d marks to remain for a mark that is %s, found %d", expected, testCase.label, remaining)
			}
		})
	}
}

func TestDeleteOldCourseTaskMarks_CleansUpMarksOnEveryTaskAndBothStatuses(t *testing.T) {
	scenario := setUpCourseTaskScenario(t)
	edgingID := mustAddCourseTask(t, scenario.courseID, "edging", "Edging", []string{"landscaper"}, 2)
	today := clubDate(t, 0)
	old := clubDate(t, -20)
	mustAddCourseTaskMark(t, old, scenario.taskID, "done", scenario.userID)
	mustAddCourseTaskMark(t, old, edgingID, "not_today", scenario.userID)
	mustAddCourseTaskMark(t, today, edgingID, "done", scenario.userID)

	deleted, err := jobs.DeleteOldCourseTaskMarks(context.Background())

	if err != nil {
		t.Fatalf("could not delete old course task marks: %v", err)
	}
	if deleted != 2 {
		t.Errorf("expected 2 marks to be deleted, got %d", deleted)
	}
	if count := countCourseTaskMarks(t); count != 1 {
		t.Errorf("expected only today's mark to remain, found %d marks", count)
	}
	if count := countRows(t, `SELECT COUNT(*) FROM course_task_marks WHERE mark_date = $1::text::date`, today); count != 1 {
		t.Errorf("expected the remaining mark to be today's, found %d marks today", count)
	}
}

func TestDeleteOldCourseTaskMarks_LeavesEverythingElseAlone(t *testing.T) {
	scenario := setUpCourseTaskScenario(t)
	mustAddCourseTaskMark(t, clubDate(t, -20), scenario.taskID, "done", scenario.userID)
	tables := append(append([]string{}, tablesLeftAlone...), "course_tasks")
	before := rowCountsOf(t, tables)

	deleted, err := jobs.DeleteOldCourseTaskMarks(context.Background())

	if err != nil {
		t.Fatalf("could not delete old course task marks: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("expected the old mark to be deleted, got %d", deleted)
	}
	if after := rowCountsOf(t, tables); !reflect.DeepEqual(after, before) {
		t.Errorf("a cleanup of course task marks changed other tables: %v became %v", before, after)
	}
}

func TestDeleteOldCourseTaskMarks_DoesNothingWhenNothingIsOld(t *testing.T) {
	scenario := setUpCourseTaskScenario(t)
	mustAddCourseTaskMark(t, clubDate(t, 0), scenario.taskID, "done", scenario.userID)
	mustAddCourseTaskMark(t, clubDate(t, -1), scenario.taskID, "done", scenario.userID)

	deleted, err := jobs.DeleteOldCourseTaskMarks(context.Background())

	if err != nil {
		t.Fatalf("could not delete old course task marks: %v", err)
	}
	if deleted != 0 {
		t.Errorf("expected nothing to be deleted, got %d", deleted)
	}
	if count := countCourseTaskMarks(t); count != 2 {
		t.Errorf("expected both marks to remain, found %d", count)
	}
}

func TestDeleteOldCourseTaskMarks_FollowsTheClubsOwnTimezone(t *testing.T) {
	for _, testCase := range cleanupTimezoneCases {
		t.Run(testCase.name, func(t *testing.T) {
			scenario := setUpCourseTaskScenario(t)
			mustExec(t, `UPDATE courses SET timezone = $1`, testCase.timezone)
			markDate := lookupText(t, `SELECT ((now() AT TIME ZONE $1::text)::date - 14)::text`, farWestTimezone)
			mustAddCourseTaskMark(t, markDate, scenario.taskID, "done", scenario.userID)

			deleted, err := jobs.DeleteOldCourseTaskMarks(context.Background())

			if err != nil {
				t.Fatalf("could not delete old course task marks: %v", err)
			}
			if deleted != testCase.deleted {
				t.Errorf("expected %d marks to be deleted, got %d", testCase.deleted, deleted)
			}
		})
	}
}

func TestDeleteOldCourseTaskMarks_RunningAgainDeletesNothingMore(t *testing.T) {
	scenario := setUpCourseTaskScenario(t)
	mustAddCourseTaskMark(t, clubDate(t, -20), scenario.taskID, "done", scenario.userID)

	first, firstErr := jobs.DeleteOldCourseTaskMarks(context.Background())
	second, secondErr := jobs.DeleteOldCourseTaskMarks(context.Background())

	if firstErr != nil || secondErr != nil {
		t.Fatalf("could not delete old course task marks: %v, %v", firstErr, secondErr)
	}
	if first != 1 || second != 0 {
		t.Errorf("expected 1 then 0 marks to be deleted, got %d then %d", first, second)
	}
}

func TestDeleteOldCourseTaskMarks_WorksWhenThereAreNoMarksAtAll(t *testing.T) {
	setUpCourseTaskScenario(t)

	deleted, err := jobs.DeleteOldCourseTaskMarks(context.Background())

	if err != nil {
		t.Fatalf("could not delete old course task marks: %v", err)
	}
	if deleted != 0 {
		t.Errorf("expected nothing to be deleted, got %d", deleted)
	}
}

func TestDeleteOldCourseTaskMarks_AndTheHoleCleanupLeaveEachOthersMarksAlone(t *testing.T) {
	scenario := setUpMarkScenario(t)
	courseID := lookupText(t, `SELECT id::text FROM courses LIMIT 1`)
	courseTaskID := mustAddCourseTask(t, courseID, "mowing", "Mowing", []string{"landscaper"}, 1)
	old := clubDate(t, -20)
	mustAddTaskMark(t, old, scenario.holeOneTeeBoxID, scenario.teeBoxMowedTaskID, "done", scenario.userID)
	mustAddCourseTaskMark(t, old, courseTaskID, "done", scenario.userID)

	deletedCourseTaskMarks, err := jobs.DeleteOldCourseTaskMarks(context.Background())
	if err != nil {
		t.Fatalf("could not delete old course task marks: %v", err)
	}
	if deletedCourseTaskMarks != 1 || len(loadTaskMarks(t)) != 1 {
		t.Errorf("the course task cleanup should delete only its own mark, deleted %d and left %d hole marks",
			deletedCourseTaskMarks, len(loadTaskMarks(t)))
	}

	deletedHoleMarks, err := jobs.DeleteOldTaskMarks(context.Background())
	if err != nil {
		t.Fatalf("could not delete old marks: %v", err)
	}
	if deletedHoleMarks != 1 || len(loadTaskMarks(t)) != 0 {
		t.Errorf("the hole cleanup should delete only its own mark, deleted %d and left %d hole marks",
			deletedHoleMarks, len(loadTaskMarks(t)))
	}
}

func TestCleanUpOldMarks_CleansBothKindsInOneRun(t *testing.T) {
	scenario := setUpMarkScenario(t)
	courseID := lookupText(t, `SELECT id::text FROM courses LIMIT 1`)
	courseTaskID := mustAddCourseTask(t, courseID, "mowing", "Mowing", []string{"landscaper"}, 1)
	today := clubDate(t, 0)
	old := clubDate(t, -20)
	mustAddTaskMark(t, old, scenario.holeOneTeeBoxID, scenario.teeBoxMowedTaskID, "done", scenario.userID)
	mustAddTaskMark(t, today, scenario.holeOneTeeBoxID, scenario.teeBoxClearedTaskID, "done", scenario.userID)
	mustAddCourseTaskMark(t, old, courseTaskID, "done", scenario.userID)
	mustAddCourseTaskMark(t, today, courseTaskID, "done", scenario.userID)

	jobs.CleanUpOldMarks(context.Background())

	holeMarks := loadTaskMarks(t)
	if len(holeMarks) != 1 || holeMarks[0].Date != today {
		t.Errorf("expected only today's hole mark to remain, got %+v", holeMarks)
	}
	if count := countCourseTaskMarks(t); count != 1 {
		t.Errorf("expected only today's course task mark to remain, found %d marks", count)
	}
	if count := countRows(t, `SELECT COUNT(*) FROM course_task_marks WHERE mark_date = $1::text::date`, today); count != 1 {
		t.Errorf("expected the remaining course task mark to be today's, found %d marks today", count)
	}
}

func TestCleanUpOldMarks_ACancelledContextLeavesCourseTaskMarksAndDoesNotPanic(t *testing.T) {
	scenario := setUpCourseTaskScenario(t)
	mustAddCourseTaskMark(t, clubDate(t, -20), scenario.taskID, "done", scenario.userID)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	jobs.CleanUpOldMarks(ctx)

	if count := countCourseTaskMarks(t); count != 1 {
		t.Errorf("expected the mark to remain when the cleanup could not run, found %d", count)
	}
}
