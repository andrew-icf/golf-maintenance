import { describe, expect, it } from 'vitest'
import { FINN, HAN, LANDO, REY, USERS } from '../../test/fixtures/assignmentGridCases'
import { choicesFor, describeChangeCount, describePeople, peopleWithTitle } from './assignmentPeople'

// Test data
const ODD_USERS = [
  null,
  'text',
  { id: '', full_name: 'No id', job_title: 'operator' },
  { full_name: 'Also no id', job_title: 'operator' },
  { id: 'user-blank', full_name: '   ', job_title: 'operator' },
  { id: 'user-spaces', full_name: '  Padmé Amidala  ', job_title: 'operator' },
  { id: 'user-no-name', job_title: 'operator' },
]

describe('peopleWithTitle', () => {
  it('lists the people with that job title, in the order given', () => {
    expect(peopleWithTitle(USERS, 'operator')).toEqual([
      { id: 'user-han', name: 'Han Solo' },
      { id: 'user-lando', name: 'Lando Calrissian' },
      { id: 'user-rey', name: 'Rey Niima' },
    ])
    expect(peopleWithTitle(USERS, 'greenskeeper').map((person) => person.name)).toEqual([
      'Luke Skywalker',
      'Finn',
    ])
  })

  it('leaves out people with no job title, and admins whose title is another one', () => {
    const names = peopleWithTitle(USERS, 'operator').map((person) => person.name)

    expect(names).not.toContain('No Title')
    expect(names).not.toContain('Mon Mothma')
  })

  it('skips what is not a person with an id, trims names, and calls a nameless person Someone', () => {
    expect(peopleWithTitle(ODD_USERS, 'operator').map((person) => person.name)).toEqual([
      'Someone',
      'Padmé Amidala',
      'Someone',
    ])
  })

  it.each([null, undefined, 'text', {}])('gives nobody for %s', (users) => {
    expect(peopleWithTitle(users, 'operator')).toEqual([])
  })
})

describe('choicesFor', () => {
  it('offers everyone who may be chosen, then anyone already chosen who is not on that list', () => {
    expect(choicesFor([HAN, LANDO], [LANDO, FINN]).map((person) => person.name)).toEqual([
      'Han Solo',
      'Lando Calrissian',
      'Finn',
    ])
  })

  it('offers only those who may be chosen when nobody is chosen', () => {
    expect(choicesFor([HAN, REY], [])).toEqual([HAN, REY])
  })

  it('does not modify what it is given', () => {
    const eligible = [HAN]

    choicesFor(eligible, [FINN])

    expect(eligible).toEqual([HAN])
  })
})

describe('describePeople', () => {
  it('says Not assigned for nobody', () => {
    expect(describePeople([])).toBe('Not assigned')
  })

  it('joins the names of several people', () => {
    expect(describePeople([HAN, LANDO])).toBe('Han Solo, Lando Calrissian')
  })
})

describe('describeChangeCount', () => {
  it.each([
    { count: 0, expected: 'No unsaved changes' },
    { count: 1, expected: '1 unsaved change' },
    { count: 3, expected: '3 unsaved changes' },
  ])('says "$expected" for $count', ({ count, expected }) => {
    expect(describeChangeCount(count)).toBe(expected)
  })
})