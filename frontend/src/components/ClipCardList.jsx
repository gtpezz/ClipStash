import ClipCard from "./ClipCard";

function ClipCardList({ items, searchQuery, onSelect, onTogglePin, onDelete }) {
    if (items.length === 0) {
        return (
            <div className="empty-state">
                <div className="empty-icon">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
                        <rect x="8" y="2" width="8" height="4" rx="1" ry="1" />
                        <path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2" />
                    </svg>
                </div>
                <p className="empty-title">
                    {searchQuery ? "Ничего не найдено" : "Буфер обмена пуст"}
                </p>
                <p className="empty-subtitle">
                    {searchQuery
                        ? "Попробуйте изменить поисковый запрос"
                        : "Скопируйте любой текст, и он появится здесь"}
                </p>
            </div>
        );
    }

    return (
        <div className="cards-list">
            {items.map((item) => (
                <ClipCard
                    key={item.id}
                    item={item}
                    onSelect={() => onSelect(item.text)}
                    onTogglePin={() => onTogglePin(item.id)}
                    onDelete={() => onDelete(item.id)}
                />
            ))}
        </div>
    );
}

export default ClipCardList;
