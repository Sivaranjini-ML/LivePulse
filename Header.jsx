export function Header({
  searchQuery,
  onSearchChange,
  user,
  onOpenAuth,
  onLogout,
  onCreateClick,
  onMenuClick,
}) {
  const initial = user?.username ? user.username.charAt(0).toUpperCase() : 'G'

  return (
    <header className="top-header">
      <div className="header-left">
        <button
          type="button"
          className="menu-toggle-btn"
          onClick={onMenuClick}
          aria-label="Open navigation menu"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <path d="M4 6h16M4 12h16M4 18h16" strokeLinecap="round" />
          </svg>
        </button>

        <div className="search-box">
          <svg className="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <circle cx="11" cy="11" r="7" />
            <path d="M20 20l-3.5-3.5" strokeLinecap="round" />
          </svg>
          <input
            type="search"
            value={searchQuery}
            onChange={(e) => onSearchChange(e.target.value)}
            placeholder="Search polls by topic, description, or creator..."
            aria-label="Search polls"
          />
          {searchQuery && (
            <button
              type="button"
              className="search-clear-btn"
              onClick={() => onSearchChange('')}
              aria-label="Clear search"
            >
              ✕
            </button>
          )}
        </div>
      </div>

      <div className="header-right">
        <button type="button" className="btn btn-primary" onClick={onCreateClick}>
          <span>+ Create Poll</span>
        </button>

        {user ? (
          <div className="profile-pill">
            <div className="profile-avatar" aria-hidden="true">
              {initial}
            </div>
            <div className="profile-meta">
              <span className="profile-name">{user.username}</span>
              <span className="profile-email">{user.email}</span>
            </div>
            <button type="button" className="btn btn-ghost btn-sm" onClick={onLogout}>
              Sign out
            </button>
          </div>
        ) : (
          <button type="button" className="btn btn-secondary" onClick={onOpenAuth}>
            Sign In / Register
          </button>
        )}
      </div>
    </header>
  )
}
