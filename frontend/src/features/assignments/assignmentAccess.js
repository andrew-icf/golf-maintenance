// Only these job titles may see and change assignments. This must match the job titles the server
// allows on PUT /api/assignments (RequireJobTitle in router.go).
export const ASSIGNMENT_EDITOR_JOB_TITLES = ['superintendent', 'assistant_superintendent']

export function canEditAssignments(user) {
  return Boolean(user?.job_title) && ASSIGNMENT_EDITOR_JOB_TITLES.includes(user.job_title)
}