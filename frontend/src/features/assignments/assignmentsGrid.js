import { addDays, formatDayLabel, getWeekDates } from '../schedule/scheduleDates'

// How many days after the club's today a day can still be changed. The server enforces the same.
export const ASSIGNMENT_WINDOW_DAYS = 14

// 'past' days are locked. 'open' days, from today up to 14 days ahead, can be changed. 'ahead' days
// are further out than that, and are locked too. Dates are 'YYYY-MM-DD', so they compare as text.
export function dayStatus(date, clubToday) {
  if (date < clubToday) {
    return 'past'
  }
  return date > addDays(clubToday, ASSIGNMENT_WINDOW_DAYS) ? 'ahead' : 'open'
}

function isObject(value) {
  return value !== null && typeof value === 'object'
}

// The people in a list from the server, or from an edit: each person once, as { id, name }. Anything
// without an id is dropped, since it could not be saved.
function peopleList(list) {
  if (!Array.isArray(list)) {
    return []
  }

  const seenIds = new Set()
  const people = []

  for (const person of list) {
    if (!isObject(person) || typeof person.id !== 'string' || person.id === '' || seenIds.has(person.id)) {
      continue
    }
    seenIds.add(person.id)
    people.push({ id: person.id, name: typeof person.name === 'string' ? person.name : '' })
  }

  return people
}

// One row per duty or hole, with a cell for each date. A date the server did not send is taken as
// having no change, so it follows the standing people.
function rowsOf(entries, kind, idField, dates) {
  if (!Array.isArray(entries)) {
    return []
  }

  return entries
    .filter((entry) => isObject(entry) && typeof entry[idField] === 'string' && entry[idField] !== '')
    .map((entry) => {
      const standing = peopleList(entry.standing)
      const days = Array.isArray(entry.days) ? entry.days.filter(isObject) : []

      return {
        kind,
        id: entry[idField],
        name: typeof entry.name === 'string' ? entry.name : '',
        standing,
        cells: dates.map((date) => {
          const day = days.find((candidate) => candidate.date === date)

          return day && Array.isArray(day.people)
            ? { date, changed: day.changed === true, people: peopleList(day.people) }
            : { date, changed: false, people: standing }
        }),
      }
    })
}

// The week the screen shows, from the answer of GET /api/assignments for that week. Today is the
// club's own, taken from the answer. Without it nothing can be changed, so every day is locked.
export function buildAssignmentGrid(assignments, weekStart) {
  const answer = isObject(assignments) ? assignments : {}
  const clubToday = typeof answer.date === 'string' ? answer.date : ''
  const dates = getWeekDates(weekStart)

  return {
    clubToday,
    weekStart,
    days: dates.map((date) => ({
      date,
      ...formatDayLabel(date),
      isToday: date === clubToday,
      status: clubToday ? dayStatus(date, clubToday) : 'past',
    })),
    duties: rowsOf(answer.duties, 'duty', 'duty_id', dates),
    holes: rowsOf(answer.holes, 'hole', 'hole_id', dates),
  }
}

// Changes the person has made and not saved yet. A Map from a cell to what it was changed to, where
// the cell is a duty or hole and either a day or the standing people (date null). A change is
// { kind, id, date, people } or, for a day put back to the standing people, { kind, id, date,
// useStanding: true }.
export function emptyEdits() {
  return new Map()
}

function keyOf(kind, id, date) {
  return `${kind}:${id}:${date ?? 'standing'}`
}

export function countChanges(edits) {
  return edits.size
}

function sameIds(first, second) {
  return first.length === second.length && first.every((person) => second.some((other) => other.id === person.id))
}

// Whether a change is what the server already has, so there is nothing to save
function matchesServer(row, date, change) {
  if (date === null) {
    return !change.useStanding && sameIds(change.people, row.standing)
  }

  const cell = row.cells.find((candidate) => candidate.date === date)
  if (!cell) {
    return false
  }
  return change.useStanding ? !cell.changed : cell.changed && sameIds(change.people, cell.people)
}

// Sets what one cell is changed to. Pass { people } to choose people (an empty list means nobody),
// or { useStanding: true } to put a day back to the standing people. A change that matches what the
// server already has takes the edit away instead. The standing people cannot be put back. Returns
// new edits and leaves the ones given alone.
export function setCellEdit(edits, row, date, change) {
  const next = new Map(edits)
  const key = keyOf(row.kind, row.id, date)

  if (date === null && change.useStanding) {
    return next
  }

  const record = change.useStanding
    ? { kind: row.kind, id: row.id, date, useStanding: true }
    : { kind: row.kind, id: row.id, date, people: peopleList(change.people) }

  if (matchesServer(row, date, record)) {
    next.delete(key)
  } else {
    next.set(key, record)
  }
  return next
}

// The same people on each of these days, for "repeat across the week". Days that cannot be changed
// are skipped.
export function setPeopleOnDays(edits, row, dates, people, clubToday) {
  let next = edits

  for (const date of dates) {
    if (dayStatus(date, clubToday) === 'open') {
      next = setCellEdit(next, row, date, { people })
    }
  }
  return next
}

// What a cell shows with the edits applied. The date is a day, or null for the standing people. A
// day that has no change of its own follows the standing people, edited or not.
export function resolveCell(row, date, edits) {
  const standingEdit = edits.get(keyOf(row.kind, row.id, null))
  const standing = standingEdit ? standingEdit.people : row.standing

  if (date === null) {
    return { people: standing, changed: false, edited: Boolean(standingEdit) }
  }

  const edit = edits.get(keyOf(row.kind, row.id, date))
  if (edit) {
    return edit.useStanding
      ? { people: standing, changed: false, edited: true }
      : { people: edit.people, changed: true, edited: true }
  }

  const cell = row.cells.find((candidate) => candidate.date === date)
  return cell?.changed
    ? { people: cell.people, changed: true, edited: false }
    : { people: standing, changed: false, edited: false }
}

function compareText(first, second) {
  if (first === second) {
    return 0
  }
  return first < second ? -1 : 1
}

// The list PUT /api/assignments takes: duties before holes, each one's standing people first and
// then its days in date order. Only ids are sent.
export function buildSaveEntries(edits) {
  return [...edits.values()]
    .filter((record) => !(record.date === null && record.useStanding))
    .sort(
      (first, second) =>
        compareText(first.kind, second.kind) ||
        compareText(first.id, second.id) ||
        compareText(first.date ?? '', second.date ?? '')
    )
    .map((record) =>
      record.useStanding
        ? { kind: record.kind, id: record.id, date: record.date, use_standing: true }
        : { kind: record.kind, id: record.id, date: record.date, user_ids: record.people.map((person) => person.id) }
    )
}