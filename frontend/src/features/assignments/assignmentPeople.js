function isObject(value) {
  return value !== null && typeof value === 'object'
}

// The people in the users list who have this job title, as { id, name }, in the order given
export function peopleWithTitle(users, jobTitle) {
  if (!Array.isArray(users)) {
    return []
  }

  return users
    .filter((user) => isObject(user) && typeof user.id === 'string' && user.id !== '' && user.job_title === jobTitle)
    .map((user) => ({
      id: user.id,
      name: typeof user.full_name === 'string' && user.full_name.trim() !== '' ? user.full_name.trim() : 'Someone',
    }))
}

// The people to offer in the picker: everyone who may be chosen, then anyone already chosen who is
// not on that list, so they can still be taken off
export function choicesFor(eligible, selected) {
  const eligibleIds = new Set(eligible.map((person) => person.id))

  return [...eligible, ...selected.filter((person) => !eligibleIds.has(person.id))]
}

export function describePeople(people) {
  return people.length === 0 ? 'Not assigned' : people.map((person) => person.name).join(', ')
}

export function describeChangeCount(count) {
  if (count === 0) {
    return 'No unsaved changes'
  }
  return count === 1 ? '1 unsaved change' : `${count} unsaved changes`
}