import { useCallback } from 'react'
import { api } from '../../../api'
import { MARK_STATUS } from './checklistMarks'
import { useMarksEngine } from './useMarksEngine'

const STALE_LIST_MESSAGE = 'Saved, but the list couldn’t refresh. Reopen the hole to see the latest.'

// A mark belongs to a row when it is for the same feature and the same task
function findOwner(serverMarks, item) {
  return serverMarks.find((mark) => mark?.feature_id === item.featureId && mark?.task_id === item.taskId)
}

const ENGINE_OPTIONS = { findOwner, staleListMessage: STALE_LIST_MESSAGE }

// Today's marks for one hole, kept in step with the server. Every save is followed by a reload, and
// the server's answer is what the page shows. The hole page keys this by hole, so a new hole starts
// from scratch.
export function useHoleMarks(holeId) {
  const loadMarks = useCallback(() => api.getHoleMarks(holeId), [holeId])
  const engine = useMarksEngine(loadMarks, ENGINE_OPTIONS)
  const { run } = engine

  const check = useCallback(
    (item) => run(item, () => api.setTaskMark(item.featureId, item.taskId, MARK_STATUS.DONE)),
    [run]
  )
  const skip = useCallback(
    (item) => run(item, () => api.setTaskMark(item.featureId, item.taskId, MARK_STATUS.NOT_TODAY)),
    [run]
  )
  const undo = useCallback((item) => run(item, () => api.clearTaskMark(item.featureId, item.taskId)), [run])

  return {
    status: engine.status,
    date: engine.date,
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