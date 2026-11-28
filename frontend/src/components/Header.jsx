function Header({ searchQuery, onSearchChange, isPaused, onTogglePause }) {
    return (
        <header className="app-header">
            <div className="search-box">
                <svg className="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                    <circle cx="11" cy="11" r="8" />
                    <path d="m21 21-4.3-4.3" />
                </svg>
                <input
                    className="search-input"
                    placeholder="Поиск по истории..."
                    value={searchQuery}
                    onChange={(e) => onSearchChange(e.target.value)}
                    autoFocus
                />
                {searchQuery && (
                    <button
                        type="button"
                        className="clear-search-btn"
                        onClick={() => onSearchChange("")}
                        title="Очистить поиск"
                    >
                        ✕
                    </button>
                )}
            </div>

            <button
                type="button"
                className={`pause-btn ${isPaused ? "is-paused" : ""}`}
                onClick={onTogglePause}
                title={isPaused ? "Возобновить слежение" : "Поставить на паузу"}
            >
                {isPaused ? (
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                        <polygon points="5 3 19 12 5 21 5 3" />
                    </svg>
                ) : (
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                        <rect x="6" y="4" width="4" height="16" rx="1" />
                        <rect x="14" y="4" width="4" height="16" rx="1" />
                    </svg>
                )}
            </button>
        </header>
    );
}

export default Header;
