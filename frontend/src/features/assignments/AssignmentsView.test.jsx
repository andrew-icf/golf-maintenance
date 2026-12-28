import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { ApiError } from '../../api'
import { USERS, WEEK_ANSWER } from '../../test/fixtures/assignmentGridCases'
import { createDeferred } from '../../test/helpers'
import { AssignmentsView } from './AssignmentsView'

const { apiMock } = vi.hoisted(() => ({
  apiMock: { getAssignments: vi.fn(), getUsers: vi.fn(), saveAssignments: vi.fn() },
}))

// The real ApiError stays, and only the calls to the server are replaced
vi.mock('../../api', async (importOriginal) => ({
  ...(await importOriginal()),
  api: apiMock,
}))

const GRID_NAME = 'Duty assignments'
const THIS_WEEK_LABEL = 'Dec 13 – Dec 19, 2026'
const NEXT_WEEK_LABEL = 'Dec 20 – Dec 26, 2026'
const NO_CHANGES_TEXT = 'No unsaved changes'
const SAVE_BUTTON = 'Save changes'

// Actions
async function renderLoaded() {
  render(<AssignmentsView />)
  await screen.findByRole('table', { name: GRID_NAME })
}

function cell(name) {
  return screen.getByRole('button', { name })
}

function checkbox(name) {
  return screen.getByRole('checkbox', { name })
}

// Opens a cell, takes the first person off, puts the second on, and applies
async function replacePerson(cellName, takeOff, putOn) {
  await userEvent.click(cell(cellName))
  await userEvent.click(checkbox(takeOff))
  await userEvent.click(checkbox(putOn))
  await userEvent.click(screen.getByRole('button', { name: 'Apply' }))
}

describe('AssignmentsView', () => {
  beforeEach(() => {
    apiMock.getAssignments.mockReset()
    apiMock.getAssignments.mockResolvedValue(WEEK_ANSWER)
    apiMock.getUsers.mockReset()
    apiMock.getUsers.mockResolvedValue(USERS)
    apiMock.saveAssignments.mockReset()
    apiMock.saveAssignments.mockResolvedValue(null)
  })

  describe('loading', () => {
    it('asks for the club’s today first, then for the week it falls in', async () => {
      await renderLoaded()

      expect(apiMock.getAssignments).toHaveBeenNthCalledWith(1)
      expect(apiMock.getAssignments).toHaveBeenNthCalledWith(2, '2026-12-13', '2026-12-19')
      expect(apiMock.getUsers).toHaveBeenCalledTimes(1)
    })

    it('says it is loading until the club’s today is known', () => {
      apiMock.getAssignments.mockReturnValue(createDeferred().promise)

      render(<AssignmentsView />)

      expect(screen.getByText('Loading assignments...')).toBeInTheDocument()
      expect(screen.queryByRole('table')).not.toBeInTheDocument()
    })

    it('shows the error when the first answer cannot be loaded', async () => {
      apiMock.getAssignments.mockRejectedValue(new ApiError('could not fetch assignments', 500))

      render(<AssignmentsView />)

      expect(await screen.findByRole('alert')).toHaveTextContent('could not fetch assignments')
      expect(screen.queryByRole('table')).not.toBeInTheDocument()
    })

    it('says so when the answer does not tell which day it is at the club', async () => {
      apiMock.getAssignments.mockResolvedValue({})

      render(<AssignmentsView />)

      expect(await screen.findByRole('alert')).toHaveTextContent('Could not tell which day it is at the club.')
    })

    it('says so when there are no duties to assign', async () => {
      apiMock.getAssignments.mockResolvedValue({ ...WEEK_ANSWER, duties: [] })

      render(<AssignmentsView />)

      expect(await screen.findByText('There are no duties to assign.')).toBeInTheDocument()
      expect(screen.queryByRole('table')).not.toBeInTheDocument()
    })

    it('keeps the grid, with the pickers off, when the people cannot be loaded', async () => {
      apiMock.getUsers.mockRejectedValue(new ApiError('could not fetch users', 500))

      await renderLoaded()

      expect(await screen.findByRole('alert')).toHaveTextContent('Could not load the people: could not fetch users')
      expect(cell('Tees, Fri 12/18: Han Solo')).toBeDisabled()
      expect(cell('Tees, standing: Han Solo')).toBeDisabled()
    })
  })

  describe('the week', () => {
    it('shows each duty with its people for each day', async () => {
      await renderLoaded()

      expect(screen.getByText(THIS_WEEK_LABEL)).toBeInTheDocument()
      expect(cell('Tees, standing: Han Solo')).toBeInTheDocument()
      expect(cell('Tees, Wed 12/16: Han Solo')).toBeInTheDocument()
      expect(cell('Tees, Thu 12/17: Lando Calrissian')).toBeInTheDocument()
      expect(cell('Rough, Wed 12/16: Not assigned')).toBeInTheDocument()
    })

    it('locks the days before today, and lets today and the days after it be picked', async () => {
      await renderLoaded()

      expect(cell('Tees, Mon 12/14: Han Solo')).toBeDisabled()
      expect(cell('Tees, Wed 12/16: Han Solo')).toBeEnabled()
      expect(cell('Tees, standing: Han Solo')).toBeEnabled()
    })

    it('asks for the next week, and for this week again', async () => {
      await renderLoaded()

      await userEvent.click(screen.getByRole('button', { name: 'Next week' }))

      expect(await screen.findByText(NEXT_WEEK_LABEL)).toBeInTheDocument()
      expect(apiMock.getAssignments).toHaveBeenLastCalledWith('2026-12-20', '2026-12-26')

      await userEvent.click(screen.getByRole('button', { name: 'This week' }))

      expect(await screen.findByText(THIS_WEEK_LABEL)).toBeInTheDocument()
      expect(apiMock.getAssignments).toHaveBeenLastCalledWith('2026-12-13', '2026-12-19')
    })

    it('does not offer This week while already on it', async () => {
      await renderLoaded()

      expect(screen.getByRole('button', { name: 'This week' })).toBeDisabled()
    })

    it('keeps unsaved changes when the person moves to another week and back', async () => {
      await renderLoaded()
      await replacePerson('Tees, Fri 12/18: Han Solo', 'Han Solo', 'Rey Niima')

      await userEvent.click(screen.getByRole('button', { name: 'Next week' }))
      await screen.findByText(NEXT_WEEK_LABEL)
      await userEvent.click(screen.getByRole('button', { name: 'Previous week' }))

      expect(await screen.findByRole('button', { name: 'Tees, Fri 12/18: Rey Niima' })).toBeInTheDocument()
      expect(screen.getByText('1 unsaved change')).toBeInTheDocument()
    })

    it('shows the error, and keeps the toolbar, when a week cannot be loaded', async () => {
      await renderLoaded()
      apiMock.getAssignments.mockRejectedValue(new ApiError('could not fetch assignments', 500))

      await userEvent.click(screen.getByRole('button', { name: 'Next week' }))

      expect(await screen.findByRole('alert')).toHaveTextContent('could not fetch assignments')
      expect(screen.getByRole('button', { name: 'Next week' })).toBeInTheDocument()
    })
  })

  describe('choosing people', () => {
    it('offers only operators, since the grid is for duties', async () => {
      await renderLoaded()

      await userEvent.click(cell('Tees, Fri 12/18: Han Solo'))

      expect(checkbox('Han Solo')).toBeChecked()
      expect(checkbox('Lando Calrissian')).not.toBeChecked()
      expect(checkbox('Rey Niima')).not.toBeChecked()
      expect(screen.queryByRole('checkbox', { name: 'Luke Skywalker' })).not.toBeInTheDocument()
      expect(screen.queryByRole('checkbox', { name: 'Mon Mothma' })).not.toBeInTheDocument()
    })

    it('changes a day, and counts it as an unsaved change', async () => {
      await renderLoaded()

      await replacePerson('Tees, Fri 12/18: Han Solo', 'Han Solo', 'Rey Niima')

      expect(cell('Tees, Fri 12/18: Rey Niima')).toBeInTheDocument()
      expect(screen.getByText('1 unsaved change')).toBeInTheDocument()
    })

    it('leaves the day as it was when the picker is cancelled', async () => {
      await renderLoaded()
      await userEvent.click(cell('Tees, Fri 12/18: Han Solo'))
      await userEvent.click(checkbox('Rey Niima'))

      await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))

      expect(screen.queryByRole('checkbox')).not.toBeInTheDocument()
      expect(cell('Tees, Fri 12/18: Han Solo')).toBeInTheDocument()
      expect(screen.getByText(NO_CHANGES_TEXT)).toBeInTheDocument()
    })

    it('makes a day Not assigned when everyone is taken off', async () => {
      await renderLoaded()
      await userEvent.click(cell('Tees, Fri 12/18: Han Solo'))
      await userEvent.click(checkbox('Han Solo'))

      await userEvent.click(screen.getByRole('button', { name: 'Apply' }))

      expect(cell('Tees, Fri 12/18: Not assigned')).toBeInTheDocument()
    })

    it('puts the same people on every open day of the week, and leaves the past days alone', async () => {
      await renderLoaded()
      await userEvent.click(cell('Tees, Wed 12/16: Han Solo'))
      await userEvent.click(checkbox('Han Solo'))
      await userEvent.click(checkbox('Rey Niima'))

      await userEvent.click(screen.getByRole('button', { name: 'Apply Weekly' }))

      for (const name of [
        'Tees, Wed 12/16: Rey Niima',
        'Tees, Thu 12/17: Rey Niima',
        'Tees, Fri 12/18: Rey Niima',
        'Tees, Sat 12/19: Rey Niima',
        'Tees, Mon 12/14: Han Solo',
      ]) {
        expect(cell(name), name).toBeInTheDocument()
      }
      expect(screen.getByText('4 unsaved changes')).toBeInTheDocument()
    })

    it('unassigns a day in one tap, whoever is ticked in the picker', async () => {
      await renderLoaded()
      await userEvent.click(cell('Tees, Fri 12/18: Han Solo'))
      await userEvent.click(checkbox('Rey Niima'))

      await userEvent.click(screen.getByRole('button', { name: 'Unassign' }))

      expect(cell('Tees, Fri 12/18: Not assigned')).toBeInTheDocument()
      expect(cell('Tees, standing: Han Solo')).toBeInTheDocument()
      expect(screen.getByText('1 unsaved change')).toBeInTheDocument()
    })

    it('unassigns the standing people, which the days without a change of their own follow', async () => {
      await renderLoaded()
      await userEvent.click(cell('Tees, standing: Han Solo'))

      await userEvent.click(screen.getByRole('button', { name: 'Unassign' }))

      expect(cell('Tees, standing: Not assigned')).toBeInTheDocument()
      expect(cell('Tees, Fri 12/18: Not assigned')).toBeInTheDocument()
      expect(cell('Tees, Thu 12/17: Lando Calrissian')).toBeInTheDocument()
    })

    it('changes the standing people, which the days without a change of their own follow', async () => {
      await renderLoaded()

      await replacePerson('Tees, standing: Han Solo', 'Han Solo', 'Lando Calrissian')

      expect(cell('Tees, standing: Lando Calrissian')).toBeInTheDocument()
      expect(cell('Tees, Fri 12/18: Lando Calrissian')).toBeInTheDocument()
      expect(cell('Tees, Thu 12/17: Lando Calrissian')).toBeInTheDocument()
    })

    it('does not offer the whole week for the standing people', async () => {
      await renderLoaded()

      await userEvent.click(cell('Tees, standing: Han Solo'))

      expect(screen.queryByRole('button', { name: 'Apply Weekly' })).not.toBeInTheDocument()
    })
  })

  describe('saving', () => {
    it('has nothing to save, or discard, until something changes', async () => {
      await renderLoaded()

      expect(screen.getByRole('button', { name: SAVE_BUTTON })).toBeDisabled()
      expect(screen.getByRole('button', { name: 'Discard changes' })).toBeDisabled()
    })

    it('sends the changes, then shows the week again with nothing unsaved', async () => {
      await renderLoaded()
      await replacePerson('Tees, Fri 12/18: Han Solo', 'Han Solo', 'Rey Niima')

      await userEvent.click(screen.getByRole('button', { name: SAVE_BUTTON }))

      await waitFor(() =>
        expect(apiMock.saveAssignments).toHaveBeenCalledWith([
          { kind: 'duty', id: 'duty-tees', date: '2026-12-18', user_ids: ['user-rey'] },
        ])
      )
      expect(await screen.findByText(NO_CHANGES_TEXT)).toBeInTheDocument()
      await screen.findByRole('table', { name: GRID_NAME })
      expect(apiMock.getAssignments).toHaveBeenCalledTimes(3)
    })

    it('shows the server’s message, and keeps the changes, when it refuses the save', async () => {
      apiMock.saveAssignments.mockRejectedValue(
        new ApiError('entry 1: only operators can be assigned to a duty', 400)
      )
      await renderLoaded()
      await replacePerson('Tees, Fri 12/18: Han Solo', 'Han Solo', 'Rey Niima')

      await userEvent.click(screen.getByRole('button', { name: SAVE_BUTTON }))

      expect(await screen.findByRole('alert')).toHaveTextContent(
        'entry 1: only operators can be assigned to a duty'
      )
      expect(screen.getByText('1 unsaved change')).toBeInTheDocument()
      expect(cell('Tees, Fri 12/18: Rey Niima')).toBeInTheDocument()
      expect(screen.getByRole('button', { name: SAVE_BUTTON })).toBeEnabled()
    })

    it('shows Saving… and holds the buttons while the server answers', async () => {
      const save = createDeferred()
      apiMock.saveAssignments.mockReturnValue(save.promise)
      await renderLoaded()
      await replacePerson('Tees, Fri 12/18: Han Solo', 'Han Solo', 'Rey Niima')

      await userEvent.click(screen.getByRole('button', { name: SAVE_BUTTON }))

      expect(screen.getByRole('button', { name: 'Saving…' })).toBeDisabled()
      expect(screen.getByRole('button', { name: 'Discard changes' })).toBeDisabled()

      save.resolve(null)
      expect(await screen.findByText(NO_CHANGES_TEXT)).toBeInTheDocument()
    })

    it('throws the changes away when they are discarded', async () => {
      await renderLoaded()
      await replacePerson('Tees, Fri 12/18: Han Solo', 'Han Solo', 'Rey Niima')

      await userEvent.click(screen.getByRole('button', { name: 'Discard changes' }))

      expect(cell('Tees, Fri 12/18: Han Solo')).toBeInTheDocument()
      expect(screen.getByText(NO_CHANGES_TEXT)).toBeInTheDocument()
      expect(apiMock.saveAssignments).not.toHaveBeenCalled()
    })
  })
})