import { ASSIGNMENT_EDITOR_JOB_TITLES } from '../../features/assignments/assignmentAccess'

// Where everyone lands after logging in
export const LANDING_PATH = '/schedule'

// Every page in the side nav. `width` is how much of the screen the page's content may use:
// 'full' fills the available space, 'reading' stays at a comfortable line length. `jobTitles`, when
// an item has it, limits the link to people with one of those job titles.
export const NAV_ITEMS = [
  { path: '/schedule', label: 'Schedule', title: 'Schedule', icon: 'schedule', width: 'full' },
  { path: '/course', label: 'Course', title: 'Course', icon: 'course', width: 'full' },
  { path: '/equipment', label: 'Equipment', title: 'Equipment', icon: 'equipment', width: 'reading' },
  {
    path: '/assignments',
    label: 'Assignments',
    title: 'Assignments',
    icon: 'assignments',
    width: 'full',
    jobTitles: ASSIGNMENT_EDITOR_JOB_TITLES,
  },
]

// The links this person sees in the side nav
export function visibleNavItems(user) {
  return NAV_ITEMS.filter(
    (item) => !item.jobTitles || (Boolean(user?.job_title) && item.jobTitles.includes(user.job_title))
  )
}

// Finds the nav item for the page being shown, given the URL's path.
// The router matches paths without regard to case, so this does too.
export function findNavItem(pathname) {
  const normalizedPath = pathname.toLowerCase()

  return NAV_ITEMS.find(
    (item) => normalizedPath === item.path || normalizedPath.startsWith(`${item.path}/`)
  )
}