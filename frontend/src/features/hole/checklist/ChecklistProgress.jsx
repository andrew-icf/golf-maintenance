// The top of the checklist: how many tasks are accounted for, a bar, and a line saying how they
// split. A task set aside for today counts as accounted for. The wording defaults to a hole's
// checklist, and another list can give its own title, its own words for having no tasks, the rule
// for being complete (or none), and the level of its heading.
export function ChecklistProgress({
  summary,
  titleId,
  title = 'Today’s checklist',
  emptyText = 'There are no tasks for this hole today.',
  ruleText = 'The hole is completed when every task is checked or marked not today.',
  headingLevel = 'h3',
}) {
  const { total, done, notToday, accountedFor, isComplete } = summary
  const percent = total > 0 ? Math.round((accountedFor / total) * 100) : 0
  const Heading = headingLevel

  return (
    <div className="checklist-top">
      <div className="checklist-top-line">
        <Heading id={ titleId } className="checklist-title">{ title }</Heading>
        { total > 0 && (
          <p className="checklist-count">
            { `${accountedFor} of ${total} ${total === 1 ? 'task' : 'tasks'} accounted for` }
          </p>
        )}
      </div>

      { total === 0 ? (
        <p className="checklist-note">{ emptyText }</p>
      ) : (
        <>
          <div
            role="progressbar"
            aria-label="Tasks accounted for"
            aria-valuemin={ 0 }
            aria-valuemax={ total }
            aria-valuenow={ accountedFor }
            className="checklist-bar"
          >
            <div className="checklist-bar-fill" style={ { width: `${percent}%` } } />
          </div>
          <p className="checklist-note">
            { isComplete
              ? 'Every task is accounted for.'
              : `${done} done · ${notToday} not today.${ruleText ? ` ${ruleText}` : ''}` }
          </p>
        </>
      )}
    </div>
  )
}