import { useCallback, useEffect, useMemo, useState } from 'react'
import { AuthModal } from './components/AuthModal'
import { CreatePollSection } from './components/CreatePollSection'
import { Header } from './components/Header'
import { PollCard } from './components/PollCard'
import { PollDetailView } from './components/PollDetailView'
import { Sidebar } from './components/Sidebar'
import {
  API_BASE_URL,
  clearAuthSession,
  closePoll,
  createPoll,
  deletePoll,
  getCurrentUser,
  getHealth,
  getStoredToken,
  getStoredUser,
  listMyPolls,
  listPolls,
  loginUser,
  registerUser,
  saveAuthSession,
} from './services/api'
import './App.css'

function isPollClosed(poll) {
  if (poll.is_closed) return true
  if (poll.expires_at) {
    return new Date(poll.expires_at).getTime() <= Date.now()
  }
  return false
}

function getInitialPollIdFromUrl() {
  const params = new URLSearchParams(window.location.search)
  return params.get('poll') || ''
}

function syncPollUrl(pollId) {
  const url = new URL(window.location.href)
  if (pollId) {
    url.searchParams.set('poll', pollId)
  } else {
    url.searchParams.delete('poll')
  }
  window.history.replaceState({}, '', url.toString())
}

function App() {
  const [activeTab, setActiveTab] = useState('dashboard')
  const [selectedPollId, setSelectedPollId] = useState(getInitialPollIdFromUrl)
  const [statusFilter, setStatusFilter] = useState('active')
  const [searchQuery, setSearchQuery] = useState('')
  const [sidebarOpen, setSidebarOpen] = useState(false)

  const [user, setUser] = useState(getStoredUser)
  const [authModalOpen, setAuthModalOpen] = useState(false)

  const [polls, setPolls] = useState([])
  const [myPolls, setMyPolls] = useState([])
  const [loadingPolls, setLoadingPolls] = useState(true)
  const [apiError, setApiError] = useState('')
  const [health, setHealth] = useState(null)
  const [copiedPollId, setCopiedPollId] = useState('')

  const refreshHealth = useCallback(async () => {
    try {
      const data = await getHealth()
      setHealth(data)
    } catch {
      setHealth(null)
    }
  }, [])

  const fetchPollsData = useCallback(async (authenticatedUser) => {
    setLoadingPolls(true)
    setApiError('')
    try {
      const publicData = await listPolls(1, 24)
      setPolls(publicData.polls || [])

      if (authenticatedUser && getStoredToken()) {
        const mineData = await listMyPolls(1, 24)
        setMyPolls(mineData.polls || [])
      } else {
        setMyPolls([])
      }
    } catch (err) {
      setApiError(err.message || `Failed to connect to backend at ${API_BASE_URL}`)
    } finally {
      setLoadingPolls(false)
    }
  }, [])

  useEffect(() => {
    let active = true

    const bootstrap = async () => {
      await refreshHealth()

      let currentUser = getStoredUser()
      if (getStoredToken()) {
        try {
          const me = await getCurrentUser()
          if (active && me?.user) {
            currentUser = me.user
            saveAuthSession(getStoredToken(), me.user)
            setUser(me.user)
          }
        } catch {
          clearAuthSession()
          currentUser = null
          if (active) setUser(null)
        }
      }

      if (active) {
        await fetchPollsData(currentUser)
      }
    }

    bootstrap()
    return () => {
      active = false
    }
  }, [fetchPollsData, refreshHealth])

  const handleLogin = async (credentials) => {
    const data = await loginUser(credentials)
    saveAuthSession(data.token, data.user)
    setUser(data.user)
    await fetchPollsData(data.user)
  }

  const handleRegister = async (payload) => {
    const data = await registerUser(payload)
    saveAuthSession(data.token, data.user)
    setUser(data.user)
    await fetchPollsData(data.user)
  }

  const handleLogout = () => {
    clearAuthSession()
    setUser(null)
    setMyPolls([])
    if (activeTab === 'my-polls') {
      setActiveTab('dashboard')
    }
  }

  const handleOpenPoll = (pollId) => {
    setSelectedPollId(pollId)
    syncPollUrl(pollId)
  }

  const handleBackToPolls = () => {
    setSelectedPollId('')
    syncPollUrl('')
    fetchPollsData(user)
  }

  const handleCreatePoll = async (payload) => {
    const data = await createPoll(payload)
    const created = data.poll
    await fetchPollsData(user)
    if (created?.id) {
      handleOpenPoll(created.id)
    } else {
      setActiveTab('my-polls')
    }
  }

  const handleClosePoll = async (pollId) => {
    const data = await closePoll(pollId)
    await fetchPollsData(user)
    return data.results
  }

  const handleDeletePoll = async (pollId) => {
    await deletePoll(pollId)
    if (selectedPollId === pollId) {
      setSelectedPollId('')
      syncPollUrl('')
    }
    await fetchPollsData(user)
  }

  const handleCopyShareLink = async (pollId) => {
    const shareUrl = `${window.location.origin}${window.location.pathname}?poll=${pollId}`
    try {
      await navigator.clipboard.writeText(shareUrl)
      setCopiedPollId(pollId)
      setTimeout(() => setCopiedPollId((prev) => (prev === pollId ? '' : prev)), 2000)
    } catch {
      window.prompt('Copy this LivePulse poll link:', shareUrl)
    }
  }

  const filteredDashboardPolls = useMemo(() => {
    const q = searchQuery.trim().toLowerCase()
    return polls.filter((poll) => {
      const closed = isPollClosed(poll)
      if (statusFilter === 'active' && closed) return false
      if (statusFilter === 'closed' && !closed) return false
      if (!q) return true
      return (
        poll.question?.toLowerCase().includes(q) ||
        poll.description?.toLowerCase().includes(q) ||
        poll.owner_name?.toLowerCase().includes(q)
      )
    })
  }, [polls, searchQuery, statusFilter])

  const filteredMyPolls = useMemo(() => {
    const q = searchQuery.trim().toLowerCase()
    if (!q) return myPolls
    return myPolls.filter(
      (poll) =>
        poll.question?.toLowerCase().includes(q) || poll.description?.toLowerCase().includes(q),
    )
  }, [myPolls, searchQuery])

  const dashboardMetrics = useMemo(() => {
    const activeCount = polls.filter((p) => !isPollClosed(p)).length
    const totalVotes = polls.reduce((sum, p) => sum + (p.total_votes || 0), 0)
    return {
      activeCount,
      totalCount: polls.length,
      totalVotes,
    }
  }, [polls])

  const renderMainContent = () => {
    if (selectedPollId) {
      return (
        <PollDetailView
          key={selectedPollId}
          pollId={selectedPollId}
          user={user}
          onBack={handleBackToPolls}
          onCopyLink={handleCopyShareLink}
          copiedPollId={copiedPollId}
          onOpenAuth={() => setAuthModalOpen(true)}
          onClosePoll={handleClosePoll}
          onDeletePoll={handleDeletePoll}
        />
      )
    }

    if (activeTab === 'create') {
      return (
        <CreatePollSection
          isAuthenticated={Boolean(user)}
          onOpenAuth={() => setAuthModalOpen(true)}
          onCreatePoll={handleCreatePoll}
        />
      )
    }

    if (activeTab === 'my-polls') {
      if (!user) {
        return (
          <section className="panel-card auth-gate-card">
            <div className="auth-gate-icon">📊</div>
            <h2>Manage your polls in one place</h2>
            <p>
              Sign in to view polls you have created, copy share links, close voting, or remove
              completed polls.
            </p>
            <button type="button" className="btn btn-primary" onClick={() => setAuthModalOpen(true)}>
              Sign In / Register
            </button>
          </section>
        )
      }

      return (
        <section className="dashboard-section">
          <div className="section-header">
            <div>
              <h2>My Polls</h2>
              <p>Track engagement, share live links, and manage your published polls.</p>
            </div>
            <button type="button" className="btn btn-primary btn-sm" onClick={() => setActiveTab('create')}>
              + New Poll
            </button>
          </div>

          {loadingPolls ? (
            <div className="panel-card empty-state">Loading your polls...</div>
          ) : filteredMyPolls.length === 0 ? (
            <div className="panel-card empty-state">
              <h3>{searchQuery ? 'No matching polls found' : 'You have not created any polls yet'}</h3>
              <p>
                {searchQuery
                  ? 'Try adjusting your search query.'
                  : 'Create your first real-time poll and share it with participants.'}
              </p>
              {!searchQuery && (
                <button type="button" className="btn btn-primary" onClick={() => setActiveTab('create')}>
                  Create First Poll
                </button>
              )}
            </div>
          ) : (
            <div className="polls-grid">
              {filteredMyPolls.map((poll) => (
                <PollCard
                  key={poll.id}
                  poll={poll}
                  onOpenPoll={handleOpenPoll}
                  onCopyLink={handleCopyShareLink}
                  copiedPollId={copiedPollId}
                  showOwnerActions
                  onClosePoll={handleClosePoll}
                  onDeletePoll={handleDeletePoll}
                />
              ))}
            </div>
          )}
        </section>
      )
    }

    return (
      <section className="dashboard-section">
        <div className="hero-banner">
          <div>
            <span className="hero-eyebrow">Real-Time Audience Pulse</span>
            <h1>Live Polls &amp; Instant Results</h1>
            <p>
              Vote, share, and watch live results stream across connected sessions via Go, Redis
              Pub/Sub, and WebSockets.
            </p>
          </div>
          <div className="hero-actions">
            <button type="button" className="btn btn-primary" onClick={() => setActiveTab('create')}>
              + Create Live Poll
            </button>
            <button type="button" className="btn btn-secondary" onClick={() => fetchPollsData(user)}>
              Refresh Feed
            </button>
          </div>
        </div>

        <div className="stats-grid">
          <div className="stat-card">
            <span className="stat-label">Active Polls</span>
            <strong className="stat-value">{dashboardMetrics.activeCount}</strong>
            <span className="stat-sub">Accepting live votes</span>
          </div>
          <div className="stat-card">
            <span className="stat-label">Total Polls</span>
            <strong className="stat-value">{dashboardMetrics.totalCount}</strong>
            <span className="stat-sub">Persisted in MongoDB</span>
          </div>
          <div className="stat-card">
            <span className="stat-label">Total Votes Cast</span>
            <strong className="stat-value">{dashboardMetrics.totalVotes}</strong>
            <span className="stat-sub">Tracked with Redis counters</span>
          </div>
          <div className="stat-card">
            <span className="stat-label">Live Transport</span>
            <strong className="stat-value accent-text">WebSocket</strong>
            <span className="stat-sub">Zero-refresh Redis Pub/Sub</span>
          </div>
        </div>

        <div className="section-header">
          <div>
            <h2>Polls Dashboard</h2>
            <p>Select any poll to vote or inspect live animated results.</p>
          </div>

          <div className="filter-pills" role="tablist" aria-label="Filter polls">
            {[
              { id: 'active', label: 'Active' },
              { id: 'all', label: 'All Polls' },
              { id: 'closed', label: 'Closed' },
            ].map((tab) => (
              <button
                key={tab.id}
                type="button"
                role="tab"
                aria-selected={statusFilter === tab.id}
                className={`filter-pill ${statusFilter === tab.id ? 'active' : ''}`}
                onClick={() => setStatusFilter(tab.id)}
              >
                {tab.label}
              </button>
            ))}
          </div>
        </div>

        {loadingPolls ? (
          <div className="panel-card empty-state">Loading active polls...</div>
        ) : filteredDashboardPolls.length === 0 ? (
          <div className="panel-card empty-state">
            <h3>No {statusFilter === 'active' ? 'active ' : ''}polls found</h3>
            <p>
              {searchQuery
                ? 'No polls matched your search filter.'
                : apiError
                  ? 'Start the Go backend with MongoDB and Redis to load and create polls.'
                  : 'Launch a new poll to start collecting live responses.'}
            </p>
            <button type="button" className="btn btn-primary" onClick={() => setActiveTab('create')}>
              Create a Poll
            </button>
          </div>
        ) : (
          <div className="polls-grid">
            {filteredDashboardPolls.map((poll) => (
              <PollCard
                key={poll.id}
                poll={poll}
                onOpenPoll={handleOpenPoll}
                onCopyLink={handleCopyShareLink}
                copiedPollId={copiedPollId}
              />
            ))}
          </div>
        )}
      </section>
    )
  }

  return (
    <div className="app-shell">
      <Sidebar
        activeTab={selectedPollId ? 'dashboard' : activeTab}
        onSelectTab={(tab) => {
          setSelectedPollId('')
          syncPollUrl('')
          setActiveTab(tab)
        }}
        myPollsCount={myPolls.length}
        isAuthenticated={Boolean(user)}
        health={health}
        onRefreshHealth={refreshHealth}
        isOpen={sidebarOpen}
        onClose={() => setSidebarOpen(false)}
      />

      <div className="app-main">
        <Header
          searchQuery={searchQuery}
          onSearchChange={(val) => {
            setSearchQuery(val)
            if (selectedPollId) {
              setSelectedPollId('')
              syncPollUrl('')
            }
          }}
          user={user}
          onOpenAuth={() => setAuthModalOpen(true)}
          onLogout={handleLogout}
          onCreateClick={() => {
            setSelectedPollId('')
            syncPollUrl('')
            setActiveTab('create')
          }}
          onMenuClick={() => setSidebarOpen(true)}
        />

        <main className="main-content">
          {apiError && (
            <div className="alert alert-warning banner-row">
              <span>
                <strong>Backend connection notice:</strong> {apiError}
              </span>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => {
                  refreshHealth()
                  fetchPollsData(user)
                }}
              >
                Retry
              </button>
            </div>
          )}

          {renderMainContent()}
        </main>
      </div>

      <AuthModal
        isOpen={authModalOpen}
        onClose={() => setAuthModalOpen(false)}
        onLogin={handleLogin}
        onRegister={handleRegister}
      />
    </div>
  )
}

export default App
