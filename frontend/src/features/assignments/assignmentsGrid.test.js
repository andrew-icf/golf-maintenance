import { describe, expect, it } from 'vitest'
import {
  CLUB_TODAY,
  DAY_STATUS_CASES,
  FINN,
  HAN,
  LANDO,
  LUKE,
  NOT_AN_ANSWER_CASES,
  ODD_WEEK_ANSWER,
  REY,
  WEEK_ANSWER,
  WEEK_DATES,
  WEEK_START,
} from '../../test/fixtures/assignmentGridCases'
import {
  buildAssignmentGrid,
  buildSaveEntries,
  countChanges,
  dayStatus,
  emptyEdits,
  resolveCell,
  setCellEdit,
  setPeopleOnDays,
} from './assignmentsGrid'

// Actions
function gridOf(answer = WEEK_ANSWER) {
  return buildAssignmentGrid(answer, WEEK_START)
}

function rowOf(grid, kind, id) {
  return [...grid.duties, ...grid.holes].find((row) => row.kind === kind && row.id === id)
}

function namesOf(people) {
  return people.map((person) => person.name)
}

function cellOn(row, date) {
  return row.cells.find((cell) => cell.date === date)
}

describe('dayStatus', () => {
  it.each(DAY_STATUS_CASES)('says $date is $expected when the club is on $clubToday ($label)', ({ clubToday, date, expected }) => {
    expect(dayStatus(date, clubToday)).toBe(expected)
  })
})

describe('buildAssignmentGrid', () => {
  it('has the seven days of the week, Sunday first, with their labels', () => {
    const { days } = gridOf()

    expect(days.map((day) => day.date)).toEqual(WEEK_DATES)
    expect(days[0]).toMatchObject({ weekday: 'Sun', monthDay: '12/13' })
    expect(days[6]).toMatchObject({ weekday: 'Sat', monthDay: '12/19' })
  })

  it('marks the club’s today, as the answer gives it', () => {
    expect(gridOf().days.filter((day) => day.isToday).map((day) => day.date)).toEqual([CLUB_TODAY])
    expect(
      gridOf({ ...WEEK_ANSWER, date: '2026-12-18' }).days.filter((day) => day.isToday).map((day) => day.date)
    ).toEqual(['2026-12-18'])
  })

  it('locks the days before today, and opens today and the days after it', () => {
    expect(gridOf().days.map((day) => day.status)).toEqual([
      'past',
      'past',
      'past',
      'open',
      'open',
      'open',
      'open',
    ])
  })

  it('lists the duties and then the holes, each with its standing people', () => {
    const grid = gridOf()

    expect(grid.duties.map((row) => row.name)).toEqual(['Tees', 'Rough'])
    expect(grid.holes.map((row) => row.id)).toEqual(['hole-1', 'hole-2'])
    expect(namesOf(rowOf(grid, 'duty', 'duty-tees').standing)).toEqual(['Han Solo'])
    expect(namesOf(rowOf(grid, 'hole', 'hole-1').standing)).toEqual(['Luke Skywalker'])
  })

  it('gives each day’s people, and whether that day was changed', () => {
    const tees = rowOf(gridOf(), 'duty', 'duty-tees')

    expect(tees.cells.map((cell) => cell.changed)).toEqual([false, false, false, false, true, false, false])
    expect(namesOf(cellOn(tees, '2026-12-17').people)).toEqual(['Lando Calrissian'])
    expect(namesOf(cellOn(tees, '2026-12-16').people)).toEqual(['Han Solo'])
  })

  it('keeps a change with nobody in it as a change', () => {
    const cell = cellOn(rowOf(gridOf(), 'duty', 'duty-rough'), CLUB_TODAY)

    expect(cell).toEqual({ date: CLUB_TODAY, changed: true, people: [] })
  })

  it('uses the standing people for a day the answer leaves out', () => {
    const answer = { ...WEEK_ANSWER, duties: [{ ...WEEK_ANSWER.duties[0], days: [] }] }

    const tees = rowOf(gridOf(answer), 'duty', 'duty-tees')

    expect(tees.cells.every((cell) => !cell.changed && namesOf(cell.people).join() === 'Han Solo')).toBe(true)
  })

  it('drops what is not a duty, a day or a person with an id, and lists each person once', () => {
    const grid = gridOf(ODD_WEEK_ANSWER)

    expect(grid.duties.map((row) => row.id)).toEqual(['duty-tees'])
    expect(grid.holes).toEqual([])
    expect(namesOf(grid.duties[0].standing)).toEqual(['Han Solo'])
    expect(namesOf(cellOn(grid.duties[0], CLUB_TODAY).people)).toEqual(['Lando Calrissian'])
    expect(cellOn(grid.duties[0], CLUB_TODAY).changed).toBe(true)
  })

  it.each(NOT_AN_ANSWER_CASES)('has the days but no rows, and nothing open, when the answer is $label', ({ answer }) => {
    const grid = buildAssignmentGrid(answer, WEEK_START)

    expect(grid.days).toHaveLength(7)
    expect(grid.duties).toEqual([])
    expect(grid.holes).toEqual([])
    expect(grid.days.some((day) => day.status === 'open')).toBe(false)
  })

  it('does not modify what it is given', () => {
    const before = structuredClone(WEEK_ANSWER)

    gridOf()

    expect(WEEK_ANSWER).toEqual(before)
  })
})

describe('resolveCell', () => {
  it('shows what the server has when nothing is edited', () => {
    const tees = rowOf(gridOf(), 'duty', 'duty-tees')

    expect(resolveCell(tees, '2026-12-17', emptyEdits())).toEqual({
      people: [LANDO],
      changed: true,
      edited: false,
    })
    expect(resolveCell(tees, '2026-12-16', emptyEdits())).toEqual({
      people: [HAN],
      changed: false,
      edited: false,
    })
    expect(resolveCell(tees, null, emptyEdits())).toEqual({ people: [HAN], changed: false, edited: false })
  })

  it('shows the people chosen for a day, as a change that has not been saved', () => {
    const tees = rowOf(gridOf(), 'duty', 'duty-tees')
    const edits = setCellEdit(emptyEdits(), tees, '2026-12-18', { people: [REY, FINN] })

    expect(resolveCell(tees, '2026-12-18', edits)).toEqual({ people: [REY, FINN], changed: true, edited: true })
  })

  it('shows nobody for a day chosen to have nobody', () => {
    const tees = rowOf(gridOf(), 'duty', 'duty-tees')
    const edits = setCellEdit(emptyEdits(), tees, '2026-12-18', { people: [] })

    expect(resolveCell(tees, '2026-12-18', edits)).toEqual({ people: [], changed: true, edited: true })
  })

  it('shows the standing people for a changed day that is put back', () => {
    const tees = rowOf(gridOf(), 'duty', 'duty-tees')
    const edits = setCellEdit(emptyEdits(), tees, '2026-12-17', { useStanding: true })

    expect(resolveCell(tees, '2026-12-17', edits)).toEqual({ people: [HAN], changed: false, edited: true })
  })

  it('lets days with no change of their own follow edited standing people, and leaves changed days alone', () => {
    const tees = rowOf(gridOf(), 'duty', 'duty-tees')
    const edits = setCellEdit(emptyEdits(), tees, null, { people: [REY] })

    expect(resolveCell(tees, null, edits)).toEqual({ people: [REY], changed: false, edited: true })
    expect(resolveCell(tees, '2026-12-16', edits)).toEqual({ people: [REY], changed: false, edited: false })
    expect(resolveCell(tees, '2026-12-17', edits).people).toEqual([LANDO])
  })

  it('shows the edited standing people for a day put back after the standing people changed', () => {
    const tees = rowOf(gridOf(), 'duty', 'duty-tees')
    let edits = setCellEdit(emptyEdits(), tees, null, { people: [REY] })
    edits = setCellEdit(edits, tees, '2026-12-17', { useStanding: true })

    expect(resolveCell(tees, '2026-12-17', edits).people).toEqual([REY])
  })
})

describe('setCellEdit', () => {
  const tees = () => rowOf(gridOf(), 'duty', 'duty-tees')
  const holeOne = () => rowOf(gridOf(), 'hole', 'hole-1')

  it('takes the edit away when a day is set to what the server already has', () => {
    const edits = setCellEdit(emptyEdits(), tees(), '2026-12-17', { people: [LANDO] })

    expect(countChanges(edits)).toBe(0)
  })

  it('treats the same people in another order as the same', () => {
    const edits = setCellEdit(emptyEdits(), holeOne(), '2026-12-18', { people: [FINN, REY] })

    expect(countChanges(edits)).toBe(0)
  })

  it('does not count putting back a day that has no change', () => {
    const edits = setCellEdit(emptyEdits(), tees(), '2026-12-16', { useStanding: true })

    expect(countChanges(edits)).toBe(0)
  })

  it('counts putting back a day that has a change', () => {
    const edits = setCellEdit(emptyEdits(), tees(), '2026-12-17', { useStanding: true })

    expect(countChanges(edits)).toBe(1)
  })

  it('takes the edit away when the standing people are set to what the server has, and keeps it otherwise', () => {
    expect(countChanges(setCellEdit(emptyEdits(), tees(), null, { people: [HAN] }))).toBe(0)
    expect(countChanges(setCellEdit(emptyEdits(), tees(), null, { people: [LANDO] }))).toBe(1)
  })

  it('cannot put the standing people back', () => {
    const edits = setCellEdit(emptyEdits(), tees(), null, { useStanding: true })

    expect(countChanges(edits)).toBe(0)
  })

  it('keeps only the latest choice for a cell', () => {
    let edits = setCellEdit(emptyEdits(), tees(), '2026-12-18', { people: [LANDO] })
    edits = setCellEdit(edits, tees(), '2026-12-18', { people: [REY] })

    expect(countChanges(edits)).toBe(1)
    expect(resolveCell(tees(), '2026-12-18', edits).people).toEqual([REY])
  })

  it('lists a person once, and leaves out anything without an id', () => {
    const edits = setCellEdit(emptyEdits(), tees(), '2026-12-18', {
      people: [REY, { ...REY }, { name: 'No id' }],
    })

    expect(resolveCell(tees(), '2026-12-18', edits).people).toEqual([REY])
  })

  it('keeps the edits of other cells', () => {
    let edits = setCellEdit(emptyEdits(), holeOne(), '2026-12-19', { people: [REY] })
    edits = setCellEdit(edits, tees(), '2026-12-18', { people: [LANDO] })

    expect(countChanges(edits)).toBe(2)
  })

  it('does not modify the edits it is given', () => {
    const before = emptyEdits()

    setCellEdit(before, tees(), '2026-12-18', { people: [REY] })

    expect(countChanges(before)).toBe(0)
  })
})

describe('setPeopleOnDays', () => {
  it('sets the people on every day that can be changed, and skips those that already match the server', () => {
    const tees = rowOf(gridOf(), 'duty', 'duty-tees')

    const edits = setPeopleOnDays(emptyEdits(), tees, WEEK_DATES, [LANDO], CLUB_TODAY)

    expect(buildSaveEntries(edits).map((entry) => entry.date)).toEqual(['2026-12-16', '2026-12-18', '2026-12-19'])
  })

  it('skips days in the past and days further ahead than the window', () => {
    const holeTwo = rowOf(gridOf(), 'hole', 'hole-2')

    const edits = setPeopleOnDays(
      emptyEdits(),
      holeTwo,
      ['2026-12-15', '2026-12-30', '2026-12-31'],
      [REY],
      CLUB_TODAY
    )

    expect(buildSaveEntries(edits).map((entry) => entry.date)).toEqual(['2026-12-30'])
  })
})

describe('buildSaveEntries', () => {
  const tees = () => rowOf(gridOf(), 'duty', 'duty-tees')
  const holeOne = () => rowOf(gridOf(), 'hole', 'hole-1')

  it('sends duties before holes, each one’s standing people first and then its days in date order', () => {
    let edits = emptyEdits()
    edits = setCellEdit(edits, holeOne(), '2026-12-19', { people: [REY] })
    edits = setCellEdit(edits, tees(), '2026-12-18', { people: [REY] })
    edits = setCellEdit(edits, holeOne(), null, { people: [REY] })
    edits = setCellEdit(edits, tees(), null, { people: [LANDO] })
    edits = setCellEdit(edits, tees(), '2026-12-17', { useStanding: true })

    expect(buildSaveEntries(edits)).toEqual([
      { kind: 'duty', id: 'duty-tees', date: null, user_ids: ['user-lando'] },
      { kind: 'duty', id: 'duty-tees', date: '2026-12-17', use_standing: true },
      { kind: 'duty', id: 'duty-tees', date: '2026-12-18', user_ids: ['user-rey'] },
      { kind: 'hole', id: 'hole-1', date: null, user_ids: ['user-rey'] },
      { kind: 'hole', id: 'hole-1', date: '2026-12-19', user_ids: ['user-rey'] },
    ])
  })

  it('sends an empty list for a day with nobody on it', () => {
    const edits = setCellEdit(emptyEdits(), tees(), '2026-12-18', { people: [] })

    expect(buildSaveEntries(edits)).toEqual([{ kind: 'duty', id: 'duty-tees', date: '2026-12-18', user_ids: [] }])
  })

  it('sends nothing when nothing was changed', () => {
    expect(buildSaveEntries(emptyEdits())).toEqual([])
  })

  it('does not send the unused people of Luke when only another cell changed', () => {
    const edits = setCellEdit(emptyEdits(), holeOne(), '2026-12-19', { people: [REY] })

    expect(JSON.stringify(buildSaveEntries(edits))).not.toContain(LUKE.id)
  })
})