import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { ACCESS_CASES } from '../../test/fixtures/assignmentGridCases'
import { AssignmentsRoute } from './AssignmentsRoute'

const { useAuthMock } = vi.hoisted(() => ({ useAuthMock: vi.fn() }))

vi.mock('../auth/AuthContext', () => ({ useAuth: useAuthMock }))

const PAGE_TEXT = 'Assignments page'
const LANDING_TEXT = 'Schedule page'

// Actions
function renderAtAssignments(user) {
  useAuthMock.mockReturnValue({ user })

  render(
    <MemoryRouter initialEntries={ ['/assignments'] }>
      <Routes>
        <Route
          path="/assignments"
          element={
            <AssignmentsRoute>
              <p>{ PAGE_TEXT }</p>
            </AssignmentsRoute>
          }
        />
        <Route path="/schedule" element={ <p>{ LANDING_TEXT }</p> } />
      </Routes>
    </MemoryRouter>
  )
}

describe('AssignmentsRoute', () => {
  beforeEach(() => {
    useAuthMock.mockReset()
  })

  it.each(ACCESS_CASES.filter((accessCase) => accessCase.allowed))('shows the page to $label', ({ user }) => {
    renderAtAssignments(user)

    expect(screen.getByText(PAGE_TEXT)).toBeInTheDocument()
    expect(screen.queryByText(LANDING_TEXT)).not.toBeInTheDocument()
  })

  it.each(ACCESS_CASES.filter((accessCase) => !accessCase.allowed))('sends $label to the landing page', ({ user }) => {
    renderAtAssignments(user)

    expect(screen.getByText(LANDING_TEXT)).toBeInTheDocument()
    expect(screen.queryByText(PAGE_TEXT)).not.toBeInTheDocument()
  })
})