import { useState, useEffect } from 'react';
import './App.css';
import {
    GetProducts,
    ToggleBan,
    SyncBans,
} from "../wailsjs/go/main/App";

interface ProductInfo {
    id: number;
    title: string;
    price: string;
    image_url: string;
    images: string[];
    product_url: string;
    release_date: string;
    body_html: string;
    available: boolean;
    banned: boolean;
}

function App() {
    const [products, setProducts] = useState<ProductInfo[]>([]);
    const [loading, setLoading] = useState(true);
    const [filter, setFilter] = useState<'all' | 'banned' | 'active'>('active');
    const [dateFilter, setDateFilter] = useState<'all' | 'has_date' | 'no_date'>('all');
    const [availFilter, setAvailFilter] = useState<'all' | 'in_stock' | 'sold_out'>('all');
    const [search, setSearch] = useState('');
    const [syncing, setSyncing] = useState(false);
    const [detail, setDetail] = useState<ProductInfo | null>(null);
    const [carouselIdx, setCarouselIdx] = useState(0);

    const fetchProducts = () => {
        setLoading(true);
        GetProducts().then((data: ProductInfo[]) => {
            setProducts(data);
            setLoading(false);
        }).catch((err: any) => {
            console.error("GetProducts error:", err);
            setLoading(false);
        });
    };

    useEffect(() => {
        fetchProducts();
    }, []);

    useEffect(() => {
        if (detail) {
            setCarouselIdx(0);
            document.body.style.overflow = 'hidden';
        } else {
            document.body.style.overflow = '';
        }
        return () => { document.body.style.overflow = ''; };
    }, [detail]);

    useEffect(() => {
        if (!detail || detail.images.length < 2) return;
        const timer = setInterval(() => {
            setCarouselIdx(i => (i + 1) % detail.images.length);
        }, 4000);
        return () => clearInterval(timer);
    }, [detail]);

    useEffect(() => {
        if (!detail || detail.images.length < 2) return;
        detail.images.forEach(src => { const img = new Image(); img.src = src; });
    }, [detail]);

    const handleToggle = (id: number) => {
        ToggleBan(id).then(() => {
            setProducts(prev => prev.map(p =>
                p.id === id ? { ...p, banned: !p.banned } : p
            ));
            setDetail(prev => prev && prev.id === id ? { ...prev, banned: !prev.banned } : prev);
        });
    };

    const handleSync = () => {
        setSyncing(true);
        SyncBans().then(() => {
            setSyncing(false);
            alert("Bans saved to banned_products.json");
        }).catch(() => setSyncing(false));
    };

    const q = search.toLowerCase().trim();
    const filtered = products.filter(p => {
        if (filter === 'banned' && !p.banned) return false;
        if (filter === 'active' && p.banned) return false;
        if (dateFilter === 'has_date' && !p.release_date) return false;
        if (dateFilter === 'no_date' && p.release_date) return false;
        if (availFilter === 'in_stock' && !p.available) return false;
        if (availFilter === 'sold_out' && p.available) return false;
        if (q && !p.title.toLowerCase().includes(q)) return false;
        return true;
    });

    return (
        <div id="App">
            <header className="header">
                <h1>🏎️ RLC News Dashboard</h1>
                <p>Hot Wheels Red Line Club — {products.length} products</p>
                <div className="toolbar">
                    <div className="filters">
                        {(['active', 'banned', 'all'] as const).map(f => (
                            <button
                                key={f}
                                className={`filter-btn ${filter === f ? 'active' : ''}`}
                                onClick={() => setFilter(f)}
                            >
                                {f.charAt(0).toUpperCase() + f.slice(1)}
                            </button>
                        ))}
                    </div>
                    <button className="sync-btn" onClick={handleSync} disabled={syncing}>
                        {syncing ? 'Saving...' : 'Save & Sync'}
                    </button>
                    <button className="refresh-btn" onClick={fetchProducts}>
                        ↻ Refresh
                    </button>
                </div>
                <div className="toolbar secondary">
                    <span className="filter-label">Date:</span>
                    {(['all', 'has_date', 'no_date'] as const).map(f => (
                        <button
                            key={f}
                            className={`filter-btn ${dateFilter === f ? 'active' : ''}`}
                            onClick={() => setDateFilter(f)}
                        >
                            {f === 'has_date' ? 'Has date' : f === 'no_date' ? 'No date' : 'Any'}
                        </button>
                    ))}
                    <span className="filter-label" style={{marginLeft:12}}>Stock:</span>
                    {(['all', 'in_stock', 'sold_out'] as const).map(f => (
                        <button
                            key={f}
                            className={`filter-btn ${availFilter === f ? 'active' : ''}`}
                            onClick={() => setAvailFilter(f)}
                        >
                            {f === 'in_stock' ? 'In Stock' : f === 'sold_out' ? 'Sold Out' : 'Any'}
                        </button>
                    ))}
                    <input
                        className="search-input"
                        type="text"
                        placeholder="Search by name..."
                        value={search}
                        onChange={e => setSearch(e.target.value)}
                    />
                </div>
            </header>

            {loading ? (
                <div className="loading">Loading products...</div>
            ) : (
                <div className="product-grid">
                    {filtered.map(p => (
                        <div key={p.id} className={`product-card ${p.banned ? 'banned' : ''}`} onClick={() => setDetail(p)}>
                            {p.image_url && (
                                <div className="product-image-wrapper">
                                    <img
                                        src={p.image_url}
                                        alt={p.title}
                                        className="product-image"
                                        loading="lazy"
                                    />
                                </div>
                            )}
                            <div className="product-body">
                                <h3>{p.title}</h3>
                                <div className="product-price-row">
                                    {p.price && <div className="product-price">${p.price}</div>}
                                    {p.available
                                        ? <span className="badge in-stock">In Stock</span>
                                        : <span className="badge sold-out">Sold Out</span>
                                    }
                                </div>
                                {p.release_date && (
                                    <div className="product-date">
                                        <strong>Release:</strong> {p.release_date}
                                    </div>
                                )}
                                <div className="product-actions">
                                    <a href={p.product_url} target="_blank" className="view-link" onClick={e => e.stopPropagation()}>
                                        View on Mattel
                                    </a>
                                    <label className="ban-toggle" onClick={e => e.stopPropagation()}>
                                        <input
                                            type="checkbox"
                                            checked={p.banned}
                                            onChange={() => handleToggle(p.id)}
                                        />
                                        <span className="toggle-label">
                                            {p.banned ? 'Banned' : 'Track'}
                                        </span>
                                    </label>
                                </div>
                            </div>
                        </div>
                    ))}
                </div>
            )}

            {detail && (
                <div className="modal-overlay" onClick={() => setDetail(null)}>
                    <div className="modal-content" onClick={e => e.stopPropagation()}>
                        <button className="modal-close" onClick={() => setDetail(null)}>✕</button>
                        <div className="modal-scroll">
                        {detail.images.length > 0 && (
                            <div className="carousel">
                                <img src={detail.images[carouselIdx]} alt={detail.title} className="modal-image" />
                                {detail.images.length > 1 && (
                                    <div className="carousel-controls">
                                        <button className="carousel-btn" onClick={() => setCarouselIdx(i => (i - 1 + detail.images.length) % detail.images.length)}>‹</button>
                                        <span className="carousel-dots">
                                            {detail.images.map((_, i) => (
                                                <span key={i} className={`carousel-dot ${i === carouselIdx ? 'active' : ''}`} onClick={() => setCarouselIdx(i)} />
                                            ))}
                                        </span>
                                        <button className="carousel-btn" onClick={() => setCarouselIdx(i => (i + 1) % detail.images.length)}>›</button>
                                    </div>
                                )}
                            </div>
                        )}
                        <div className="modal-body">
                            <h2>{detail.title}</h2>
                            <div className="modal-meta">
                                {detail.price && <span className="modal-price">${detail.price}</span>}
                                {detail.available
                                    ? <span className="badge in-stock">In Stock</span>
                                    : <span className="badge sold-out">Sold Out</span>
                                }
                            </div>
                            {detail.release_date && (
                                <div className="modal-date"><strong>Release:</strong> {detail.release_date}</div>
                            )}
                            <div className="product-actions" style={{marginTop:12}}>
                                <a href={detail.product_url} target="_blank" className="view-link">
                                    View on Mattel →
                                </a>
                                <label className="ban-toggle" onClick={e => e.stopPropagation()}>
                                    <input
                                        type="checkbox"
                                        checked={detail.banned}
                                        onChange={() => handleToggle(detail.id)}
                                    />
                                    <span className="toggle-label">
                                        {detail.banned ? 'Banned' : 'Track'}
                                    </span>
                                </label>
                            </div>
                            {detail.body_html && (
                                <div
                                    className="modal-description"
                                    dangerouslySetInnerHTML={{ __html: detail.body_html }}
                                />
                            )}
                        </div>
                    </div>
                    </div>
                </div>
            )}
        </div>
    );
}

export default App;
