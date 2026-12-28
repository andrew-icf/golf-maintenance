import { useEffect, useMemo, useState } from 'react'
import { api } from '../../api'
import {
  addDays,
  addWeeks,
  formatShortDate,
  formatWeekRange,
  getWeekDates,
  getWeekStart,
} from '../schedule/scheduleDates'
import { AssignmentPicker } from './AssignmentPicker'
import { AssignmentsTable } from './AssignmentsTable'
import { choicesFor, describeChangeCount, peopleWithTitle } from './assignmentPeople'
import {
  buildAssignmentGrid,
  buildSaveEntries,
  countChanges,
  emptyEdits,
  resolveCell,
  setCellEdit,
  setPeopleOnDays,
} from './assignmentsGrid'
import './AssignmentsView.css'

const NO_CLUB_DATE_MESSAGE = 'Could not tell which day it is at the club.'

function pickerTitle(row, date) {
  return date === null ? `${row.name}: standing people` : `${row.name}, ${formatShortDate(date)}`
}

export function AssignmentsView() {
  const [clubToday, setClubToday] = useState('')
  const [weekStart, setWeekStart] = useState('')
  const [loadedWeek, setLoadedWeek] = useState(null)
  const [refreshCount, setRefreshCount] = useState(0)
  const [users, setUsers] = useState(null)
  const [weekError, setWeekError] = useState('')
  const [usersError, setUsersError] = useState('')
  const [saveError, setSaveError] = useState('')
  const [isSaving, setIsSaving] = useState(false)
  const [edits, setEdits] = useState(emptyEdits)
  const [picking, setPicking] = useState(null)

  // Today comes from the server, since the club's day is not always the one on this device
  useEffect(() => {
    api
      .getAssignments()
      .then((answer) => {
        if (typeof answer?.date !== 'string' || answer.date === '') {
          throw new Error(NO_CLUB_DATE_MESSAGE)
        }
        setClubToday(answer.date)
        setWeekStart(getWeekStart(answer.date))
      })
      .catch((requestError) => setWeekError(requestError.message))

    api
      .getUsers()
      .then(setUsers)
      .catch((requestError) => setUsersError(requestError.message))
  }, [])

  useEffect(() => {
    if (!weekStart) {
      return undefined
    }

    // A slow answer for a week the person has already left must not replace the week on screen
    let isCurrent = true

    api
      .getAssignments(weekStart, addDays(weekStart, 6))
      .then((answer) => {
        if (isCurrent) {
          setLoadedWeek({ weekStart, answer })
          setWeekError('')
        }
      })
      .catch((requestError) => {
        if (isCurrent) {
          setWeekError(requestError.message)
        }
      })

    return () => {
      isCurrent = false
    }
  }, [weekStart, refreshCount])

  const operators = useMemo(() => peopleWithTitle(users, 'operator'), [users])

  if (!weekStart) {
    return weekError ? (
      <p role="alert" className="error">{ weekError }</p>
    ) : (
      <p className="status">Loading assignments...</p>
    )
  }

  const grid = loadedWeek?.weekStart === weekStart ? buildAssignmentGrid(loadedWeek.answer, weekStart) : null
  const thisWeekStart = getWeekStart(clubToday)
  const changeCount = countChanges(edits)
  const pickedRow = grid && picking ? grid.duties.find((row) => row.id === picking.id) : undefined
  const pickedCell = pickedRow ? resolveCell(pickedRow, picking.date, edits) : null

  function goToWeek(newWeekStart) {
    setWeekError('')
    setPicking(null)
    setWeekStart(newWeekStart)
  }

  function handleApply(people) {
    setEdits(setCellEdit(edits, pickedRow, picking.date, { people }))
    setPicking(null)
  }

  function handleApplyToWeek(people) {
    setEdits(setPeopleOnDays(edits, pickedRow, getWeekDates(weekStart), people, grid.clubToday))
    setPicking(null)
  }

  function handleDiscard() {
    setEdits(emptyEdits())
    setSaveError('')
  }

  async function handleSave() {
    setSaveError('')
    setIsSaving(true)

    try {
      await api.saveAssignments(buildSaveEntries(edits))
      setEdits(emptyEdits())
      setLoadedWeek(null)
      setRefreshCount((current) => current + 1)
    } catch (requestError) {
      // The server refuses a whole save or none of it, so the changes stay to be fixed and tried again
      setSaveError(requestError.message)
    } finally {
      setIsSaving(false)
    }
  }

  return (
    <div className="assignments-view">
      <div className="assignments-toolbar">
        <div className="week-nav">
          <button type="button" aria-label="Previous week" onClick={ () => goToWeek(addWeeks(weekStart, -1)) }>
            ‹
          </button>
          <div className="week-nav-center">
            <span className="week-nav-label">{ formatWeekRange(weekStart) }</span>
            <button
              type="button"
              className="this-week-button"
              onClick={ () => goToWeek(thisWeekStart) }
              disabled={ weekStart === thisWeekStart }
            >
              This week
            </button>
          </div>
          <button type="button" aria-label="Next week" onClick={ () => goToWeek(addWeeks(weekStart, 1)) }>
            ›
          </button>
        </div>

        <div className="assignments-savebar">
          <span className={ changeCount > 0 ? 'assignments-change-count has-changes' : 'assignments-change-count' }>
            { describeChangeCount(changeCount) }
          </span>
          <button type="button" onClick={ handleDiscard } disabled={ changeCount === 0 || isSaving }>
            Discard changes
          </button>
          <button
            type="button"
            className="primary"
            onClick={ handleSave }
            disabled={ changeCount === 0 || isSaving }
          >
            { isSaving ? 'Saving…' : 'Save changes' }
          </button>
        </div>
      </div>

      { saveError && <p role="alert" className="error">{ saveError }</p> }
      { weekError && <p role="alert" className="error">{ weekError }</p> }
      { usersError && <p role="alert" className="error">{ `Could not load the people: ${usersError}` }</p> }
      { !grid && !weekError && <p className="status">Loading week...</p> }

      { grid && grid.duties.length === 0 && <p className="status">There are no duties to assign.</p> }
      { grid && grid.duties.length > 0 && (
        <section className="assignments-section">
          <h3 className="assignments-section-title">Duties</h3>
          <AssignmentsTable
            label="Duty assignments"
            rowTitle="Duty"
            rows={ grid.duties }
            days={ grid.days }
            edits={ edits }
            canPick={ Boolean(users) && !usersError }
            onPick={ (row, date) => setPicking({ kind: row.kind, id: row.id, date }) }
          />
        </section>
      )}

      { pickedRow && (
        <AssignmentPicker
          key={ `${picking.kind}:${picking.id}:${picking.date ?? 'standing'}` }
          title={ pickerTitle(pickedRow, picking.date) }
          choices={ choicesFor(operators, pickedCell.people) }
          selectedIds={ pickedCell.people.map((person) => person.id) }
          isDay={ picking.date !== null }
          onApply={ handleApply }
          onApplyToWeek={ handleApplyToWeek }
          onClose={ () => setPicking(null) }
        />
      )}
    </div>
  )
}