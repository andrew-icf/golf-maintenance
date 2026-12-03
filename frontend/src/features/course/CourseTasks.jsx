import { useId, useMemo } from 'react'
import { useAuth } from '../auth/AuthContext'
import { ChecklistProgress } from '../hole/checklist/ChecklistProgress'
import { ChecklistRow } from '../hole/checklist/ChecklistRow'
import { formatClubDate, summarizeProgress } from '../hole/checklist/checklistMarks'
import { useCourseTaskMarks } from '../hole/checklist/useCourseTaskMarks'
import { buildCourseTaskItems, courseMarksFromServer } from './courseTaskRows'
import '../hole/checklist/Checklist.css'
import './CourseTasks.css'

// The club's tasks for the whole course, such as mowing and edging, with today's checks. They are
// the same rows as the hole checklist: anyone may see them, and only the people a task is for (and
// admins) may check it. The tasks and the checks come from the server.
export function CourseTasks() {
  const { user } = useAuth()
  const titleId = useId()
  const { status, date, tasks, serverMarks, error, pendingIds, notice, check, skip, undo, retry, dismissNotice } =
    useCourseTaskMarks()
  const items = useMemo(() => buildCourseTaskItems(tasks), [tasks])
  const marks = useMemo(() => courseMarksFromServer(items, serverMarks), [items, serverMarks])
  const summary = summarizeProgress(items, marks)
  const clubDate = formatClubDate(date)

  if (status === 'loading') {
    return <p className="status">Loading course tasks…</p>
  }

  if (status === 'error') {
    return (
      <div className="course-tasks-error">
        <p role="alert" className="error">{ `Could not load the course tasks: ${error}` }</p>
        <button type="button" className="course-tasks-retry" onClick={ retry }>
          Try again
        </button>
      </div>
    )
  }

  return (
    <section className="checklist" aria-labelledby={ titleId }>
      <ChecklistProgress
        summary={ summary }
        titleId={ titleId }
        title="Course tasks"
        headingLevel="h2"
        emptyText="There are no course tasks today."
        ruleText=""
      />
      { clubDate && <p className="course-tasks-date">{ `Checks for ${clubDate}` }</p> }

      { items.length > 0 && (
        <ul className="checklist-list tone-greenskeeper">
          {items.map((item) => (
            <ChecklistRow
              key={ item.id }
              item={ item }
              mark={ marks.get(item.id) }
              user={ user }
              label={ item.name }
              isSaving={ pendingIds.has(item.id) }
              notice={ notice?.itemId === item.id ? notice.message : undefined }
              onCheck={ check }
              onSkip={ skip }
              onUndo={ undo }
              onDismissNotice={ dismissNotice }
            />
          ))}
        </ul>
      )}
    </section>
  )
}