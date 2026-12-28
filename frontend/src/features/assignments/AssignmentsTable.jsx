import { describePeople } from './assignmentPeople'
import { resolveCell } from './assignmentsGrid'

function CellButton({ label, resolved, disabled, onClick }) {
  const classNames = ['assignments-cell']
  if (resolved.changed) {
    classNames.push('is-changed')
  }
  if (resolved.edited) {
    classNames.push('is-edited')
  }
  if (resolved.people.length === 0) {
    classNames.push('is-empty')
  }

  return (
    <button
      type="button"
      className={ classNames.join(' ') }
      aria-label={ `${label}: ${describePeople(resolved.people)}` }
      disabled={ disabled }
      onClick={ onClick }
    >
      { describePeople(resolved.people) }
    </button>
  )
}

function dayClassName(day) {
  return `assignments-day-${day.status}${day.isToday ? ' today' : ''}`
}

// A week of assignments: one row for each duty or hole, with its standing people and then each day.
// Only open days can be picked, and nothing can be picked while canPick is false.
export function AssignmentsTable({ label, rowTitle, rows, days, edits, canPick, onPick }) {
  return (
    <div className="assignments-grid-scroll">
      <table className="assignments-grid" aria-label={ label }>
        <thead>
          <tr>
            <th scope="col" className="assignments-row-title">{ rowTitle }</th>
            <th scope="col" className="assignments-standing">Standing</th>
            {days.map((day) => (
              <th key={ day.date } scope="col" className={ dayClassName(day) }>
                <span className="assignments-day-weekday">{ day.weekday }</span>{' '}
                <span className="assignments-day-date">{ day.monthDay }</span>
                { day.isToday && <span className="assignments-today">Today</span> }
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={ `${row.kind}:${row.id}` }>
              <th scope="row" className="assignments-row-title">{ row.name }</th>
              <td className="assignments-standing">
                <CellButton
                  label={ `${row.name}, standing` }
                  resolved={ resolveCell(row, null, edits) }
                  disabled={ !canPick }
                  onClick={ () => onPick(row, null) }
                />
              </td>
              {days.map((day) => (
                <td key={ day.date } className={ dayClassName(day) }>
                  <CellButton
                    label={ `${row.name}, ${day.weekday} ${day.monthDay}` }
                    resolved={ resolveCell(row, day.date, edits) }
                    disabled={ !canPick || day.status !== 'open' }
                    onClick={ () => onPick(row, day.date) }
                  />
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}