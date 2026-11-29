import { useCallback, useEffect, useRef, useState } from 'react'
import { ApiError, isClockInRequired } from '../../../api'

const LOADING = { status: 'loading', date: null, marks: [], payload: null, error: '' }

function describeFailure(error) {
  return error instanceof Error && error.message ? error.message : 'Could not load the marks'
}

// What to tell the person about the row they just tapped, or nothing
function buildNotice(item, failure, reloaded, { findOwner, staleListMessage }) {
  let message = ''

  if (failure) {
    // The clock-in screen takes over, so there is nothing to say
    if (isClockInRequired(failure)) {
      return null
    }
    if (failure instanceof ApiError && failure.status === 409) {
      const owner = findOwner(reloaded.marks, item)
      message = `${owner?.user_name || 'Someone'} already marked this`
    } else if (failure instanceof ApiError && failure.status === 403) {
      message = 'You can’t check this task'
    } else {
      message = 'Couldn’t save. Try again.'
    }
  } else if (!reloaded.ok) {
    message = staleListMessage
  }

  return message ? { itemId: item.id, message } : null
}

// The part of keeping marks in step with the server that does not depend on what the marks are for.
// Every save is followed by a reload, and the server's answer is what the page shows.
//
// loadMarks asks the server for the marks and gives back { date, marks }. It must stay the same
// function until the thing it loads changes, since a new one starts a new load. findOwner says
// which mark belongs to a row, so a 409 can name the person who got there first.
export function useMarksEngine(loadMarks, { findOwner, staleListMessage }) {
  const [load, setLoad] = useState(LOADING)
  const [pendingIds, setPendingIds] = useState(() => new Set())
  const [notice, setNotice] = useState(null)
  const pendingRef = useRef(new Set())
  const latestRequest = useRef(0)

  // Only the newest request is shown, so answers that arrive out of order cannot show old data
  const fetchMarks = useCallback(async () => {
    latestRequest.current += 1
    const thisRequest = latestRequest.current

    try {
      const result = await loadMarks()
      const marks = Array.isArray(result?.marks) ? result.marks : []
      if (thisRequest === latestRequest.current) {
        const date = typeof result?.date === 'string' ? result.date : null
        setLoad({ status: 'ready', date, marks, payload: result, error: '' })
      }
      return { ok: true, marks }
    } catch (error) {
      if (thisRequest === latestRequest.current) {
        // Marks already on screen stay there when a later reload fails
        setLoad((current) =>
          current.status === 'ready' ? current : { ...LOADING, status: 'error', error: describeFailure(error) }
        )
      }
      return { ok: false, marks: [] }
    }
  }, [loadMarks])

  useEffect(() => {
    fetchMarks()
  }, [fetchMarks])

  // Runs one tap: send it, reload the marks, then say what happened. A row that is still saving
  // ignores a second tap.
  const run = useCallback(
    async (item, send) => {
      if (!item || pendingRef.current.has(item.id)) {
        return
      }

      pendingRef.current.add(item.id)
      setPendingIds(new Set(pendingRef.current))
      setNotice(null)

      let failure = null
      try {
        await send()
      } catch (error) {
        failure = error
      }
      const reloaded = await fetchMarks()

      pendingRef.current.delete(item.id)
      setPendingIds(new Set(pendingRef.current))
      setNotice(buildNotice(item, failure, reloaded, { findOwner, staleListMessage }))
    },
    [fetchMarks, findOwner, staleListMessage]
  )

  const retry = useCallback(() => {
    setLoad(LOADING)
    fetchMarks()
  }, [fetchMarks])

  const dismissNotice = useCallback(() => setNotice(null), [])

  return {
    status: load.status,
    date: load.date,
    serverMarks: load.marks,
    payload: load.payload,
    error: load.error,
    pendingIds,
    notice,
    run,
    retry,
    dismissNotice,
  }
}