import Link from 'next/link';
import { fetchPublishedArticles, getArticleImage, relTime } from '@/lib/api';

// Demo Opinions for Opinion Section ("মতামত") — until backend opinion API endpoint is ready
const DEMO_OPINIONS = [
  { id: 'op-1', title: 'অর্থনীতির টেকসই প্রবৃদ্ধিতে ডিজিটাল উদ্ভাবনের গুরুত্ব', author: 'অধ্যাপক ড. রফিকুল ইসলাম', role: 'অর্থনীতিবিদ' },
  { id: 'op-2', title: 'জলবায়ু পরিবর্তন ও বাংলাদেশের স্থানীয় সমাধান উদ্যোগ', author: 'ড. ফারহানা আহমেদ', role: 'পরিবেশ বিজ্ঞানী' },
  { id: 'op-3', title: 'স্মার্ট বাংলাদেশ গঠনে তরুণ প্রজন্মের ভূমিকা ও সম্ভাবনা', author: 'তানভীর হাসান', role: 'প্রযুক্তি বিশ্লেষক' },
  { id: 'op-4', title: 'উচ্চশিক্ষা ও গবেষণায় জাতীয় বাজেট বরাদ্দ বৃদ্ধি সময়োপযোগী', author: 'ড. মো: আনোয়ার হোসেন', role: 'শিক্ষাবিদ' }
];

// Photo Gallery ("ছবি") Section Items
const GALLERY_ITEMS = [
  { title: 'পদ্মা সেতু সংলগ্ন নদীর প্রাকৃতিক রূপ ও গোধূলির দৃশ্য', img: 'https://images.unsplash.com/photo-1547683905-f686c993aae5?auto=format&fit=crop&w=800&q=80', caption: 'পদ্মা পাড়' },
  { title: 'জাতীয় স্মৃতিসৌধে শ্রদ্ধা ও স্মরণের নানা আলোকচিত্র', img: 'https://images.unsplash.com/photo-1572949645841-094f3a9c4c94?auto=format&fit=crop&w=800&q=80', caption: 'স্মৃতিসৌধ' },
  { title: 'সুন্দরবনের গহীন অরণ্যে বন্যপ্রাণীদের বিচরণ ও জীববৈচিত্র্য', img: 'https://images.unsplash.com/photo-1585829365295-ab7cd400c167?auto=format&fit=crop&w=800&q=80', caption: 'সুন্দরবন' },
  { title: 'কক্সবাজার সমুদ্র সৈকতে পর্যটকদের মিলনমেলা ও সূর্যাস্ত', img: 'https://images.unsplash.com/photo-1504711434969-e33886168f5c?auto=format&fit=crop&w=800&q=80', caption: 'কক্সবাজার' }
];

export default async function HomePage() {
  // Fetch real published articles from backend (PostgreSQL DB)
  const { articles } = await fetchPublishedArticles();
  
  // Format DB articles
  const newsList = (articles || []).map((art, index) => ({
    ...art,
    uniqueKey: `db-art-${art.id}-${index}`,
    img: getArticleImage(art.id, art.thumbnail_url)
  }));

  const hasArticles = newsList.length > 0;
  const leadNews = newsList[0];
  const sideLeftNews = newsList.slice(1, 6);
  const row4Col = newsList.slice(6, 10);
  const rowAsym = newsList.slice(10, 15);
  const darkSection = newsList.slice(15, 19);
  const bottomGrid = newsList.slice(19, 27);

  const cleanHTML = (html: string) => {
    return (html || '').replace(/<[^>]*>/g, ' ').substring(0, 150) + '...';
  };

  return (
    <div className="container" style={{ paddingBottom: '4rem' }}>
      
      {/* =========================================================
          HERO SECTION (3 COLUMNS)
          ========================================================= */}
      <section className="layout-hero" style={{ marginBottom: '3rem' }}>
        {/* Left Column - Real DB Stories */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: '0' }}>
          {sideLeftNews.length > 0 ? sideLeftNews.map(news => (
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
          )) : (
            <div style={{ padding: '1rem', color: 'var(--c-text-muted)', fontSize: '0.85rem', background: 'var(--bg-off)', borderRadius: '6px' }}>
              আরও সংবাদ যুক্ত করতে অ্যাডমিন প্যানেলে প্রবেশ করুন।
            </div>
          )}
        </div>

        {/* Center Column - Main Lead DB Story */}
        <div style={{ borderLeft: '1px solid var(--border-light)', borderRight: '1px solid var(--border-light)', padding: '0 1.5rem' }}>
          {hasArticles ? (
            <div className="card-lead">
              <img src={leadNews.img} alt={leadNews.title} className="card-lead-img" />
              <Link href={`/article/${leadNews.id}`}>
                <h1 className="card-lead-title">{leadNews.title}</h1>
              </Link>
              <p className="card-lead-excerpt">{cleanHTML(leadNews.content)}</p>
            </div>
          ) : (
            <div style={{ padding: '3rem 1.5rem', textAlign: 'center', background: 'var(--bg-off)', borderRadius: '8px' }}>
              <div style={{ fontSize: '2.5rem', marginBottom: '0.5rem' }}>📰</div>
              <h2 style={{ fontSize: '1.4rem', fontWeight: 800 }}>কোনো সংবাদ প্রকাশিত হয়নি</h2>
              <p style={{ color: 'var(--c-text-muted)', fontSize: '0.9rem', marginTop: '0.5rem' }}>
                অ্যাডমিন প্যানেল থেকে সংবাদ তৈরি ও প্রকাশ করলে তা সাথে সাথে এখানে প্রদর্শিত হবে।
              </p>
            </div>
          )}
        </div>

        {/* Right Column - Demo Opinion Section ("মতামত") */}
        <div>
          <div style={{ background: 'var(--bg-off)', padding: '1.25rem', marginBottom: '1.5rem', border: '1px solid var(--border-light)', borderRadius: '8px' }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '1rem', borderBottom: '2px solid var(--c-red)', paddingBottom: '0.5rem' }}>
              <h3 style={{ fontSize: '1.25rem', fontWeight: 800, color: 'var(--c-red)', margin: 0 }}>✍️ মতামত</h3>
              <span style={{ fontSize: '0.75rem', background: 'rgba(239,68,68,0.1)', color: 'var(--c-red)', padding: '2px 8px', borderRadius: '12px', fontWeight: 700 }}>ডেমো</span>
            </div>
            <div style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>
              {DEMO_OPINIONS.map((op) => (
                <div key={op.id} style={{ borderBottom: '1px solid var(--border-light)', paddingBottom: '0.75rem' }}>
                  <Link href="#" style={{ fontWeight: 700, fontSize: '0.95rem', lineHeight: 1.35, color: 'var(--c-text-main)', display: 'block', marginBottom: '0.35rem' }}>
                    "{op.title}"
                  </Link>
                  <div style={{ fontSize: '0.8rem', color: 'var(--c-text-muted)', display: 'flex', gap: '0.4rem', alignItems: 'center' }}>
                    <strong style={{ color: 'var(--c-text-main)' }}>{op.author}</strong> • <span>{op.role}</span>
                  </div>
                </div>
              ))}
            </div>
          </div>
          <div style={{ width: '100%', height: '220px', background: 'var(--bg-off)', border: '1px solid var(--border-light)', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--c-text-light)', fontSize: '0.85rem', borderRadius: '8px' }}>
            বিজ্ঞাপন (300x250)
          </div>
        </div>
      </section>

      {/* =========================================================
          PHOTO GALLERY SECTION ("ছবি")
          ========================================================= */}
      <section style={{ marginBottom: '3.5rem', background: '#0f172a', padding: '2rem 1.5rem', borderRadius: '12px', color: '#fff' }}>
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '1.5rem', borderBottom: '2px solid #38bdf8', paddingBottom: '0.75rem' }}>
          <h2 style={{ fontSize: '1.6rem', fontWeight: 900, color: '#fff', margin: 0, display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
            📸 ছবি (ফটো গ্যালারি)
          </h2>
          <span style={{ fontSize: '0.8rem', color: '#94a3b8' }}>ফটোগ্রাফি ও অ্যালবাম</span>
        </div>
        <div className="layout-4col-eq">
          {GALLERY_ITEMS.map((item, idx) => (
            <div key={idx} className="card-standard" style={{ background: '#1e293b', padding: '0.75rem', borderRadius: '8px', border: '1px solid #334155' }}>
              <div style={{ overflow: 'hidden', borderRadius: '6px', marginBottom: '0.75rem', aspectRatio: '4/3' }}>
                <img src={item.img} alt={item.title} style={{ width: '100%', height: '100%', objectFit: 'cover', transition: 'transform 0.3s ease' }} />
              </div>
              <div style={{ fontSize: '0.75rem', color: '#38bdf8', fontWeight: 700, marginBottom: '0.25rem' }}>{item.caption}</div>
              <div style={{ fontSize: '0.95rem', fontWeight: 700, color: '#f8fafc', lineHeight: 1.35 }}>{item.title}</div>
            </div>
          ))}
        </div>
      </section>

      {/* =========================================================
          AD BANNER
          ========================================================= */}
      <div className="ad-banner-full" style={{ marginBottom: '3rem' }}>
        Advertisement (970x90)
      </div>

      {/* =========================================================
          CATEGORY BLOCK 1 (4 Columns) - REAL DB
          ========================================================= */}
      {row4Col.length > 0 && (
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
      )}

      {/* =========================================================
          CATEGORY BLOCK 2 (Asymmetric) - REAL DB
          ========================================================= */}
      {rowAsym.length > 0 && (
        <section style={{ marginBottom: '3rem' }}>
          <h2 className="section-title">আন্তর্জাতিক</h2>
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
      )}

      {/* =========================================================
          DARK SECTION (Sports) - REAL DB
          ========================================================= */}
      {darkSection.length > 0 && (
        <section className="section-dark" style={{ marginBottom: '3rem', borderRadius: '12px' }}>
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
      )}

      {/* =========================================================
          BOTTOM GRID (Entertainment) - REAL DB
          ========================================================= */}
      {bottomGrid.length > 0 && (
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
          {bottomGrid.length > 4 && (
            <div className="layout-4col-eq" style={{ marginTop: '1.5rem', paddingTop: '1.5rem', borderTop: '1px solid var(--border-light)' }}>
              {bottomGrid.slice(4, 8).map(news => (
                <div key={news.uniqueKey} className="card-standard">
                  <Link href={`/article/${news.id}`} className="card-standard-title" style={{ fontSize: '1.05rem' }}>{news.title}</Link>
                </div>
              ))}
            </div>
          )}
        </section>
      )}

    </div>
  );
}
