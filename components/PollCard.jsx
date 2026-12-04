function isPollEffectivelyClosed(poll) {
  if (poll.is_closed) return true
  if (poll.expires_at) {
    return new Date(poll.expires_at).getTime() <= Date.now()
  }
  return false
}

function formatRelativeDate(isoString) {
  if (!isoString) return ''
  const date = new Date(isoString)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleDateString(undefined, {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
  })
}

export function PollCard({
  poll,
  onOpenPoll,
  onCopyLink,
  copiedPollId,
  showOwnerActions = false,
  onClosePoll,
  onDeletePoll,
}) {
  const closed = isPollEffectivelyClosed(poll)
  const totalVotes = poll.total_votes || 0
  const previewOptions = (poll.options || []).slice(0, 3)
  const extraCount = Math.max(0, (poll.options || []).length - 3)
  const isCopied = copiedPollId === poll.id

  return (
    <article className="poll-card">
      <div className="poll-card-top">
        <div className="poll-badges">
          <span className={`status-pill ${closed ? 'closed' : 'live'}`}>
            <span className="status-pill-dot" />
            {closed ? 'Closed' : 'Live'}
          </span>
          <span className="meta-pill">
            {poll.allow_multiple ? 'Multi-choice' : 'Single choice'}
          </span>
          {poll.require_auth && <span className="meta-pill accent">Auth required</span>}
        </div>
        <span className="poll-date">{formatRelativeDate(poll.created_at)}</span>
      </div>

      <button type="button" className="poll-card-title-btn" onClick={() => onOpenPoll(poll.id)}>
        <h3 className="poll-card-title">{poll.question}</h3>
      </button>

      {poll.description && <p className="poll-card-desc">{poll.description}</p>}

      <div className="poll-preview-options">
        {previewOptions.map((option) => {
          const pct = totalVotes > 0 ? Math.round((option.votes / totalVotes) * 1000) / 10 : 0
          return (
            <div key={option.id} className="preview-option-row">
              <div className="preview-option-label">
                <span>{option.text}</span>
                <span>{pct}%</span>
              </div>
              <div className="progress-track">
                <div className="progress-fill" style={{ width: `${pct}%` }} />
              </div>
            </div>
          )
        })}
        {extraCount > 0 && (
          <div className="more-options-note">+{extraCount} more option{extraCount > 1 ? 's' : ''}</div>
        )}
      </div>

      <div className="poll-card-footer">
        <div className="poll-stats-text">
          <span>by {poll.owner_name || 'Creator'}</span>
          <span>•</span>
          <strong>
            {totalVotes} vote{totalVotes === 1 ? '' : 's'}
          </strong>
        </div>

        <div className="poll-card-actions">
          <button
            type="button"
            className="btn btn-ghost btn-sm"
            onClick={() => onCopyLink(poll.id)}
          >
            {isCopied ? 'Copied!' : 'Share'}
          </button>
          <button
            type="button"
            className="btn btn-primary btn-sm"
            onClick={() => onOpenPoll(poll.id)}
          >
            {closed ? 'View Results' : 'Vote / Live'}
          </button>
        </div>
      </div>

      {showOwnerActions && (
        <div className="poll-owner-bar">
          {!closed && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => onClosePoll(poll.id)}
            >
              Close Poll
            </button>
          )}
          <button
            type="button"
            className="btn btn-danger btn-sm"
            onClick={() => onDeletePoll(poll.id)}
          >
            Delete Poll
          </button>
        </div>
      )}
    </article>
  )
}
