export const TODAY = '2026-12-14'
export const TOMORROW = '2026-12-15'
export const CLUB_DAY = '2026-11-17'

export const HAN = { id: 'user-han', name: 'Han Solo' }
export const LANDO = { id: 'user-lando', name: 'Lando Calrissian' }
export const CHEWIE = { id: 'user-chewie', name: 'Chewbacca' }
export const LUKE = { id: 'user-luke', name: 'Luke Skywalker' }
export const REY = { id: 'user-rey', name: 'Rey Niima' }
export const FINN = { id: 'user-finn', name: 'Finn' }
export const YODA = { id: 'user-yoda', name: 'Yoda' }

export const ASSIGNMENTS = {
  date: TODAY,
  duties: [
    {
      duty_id: 'duty-tees',
      code: 'tees',
      name: 'Tees',
      standing: [HAN],
      days: [
        { date: TOMORROW, changed: true, people: [LANDO] },
        { date: TODAY, changed: false, people: [HAN] },
      ],
    },
    {
      duty_id: 'duty-bunkers',
      code: 'bunkers',
      name: 'Bunkers',
      standing: [HAN],
      days: [{ date: TODAY, changed: true, people: [LANDO, CHEWIE] }],
    },
    {
      duty_id: 'duty-rough',
      code: 'rough',
      name: 'Rough',
      standing: [HAN],
      days: [{ date: TODAY, changed: true, people: [] }],
    },
    {
      duty_id: 'duty-fairways',
      code: 'fairways',
      name: 'Fairways',
      standing: [CHEWIE],
      days: [],
    },
  ],
  holes: [
    {
      hole_id: 'hole-1',
      standing: [LUKE],
      days: [{ date: TODAY, changed: true, people: [REY, FINN] }],
    },
    {
      hole_id: 'hole-2',
      standing: [FINN],
      days: [{ date: TODAY, changed: false, people: [FINN] }],
    },
  ],
}

export const ASSIGNMENT_NAMES_BY_DUTY = {
  tees: ['Han Solo'],
  bunkers: ['Lando Calrissian', 'Chewbacca'],
  rough: [],
  fairways: ['Chewbacca'],
}

export const NOT_ASSIGNMENTS_CASES = [
  { label: 'null', assignments: null },
  { label: 'undefined', assignments: undefined },
  { label: 'text', assignments: 'nothing' },
  { label: 'a list', assignments: [] },
  { label: 'an empty object', assignments: {} },
]

export const ODD_ASSIGNMENTS = {
  date: TODAY,
  duties: [
    { code: 'tees', standing: [], days: [{ date: TODAY, people: [null, 'text', 7, HAN] }] },
    { code: 'bunkers', standing: 'nobody', days: 'none' },
    null,
    { code: '', standing: [HAN], days: [] },
  ],
  holes: [null, { hole_id: 'hole-1', standing: [], days: [{ date: TODAY, people: [null, LUKE] }] }],
}

export function assignmentsOnHole(holeId) {
  return {
    date: CLUB_DAY,
    duties: [
      {
        duty_id: 'duty-rolling',
        code: 'rolling',
        name: 'Rolling',
        standing: [HAN],
        days: [{ date: CLUB_DAY, changed: false, people: [HAN] }],
      },
    ],
    holes: [
      { hole_id: holeId, standing: [YODA], days: [{ date: CLUB_DAY, changed: false, people: [YODA] }] },
      { hole_id: 'another-hole', standing: [REY], days: [{ date: CLUB_DAY, changed: false, people: [REY] }] },
    ],
  }
}