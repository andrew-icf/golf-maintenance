import { Navigate } from 'react-router-dom'
import { LANDING_PATH } from '../../components/layout/navItems'
import { useAuth } from '../auth/AuthContext'
import { canEditAssignments } from './assignmentAccess'

// The Assignments screen is only for the people who may change assignments. Anyone else who types
// the address is sent to the landing page.
export function AssignmentsRoute({ children }) {
  const { user } = useAuth()

  return canEditAssignments(user) ? children : <Navigate to={ LANDING_PATH } replace />
}