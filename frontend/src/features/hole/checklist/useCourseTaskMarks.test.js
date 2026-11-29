import { beforeEach, describe, expect, it, vi } from 'vitest'
import { act, renderHook, waitFor } from '@testing-library/react'
import { ApiError } from '../../../api'
import { createDeferred } from '../../../test/helpers'
import { useCourseTaskMarks } from './useCourseTaskMarks'

const { apiMock } = vi.hoisted(() => ({
  apiMock: { getCourseTasks: vi.fn(), setCourseTaskMark: vi.fn(), clearCourseTaskMark: vi.fn() },
}))

// The real ApiError and isClockInRequired stay, and only the calls to the server are replaced
vi.mock('../../../api', async (importOriginal) => ({
  ...(await importOriginal()),
  api: apiMock,
}))

const CLUB_DATE = '2026-11-28'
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
  allowed_job_titles: ['landscaper', 'greenskeeper'],
  position: 2,
}
const MOWING = { id: MOWING_TASK.id, taskId: MOWING_TASK.id }
const EDGING = { id: EDGING_TASK.id, taskId: EDGING_TASK.id }

const YODAS_MARK = makeCourseMark(MOWING_TASK.id)
const LUKES_MARK = makeCourseMark(EDGING_TASK.id, { user_id: 'user-luke', user_name: 'Luke Skywalker' })

const SAVE_FAILED_TEXT = 'Couldn’t save. Try again.'
const NOT_ALLOWED_TEXT = 'You can’t check this task'
const STALE_LIST_TEXT = 'Saved, but the list couldn’t refresh. Reopen the page to see the latest.'

const ACTION_CASES = [
  { name: 'check', mock: 'setCourseTaskMark', args: [MOWING.taskId, 'done'] },
  { name: 'skip', mock: 'setCourseTaskMark', args: [MOWING.taskId, 'not_today'] },
  { name: 'undo', mock: 'clearCourseTaskMark', args: [MOWING.taskId] },
]

// Actions
function makeCourseMark(taskId, overrides = {}) {
  return {
    task_id: taskId,
    status: 'done',
    user_id: 'user-yoda',
    user_name: 'Yoda',
    marked_at: '2026-11-28T16:00:00Z',
    ...overrides,
  }
}

function courseResponse(marks = [], tasks = [MOWING_TASK, EDGING_TASK]) {
  return { date: CLUB_DATE, tasks, marks }
}

async function renderLoadedHook(marks = [], tasks) {
  apiMock.getCourseTasks.mockResolvedValue(courseResponse(marks, tasks))
  const view = renderHook(() => useCourseTaskMarks())
  await waitFor(() => expect(view.result.current.status).toBe('ready'))
  return view
}

// Taps a row and waits for everything it sets going to finish
async function tap(result, action, item) {
  await act(async () => {
    await result.current[action](item)
  })
}

describe('useCourseTaskMarks', () => {
  beforeEach(() => {
    apiMock.getCourseTasks.mockReset()
    apiMock.setCourseTaskMark.mockReset()
    apiMock.clearCourseTaskMark.mockReset()
  })

  describe('loading', () => {
    it('starts loading and asks for the course tasks once', async () => {
      const pending = createDeferred()
      apiMock.getCourseTasks.mockReturnValue(pending.promise)

      const { result } = renderHook(() => useCourseTaskMarks())

      expect(result.current.status).toBe('loading')
      expect(apiMock.getCourseTasks).toHaveBeenCalledTimes(1)
      await act(async () => {
        pending.resolve(courseResponse())
      })
    })

    it('is ready with the club’s date, the tasks and the marks once they arrive', async () => {
      const { result } = await renderLoadedHook([YODAS_MARK])

      expect(result.current.date).toBe(CLUB_DATE)
      expect(result.current.tasks).toEqual([MOWING_TASK, EDGING_TASK])
      expect(result.current.serverMarks).toEqual([YODAS_MARK])
      expect(result.current.error).toBe('')
    })

    it('has no tasks when the server sends none', async () => {
      apiMock.getCourseTasks.mockResolvedValue({ date: CLUB_DATE, marks: [] })

      const { result } = renderHook(() => useCourseTaskMarks())
      await waitFor(() => expect(result.current.status).toBe('ready'))

      expect(result.current.tasks).toEqual([])
    })

    it('has no tasks when what the server sends is not a list', async () => {
      apiMock.getCourseTasks.mockResolvedValue({ date: CLUB_DATE, tasks: 'nope', marks: [] })

      const { result } = renderHook(() => useCourseTaskMarks())
      await waitFor(() => expect(result.current.status).toBe('ready'))

      expect(result.current.tasks).toEqual([])
    })

    it('shows the server’s words when the first load fails', async () => {
      apiMock.getCourseTasks.mockRejectedValue(new ApiError('course not found', 404))

      const { result } = renderHook(() => useCourseTaskMarks())
      await waitFor(() => expect(result.current.status).toBe('error'))

      expect(result.current.error).toBe('course not found')
      expect(result.current.tasks).toEqual([])
    })

    it('tries again on retry, showing loading first', async () => {
      apiMock.getCourseTasks.mockRejectedValueOnce(new ApiError('could not fetch course tasks', 500))
      const { result } = renderHook(() => useCourseTaskMarks())
      await waitFor(() => expect(result.current.status).toBe('error'))
      const retried = createDeferred()
      apiMock.getCourseTasks.mockReturnValue(retried.promise)

      act(() => {
        result.current.retry()
      })

      expect(result.current.status).toBe('loading')
      await act(async () => {
        retried.resolve(courseResponse([YODAS_MARK]))
      })
      expect(result.current.status).toBe('ready')
      expect(result.current.serverMarks).toEqual([YODAS_MARK])
    })
  })

  describe('saving a tap', () => {
    describe.each(ACTION_CASES)('$name', ({ name, mock, args }) => {
      it('sends the row’s task to the server, then reloads', async () => {
        const { result } = await renderLoadedHook()
        apiMock[mock].mockResolvedValue(YODAS_MARK)

        await tap(result, name, MOWING)

        expect(apiMock[mock]).toHaveBeenCalledWith(...args)
        expect(apiMock.getCourseTasks).toHaveBeenCalledTimes(2)
      })
    })

    it('keeps the row saving until the server has answered and the marks have reloaded', async () => {
      const { result } = await renderLoadedHook()
      const save = createDeferred()
      const reload = createDeferred()
      apiMock.setCourseTaskMark.mockReturnValue(save.promise)
      apiMock.getCourseTasks.mockReturnValue(reload.promise)

      act(() => {
        result.current.check(MOWING)
      })
      expect([...result.current.pendingIds]).toEqual([MOWING.id])

      await act(async () => {
        save.resolve(YODAS_MARK)
      })
      expect([...result.current.pendingIds]).toEqual([MOWING.id])

      await act(async () => {
        reload.resolve(courseResponse([YODAS_MARK]))
      })
      expect(result.current.pendingIds.size).toBe(0)
    })

    it('shows the marks the server sends after saving', async () => {
      const { result } = await renderLoadedHook()
      apiMock.setCourseTaskMark.mockResolvedValue(YODAS_MARK)
      apiMock.getCourseTasks.mockResolvedValue(courseResponse([YODAS_MARK]))

      await tap(result, 'check', MOWING)

      expect(result.current.serverMarks).toEqual([YODAS_MARK])
      expect(result.current.notice).toBeNull()
    })

    it('ignores a second tap on a row that is still saving', async () => {
      const { result } = await renderLoadedHook()
      const save = createDeferred()
      apiMock.setCourseTaskMark.mockReturnValue(save.promise)

      act(() => {
        result.current.check(MOWING)
      })
      act(() => {
        result.current.check(MOWING)
      })

      expect(apiMock.setCourseTaskMark).toHaveBeenCalledTimes(1)
      await act(async () => {
        save.resolve(YODAS_MARK)
      })
    })

    it('shows the tasks from the newest answer', async () => {
      const { result } = await renderLoadedHook([], [MOWING_TASK])
      apiMock.setCourseTaskMark.mockResolvedValue(YODAS_MARK)
      apiMock.getCourseTasks.mockResolvedValue(courseResponse([], [MOWING_TASK, EDGING_TASK]))

      await tap(result, 'check', MOWING)

      expect(result.current.tasks).toEqual([MOWING_TASK, EDGING_TASK])
    })
  })

  describe('when something goes wrong', () => {
    it('tells the person who already marked it, matching the mark by its task', async () => {
      const { result } = await renderLoadedHook()
      apiMock.setCourseTaskMark.mockRejectedValue(new ApiError('already marked, undo it first', 409))
      apiMock.getCourseTasks.mockResolvedValue(courseResponse([LUKES_MARK, YODAS_MARK]))

      await tap(result, 'check', MOWING)

      expect(result.current.notice).toEqual({ itemId: MOWING.id, message: 'Yoda already marked this' })
    })

    it('says "Someone" when the reload has no mark for the task', async () => {
      const { result } = await renderLoadedHook()
      apiMock.setCourseTaskMark.mockRejectedValue(new ApiError('already marked, undo it first', 409))
      apiMock.getCourseTasks.mockResolvedValue(courseResponse([LUKES_MARK]))

      await tap(result, 'check', MOWING)

      expect(result.current.notice).toEqual({ itemId: MOWING.id, message: 'Someone already marked this' })
    })

    it('tells the person when they may not check the task', async () => {
      const { result } = await renderLoadedHook()
      apiMock.setCourseTaskMark.mockRejectedValue(new ApiError('you are not allowed to check this task', 403))

      await tap(result, 'check', EDGING)

      expect(result.current.notice).toEqual({ itemId: EDGING.id, message: NOT_ALLOWED_TEXT })
    })

    it('tells the person the save failed when the server errors', async () => {
      const { result } = await renderLoadedHook()
      apiMock.setCourseTaskMark.mockRejectedValue(new ApiError('could not save the mark', 500))

      await tap(result, 'check', MOWING)

      expect(result.current.notice).toEqual({ itemId: MOWING.id, message: SAVE_FAILED_TEXT })
      expect(result.current.pendingIds.size).toBe(0)
    })

    it('says nothing when the server wants the person to clock in, since that screen appears', async () => {
      const { result } = await renderLoadedHook()
      apiMock.setCourseTaskMark.mockRejectedValue(new ApiError('clock in required', 403))

      await tap(result, 'check', MOWING)

      expect(result.current.notice).toBeNull()
    })

    it('keeps the marks on screen and says so when a save worked but the reload failed', async () => {
      const { result } = await renderLoadedHook([LUKES_MARK])
      apiMock.setCourseTaskMark.mockResolvedValue(YODAS_MARK)
      apiMock.getCourseTasks.mockRejectedValue(new TypeError('Failed to fetch'))

      await tap(result, 'check', MOWING)

      expect(result.current.notice).toEqual({ itemId: MOWING.id, message: STALE_LIST_TEXT })
      expect(result.current.status).toBe('ready')
      expect(result.current.serverMarks).toEqual([LUKES_MARK])
    })

    it('clears the message when it is dismissed', async () => {
      const { result } = await renderLoadedHook()
      apiMock.setCourseTaskMark.mockRejectedValue(new ApiError('could not save the mark', 500))
      await tap(result, 'check', MOWING)

      act(() => {
        result.current.dismissNotice()
      })

      expect(result.current.notice).toBeNull()
    })
  })
})