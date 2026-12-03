import { beforeEach, describe, expect, it, vi } from 'vitest'
import { act, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { ApiError } from '../../api'
import { createDeferred } from '../../test/helpers'
import { CourseTasks } from './CourseTasks'

const { apiMock, authMock } = vi.hoisted(() => ({
  apiMock: { getCourseTasks: vi.fn(), setCourseTaskMark: vi.fn(), clearCourseTaskMark: vi.fn() },
  authMock: { user: null },
}))

// The real ApiError stays, and only the calls to the server are replaced
vi.mock('../../api', async (importOriginal) => ({
  ...(await importOriginal()),
  api: apiMock,
}))
vi.mock('../auth/AuthContext', () => ({ useAuth: () => ({ user: authMock.user }) }))

const CLUB_DATE = '2026-11-28'
const REGION_NAME = 'Course tasks'
const LOADING_TEXT = 'Loading course tasks…'
const SAVING_TEXT = 'Saving…'

const LANDSCAPER = { id: 'user-luke', full_name: 'Luke Skywalker', role: 'staff', job_title: 'landscaper' }
const MECHANIC = { id: 'user-wedge', full_name: 'Wedge Antilles', role: 'staff', job_title: 'mechanic' }
const ADMIN = { id: 'user-mon', full_name: 'Mon Mothma', role: 'admin', job_title: 'superintendent' }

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

function courseResponse(marks = [], tasks = [MOWING_TASK, EDGING_TASK]) {
  return { date: CLUB_DATE, tasks, marks }
}

// Renders the block and waits for the tasks to arrive. marks is what the server sends the first time.
async function renderLoaded({ marks = [], tasks, user = LANDSCAPER } = {}) {
  authMock.user = user
  apiMock.getCourseTasks.mockResolvedValue(courseResponse(marks, tasks))
  render(<CourseTasks />)
  await screen.findByRole('region', { name: REGION_NAME })
}

function box(name) {
  return screen.getByRole('checkbox', { name })
}

describe('CourseTasks', () => {
  beforeEach(() => {
    apiMock.getCourseTasks.mockReset()
    apiMock.setCourseTaskMark.mockReset()
    apiMock.clearCourseTaskMark.mockReset()
    authMock.user = LANDSCAPER
  })

  describe('loading', () => {
    it('says it is loading, and shows no tasks, until they arrive', async () => {
      const pending = createDeferred()
      apiMock.getCourseTasks.mockReturnValue(pending.promise)

      render(<CourseTasks />)

      expect(screen.getByText(LOADING_TEXT)).toBeInTheDocument()
      expect(screen.queryByRole('region')).not.toBeInTheDocument()
      await act(async () => {
        pending.resolve(courseResponse())
      })
      expect(await screen.findByRole('region', { name: REGION_NAME })).toBeInTheDocument()
      expect(screen.queryByText(LOADING_TEXT)).not.toBeInTheDocument()
    })

    it('shows the error and a way to try again when the tasks cannot be loaded', async () => {
      const user = userEvent.setup()
      apiMock.getCourseTasks.mockRejectedValueOnce(new ApiError('course not found', 404))
      render(<CourseTasks />)

      expect(await screen.findByRole('alert')).toHaveTextContent('Could not load the course tasks: course not found')

      apiMock.getCourseTasks.mockResolvedValue(courseResponse())
      await user.click(screen.getByRole('button', { name: 'Try again' }))

      expect(await screen.findByRole('region', { name: REGION_NAME })).toBeInTheDocument()
    })
  })

  describe('the list', () => {
    it('is a level 2 heading called Course tasks', async () => {
      await renderLoaded()

      expect(screen.getByRole('heading', { level: 2, name: REGION_NAME })).toBeInTheDocument()
    })

    it('lists every task in the order the server gives', async () => {
      await renderLoaded()

      const names = screen.getAllByRole('checkbox').map((checkbox) => checkbox.getAttribute('aria-label'))
      expect(names).toEqual(['Mowing', 'Edging'])
    })

    it('says which day the checks are for', async () => {
      await renderLoaded()

      expect(screen.getByText('Checks for Saturday, November 28')).toBeInTheDocument()
    })

    it('says how many tasks are accounted for', async () => {
      await renderLoaded({ marks: [makeMark(MOWING_TASK.id)] })

      expect(screen.getByText('1 of 2 tasks accounted for')).toBeInTheDocument()
      expect(screen.getByRole('progressbar', { name: 'Tasks accounted for' })).toHaveAttribute('aria-valuenow', '1')
    })

    it('does not talk about holes', async () => {
      await renderLoaded()

      expect(screen.queryByText(/hole/i)).not.toBeInTheDocument()
    })

    it('says so when there are no course tasks', async () => {
      await renderLoaded({ tasks: [] })

      expect(screen.getByText('There are no course tasks today.')).toBeInTheDocument()
      expect(screen.queryAllByRole('checkbox')).toHaveLength(0)
      expect(screen.queryByText(/accounted for/)).not.toBeInTheDocument()
    })
  })

  describe('who did what', () => {
    it('says who checked a task off', async () => {
      await renderLoaded({ marks: [makeMark(MOWING_TASK.id)] })

      expect(screen.getByText(/^Yoda · /)).toBeInTheDocument()
      expect(box('Mowing')).toBeChecked()
    })

    it('says "You" when the person looking checked it', async () => {
      await renderLoaded({ marks: [makeMark(MOWING_TASK.id, { user_id: LANDSCAPER.id, user_name: 'Luke Skywalker' })] })

      expect(screen.getByText(/^You · /)).toBeInTheDocument()
    })

    it('shows a task set aside for today with an Undo button and a box that cannot be checked', async () => {
      await renderLoaded({ marks: [makeMark(EDGING_TASK.id, { status: 'not_today' })] })

      expect(screen.getByRole('button', { name: 'Undo: Edging' })).toBeInTheDocument()
      expect(box('Edging')).toBeDisabled()
    })
  })

  describe('tapping a task', () => {
    it('checks it off, saves it, and shows the checked box once the marks reload', async () => {
      const user = userEvent.setup()
      await renderLoaded()
      apiMock.setCourseTaskMark.mockResolvedValue(makeMark(MOWING_TASK.id))
      apiMock.getCourseTasks.mockResolvedValue(courseResponse([makeMark(MOWING_TASK.id, { user_id: LANDSCAPER.id })]))

      await user.click(box('Mowing'))

      await waitFor(() => expect(box('Mowing')).toBeChecked())
      expect(apiMock.setCourseTaskMark).toHaveBeenCalledWith(MOWING_TASK.id, 'done')
    })

    it('sets a task aside with Not today', async () => {
      const user = userEvent.setup()
      await renderLoaded()
      apiMock.setCourseTaskMark.mockResolvedValue(makeMark(MOWING_TASK.id, { status: 'not_today' }))
      apiMock.getCourseTasks.mockResolvedValue(
        courseResponse([makeMark(MOWING_TASK.id, { status: 'not_today', user_id: LANDSCAPER.id })])
      )

      await user.click(screen.getByRole('button', { name: 'Not today: Mowing' }))

      expect(await screen.findByRole('button', { name: 'Undo: Mowing' })).toBeInTheDocument()
      expect(apiMock.setCourseTaskMark).toHaveBeenCalledWith(MOWING_TASK.id, 'not_today')
    })

    it('takes a check back when a checked box is tapped', async () => {
      const user = userEvent.setup()
      await renderLoaded({ marks: [makeMark(MOWING_TASK.id, { user_id: LANDSCAPER.id })] })
      apiMock.clearCourseTaskMark.mockResolvedValue(null)
      apiMock.getCourseTasks.mockResolvedValue(courseResponse([]))

      await user.click(box('Mowing'))

      await waitFor(() => expect(box('Mowing')).not.toBeChecked())
      expect(apiMock.clearCourseTaskMark).toHaveBeenCalledWith(MOWING_TASK.id)
    })

    it('says Saving… and holds the box until the save has finished', async () => {
      const user = userEvent.setup()
      await renderLoaded()
      const save = createDeferred()
      apiMock.setCourseTaskMark.mockReturnValue(save.promise)

      await user.click(box('Mowing'))

      expect(await screen.findByText(SAVING_TEXT)).toBeInTheDocument()
      expect(box('Mowing')).toBeDisabled()
      await act(async () => {
        save.resolve(makeMark(MOWING_TASK.id))
      })
      await waitFor(() => expect(screen.queryByText(SAVING_TEXT)).not.toBeInTheDocument())
    })
  })

  describe('who may check', () => {
    it('locks every task for someone whose job is not on the list, and offers them no buttons', async () => {
      await renderLoaded({ user: MECHANIC })

      expect(box('Mowing')).toBeDisabled()
      expect(box('Edging')).toBeDisabled()
      expect(screen.getAllByRole('img', { name: /^Locked: for / })).toHaveLength(2)
      expect(screen.queryAllByRole('button')).toHaveLength(0)
    })

    it('lets an admin check every task', async () => {
      await renderLoaded({ user: ADMIN })

      expect(box('Mowing')).toBeEnabled()
      expect(box('Edging')).toBeEnabled()
      expect(screen.queryAllByRole('img', { name: /^Locked/ })).toHaveLength(0)
    })
  })

  describe('when something goes wrong', () => {
    it('says who already marked it, and goes away when dismissed', async () => {
      const user = userEvent.setup()
      await renderLoaded()
      apiMock.setCourseTaskMark.mockRejectedValue(new ApiError('already marked, undo it first', 409))
      apiMock.getCourseTasks.mockResolvedValue(courseResponse([makeMark(MOWING_TASK.id)]))

      await user.click(box('Mowing'))

      expect(await screen.findByRole('alert')).toHaveTextContent('Yoda already marked this')
      await user.click(screen.getByRole('button', { name: 'Dismiss message: Mowing' }))
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })

    it('says the person may not check it when the server refuses', async () => {
      const user = userEvent.setup()
      await renderLoaded()
      apiMock.setCourseTaskMark.mockRejectedValue(new ApiError('you are not allowed to check this task', 403))

      await user.click(box('Mowing'))

      expect(await screen.findByRole('alert')).toHaveTextContent('You can’t check this task')
    })
  })
})