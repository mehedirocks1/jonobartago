import Link from 'next/link';
import { fetchArticleById, fetchPublishedArticles, getArticleImage, formatArticleContent, relTime, fmtDate } from '@/lib/api';
import { notFound } from 'next/navigation';

export default async function ArticleDetailPage({ params }: { params: { id: string } }) {
  const articleId = Number(params.id);
  
  // Fetch article
  const article = await fetchArticleById(articleId);
  if (!article) return notFound();

  // Fetch all articles to find related ones
  const { articles } = await fetchPublishedArticles();
  
  // Clean content helper — for preview snippets only
  const cleanText = (html: string) => {
    return (html || '').replace(/<[^>]*>/g, ' ').replace(/\s+/g, ' ').trim().substring(0, 150) + '…';
  };

  // Find related articles (same category or location)
  const related = articles
    .filter(a => a.id !== articleId)
    .sort((a, b) => {
      let score = 0;
      if (a.location_id === article.location_id) score += 2;
      if (a.category_id === article.category_id) score += 3;
      return score > 0 ? -1 : 0;
    })
    .slice(0, 4);

  return (
    <>
      {/* Scoped article body styles */}
      <style>{`
        .article-body {
          font-family: 'Hind Siliguri', 'Noto Serif Bengali', Georgia, serif;
          font-size: 1.2rem;
          line-height: 1.95;
          color: var(--c-text-main);
        }

        /* Headings */
        .article-body h1 {
          font-size: 2rem;
          font-weight: 800;
          line-height: 1.25;
          margin: 2rem 0 1rem;
          color: var(--c-text-main);
          border-bottom: 2px solid var(--border-light);
          padding-bottom: 0.4rem;
        }
        .article-body h2 {
          font-size: 1.6rem;
          font-weight: 700;
          line-height: 1.3;
          margin: 1.75rem 0 0.75rem;
          color: var(--c-text-main);
        }
        .article-body h3 {
          font-size: 1.3rem;
          font-weight: 700;
          margin: 1.5rem 0 0.6rem;
          color: var(--c-text-main);
        }
        .article-body h4 {
          font-size: 1.1rem;
          font-weight: 700;
          margin: 1.25rem 0 0.5rem;
          color: var(--c-text-main);
        }

        /* Paragraphs */
        .article-body p {
          margin-bottom: 1.3em;
        }

        /* Bold / Italic / Underline / Strike */
        .article-body strong, .article-body b { font-weight: 700; }
        .article-body em, .article-body i { font-style: italic; }
        .article-body u { text-decoration: underline; text-underline-offset: 2px; }
        .article-body s { text-decoration: line-through; opacity: 0.7; }

        /* Blockquote */
        .article-body blockquote {
          border-left: 4px solid var(--c-red);
          background: rgba(var(--c-red-rgb, 220,38,38), 0.06);
          margin: 1.5rem 0;
          padding: 1rem 1.5rem;
          border-radius: 0 6px 6px 0;
          font-style: italic;
          color: var(--c-text-muted);
          font-size: 1.1rem;
        }

        /* Lists */
        .article-body ul {
          list-style: disc;
          padding-left: 1.75rem;
          margin: 0.75rem 0 1.25rem;
        }
        .article-body ol {
          list-style: decimal;
          padding-left: 1.75rem;
          margin: 0.75rem 0 1.25rem;
        }
        .article-body li {
          margin-bottom: 0.4em;
          line-height: 1.7;
        }

        /* Code / Pre */
        .article-body code {
          font-family: 'JetBrains Mono', 'Courier New', monospace;
          font-size: 0.88em;
          background: rgba(0,0,0,0.08);
          padding: 0.15em 0.4em;
          border-radius: 4px;
        }
        .article-body pre {
          background: #0d1117;
          color: #e6edf3;
          border-radius: 8px;
          padding: 1.25rem 1.5rem;
          font-family: 'JetBrains Mono', monospace;
          font-size: 0.9rem;
          line-height: 1.7;
          overflow-x: auto;
          margin: 1.25rem 0;
          border: 1px solid rgba(255,255,255,0.06);
        }
        .article-body pre code {
          background: none;
          padding: 0;
          font-size: inherit;
        }

        /* Images */
        .article-body img {
          max-width: 100%;
          height: auto;
          border-radius: 8px;
          margin: 1.25rem 0;
          display: block;
          box-shadow: 0 4px 20px rgba(0,0,0,0.12);
        }

        /* Links */
        .article-body a {
          color: var(--c-red);
          text-decoration: underline;
          text-underline-offset: 2px;
          transition: opacity 0.15s;
        }
        .article-body a:hover { opacity: 0.75; }

        /* Horizontal rule */
        .article-body hr {
          border: none;
          border-top: 2px solid var(--border-light);
          margin: 2rem 0;
        }

        /* Tables */
        .article-body table {
          width: 100%;
          border-collapse: collapse;
          margin: 1.5rem 0;
          font-size: 0.95rem;
        }
        .article-body th, .article-body td {
          border: 1px solid var(--border-light);
          padding: 0.65rem 1rem;
          text-align: left;
        }
        .article-body th {
          background: rgba(0,0,0,0.05);
          font-weight: 700;
        }
        .article-body tr:nth-child(even) td {
          background: rgba(0,0,0,0.02);
        }

        /* Quill-specific align classes */
        .article-body .ql-align-center { text-align: center; }
        .article-body .ql-align-right  { text-align: right; }
        .article-body .ql-align-justify { text-align: justify; }

        /* Quill size classes */
        .article-body .ql-size-small { font-size: 0.85em; }
        .article-body .ql-size-large { font-size: 1.3em; }
        .article-body .ql-size-huge  { font-size: 1.6em; }
      `}</style>

      <div className="container" style={{ paddingBottom: '4rem', maxWidth: '800px', margin: '0 auto', marginTop: '2rem' }}>
        
        {/* Breadcrumb / Category */}
        <div style={{ marginBottom: '1.5rem', display: 'flex', gap: '0.5rem', alignItems: 'center', fontWeight: 700 }}>
          <Link href="/" style={{ color: 'var(--c-red)' }}>প্রচ্ছদ</Link>
          <span style={{ color: 'var(--c-text-muted)' }}>&gt;</span>
          {article.category_name && (
            <Link href="#" style={{ color: 'var(--c-red)' }}>{article.category_name}</Link>
          )}
        </div>

        {/* Headline */}
        <h1 style={{ fontSize: '2.5rem', fontWeight: 800, lineHeight: 1.3, marginBottom: '1rem' }}>
          {article.title}
        </h1>

        {/* Author and Date Meta */}
        <div style={{ borderBottom: '1px solid var(--border-light)', paddingBottom: '1rem', marginBottom: '2rem', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <div>
            <div style={{ fontWeight: 700, fontSize: '1.1rem' }}>{article.author_name || 'নিজস্ব প্রতিবেদক'}</div>
            <div style={{ color: 'var(--c-text-muted)', fontSize: '0.9rem', marginTop: '0.2rem' }}>
              {article.location_name} | প্রকাশিত: {fmtDate(article.created_at)}
            </div>
          </div>
          <div style={{ display: 'flex', gap: '0.5rem' }}>
            <button style={{ padding: '0.4rem 0.8rem', border: '1px solid var(--border-light)', borderRadius: '4px', background: 'var(--bg-off)' }}>শেয়ার</button>
          </div>
        </div>

        {/* Hero Image */}
        <img
          src={getArticleImage(article.id, article.thumbnail_url)}
          alt={article.title}
          style={{ width: '100%', height: 'auto', marginBottom: '2rem', borderRadius: '8px' }}
        />

        {/* Article Content — rendered with full rich-text CSS and absolute image URLs */}
        <div
          className="article-body"
          dangerouslySetInnerHTML={{ __html: formatArticleContent(article.content) }}
        />

        {/* Bottom Ad Space */}
        <div style={{ width: '100%', height: '250px', background: 'var(--bg-off)', border: '1px solid var(--border-light)', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--c-text-light)', fontSize: '0.875rem', marginBottom: '3rem', borderRadius: '8px' }}>
          Advertisement (300x250)
        </div>

        {/* Related News */}
        {related.length > 0 && (
          <div style={{ borderTop: '2px solid var(--c-text-main)', paddingTop: '1.5rem' }}>
            <h2 style={{ fontSize: '1.5rem', fontWeight: 700, marginBottom: '1.5rem' }}>আরও পড়ুন</h2>
            <div className="layout-4col-eq">
              {related.map(item => (
                <div key={item.id} className="card-standard">
                  <img src={getArticleImage(item.id, item.thumbnail_url)} alt={item.title} className="card-standard-img" />
                  <Link href={`/article/${item.id}`} className="card-standard-title" style={{ fontSize: '1.1rem' }}>
                    {item.title}
                  </Link>
                  <div style={{ fontSize: '0.85rem', color: 'var(--c-text-muted)' }}>{relTime(item.created_at)}</div>
                </div>
              ))}
            </div>
          </div>
        )}

      </div>
    </>
  );
}
