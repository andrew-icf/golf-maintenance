-- A new club starts from this list.
-- Safe to rerun, since it adds anything missing and puts the duties and tasks listed here back to
-- these defaults. So do not rerun it once the superintendent has edited the list (roadmap step 16).
-- Duties and tasks it does not list are left alone, with one exception: the four duties from before
-- the split (tees_and_fairways, greens, rolling, and spraying) are removed once no task is on them.
-- A task keeps its place in the list when it moves to its new duty.
-- The order of the tasks is their order on the page: within each column of a section, a task comes
-- after the ones with a lower position.
-- The duties' order is their order on the Assignments screen. Greenskeeper tasks is the one duty
-- that is not assignable: nobody holds it, since whoever is on a hole answers for it.

BEGIN;

INSERT INTO duties (code, name, position, assignable)
VALUES
    ('greenskeeper', 'Greenskeeper tasks', 1, false),
    ('tees', 'Tees', 2, true),
    ('fairways', 'Fairways', 3, true),
    ('fairways_sprayed', 'Fairways - sprayed', 4, true),
    ('rough', 'Rough', 5, true),
    ('bunkers', 'Bunkers', 6, true),
    ('greens_mowed', 'Greens - mowed', 7, true),
    ('greens_rolled', 'Greens - rolled', 8, true),
    ('greens_sprayed', 'Greens - sprayed', 9, true)
ON CONFLICT (code) DO UPDATE
SET name = EXCLUDED.name, position = EXCLUDED.position, assignable = EXCLUDED.assignable;

INSERT INTO hole_tasks (code, feature_type, name, allowed_job_titles, duty_id, position)
SELECT
    task_list.code,
    task_list.feature_type::hole_feature_type,
    task_list.name,
    ARRAY[task_list.job_title::job_title_type],
    duties.id,
    task_list.position
FROM (VALUES
    ('tee-box-cleared', 'tee_box', 'Cleared', 'greenskeeper', 'greenskeeper', 1),
    ('collect-garbage', 'tee_box', 'Collect garbage', 'greenskeeper', 'greenskeeper', 2),
    ('tee-box-mowed', 'tee_box', 'Mowed', 'operator', 'tees', 3),
    ('par-3-tee-box-cleared', 'par_3_tee_box', 'Cleared', 'greenskeeper', 'greenskeeper', 4),
    ('par-3-tee-box-mowed', 'par_3_tee_box', 'Mowed', 'operator', 'tees', 5),
    ('fairway-mowed', 'fairway', 'Fairway mowed', 'operator', 'fairways', 6),
    ('cart-signs', 'fairway', 'Cart signs', 'greenskeeper', 'greenskeeper', 7),
    ('fairway-sprayed', 'fairway', 'Fairway sprayed', 'operator', 'fairways_sprayed', 8),
    ('rough-mowed', 'rough', 'Rough mowed', 'operator', 'rough', 9),
    ('bunker-raked-machine', 'bunker', 'Raked by machine', 'operator', 'bunkers', 10),
    ('bunker-raked-hand', 'bunker', 'Raked by hand', 'greenskeeper', 'greenskeeper', 11),
    ('pin-placement', 'green', 'Pin placement', 'greenskeeper', 'greenskeeper', 12),
    ('ball-marks', 'green', 'Ball marks', 'greenskeeper', 'greenskeeper', 13),
    ('top-dress', 'green', 'Top dress', 'greenskeeper', 'greenskeeper', 14),
    ('green-mowed', 'green', 'Mowed', 'operator', 'greens_mowed', 15),
    ('green-rolled', 'green', 'Rolled', 'operator', 'greens_rolled', 16),
    ('green-sprayed', 'green', 'Sprayed', 'operator', 'greens_sprayed', 17)
) AS task_list(code, feature_type, name, job_title, duty_code, position)
JOIN duties ON duties.code = task_list.duty_code
ON CONFLICT (code) DO UPDATE
SET feature_type = EXCLUDED.feature_type,
    name = EXCLUDED.name,
    allowed_job_titles = EXCLUDED.allowed_job_titles,
    duty_id = EXCLUDED.duty_id,
    position = EXCLUDED.position;

-- The duties from before the split. The tasks were just moved off them, and a duty that a task
-- still uses is kept.
DELETE FROM duties
WHERE code IN ('tees_and_fairways', 'greens', 'rolling', 'spraying')
  AND NOT EXISTS (SELECT 1 FROM hole_tasks WHERE hole_tasks.duty_id = duties.id);

COMMIT;

-- The list now
SELECT hole_tasks.position, hole_tasks.feature_type, hole_tasks.name,
       array_to_string(hole_tasks.allowed_job_titles, ',') AS may_check,
       duties.name AS duty
FROM hole_tasks
JOIN duties ON duties.id = hole_tasks.duty_id
ORDER BY hole_tasks.position;