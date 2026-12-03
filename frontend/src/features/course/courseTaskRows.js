import { MARK_STATUS } from '../hole/checklist/checklistMarks'

function isNonBlankText(value) {
  return typeof value === 'string' && value.trim() !== ''
}

// The rows of the Course tasks block, from the club's course tasks as the server lists them. A row
// carries what ChecklistRow and the permission check read: an id, a name, and the job titles allowed
// to check it. Tasks keep the order the server gives them. A task with no usable id or name is left
// out, and when an id is listed twice the first one is used.
export function buildCourseTaskItems(tasks) {
  if (!Array.isArray(tasks)) {
    return []
  }

  const seenIds = new Set()
  const items = []
  for (const task of tasks) {
    if (!task || typeof task !== 'object' || !isNonBlankText(task.id) || !isNonBlankText(task.name)) {
      continue
    }
    if (seenIds.has(task.id)) {
      continue
    }

    seenIds.add(task.id)
    items.push({
      id: task.id,
      taskId: task.id,
      name: task.name,
      allowedJobTitles: Array.isArray(task.allowed_job_titles) ? [...task.allowed_job_titles] : [],
    })
  }

  return items
}

// Turns the server's marks into a Map from a row's id to its mark, in the same shape the hole
// checklist uses. A mark is matched to a task by its task id alone, and one that matches nothing, or
// isn't a done or not_today mark, is left out. When a task has more than one mark, the first is used.
export function courseMarksFromServer(items, serverMarks) {
  const itemIdByTaskId = new Map()
  for (const item of items ?? []) {
    if (item.taskId) {
      itemIdByTaskId.set(item.taskId, item.id)
    }
  }

  const marks = new Map()
  if (!Array.isArray(serverMarks)) {
    return marks
  }

  for (const serverMark of serverMarks) {
    if (!serverMark || typeof serverMark !== 'object') {
      continue
    }
    if (serverMark.status !== MARK_STATUS.DONE && serverMark.status !== MARK_STATUS.NOT_TODAY) {
      continue
    }

    const itemId = itemIdByTaskId.get(serverMark.task_id)
    if (itemId === undefined || marks.has(itemId)) {
      continue
    }

    marks.set(itemId, {
      status: serverMark.status,
      byId: typeof serverMark.user_id === 'string' ? serverMark.user_id : '',
      byName: typeof serverMark.user_name === 'string' ? serverMark.user_name : '',
      at: typeof serverMark.marked_at === 'string' ? Date.parse(serverMark.marked_at) : NaN,
    })
  }

  return marks
}