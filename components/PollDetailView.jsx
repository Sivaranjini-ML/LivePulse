import { useEffect, useState } from 'react'
import { buildPollWebSocketUrl, castVote, getPollDetails } from '../services/api'

export function PollDetailView({
  pollId,
  user,
  onBack,
  onCopyLink,
  copiedPollId,
  onOpenAuth,
  onClosePoll,
  onDeletePoll,
}) {
  const [results, setResults] = useState(null)
  const [hasVoted, setHasVoted] = useState(false)
  const [selectedOptions, setSelectedOptions] = useState([])
  const [loading, setLoading] = useState(true)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')
  const [voteFeedback, setVoteFeedback] = useState('')
  const [wsStatus, setWsStatus] = useState('connecting')

  useEffect(() => {
    let active = true

    getPollDetails(pollId)
      .then((data) => {
        if (!active) return
        setResults(data.poll)
        setHasVoted(Boolean(data.has_voted))
        setError('')
      })
      .catch((err) => {
        if (!active) return
        setError(err.message || 'Failed to load poll details.')
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [pollId, user?.id])

  useEffect(() => {
    if (!pollId) return undefined

    let ws
    let reconnectTimer
    let disposed = false

    const connect = () => {
      if (disposed) return
      ws = new WebSocket(buildPollWebSocketUrl(pollId))

      ws.onopen = () => {
        if (!disposed) setWsStatus('connected')
      }

      ws.onmessage = (event) => {
        if (disposed) return
        try {
          const updated = JSON.parse(event.data)
          if (updated && updated.poll_id === pollId) {
            setResults(updated)
          }
        } catch {
          // Ignore malformed frame
        }
      }

      ws.onerror = () => {
        if (!disposed) setWsStatus('offline')
      }

      ws.onclose = () => {
        if (disposed) return
        setWsStatus('reconnecting')
        reconnectTimer = setTimeout(connect, 2500)
      }
    }

    connect()

    return () => {
      disposed = true
      if (reconnectTimer) clearTimeout(reconnectTimer)
      if (ws && ws.readyState <= WebSocket.OPEN) {
        ws.close()
      }
    }
  }, [pollId])

  const handleToggleOption = (optionId) => {
    if (!results) return
    if (results.allow_multiple) {
      setSelectedOptions((prev) =>
        prev.includes(optionId) ? prev.filter((id) => id !== optionId) : [...prev, optionId],
      )
    } else {
      setSelectedOptions([optionId])
    }
  }

  const handleSubmitVote = async (e) => {
    e.preventDefault()
    if (selectedOptions.length === 0) {
      setError('Please select at least one option to submit your vote.')
      return
    }

    setError('')
    setVoteFeedback('')
    setSubmitting(true)
    try {
      const data = await castVote(pollId, selectedOptions)
      setResults(data.results)
      setHasVoted(true)
      setVoteFeedback('Your vote has been recorded and broadcasted live!')
    } catch (err) {
      if (err.status === 409) {
        setHasVoted(true)
      }
      setError(err.message || 'Could not record vote.')
    } finally {
      setSubmitting(false)
    }
  }

  if (loading) {
    return (
      <section className="panel-card">
        <div className="empty-state">Loading live poll & WebSocket stream...</div>
      </section>
    )
  }

  if (!results) {
    return (
      <section className="panel-card">
        <button type="button" className="btn btn-ghost btn-sm" onClick={onBack}>
          ← Back to Polls
        </button>
        <div className="alert alert-error" style={{ marginTop: 16 }}>
          {error || 'Poll not found.'}
        </div>
      </section>
    )
  }

  const isOwner = user && user.id === results.owner_id
  const canVote = !results.is_closed && !hasVoted && (!results.require_auth || Boolean(user))

  return (
    <section className="poll-detail-layout">
      <div className="detail-topbar">
        <button type="button" className="btn btn-ghost btn-sm" onClick={onBack}>
          ← Back to Polls
        </button>

        <div className="detail-topbar-actions">
          <span className={`ws-badge ${wsStatus}`}>
            <span className="status-pill-dot" />
            {wsStatus === 'connected'
              ? 'Live WebSocket'
              : wsStatus === 'reconnecting'
                ? 'Reconnecting...'
                : wsStatus === 'connecting'
                  ? 'Connecting...'
                  : 'Offline'}
          </span>

          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={() => onCopyLink(results.poll_id)}
          >
            {copiedPollId === results.poll_id ? 'Link Copied!' : 'Share Poll Link'}
          </button>

          {isOwner && !results.is_closed && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={async () => {
                const updated = await onClosePoll(results.poll_id)
                if (updated) setResults(updated)
              }}
            >
              Close Poll
            </button>
          )}

          {isOwner && (
            <button
              type="button"
              className="btn btn-danger btn-sm"
              onClick={() => onDeletePoll(results.poll_id)}
            >
              Delete Poll
            </button>
          )}
        </div>
      </div>

      <div className="panel-card poll-detail-card">
        <div className="poll-card-top">
          <div className="poll-badges">
            <span className={`status-pill ${results.is_closed ? 'closed' : 'live'}`}>
              <span className="status-pill-dot" />
              {results.is_closed ? 'Closed' : 'Live Voting'}
            </span>
            <span className="meta-pill">
              {results.allow_multiple ? 'Multiple selection' : 'Single choice'}
            </span>
            {results.require_auth && <span className="meta-pill accent">Sign-in required</span>}
          </div>
          <span className="poll-date">
            Created by <strong>{results.owner_name || 'Creator'}</strong>
          </span>
        </div>

        <h1 className="detail-question">{results.question}</h1>
        {results.description && <p className="detail-description">{results.description}</p>}

        {error && <div className="alert alert-error">{error}</div>}
        {voteFeedback && <div className="alert alert-success">{voteFeedback}</div>}

        {results.require_auth && !user && !results.is_closed && (
          <div className="alert alert-info auth-prompt-inline">
            <span>This poll requires authentication before voting.</span>
            <button type="button" className="btn btn-primary btn-sm" onClick={onOpenAuth}>
              Sign In to Vote
            </button>
          </div>
        )}

        <form onSubmit={handleSubmitVote} className="live-options-list">
          {(results.options || []).map((option) => {
            const isSelected = selectedOptions.includes(option.id)
            return (
              <label
                key={option.id}
                className={`live-option-card ${isSelected ? 'selected' : ''} ${
                  !canVote ? 'readonly' : ''
                }`}
              >
                <div className="live-option-fill" style={{ width: `${option.percentage || 0}%` }} />
                <div className="live-option-content">
                  <div className="live-option-left">
                    {canVote && (
                      <input
                        type={results.allow_multiple ? 'checkbox' : 'radio'}
                        name="poll-option"
                        checked={isSelected}
                        onChange={() => handleToggleOption(option.id)}
                      />
                    )}
                    <span className="live-option-text">{option.text}</span>
                  </div>
                  <div className="live-option-metrics">
                    <strong>{option.percentage ?? 0}%</strong>
                    <span>
                      {option.votes} vote{option.votes === 1 ? '' : 's'}
                    </span>
                  </div>
                </div>
              </label>
            )
          })}

          <div className="detail-footer-bar">
            <div className="total-votes-pill">
              Total Votes: <strong>{results.total_votes || 0}</strong>
            </div>

            {canVote ? (
              <button
                type="submit"
                className="btn btn-primary"
                disabled={submitting || selectedOptions.length === 0}
              >
                {submitting ? 'Submitting Vote...' : 'Submit Vote'}
              </button>
            ) : (
              <span className="voted-note">
                {results.is_closed
                  ? 'Voting is closed for this poll.'
                  : hasVoted
                    ? 'You have already voted. Results update live automatically.'
                    : ''}
              </span>
            )}
          </div>
        </form>
      </div>
    </section>
  )
}
