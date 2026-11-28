function ClipCard({ item, onSelect, onTogglePin, onDelete }) {
    const formattedTime = new Date(item.created_at).toLocaleTimeString([], {
        hour: "2-digit",
        minute: "2-digit",
    });

    const charCount = item.text.length;

    return (
        <div
            onClick={onSelect}
            className={`clip-card ${item.is_pinned ? "is-pinned" : ""}`}
        >
            <div className="clip-text">{item.text}</div>

            <div className="clip-footer">
                <div className="clip-meta">
                    {item.is_pinned && <span className="pin-badge">Закреплено</span>}
                    <span>{formattedTime}</span>
                    <span className="meta-dot">•</span>
                    <span>{charCount} симв.</span>
                </div>

                <div className="clip-actions">
                    <button
                        type="button"
                        className={`icon-btn pin-btn ${item.is_pinned ? "active" : ""}`}
                        title={item.is_pinned ? "Открепить" : "Закрепить"}
                        onClick={(e) => {
                            e.stopPropagation();
                            onTogglePin();
                        }}
                    >
                        <svg viewBox="0 0 24 24" fill={item.is_pinned ? "currentColor" : "none"} stroke="currentColor" strokeWidth="2">
                            <path d="M12 17v5" />
                            <path d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z" />
                        </svg>
                    </button>

                    <button
                        type="button"
                        className="icon-btn delete-btn"
                        title="Удалить"
                        onClick={(e) => {
                            e.stopPropagation();
                            onDelete();
                        }}
                    >
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                            <path d="M3 6h18" />
                            <path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6" />
                            <path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2" />
                        </svg>
                    </button>
                </div>
            </div>
        </div>
    );
}

export default ClipCard;
