import { describe, expect, it } from 'vitest'
import { ACCESS_CASES } from '../../test/fixtures/assignmentGridCases'
import { canEditAssignments } from './assignmentAccess'

describe('canEditAssignments', () => {
  it.each(ACCESS_CASES)('says $allowed for $label', ({ user, allowed }) => {
    expect(canEditAssignments(user)).toBe(allowed)
  })
})