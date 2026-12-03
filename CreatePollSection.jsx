import { useState } from 'react'

export function CreatePollSection({ isAuthenticated, onOpenAuth, onCreatePoll }) {
  const [question, setQuestion] = useState('')
  const [description, setDescription] = useState('')
  const [options, setOptions] = useState(['', ''])
  const [allowMultiple, setAllowMultiple] = useState(false)
  const [requireAuth, setRequireAuth] = useState(false)
  const [expiresInMinutes, setExpiresInMinutes] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  const handleOptionChange = (index, value) => {
    setOptions((prev) => prev.map((item, i) => (i === index ? value : item)))
  }

  const handleAddOption = () => {
    if (options.length >= 20) return
    setOptions((prev) => [...prev, ''])
  }

  const handleRemoveOption = (index) => {
    if (options.length <= 2) return
    setOptions((prev) => prev.filter((_, i) => i !== index))
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')

    const cleanedOptions = options.map((opt) => opt.trim()).filter(Boolean)
    if (question.trim().length < 3) {
      setError('Question must be at least 3 characters long.')
      return
    }
    if (cleanedOptions.length < 2) {
      setError('Please enter at least 2 non-empty options.')
      return
    }

    const uniqueSet = new Set(cleanedOptions.map((o) => o.toLowerCase()))
    if (uniqueSet.size !== cleanedOptions.length) {
      setError('Poll options must be unique.')
      return
    }

    const payload = {
      question: question.trim(),
      description: description.trim(),
      options: cleanedOptions,
      allow_multiple: allowMultiple,
      require_auth: requireAuth,
      ...(expiresInMinutes ? { expires_in_minutes: Number(expiresInMinutes) } : {}),
    }

    setSubmitting(true)
    try {
      await onCreatePoll(payload)
      setQuestion('')
      setDescription('')
      setOptions(['', ''])
      setAllowMultiple(false)
      setRequireAuth(false)
      setExpiresInMinutes('')
    } catch (err) {
      setError(err.message || 'Failed to create poll.')
    } finally {
      setSubmitting(false)
    }
  }

  if (!isAuthenticated) {
    return (
      <section className="panel-card auth-gate-card">
        <div className="auth-gate-icon">⚡</div>
        <h2>Sign in to launch a live poll</h2>
        <p>
          Creating and managing polls is protected with JWT authentication. Sign in or register an
          account to publish your poll and stream real-time results.
        </p>
        <button type="button" className="btn btn-primary" onClick={onOpenAuth}>
          Sign In / Create Account
        </button>
      </section>
    )
  }

  return (
    <section className="panel-card create-poll-card">
      <div className="section-header">
        <div>
          <h2>Create a New Live Poll</h2>
          <p>Configure options, voting rules, and shareable real-time results.</p>
        </div>
      </div>

      {error && <div className="alert alert-error">{error}</div>}

      <form className="poll-form" onSubmit={handleSubmit}>
        <div className="form-group">
          <label htmlFor="poll-question">Poll Question *</label>
          <input
            id="poll-question"
            type="text"
            value={question}
            onChange={(e) => setQuestion(e.target.value)}
            placeholder="e.g., Which backend architecture fits our Q4 rollout?"
            maxLength={300}
            required
          />
        </div>

        <div className="form-group">
          <label htmlFor="poll-description">Description (Optional)</label>
          <textarea
            id="poll-description"
            rows={3}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="Add context or instructions for voters..."
            maxLength={1000}
          />
        </div>

        <div className="form-group">
          <div className="options-label-row">
            <label>Answer Options * ({options.length}/20)</label>
            <button
              type="button"
              className="btn btn-ghost btn-sm"
              onClick={handleAddOption}
              disabled={options.length >= 20}
            >
              + Add Option
            </button>
          </div>

          <div className="options-builder-list">
            {options.map((opt, index) => (
              <div key={index} className="option-input-row">
                <span className="option-index">{index + 1}</span>
                <input
                  type="text"
                  value={opt}
                  onChange={(e) => handleOptionChange(index, e.target.value)}
                  placeholder={`Option ${index + 1}`}
                  maxLength={150}
                  required
                />
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  onClick={() => handleRemoveOption(index)}
                  disabled={options.length <= 2}
                  aria-label={`Remove option ${index + 1}`}
                >
                  ✕
                </button>
              </div>
            ))}
          </div>
        </div>

        <div className="form-grid-2">
          <label className="toggle-tile">
            <input
              type="checkbox"
              checked={allowMultiple}
              onChange={(e) => setAllowMultiple(e.target.checked)}
            />
            <div>
              <strong>Allow multiple choices</strong>
              <span>Voters can select more than one option.</span>
            </div>
          </label>

          <label className="toggle-tile">
            <input
              type="checkbox"
              checked={requireAuth}
              onChange={(e) => setRequireAuth(e.target.checked)}
            />
            <div>
              <strong>Require authentication</strong>
              <span>Only signed-in users can submit votes.</span>
            </div>
          </label>
        </div>

        <div className="form-group">
          <label htmlFor="poll-expiry">Auto-Close Duration</label>
          <select
            id="poll-expiry"
            value={expiresInMinutes}
            onChange={(e) => setExpiresInMinutes(e.target.value)}
          >
            <option value="">No automatic expiration</option>
            <option value="15">15 minutes</option>
            <option value="60">1 hour</option>
            <option value="360">6 hours</option>
            <option value="1440">24 hours</option>
            <option value="10080">7 days</option>
          </select>
        </div>

        <div className="form-actions">
          <button type="submit" className="btn btn-primary" disabled={submitting}>
            {submitting ? 'Publishing Poll...' : 'Publish Live Poll'}
          </button>
        </div>
      </form>
    </section>
  )
}
