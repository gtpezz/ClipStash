function Footer({ itemsCount, maxItems, onClearUnpinned }) {
    return (
        <footer className="app-footer">
            <div className="counter">
                <span className="counter-accent">{itemsCount}</span>
                <span> / {maxItems} записей</span>
            </div>

            <button
                type="button"
                className="clear-all-btn"
                onClick={onClearUnpinned}
                disabled={itemsCount === 0}
            >
                Очистить историю
            </button>
        </footer>
    );
}

export default Footer;
