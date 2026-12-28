import { useState } from 'react'
import { Modal } from '../../components/Modal'

// Chooses the people for one cell. Choosing nobody means not assigned, and Unassign does that in
// one tap. A day can also be set for every open day this week.
export function AssignmentPicker({
  title,
  choices,
  selectedIds,
  isDay,
  onApply,
  onApplyToWeek,
  onClose,
}) {
  const [chosenIds, setChosenIds] = useState(selectedIds)
  const chosenPeople = choices.filter((person) => chosenIds.includes(person.id))

  function toggle(personId) {
    setChosenIds((current) =>
      current.includes(personId) ? current.filter((id) => id !== personId) : [...current, personId]
    )
  }

  function handleSubmit(event) {
    event.preventDefault()
    onApply(chosenPeople)
  }

  return (
    <Modal title={ title } onClose={ onClose }>
      <form className="assignment-picker" onSubmit={ handleSubmit }>
        <fieldset className="assignment-picker-people">
          <legend>People</legend>
          { choices.length === 0 ? (
            <p className="status">There are no people to choose from.</p>
          ) : (
            <ul>
              {choices.map((person) => (
                <li key={ person.id }>
                  <label>
                    <input
                      type="checkbox"
                      checked={ chosenIds.includes(person.id) }
                      onChange={ () => toggle(person.id) }
                    />
                    { person.name }
                  </label>
                </li>
              ))}
            </ul>
          )}
        </fieldset>
        <p className="assignment-picker-hint">Choosing nobody means not assigned.</p>

        <div className="assignment-picker-actions">
          <button type="submit" className="primary">Apply</button>
          { isDay && (
            <button type="button" className="outline" onClick={ () => onApplyToWeek(chosenPeople) }>
              Apply Weekly
            </button>
          )}
          <button type="button" className="cancel" onClick={ onClose }>Cancel</button>
          <button type="button" className="danger" onClick={ () => onApply([]) }>Unassign</button>
        </div>
      </form>
    </Modal>
  )
}