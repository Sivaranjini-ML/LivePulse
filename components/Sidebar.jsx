export function Sidebar({
  activeTab,
  onSelectTab,
  myPollsCount,
  isAuthenticated,
  health,
  onRefreshHealth,
  isOpen,
  onClose,
}) {
  const navItems = [
    {
      id: 'dashboard',
      label: 'Active Polls',
      icon: (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
          <rect x="3" y="3" width="7" height="7" rx="1.5" />
          <rect x="14" y="3" width="7" height="7" rx="1.5" />
          <rect x="3" y="14" width="7" height="7" rx="1.5" />
          <rect x="14" y="14" width="7" height="7" rx="1.5" />
        </svg>
      ),
    },
    {
      id: 'create',
      label: 'Create Poll',
      icon: (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
          <circle cx="12" cy="12" r="9" />
          <path d="M12 8v8M8 12h8" />
        </svg>
      ),
    },
    {
      id: 'my-polls',
      label: 'My Polls',
      badge: isAuthenticated ? myPollsCount : null,
      icon: (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
          <path d="M9 11l3 3L22 4" />
          <path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11" />
        </svg>
      ),
    },
  ]

  const isHealthy = health?.status === 'ok'

  return (
    <>
      {isOpen && <div className="sidebar-backdrop" onClick={onClose} aria-hidden="true" />}
      <aside className={`sidebar ${isOpen ? 'sidebar-open' : ''}`}>
        <div className="sidebar-top">
          <div className="brand" onClick={() => onSelectTab('dashboard')} role="button" tabIndex={0}>
            <div className="brand-logo" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2">
                <path d="M3 12h4l2.5-6 4 12 2.5-6H21" strokeLinecap="round" strokeLinejoin="round" />
              </svg>
            </div>
            <div>
              <span className="brand-name">LivePulse</span>
              <span className="brand-tagline">Real-Time Polling</span>
            </div>
          </div>

          <button
            type="button"
            className="sidebar-close-btn"
            onClick={onClose}
            aria-label="Close navigation"
          >
            ✕
          </button>
        </div>

        <nav className="sidebar-nav" aria-label="Primary Navigation">
          <span className="nav-section-label">Workspace</span>
          {navItems.map((item) => (
            <button
              key={item.id}
              type="button"
              className={`nav-item ${activeTab === item.id ? 'active' : ''}`}
              onClick={() => {
                onSelectTab(item.id)
                onClose()
              }}
            >
              <span className="nav-icon">{item.icon}</span>
              <span className="nav-label">{item.label}</span>
              {typeof item.badge === 'number' && <span className="nav-badge">{item.badge}</span>}
            </button>
          ))}
        </nav>

        <div className="sidebar-footer">
          <div className="status-card">
            <div className="status-card-header">
              <div className="status-title-row">
                <span className={`pulse-dot ${isHealthy ? 'online' : 'offline'}`} />
                <span>Backend Engine</span>
              </div>
              <button
                type="button"
                className="icon-ghost-btn"
                onClick={onRefreshHealth}
                title="Refresh backend status"
              >
                ↻
              </button>
            </div>

            <div className="status-metrics">
              <div className="status-metric">
                <span>API</span>
                <strong className={health ? 'up' : 'down'}>{health ? 'Online' : 'Offline'}</strong>
              </div>
              <div className="status-metric">
                <span>MongoDB</span>
                <strong className={health?.mongodb === 'up' ? 'up' : 'down'}>
                  {health?.mongodb || '—'}
                </strong>
              </div>
              <div className="status-metric">
                <span>Redis</span>
                <strong className={health?.redis === 'up' ? 'up' : 'down'}>
                  {health?.redis || '—'}
                </strong>
              </div>
            </div>
          </div>
        </div>
      </aside>
    </>
  )
}
