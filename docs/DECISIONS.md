# Decisions

The product and engineering decisions for Golf Maintenance. **This file is the source of truth.** When the README, a chat, or the code disagrees with it, this file wins until someone changes it here on purpose.

- **Status** of each decision: **Built** (in the code and tested), **Decided** (settled, not built yet), or **Open** (needs an answer, collected in section 16).
- **To change a decision:** edit it here, add a line to the change log at the bottom, and update the code and tests in the same commit. Never quietly build something that contradicts a decision. Ask first.
- The build order lives in `docs/ROADMAP.md`. Commands, coding conventions, and testing rules live in `AGENTS.md`.

Last updated: 2026-12-03.

---

## 1. Product

- **What it is.** A web app for a golf course maintenance crew: who is working when (schedule), clocking in and out, the course and its holes, equipment, and a daily per-hole task checklist. First club: Prince Waikiki.
- **Devices.** The cart tablet is the staff device. Admins mostly use a desktop. Phones and tablets held upright get a compact layout (section 13).
- **General, not club-specific.** Nothing about one club is written into code. Club-specific things (the hole layout, the task list, the duties, the pin patterns) are data that an admin can change, so another club can start from the defaults.
- **Time.** The developer works in Mountain time. Dates travel through the app as `YYYY-MM-DD` strings and are only turned into dates in `scheduleDates.js`, from local calendar fields. **The checklist's day follows the course's own timezone** (`courses.timezone`, Pacific/Honolulu for now), worked out on the server, so a check made late in the afternoon never lands on tomorrow. The schedule and the clock still use the device's date, and moving them over is a backlog item.

## 2. Roles and job titles (Built)

| Role | Job titles |
|---|---|
| admin | superintendent, assistant_superintendent, master_mechanic |
| staff | operator, greenskeeper, landscaper, mechanic, office_admin |

- The **server derives the role from the job title** (`backend/internal/models/job_title.go`). A role sent by the client is ignored. The role is compared exactly: `Admin` is not `admin`.
- `gardener` was renamed `greenskeeper` and is no longer a valid title.
- **Admins** edit features, the task list, and the weekly plan (all three admin titles, unless that is narrowed later). **Staff** are read-only except for checking tasks (section 7.3).
- **The server enforces every rule.** The frontend only mirrors a rule to decide what to show.

## 3. Sessions, clocking in, and the clock gate (Built)

### The rule

Information about you and your own time stays open before you clock in. **Work is gated.** Staff must be clocked in to reach anything that is work. Admins are exempt. The server enforces it. Every new endpoint is classified when it is added, and the decision is written down:

| Kind | Endpoints | Rule |
|---|---|---|
| Open (any logged-in person) | `GET /me`, `GET /api/my-schedule`, `POST /clock-in`, `POST /clock-out`, `POST /api/change-password` | On or off the clock |
| Gated (staff must be clocked in) | `GET /api/course`, `GET /api/hole-tasks`, `GET /api/holes/{holeId}/marks`, `PUT /api/marks/{featureId}/{taskId}`, `DELETE /api/marks/{featureId}/{taskId}`, `GET /api/course-tasks`, `PUT /api/course-task-marks/{taskId}`, `DELETE /api/course-task-marks/{taskId}`, `GET /api/equipment`, `PUT /api/equipment/{id}`, `GET /api/schedule`, `GET /api/roster` | 403 `clock in required` otherwise |
| Admin-only | creating users, creating, repeating, editing, and deleting shifts | 403 for staff, and admins are never held at the gate |

- "Clocked in" means a `clock_entries` row with `clock_out IS NULL`. A forgotten clock-out still counts as clocked in (the fix is parked, section 15).
- `/me` reports `clocked_in` and `clocked_in_since` (the time of the open entry, or null).
- Sessions are a cookie that expires after 7 days.

### What staff see

- **The clock-in screen.** Staff who are not clocked in see a modal that cannot be dismissed. It shows a welcome, today's shift, their own Sunday-to-Saturday week, Clock in, Change password, and Log out. If their schedule fails to load, they can still clock in.
- **While held**, the pages are not rendered and the sidebar's course request waits, so nothing fires a request that would be refused.
- **After clock-in**, the top bar shows "On the clock · 3h 12m" with Clock out (it asks first). Admins who are not clocked in get a Clock in button there, since they never meet the screen.
- **Clocking out.** Staff are logged out as well as clocked out, so the next person on a shared tablet does not find them signed in or clock in as them. Admins stay logged in, and their control flips to Clock in. If clocking out works but logging out fails, the clock-in screen appears.
- **If the server says `clock in required`** during a session, the app asks who is clocked in again, so the clock-in screen appears on its own.
- **Only a real 401 signs someone out.** A dropped connection or a server error does not. The newest check of "who am I" always wins over a slower older one.

### Changing a password

- Anyone logged in, on or off the clock. It is on the clock-in screen and in the top bar.
- Needs the current password. The new one is at least 8 characters (counted as a person counts, so an emoji is one), at most 72 bytes (bcrypt's limit), not only spaces, and different from the current one. No special-character rules.
- A wrong current password is a **403**, not a 401, because the app reads a 401 as "your session is gone."
- The person's **other sessions end** and this one stays.
- Not built: resetting a forgotten password, and "must change password at first login." Both belong with user management (section 15).

## 4. Schedule (Built)

- Weeks start on Sunday. Range queries take a start and end and are limited to 62 days.
- Admins create, repeat, edit, and delete shifts. A repeat skips dates that already have a shift. A delete takes up to 200 ids.
- **A person can have two shifts in one day** (leaving for an appointment and coming back, or a split day). There is no policing of hours and no overlap check. An optional warning for overlapping or very long days is on the backlog.
- `GET /api/my-schedule` returns only the logged-in person's shifts and is open before clock-in.

## 5. Course structure (Built)

- Our `courses` table is **the club** (Prince Waikiki). Its **`layouts`** are the courses people play: "Course A", "Course B", "Course C", each with a code letter used in hole labels like `C7`.
- A club with one layout shows "Hole 7". The sidebar shows "27 holes · 3 courses" only when there are several layouts.
- Holes belong to a layout, are unique per layout, and have a number of 1 or more. Any club shape works: one to 36 holes, and counts that are not multiples of 9.
- Each layout has a `front_hole_count`, which splits it into Front and Back (for Prince Waikiki, holes 1 to 5 and 6 to 9). The hole page says "Course C · Back C".
- **Amenities belong to the club.** An amenity may point at a hole (the comfort stations sit on A5, B6, and C7), and that link is cleared if the hole goes away.
- **The club has a timezone,** `Pacific/Honolulu` by default. The database refuses a name it does not know. It decides what day it is for the checklist (section 7.4). There is no editor for it yet (roadmap step 16).
- Prince Waikiki dev data: three nines of 9 holes, par 36 each, yardages 3,514, 3,600, and 3,649 (10,763 total).
- `GET /api/course` returns `layouts` with their holes, each hole with its features (section 6), plus an older flat `holes` list that is still sent and is to be removed (roadmap step 17).

## 6. Hole features (Built, roadmap step 6)

- **Features are the nouns on a hole. Tasks are the verbs.** A hole's checklist for a day is its features combined with the task list.
- **The standard features** are the tee box, the par 3 tee box, the fairway, the approach, the rough, the green, and numbered bunkers.
- **Every hole has exactly one fairway.** The par 3 tee box plays to that same fairway, so there is no separate fairway for it. **Every hole has a par 3 tee box.**
- **A database trigger gives every new hole the standard six features** (everything except bunkers) at the moment the hole is created, so a hole can never exist without them. Existing holes were backfilled by the migration.
- **Bunkers** are counted per hole and numbered from 1. A hole with none has no Bunkers area.
- **Bunker counts are seeded for now.** Editing them in the app waits for the admin editors (roadmap step 16). Until the real counts are supplied, the seed uses a placeholder pattern of 2 to 5 per hole, clearly marked as placeholder data. The seed is `backend/seed/dev_bunkers.sql`, and it runs after `dev_course.sql`, which rebuilds the holes and their bunkers.
- **The server sends each hole's features** with `GET /api/course`, in the courses' holes and in the older flat list. They come in a fixed order, the standard six in the order above and then the bunkers by number. Each has an id, a type, and a position, and a hole with none gets an empty list.
- **Each task names the kind of feature it belongs to**, and a hole's checklist has only the tasks of the features it has. A hole with no bunkers has no Bunkers area, and a hole with four has four sections, each numbered by the bunker's own position.
- The approach has no tasks yet.

## 7. The daily hole checklist

### 7.1 The task list (Built, roadmap step 7)

Seeded from Prince Waikiki. G is greenskeeper and O is operator. The duty is who is answerable (section 8). The order below is the stored order.

| Area | Section | Task | May check | Duty |
|---|---|---|---|---|
| Tee box | Tee box | Cleared | G | Greenskeeper tasks |
| Tee box | Tee box | Collect garbage | G | Greenskeeper tasks |
| Tee box | Tee box | Mowed | O | Tees and fairways |
| Tee box | Par 3 tee box | Cleared | G | Greenskeeper tasks |
| Tee box | Par 3 tee box | Mowed | O | Tees and fairways |
| Fairway | (none) | Fairway mowed | O | Tees and fairways |
| Fairway | (none) | Cart signs | G | Greenskeeper tasks |
| Fairway | (none) | Fairway sprayed | O | Spraying |
| Rough | (none) | Rough mowed | O | Rough |
| Bunkers | each bunker | Raked by machine | O | Bunkers |
| Bunkers | each bunker | Raked by hand | G | Greenskeeper tasks |
| Green | (none) | Pin placement | G | Greenskeeper tasks |
| Green | (none) | Ball marks | G | Greenskeeper tasks |
| Green | (none) | Top dress | G | Greenskeeper tasks |
| Green | (none) | Mowed | O | Greens |
| Green | (none) | Rolled | O | Rolling |
| Green | (none) | Sprayed | O | Spraying |

- That is 15 tasks on a hole with no bunkers, plus 2 per bunker (21 with three).
- **Collect garbage** is a greenskeeper task on every hole, in the Tee box section after Cleared, since it is a tee box task.
- **The list lives in two tables.** `duties` has a code, a name, and an order. `hole_tasks` has a short code, the kind of feature it needs (section 6), a name, the job titles that may check it, its duty, and an order. The job titles may be an empty list, which means only admins may check it. The code never changes when a task is renamed, so later records can refer to it.
- **A task is made once for each feature of its kind on a hole**, which is why the bunker tasks repeat for every bunker and nothing else does.
- **Areas and sections are not stored.** They follow from a task's feature type. The tee box and the par 3 tee box each get a section under the Tee box area, a bunker's section is "Bunker N" by its own position, and everything else has none.
- **The default list is `backend/seed/default_tasks.sql`,** safe to rerun and run by hand like the other seeds. Rerunning it puts the tasks and duties it lists back to these defaults, so it must not be rerun once the superintendent can edit them (roadmap step 16).
- **`GET /api/hole-tasks`** sends the duties and the tasks in order. It is gated (section 3).
- **Landscaper tasks are course-wide**, not per hole. They belong to the whole course, like flowers and bushes around the clubhouse. They have their own "Course tasks" block on the Course page, built in roadmap step 10 (section 7.7). A link to an amenity is not built.
- The club keeps **one task list** attached to feature types. Admins edit it from the app (roadmap step 16) and staff cannot. A new club starts from this default list.

### 7.2 Which tasks are on for a day (Decided)

- **Tasks carry no scheduling rules.** There is no "every other day," no "not on weekends," and no per-task frequency. Every task can happen every day. This was tried and deliberately removed, to keep tasks general across clubs.
- **The superintendent plans each week.** For the coming week they tick which tasks are on for each day, in a grid of tasks against days. A "copy to next week" action saves retyping. A task with no plan for a day stays on.
- **Weekends are just a plan.** Example for Prince Waikiki: operators do only the greens mowing and the machine bunker rake, and greenskeepers do the tee box and green tasks, with no hand raking and no par 3 tasks. One greenskeeper covers all nine holes of Course C (an assignment shortcut, section 8).
- Built in roadmap step 16, with the editors.

### 7.3 Who may check, set aside, and undo (Built; the server enforces it and the page mirrors it)

- Anyone whose job title is on a task's list may check it **on any hole**. Any greenskeeper may check any greenskeeper task, and any operator any operator task. Admins may check anything.
- **The server enforces it.** Staff must also be clocked in, and admins are exempt from that. A person who may not check a task gets a 403 whose message says so, in words that are never the clock-in message, because the app brings up the clock-in screen when it sees that one.
- **Everyone sees every task.** People who may not check a task see it dimmed in place with a lock that says who it is for. Landscapers, mechanics, and office admins view only.
- **It is an honor system.** Each person checks off only their own work. The people named under "Responsible today" are answerable if something is missed. Permission and responsibility are separate things.
- **Not today** is available on every open task, to anyone who may check it. A task set aside counts as accounted for.
- **Undo** takes back a check or a "not today." Anyone who may check the task may undo it, whoever made the mark.
- The role that a task sits under in the layout is the first job title it names. Who may actually check it is decided by the permission rule, not by the column.

### 7.4 Marks (Built: the server in roadmap step 8, the page in step 9)

- A mark is `done` or `not_today`, with who made it and when. A task with no mark is open. There is one mark for a task on a feature of a hole on a day, and a bunker's task is marked on that bunker's own feature, which is how it knows which bunker.
- **Only the latest state is kept.** Undoing deletes the mark, so there is no history of who marked and undid what. With an honor system and 14-day retention that is enough, and a history is parked (section 15).
- **The first tap wins.** The first person to mark a task stays on record. Marking it the same way again changes nothing and answers with the mark that is there. Marking it the other way is a **409** ("already marked, undo it first"), so two people tapping at the same moment on different tablets cannot overwrite each other, and the one who lost is shown who has it.
- **Undo is never an error.** Undoing a task nobody marked succeeds, since the page may be a moment behind.
- **No backdating.** The page never sends a date. A mark is always for the club's own today, from the course's timezone (section 5), and the server works it out in SQL as `(now() AT TIME ZONE courses.timezone)::date`.
- **What the server refuses:** a malformed id is a 400, never a 500. An unknown feature or task is a 404. A task for another kind of feature than the one named (a green task on a tee box) is a 400. A body without a status of exactly `done` or `not_today` is a 400.
- **The routes** (all gated, section 3): `GET /api/holes/{holeId}/marks` sends the club's date and today's marks for one hole, each with the feature, the task, the status, who made it (id and name), and when. `PUT /api/marks/{featureId}/{taskId}` takes `{"status": "done"}` or `{"status": "not_today"}` and answers with the mark. `DELETE` on the same path undoes it.
- **When a page learns about other people's checks:** when a hole is opened, and after each of the person's own taps. There is no timer and no refresh when the tab regains focus, so a tablet that is left alone makes no requests. The first-tap-wins rule means a page that is behind can never overwrite anyone.
- **The page never works out a mark itself.** It sends the change, and then it shows what the server says.
- The screen shows the person's **name**. The id is used only to tell "is this me?", so the row says "You · 6:12am" instead of a name. The made-up people under Responsible today have ids that start with `sample-`, so they can never be mistaken for the person looking.
- **Times show in the device's own clock**, so a tablet at the course shows the course's time.

### 7.5 A hole is completed (Decided, roadmap step 12)

- **Automatically** when every task on the hole is done or set aside, and there is at least one task.
- **Or by hand** by the people listed under "Responsible today" for that hole, and by admins. It records who did it and how many tasks were skipped.
- Resets daily.
- The "Not completed" chip at the top of the hole page becomes the control: tapping it toggles for people who may, and it is only a status for everyone else. Hole cards on the Course page show progress and a completed mark.

### 7.6 How the checklist is laid out (Built)

- **Role columns.** Greenskeeper tasks on the left, operator tasks on the right. Any other role follows, and tasks that name no role go in an Other column. The viewer's own column carries a "Your tasks" tag, and an admin's columns are all theirs.
- **Area labels run vertically down the left edge** (Tee box, Fairway, Rough, Bunkers, Green). Sections (Tee box, Par 3 tee box, Bunker 1, and so on) are thin sub-headings across both columns, and an area with no tasks is left out.
- **Color.** Greenskeeper boxes are green and operator boxes are amber. A task you may not check keeps its color, paler. A task set aside is gray. Color never carries the meaning alone. Role chips appear only on the "Responsible today" card.
- Real checkboxes, with names like "Bunkers, Bunker 2: Raked by hand." "Not today" and "Undo" buttons are the same width.
- On a narrow screen the columns stack and each stacked group gets a small role label.
- **The hole page** uses the full width. Order: back link, header, par and yardage, "Responsible today" with a note that its people are samples, "Checks for" the club's day, the checklist, then amenities (left) with Notes to come (right). Headings nest: hole title h2, page sections h3, area labels h4, section titles h5. The page loads the course and the task list together, and the checklist then loads the hole's marks. If the task list cannot be loaded, it still shows the hole and its amenities, with a message where the checklist would be.
- **The checklist is live (roadmap step 9).** It holds back until the hole's marks arrive, since a page of empty boxes would look like nothing was done. A tap shows Saving… on that row, which cannot be tapped again, and when the server has answered the page reloads the hole's marks, so what is shown is always what the server says. A short message appears on the row, with a Dismiss button, if someone else got there first (naming them), if the person may not check the task, or if it did not save. If the marks cannot be loaded the page says so, with a Try again button. When to reload is in section 7.4.
- **The people under Responsible today are still samples,** with a note saying so, until roadmap step 11.

### 7.7 Course tasks (Built, roadmap step 10)

Course-wide tasks that belong to the whole club, not to a hole: mowing the grounds, edging, gardening, and so on. Landscapers and greenskeepers check them.

- **The list lives in two tables.** `course_tasks` has a short code (lowercase letters, digits, and underscores, starting with a letter), a name, the job titles that may check it, and an order. The job titles may not be an empty list here, and a code is unique within a course. `course_task_marks` holds one mark per task per day, with its status, who made it, and when. A mark goes when its task goes, and a person who has marked something cannot be deleted.
- **The default list is `backend/seed/default_course_tasks.sql`,** safe to rerun and run by hand like the other seeds. In order: Mowing, Edging, Wear Repair, Irrigation management, Gardening, Pruning, General Clean up, and Garbage, each for landscapers and greenskeepers. It adds the list to every course. Like `default_tasks.sql`, rerunning it puts the tasks back to these defaults, so it must not be rerun once the superintendent can edit them (roadmap step 16).
- **Who may check:** anyone whose job title is on the task's list, and admins. This is the same rule as a hole's tasks (section 7.3), and the server uses the same code for it. Everyone sees every task, and a person who may not check one sees it dimmed with a lock.
- **The marks work like a hole's marks** (section 7.4), for the same reasons: the first tap wins, the other status is a 409 ("already marked, undo it first"), undo is never an error, there is no backdating, and the day is the club's own, worked out in SQL from the course's timezone. A mark is deleted once its day is more than 14 days behind the club's today, in the same daily cleanup as a hole's marks (section 12).
- **The routes** (all gated, section 3): `GET /api/course-tasks` sends the club's date, the tasks in order with the job titles that may check each, and today's marks, each with who made it and when, all in one answer. `PUT /api/course-task-marks/{taskId}` takes `{"status": "done"}` or `{"status": "not_today"}` and answers with the mark. `DELETE` on the same path undoes it. A malformed id is a 400, an unknown task is a 404, and a bad status is a 400. Like `GET /api/course`, the list takes the first course in the table (backlog: scope queries by `course_id`).
- **The page** shows a Course tasks block on the Course page, below the courses and above the amenities, with the same rows as a hole's checklist (Saving…, a short message with Dismiss, and Try again if the list cannot be loaded). It loads when the page opens and after each of the person's own taps, with no timer, like a hole's marks. The shared loading logic is `useMarksEngine`, with `useHoleMarks` and `useCourseTaskMarks` on top of it.
- **The real task list is still to come.** The default list is a starting point from the club, and admins will edit it in roadmap step 16.

## 8. Duties and who is responsible

- **Duties** group tasks by who is answerable: Greenskeeper tasks, Bunkers, Greens (mowing), Rolling, Spraying (the chemical work), Rough, and Tees and fairways. They are stored in the `duties` table (section 7.1).
- **Operators hold duties across the whole club.** There is one person per duty, usually "their" job, especially senior staff. Others may cover bunkers or greens depending on staffing, so assignment has to be loose:
  - a **standing person** for each duty, set once
  - a **change for a single day** by an admin
  - a duty may be **unassigned** and shows "Not assigned"
  - one person may hold **several duties**, and a duty may list **several people**
- **Greenskeepers are assigned per hole.** One greenskeeper does all the greenskeeper tasks of their assigned hole. Defaults to assign in bulk: Front or Back of a course (for example, Front C is C1 to C5), or the whole course (a weekend greenskeeper covers all of C).
- **The "Responsible today" card** lists each duty with its people and their role chip, with "(you)" beside the viewer, matched by id. It shows nothing when there are no duties.
- Real assignments come in roadmap step 11. Until then the card uses sample people, with a note saying so, and the person looking takes one duty that fits their title.

## 9. Pin position (Decided, roadmap step 13)

- **Diagram.** A circle with one vertical line and two horizontal lines in thirds, back of the green at the top, and today's section shaded. Six sections, numbered 1 to 6 in reading order from the back left.
- **Each hole number from 1 to 9 has its own fixed numbering pattern**, shared across Courses A, B, and C. The patterns are made once at setup, editable by the superintendent, and never reshuffled. Development patterns for holes 1 to 9: 3,2,5,1,4,6 / 1,6,2,5,4,3 / 6,5,1,3,2,4 / 2,4,6,3,1,5 / 5,1,4,6,3,2 / 4,3,1,2,6,5 / 6,2,3,5,1,4 / 1,5,6,4,2,3 / 3,6,4,1,5,2.
- **One club-wide count from 1 to 6 advances every calendar day,** and every hole uses the same number that day. The superintendent sets "day 1" and restarts the count in one place. It overwrites an anchor, with no history.
- Shown as a "Pin today" tile on the hole page, which opens the diagram when tapped.

## 10. Green mow direction (Decided, roadmap step 14)

- One club-wide rotation. Every green is cut in the same direction each day.
- It steps one clock hour a day: 6 to 12, then 7 to 1, and so on.
- Drawn as a small clock face showing only the two numbers with an arrow from the first to the second, so the direction is visual.
- **Open:** whether the cycle is 6 days or 12, and where it sits on the page (section 16). It was left off the hole page for now because the row was getting crowded.

## 11. Notes and photos

- **Now:** a placeholder block only. Categories (damage, items missing, dryness, wetness), a note field, and an Add photo button, all labeled "not saved yet."
- **Later (roadmap step 16):** real notes and photos with file storage.

## 12. Retention

- **14 days** for daily checklists, notes, and photos, then they are deleted automatically.
- **For checklist marks this is built.** A mark is deleted once its day is more than 14 days behind the club's today, so a mark from exactly 14 days ago is still kept. The server does it when it starts and then once a day (section 14). **Course task marks follow the same rule** (section 7.7), in the same daily run. Notes and photos will follow the same 14 days when they exist.
- Clock and schedule records are separate. They may have legal retention rules, so check with the club and payroll before deleting anything.

## 13. Layout and devices (Built)

- **Desktop and tablets turned sideways:** a sidebar beside the page. The sidebar is sticky.
- **Phones, narrow windows, and tablets held upright:** the sidebar becomes a strip across the top (app and course names on one line, the three links in a row). The condition is a width of 820px or less, or portrait orientation and 1100px or less. It lives in three CSS files (`AppLayout.css`, `SideNav.css`, `TopBar.css`), which must be changed together.
- Touch targets are at least 44px.
- A hamburger menu for the clock status, clock in and out, change password, and log out is planned for the top bar (roadmap step 21).
- Design references are on the canvas at https://claude.ai/artifact/M1oRNKCFQVdXPjozGoUMMr (three versions of the hole page; the third, with area labels down the left, was chosen).

## 14. Engineering decisions

- **Stack.** Go with chi and pgx, goose migrations, and Postgres in Docker. React with Vite, react-router-dom, Vitest, React Testing Library, and oxlint. Details are in `AGENTS.md`.
- **Tests accompany every feature**, and each new test is proven by a deliberate break check. No tests that only guard CSS or layout.
- **Backend tests.** Every test starts with exactly one of `setUpStaff`, `setUpClockedInStaff`, or `setUpAdmin`, because each wipes the database. Suites run with `-p 1` because they share one database. A new table is added to the `TRUNCATE` list in `testutil.SetupTestDB`.
- **Migrations are applied to both databases** (`golf_maintenance` and `golf_maintenance_test`).
- **The club's day is worked out in SQL from the course's timezone,** never with `CURRENT_DATE` or the server's clock, because the database runs in UTC. The tests build their dates the same way, so they do not depend on when they are run.
- **Background jobs live in `backend/internal/jobs`.** `RunEvery` runs a job once at startup and then on an interval until it is stopped, and `main.go` uses it for the 14-day mark cleanup, once a day. The cleanup deletes old hole marks and old course task marks in one run, and a problem with one kind never stops the other. A job logs its problems and never stops the server. Clearing expired sessions can use the same runner.
- **Secrets stay out of git.** `.env` files and curl cookie files are ignored. Curl cookie jars go in `/tmp`. The cookie files were once tracked and are not anymore.
- **File names.** Never two files whose names differ only by capitalization. macOS ignores case, and Vite resolves the wrong file.
- **Errors.** A failed API request throws an error that carries its status. Two lint warnings are accepted, both `react(set-state-in-effect)`: `AuthContext.jsx` and `useMarksEngine.js` (the loading logic that `useHoleMarks` and `useCourseTaskMarks` share). Each loads data when something opens and sets state only after the answer arrives, which is what an effect is for, and every way of quieting the warning makes the code worse.
- **Dev data.** `backend/seed/dev_seed.sql` makes 21 staff (20 Star Wars crew and a landscaper, `newstaffer@example.com`, all with the password `password123`) and no admin. `backend/seed/dev_course.sql` makes Prince Waikiki, and `backend/seed/dev_bunkers.sql` gives its holes placeholder bunkers and must run after it. `backend/seed/default_tasks.sql` loads the default duties and hole tasks and `backend/seed/default_course_tasks.sql` loads the default course tasks, and both can run at any time. The dev database also has an admin, `test@example.com`, that was made by hand and that the seeds do not create (see section 16).
- Security headers such as `X-Content-Type-Options: nosniff` on every response are on the deployment list.

## 15. Parked (decided to do later)

- Forgotten clock-out: auto-close or notices (an idea: a 10-hour rule).
- Email and text alerts.
- Language support (last).
- User management screens, including resetting a forgotten password and "must change your password at first login."
- Timesheets and time off.
- Deployment: HTTPS, security headers, backups, and an offline mode.
- A weather and conditions panel (National Weather Service, height of cut, direction).
- A course map or drawing tool, and a people-on-holes view.
- A short PIN or badge login for shared tablets, and an automatic log-out after inactivity (roadmap step 19).
- Hole images: whether on the details page only (recommended, since nine-across cards are too small) or on the cards, and where they come from (club photos, drawn shapes, or none).
- A history of who marked and undid what on the checklist, and looking at past days' checklists (the admin board in step 22 may want them). Neither is built, since only the latest state of each mark is kept (section 7.4).
- A page picking up other tablets' checks by itself, with a timer or when the tab regains focus. It was decided against for now (section 7.4), and it would be a small change inside `useMarksEngine` if it turns out to be a nuisance, and it would cover the hole page and the course tasks together.

## 16. Open questions

- **Weekly plan:** should a week with no plan be all-on, or carry last week's plan forward?
- **Plan edits:** do they take effect from the next day, with an option to apply them to today as well (for a mid-day decision like rain)?
- **Weekend cart signs:** do they stay on? The weekend example does not mention them.
- **Green mow cycle:** after 11 to 5, does it go 12 to 6 (a 12-day cycle) or start over at 6 to 12 (a 6-day cycle)? And where on the hole page does it sit (a tap-to-open tile, a "Today's setup" strip, or a mini clock)?
- **Real bunker counts** for all 27 holes.
- **The real course task list** (the default in section 7.7 is a starting point), and whether any task should link to an amenity. A link is not built.
- **Who may edit tasks:** all three admin titles (the current assumption), or only the superintendent.
- **Manual completion:** confirm that "the people listed on a hole's card, plus admins" is the right group.
- **Hole images:** placement and source (section 15).
- **Legal retention** for clock and schedule records.
- **Dev seed and the admin:** the dev database has an admin, `test@example.com`, made by hand, with a password that is not the seed's `password123`. The seeds create no admin, so a fresh setup has none. Should `dev_seed.sql` create one, or is a hand-made admin the intended way?

## 17. Change log

- 2026-11-11: First version, written from the planning conversation.
- 2026-11-11: Conventions and stack details moved from `CLAUDE.md` to `AGENTS.md`. No decision changed.
- Early November 2026: removed per-task scheduling ("every other day," "not on weekends") in favor of a weekly plan the superintendent edits. Tee box tasks became Cleared and Mowed in two sections. The checklist moved to role columns with area labels down the left.
- 2026-11-13: Hole features built (roadmap step 6): a `hole_features` table, a trigger that gives every hole the standard six, placeholder bunker counts for the dev course, the server sending each hole's features, and the checklist built from them. Each task now names the kind of feature it belongs to.
- 2026-11-13: Corrected section 14. `dev_seed.sql` creates no admin, and the question of whether it should moved to section 16.
- 2026-11-15: The task list moved into the database (roadmap step 7): `duties` and `hole_tasks` tables, the default list as `default_tasks.sql`, and `GET /api/hole-tasks`, which is gated. Areas and sections are worked out from a task's feature type, and Collect garbage moved into the Tee box section after Cleared.
- 2026-11-17: The daily checklist backend (roadmap step 8): checklist marks are stored per task, feature, and day, and the server enforces who may check, with the first tap winning and a 409 for the other status. The checklist's day follows the course's timezone, Hawaii for now, and marks are deleted 14 days after their day. The three marks routes are gated.
- 2026-11-18: The checklist went live (roadmap step 9): the hole page loads each hole's marks from the server and saves every check, not today, and undo through it, reloading the marks after each tap and not on a timer. The mark cleanup moved from every hour to once a day, and a second lint warning was accepted for loading marks when a hole opens.
- 2026-12-03: Course tasks (roadmap step 10): the club's course-wide tasks for landscapers and greenskeepers, in `course_tasks` and `course_task_marks`, with the default list as `default_course_tasks.sql`. `GET /api/course-tasks` and the two course task marks routes are gated, and they follow the same rules as a hole's marks (section 7.7). The daily cleanup also deletes old course task marks. The shared marks loading moved into `useMarksEngine`, and the accepted lint warning moved there from `useHoleMarks.js`. The landscaper placeholder line in section 7.1 became section 7.7.
