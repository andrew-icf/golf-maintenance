export const CLUB_TODAY = '2026-12-16'
export const WEEK_START = '2026-12-13'
export const WEEK_DATES = [
  '2026-12-13',
  '2026-12-14',
  '2026-12-15',
  '2026-12-16',
  '2026-12-17',
  '2026-12-18',
  '2026-12-19',
]

export const HAN = { id: 'user-han', name: 'Han Solo' }
export const LANDO = { id: 'user-lando', name: 'Lando Calrissian' }
export const LUKE = { id: 'user-luke', name: 'Luke Skywalker' }
export const REY = { id: 'user-rey', name: 'Rey Niima' }
export const FINN = { id: 'user-finn', name: 'Finn' }

// The seven days of the week as the server sends them: a day with a change lists its own people,
// and any other day lists the standing people
function daysOf(standing, changes = {}) {
  return WEEK_DATES.map((date) =>
    Object.hasOwn(changes, date)
      ? { date, changed: true, people: changes[date] }
      : { date, changed: false, people: standing }
  )
}

// Today is Wednesday the 16th. Tees has Lando on Thursday, Rough has nobody on Wednesday, and hole-1
// has Rey and Finn on Friday.
export const WEEK_ANSWER = {
  date: CLUB_TODAY,
  duties: [
    {
      duty_id: 'duty-tees',
      code: 'tees',
      name: 'Tees',
      standing: [HAN],
      days: daysOf([HAN], { '2026-12-17': [LANDO] }),
    },
    {
      duty_id: 'duty-rough',
      code: 'rough',
      name: 'Rough',
      standing: [HAN],
      days: daysOf([HAN], { '2026-12-16': [] }),
    },
  ],
  holes: [
    { hole_id: 'hole-1', standing: [LUKE], days: daysOf([LUKE], { '2026-12-18': [REY, FINN] }) },
    { hole_id: 'hole-2', standing: [FINN], days: daysOf([FINN]) },
  ],
}

// Whether a day can still be changed: not before today, and not more than 14 days after it
export const DAY_STATUS_CASES = [
  { label: 'yesterday', clubToday: CLUB_TODAY, date: '2026-12-15', expected: 'past' },
  { label: 'a long time ago', clubToday: CLUB_TODAY, date: '2026-01-01', expected: 'past' },
  { label: 'today', clubToday: CLUB_TODAY, date: CLUB_TODAY, expected: 'open' },
  { label: 'the last day that can be changed', clubToday: CLUB_TODAY, date: '2026-12-30', expected: 'open' },
  { label: 'the day after that', clubToday: CLUB_TODAY, date: '2026-12-31', expected: 'ahead' },
  { label: 'the last day, across a new year', clubToday: '2026-12-20', date: '2027-01-03', expected: 'open' },
  { label: 'the day after that, across a new year', clubToday: '2026-12-20', date: '2027-01-04', expected: 'ahead' },
]

export const NOT_AN_ANSWER_CASES = [
  { label: 'null', answer: null },
  { label: 'undefined', answer: undefined },
  { label: 'text', answer: 'nothing' },
  { label: 'a list', answer: [] },
  { label: 'an empty object', answer: {} },
]

// An answer with bad entries mixed in with one good duty. Only the good duty should come out, with
// its good people.
export const ODD_WEEK_ANSWER = {
  date: CLUB_TODAY,
  duties: [
    null,
    'text',
    { duty_id: '', name: 'No id', standing: [HAN], days: [] },
    {
      duty_id: 'duty-tees',
      name: 'Tees',
      standing: [HAN, HAN, { name: 'No id' }, null],
      days: [{ date: CLUB_TODAY, changed: true, people: [LANDO, { id: '' }] }, null],
    },
  ],
  holes: 'none',
}

export const USERS = [
  { id: 'user-han', full_name: 'Han Solo', role: 'staff', job_title: 'operator' },
  { id: 'user-lando', full_name: 'Lando Calrissian', role: 'staff', job_title: 'operator' },
  { id: 'user-rey', full_name: 'Rey Niima', role: 'staff', job_title: 'operator' },
  { id: 'user-luke', full_name: 'Luke Skywalker', role: 'staff', job_title: 'greenskeeper' },
  { id: 'user-finn', full_name: 'Finn', role: 'staff', job_title: 'greenskeeper' },
  { id: 'user-mon', full_name: 'Mon Mothma', role: 'admin', job_title: 'superintendent' },
  { id: 'user-nobody', full_name: 'No Title', role: 'staff', job_title: null },
]

// Who may see and use the Assignments screen
export const ACCESS_CASES = [
  { label: 'a superintendent', user: { id: 'u1', job_title: 'superintendent' }, allowed: true },
  { label: 'an assistant superintendent', user: { id: 'u2', job_title: 'assistant_superintendent' }, allowed: true },
  { label: 'a master mechanic', user: { id: 'u3', job_title: 'master_mechanic' }, allowed: false },
  { label: 'an operator', user: { id: 'u4', job_title: 'operator' }, allowed: false },
  { label: 'a greenskeeper', user: { id: 'u5', job_title: 'greenskeeper' }, allowed: false },
  { label: 'a landscaper', user: { id: 'u6', job_title: 'landscaper' }, allowed: false },
  { label: 'an office admin', user: { id: 'u7', job_title: 'office_admin' }, allowed: false },
  { label: 'a person with no job title', user: { id: 'u8', job_title: null }, allowed: false },
  { label: 'nobody', user: null, allowed: false },
]