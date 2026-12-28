import { useMemo } from 'react'
import { Checklist } from './Checklist'
import { ResponsibleToday } from './ResponsibleToday'
import { formatClubDate, marksFromServer } from './checklistMarks'
import { buildChecklistItems, listDuties } from './checklistTasks'
import { buildAssignedPeople } from './responsibleList'
import { useHoleMarks } from './useHoleMarks'
import './HoleChecklist.css'

// Who is responsible and today's checklist for one hole. The tasks follow the club's task list and
// the hole's features, and the checks come from the server. Who is responsible comes from the
// assignments the page loaded, and the checklist works without them. The hole page keys this by hole.
export function HoleChecklist({ holeId, user, features, taskList, assignments, assignmentsError }) {
  const items = useMemo(() => buildChecklistItems(features, taskList), [features, taskList])
  const { status, date, serverMarks, error, pendingIds, notice, check, skip, undo, retry, dismissNotice } =
    useHoleMarks(holeId)
  const marks = useMemo(() => marksFromServer(items, serverMarks), [items, serverMarks])
  const assignedPeople = useMemo(() => buildAssignedPeople(assignments, holeId), [assignments, holeId])
  const duties = listDuties(items, taskList?.duties)
  const clubDate = formatClubDate(date)

  return (
    <>
      {/* No people at all means the assignments have not arrived or were not usable, so no list */}
      { assignedPeople.size > 0 && <ResponsibleToday duties={ duties } assignments={ assignedPeople } user={ user } /> }
      { assignmentsError && duties.length > 0 && (
        <p role="alert" className="error">{ `Could not load who is responsible: ${assignmentsError}` }</p>
      )}

      { status === 'loading' && <p className="status">Loading today’s checks…</p> }

      { status === 'error' && (
        <div className="hole-checklist-error">
          <p role="alert" className="error">{ `Could not load today’s checks: ${error}` }</p>
          <button type="button" className="hole-checklist-retry" onClick={ retry }>
            Try again
          </button>
        </div>
      )}

      { status === 'ready' && (
        <>
          { clubDate && <p className="hole-checklist-date">{ `Checks for ${clubDate}` }</p> }
          <Checklist
            items={ items }
            marks={ marks }
            user={ user }
            pendingIds={ pendingIds }
            notice={ notice }
            onCheck={ check }
            onSkip={ skip }
            onUndo={ undo }
            onDismissNotice={ dismissNotice }
          />
        </>
      )}
    </>
  )
}