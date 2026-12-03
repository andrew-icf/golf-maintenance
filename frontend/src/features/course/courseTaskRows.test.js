import { describe, expect, it } from 'vitest'
import { buildCourseTaskItems, courseMarksFromServer } from './courseTaskRows'

const MOWING_TASK = {
  id: 'course-task-mowing',
  code: 'mowing',
  name: 'Mowing',
  allowed_job_titles: ['landscaper', 'greenskeeper'],
  position: 1,
}
const EDGING_TASK = {
  id: 'course-task-edging',
  code: 'edging',
  name: 'Edging',
  allowed_job_titles: ['landscaper'],
  position: 2,
}

const NOT_A_TASK_LIST_CASES = [
  { label: 'nothing', tasks: undefined },
  { label: 'null', tasks: null },
  { label: 'text', tasks: 'Mowing' },
  { label: 'an object', tasks: { 0: MOWING_TASK } },
  { label: 'an empty list', tasks: [] },
]

// Entries that cannot be a row, mixed in among two good tasks
const UNUSABLE_ENTRIES = [
  null,
  42,
  'Mowing',
  { name: 'No id' },
  { id: '', name: 'Blank id' },
  { id: '   ', name: 'Whitespace id' },
  { id: 'course-task-no-name' },
  { id: 'course-task-blank-name', name: '' },
  { id: 'course-task-whitespace-name', name: '   ' },
]

const NOT_A_TITLE_LIST_CASES = [
  { label: 'missing', allowed_job_titles: undefined },
  { label: 'null', allowed_job_titles: null },
  { label: 'text', allowed_job_titles: 'landscaper' },
]

const NOT_A_MARK_LIST_CASES = [
  { label: 'nothing', serverMarks: undefined },
  { label: 'null', serverMarks: null },
  { label: 'text', serverMarks: 'done' },
  { label: 'an object', serverMarks: { task_id: MOWING_TASK.id, status: 'done' } },
]

const UNKNOWN_STATUS_CASES = [
  { label: 'late', status: 'late' },
  { label: 'a capital', status: 'DONE' },
  { label: 'nothing', status: undefined },
]

// Actions
function makeMark(taskId, overrides = {}) {
  return {
    task_id: taskId,
    status: 'done',
    user_id: 'user-yoda',
    user_name: 'Yoda',
    marked_at: '2026-11-28T16:00:00Z',
    ...overrides,
  }
}

describe('buildCourseTaskItems', () => {
  it('makes a row for each task, with what the row and the permission check read', () => {
    expect(buildCourseTaskItems([MOWING_TASK, EDGING_TASK])).toEqual([
      {
        id: MOWING_TASK.id,
        taskId: MOWING_TASK.id,
        name: 'Mowing',
        allowedJobTitles: ['landscaper', 'greenskeeper'],
      },
      { id: EDGING_TASK.id, taskId: EDGING_TASK.id, name: 'Edging', allowedJobTitles: ['landscaper'] },
    ])
  })

  it('keeps the order the server gives, whatever the positions say', () => {
    const items = buildCourseTaskItems([EDGING_TASK, MOWING_TASK])

    expect(items.map((item) => item.name)).toEqual(['Edging', 'Mowing'])
  })

  it('does not share the server’s list of job titles', () => {
    const task = { ...MOWING_TASK, allowed_job_titles: ['landscaper'] }

    const [item] = buildCourseTaskItems([task])
    item.allowedJobTitles.push('operator')

    expect(task.allowed_job_titles).toEqual(['landscaper'])
  })

  it.each(NOT_A_TASK_LIST_CASES)('builds nothing from $label', ({ tasks }) => {
    expect(buildCourseTaskItems(tasks)).toEqual([])
  })

  it('leaves out entries that cannot be a row, and keeps the good ones', () => {
    const items = buildCourseTaskItems([MOWING_TASK, ...UNUSABLE_ENTRIES, EDGING_TASK])

    expect(items.map((item) => item.id)).toEqual([MOWING_TASK.id, EDGING_TASK.id])
  })

  it.each(NOT_A_TITLE_LIST_CASES)('allows nobody but admins when the job titles are $label', ({ allowed_job_titles }) => {
    const [item] = buildCourseTaskItems([{ ...MOWING_TASK, allowed_job_titles }])

    expect(item.allowedJobTitles).toEqual([])
  })

  it('uses the first task when an id is listed twice', () => {
    const items = buildCourseTaskItems([MOWING_TASK, { ...MOWING_TASK, name: 'Mowing again' }])

    expect(items).toHaveLength(1)
    expect(items[0].name).toBe('Mowing')
  })
})

describe('courseMarksFromServer', () => {
  const items = buildCourseTaskItems([MOWING_TASK, EDGING_TASK])

  it('maps each mark to its row, saying what was done, by whom, and when', () => {
    const marks = courseMarksFromServer(items, [
      makeMark(MOWING_TASK.id),
      makeMark(EDGING_TASK.id, {
        status: 'not_today',
        user_id: 'user-luke',
        user_name: 'Luke Skywalker',
        marked_at: '2026-11-28T17:30:00Z',
      }),
    ])

    expect(marks.size).toBe(2)
    expect(marks.get(MOWING_TASK.id)).toEqual({
      status: 'done',
      byId: 'user-yoda',
      byName: 'Yoda',
      at: Date.parse('2026-11-28T16:00:00Z'),
    })
    expect(marks.get(EDGING_TASK.id)).toEqual({
      status: 'not_today',
      byId: 'user-luke',
      byName: 'Luke Skywalker',
      at: Date.parse('2026-11-28T17:30:00Z'),
    })
  })

  it('leaves out a mark for a task that is not on the list', () => {
    const marks = courseMarksFromServer(items, [makeMark('course-task-gone')])

    expect(marks.size).toBe(0)
  })

  it.each(UNKNOWN_STATUS_CASES)('leaves out a mark whose status is $label', ({ status }) => {
    const marks = courseMarksFromServer(items, [makeMark(MOWING_TASK.id, { status })])

    expect(marks.size).toBe(0)
  })

  it.each(NOT_A_MARK_LIST_CASES)('gives no marks for $label', ({ serverMarks }) => {
    expect(courseMarksFromServer(items, serverMarks).size).toBe(0)
  })

  it('skips entries that are not marks and keeps the real ones', () => {
    const marks = courseMarksFromServer(items, [null, 42, 'done', makeMark(EDGING_TASK.id)])

    expect([...marks.keys()]).toEqual([EDGING_TASK.id])
  })

  it('keeps the first mark when a task has more than one', () => {
    const marks = courseMarksFromServer(items, [
      makeMark(MOWING_TASK.id),
      makeMark(MOWING_TASK.id, { status: 'not_today', user_name: 'Luke Skywalker' }),
    ])

    expect(marks.get(MOWING_TASK.id).status).toBe('done')
    expect(marks.get(MOWING_TASK.id).byName).toBe('Yoda')
  })

  it('uses empty text and an unreadable time when the mark does not say who or when', () => {
    const marks = courseMarksFromServer(items, [{ task_id: MOWING_TASK.id, status: 'done' }])

    const mark = marks.get(MOWING_TASK.id)
    expect(mark.status).toBe('done')
    expect(mark.byId).toBe('')
    expect(mark.byName).toBe('')
    expect(mark.at).toBeNaN()
  })
})