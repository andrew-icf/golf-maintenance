import { useCallback, useMemo } from 'react'
import { api } from '../../../api'
import { MARK_STATUS } from './checklistMarks'
import { useMarksEngine } from './useMarksEngine'

const STALE_LIST_MESSAGE = 'Saved, but the list couldn’t refresh. Reopen the page to see the latest.'

// A course task has no feature, so a mark belongs to a row when it is for the same task
function findOwner(serverMarks, item) {
  return serverMarks.find((mark) => mark?.task_id === item.taskId)
}

const ENGINE_OPTIONS = { findOwner, staleListMessage: STALE_LIST_MESSAGE }

// One function for the life of the page, so the course tasks load once when it opens
function loadCourseTasks() {
  return api.getCourseTasks()
}

// The club's course tasks and today's marks on them, kept in step with the server. Every save is
// followed by a reload, and the server's answer is what the page shows.
export function useCourseTaskMarks() {
  const engine = useMarksEngine(loadCourseTasks, ENGINE_OPTIONS)
  const { run, payload } = engine

  const tasks = useMemo(() => (Array.isArray(payload?.tasks) ? payload.tasks : []), [payload])

  const check = useCallback(
    (item) => run(item, () => api.setCourseTaskMark(item.taskId, MARK_STATUS.DONE)),
    [run]
  )
  const skip = useCallback(
    (item) => run(item, () => api.setCourseTaskMark(item.taskId, MARK_STATUS.NOT_TODAY)),
    [run]
  )
  const undo = useCallback((item) => run(item, () => api.clearCourseTaskMark(item.taskId)), [run])

  return {
    status: engine.status,
    date: engine.date,
    tasks,
    serverMarks: engine.serverMarks,
    error: engine.error,
    pendingIds: engine.pendingIds,
    notice: engine.notice,
    check,
    skip,
    undo,
    retry: engine.retry,
    dismissNotice: engine.dismissNotice,
  }
}