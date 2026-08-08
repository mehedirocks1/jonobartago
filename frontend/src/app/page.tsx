import Link from 'next/link';
import { fetchPublishedArticles, getArticleImage, relTime, Article } from '@/lib/api';

// Create a safe padding function to ensure we always have 40 articles to fill the layout grid
function getPaddedArticles(articles: Article[], count: number): any[] {
  if (articles.length === 0) return Array(count).fill(null); // Fallback if no API data
  const padded = [];
  for (let i = 0; i < count; i++) {
    padded.push(articles[i % articles.length]); // Repeat articles to fill the space
  }
  return padded.map((art, index) => ({
    ...art,
    // Add unique key based on index to avoid React key warnings since we're repeating
    uniqueKey: `padded-${art.id}-${index}`,
    img: getArticleImage(art.id)
  }));
}

export default async function HomePage() {
  // Fetch real articles from the backend API
  const { articles } = await fetchPublishedArticles();
  
  // Pad the articles array so we have exactly 40 items to perfectly fill out our complex design grid
  const newsList = getPaddedArticles(articles, 40);

  // If there are literally no articles in the DB at all (not even 1), show a graceful fallback
  if (articles.length === 0) {
    return (
      <div className="container" style={{ padding: '4rem 1rem', textAlign: 'center' }}>
        <h1 style={{ fontSize: '2rem', color: 'var(--c-text-muted)' }}>No articles found in the database.</h1>
        <p>Please write some articles in the Admin panel to populate the layout.</p>
      </div>
    );
  }

  // Slice the padded list into our various sections
  const leadNews = newsList[0];
  const sideLeftNews = newsList.slice(1, 6);
  const sideRightOpinions = newsList.slice(6, 11);
  const row4Col = newsList.slice(11, 15);
  const rowAsym = newsList.slice(15, 20);
  const darkSection = newsList.slice(20, 24);
  const bottomGrid = newsList.slice(24, 32);

  const cleanHTML = (html: string) => {
    return (html || '').replace(/<[^>]*>/g, ' ').substring(0, 150) + '...';
  };

  return (
    <div className="container" style={{ paddingBottom: '4rem' }}>
      
      {/* =========================================================
          HERO SECTION (3 COLUMNS)
          ========================================================= */}
      <section className="layout-hero">
        {/* Left Column - List of small news */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: '0' }}>
          {sideLeftNews.map(news => (
            <div key={news.uniqueKey} className="card-mini">
              <img src={news.img} alt={news.title} className="card-mini-img" />
              <div>
                <Link href={`/article/${news.id}`} className="card-mini-title">
                  {news.title}
                </Link>
                <div style={{ fontSize: '0.8rem', color: 'var(--c-text-muted)', marginTop: '0.25rem' }}>
                  {relTime(news.created_at)}
                </div>
              </div>
            </div>
          ))}
        </div>

        {/* Center Column - Main Lead */}
        <div style={{ borderLeft: '1px solid var(--border-light)', borderRight: '1px solid var(--border-light)', padding: '0 1.5rem' }}>
          <div className="card-lead">
            <img src={leadNews.img} alt={leadNews.title} className="card-lead-img" />
            <Link href={`/article/${leadNews.id}`}>
              <h1 className="card-lead-title">{leadNews.title}</h1>
            </Link>
            <p className="card-lead-excerpt">{cleanHTML(leadNews.content)}</p>
          </div>
          <div className="layout-2col-asym" style={{ marginTop: '1.5rem' }}>
            <div className="card-standard">
              <img src={newsList[35].img} className="card-standard-img" style={{ aspectRatio: '3/2' }} />
              <Link href={`/article/${newsList[35].id}`} className="card-standard-title">{newsList[35].title}</Link>
            </div>
            <div className="card-standard">
              <img src={newsList[36].img} className="card-standard-img" style={{ aspectRatio: '3/2' }} />
              <Link href={`/article/${newsList[36].id}`} className="card-standard-title" style={{ fontSize: '1rem' }}>{newsList[36].title}</Link>
            </div>
          </div>
        </div>

        {/* Right Column - Opinions & Ad */}
        <div>
          <div style={{ background: 'var(--bg-off)', padding: '1rem', marginBottom: '1.5rem', border: '1px solid var(--border-light)' }}>
            <h3 style={{ fontSize: '1.2rem', fontWeight: 700, marginBottom: '1rem', color: 'var(--c-red)' }}>মতামত</h3>
            <ul className="list-numbered">
              {sideRightOpinions.map(news => (
                <li key={news.uniqueKey}>
                  <Link href={`/article/${news.id}`} style={{ fontWeight: 600, fontSize: '1.05rem', lineHeight: 1.3 }}>
                    {news.title}
                  </Link>
                </li>
              ))}
            </ul>
          </div>
          <div style={{ width: '100%', height: '250px', background: 'var(--bg-off)', border: '1px solid var(--border-light)', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--c-text-light)', fontSize: '0.875rem' }}>
            Ad (300x250)
          </div>
        </div>
      </section>

      {/* =========================================================
          AD BANNER
          ========================================================= */}
      <div className="ad-banner-full">
        Advertisement (970x90)
      </div>

      {/* =========================================================
          CATEGORY BLOCK 1 (4 Columns)
          ========================================================= */}
      <section style={{ marginBottom: '3rem' }}>
        <h2 className="section-title">বাংলাদেশ</h2>
        <div className="layout-4col-eq">
          {row4Col.map(news => (
            <div key={news.uniqueKey} className="card-standard">
              <img src={news.img} alt={news.title} className="card-standard-img" />
              <Link href={`/article/${news.id}`} className="card-standard-title">{news.title}</Link>
              <div style={{ fontSize: '0.85rem', color: 'var(--c-text-muted)' }}>{relTime(news.created_at)}</div>
            </div>
          ))}
        </div>
      </section>

      {/* =========================================================
          CATEGORY BLOCK 2 (Asymmetric)
          ========================================================= */}
      <section style={{ marginBottom: '3rem' }}>
        <h2 className="section-title">বিশ্ব</h2>
        <div className="layout-2col-asym">
          <div className="card-standard">
            <img src={rowAsym[0].img} alt={rowAsym[0].title} className="card-standard-img" style={{ aspectRatio: '2/1' }} />
            <Link href={`/article/${rowAsym[0].id}`} className="card-standard-title" style={{ fontSize: '1.6rem' }}>
              {rowAsym[0].title}
            </Link>
            <p style={{ color: 'var(--c-text-muted)' }}>{cleanHTML(rowAsym[0].content)}</p>
          </div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: '0' }}>
            {rowAsym.slice(1).map(news => (
              <div key={news.uniqueKey} className="card-mini" style={{ padding: '0.5rem 0' }}>
                <div>
                  <Link href={`/article/${news.id}`} className="card-mini-title" style={{ fontSize: '1rem' }}>
                    {news.title}
                  </Link>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* =========================================================
          DARK SECTION
          ========================================================= */}
      <section className="section-dark">
        <div className="container">
          <h2 className="section-title" style={{ color: '#fff' }}>খেলা</h2>
          <div className="layout-4col-eq">
            {darkSection.map(news => (
              <div key={news.uniqueKey} className="card-standard">
                <img src={news.img} alt={news.title} className="card-standard-img" />
                <Link href={`/article/${news.id}`} className="card-standard-title" style={{ color: '#fff' }}>
                  {news.title}
                </Link>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* =========================================================
          BOTTOM GRID
          ========================================================= */}
      <section style={{ marginBottom: '3rem' }}>
        <h2 className="section-title">বিনোদন</h2>
        <div className="layout-4col-eq">
          {bottomGrid.slice(0, 4).map(news => (
            <div key={news.uniqueKey} className="card-standard">
              <img src={news.img} alt={news.title} className="card-standard-img" />
              <Link href={`/article/${news.id}`} className="card-standard-title">{news.title}</Link>
            </div>
          ))}
        </div>
        <div className="layout-4col-eq" style={{ marginTop: '1.5rem', paddingTop: '1.5rem', borderTop: '1px solid var(--border-light)' }}>
          {bottomGrid.slice(4, 8).map(news => (
            <div key={news.uniqueKey} className="card-standard">
              <Link href={`/article/${news.id}`} className="card-standard-title" style={{ fontSize: '1.05rem' }}>{news.title}</Link>
            </div>
          ))}
        </div>
      </section>

    </div>
  );
}
