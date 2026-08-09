export const API_BASE = 'http://localhost:8080/api/v1';

export interface Article {
  id: number;
  title: string;
  content: string;
  status: string;
  author_id: number;
  author_name: string;
  location_id: number;
  location_name: string;
  category_id?: number;
  category_name?: string;
  category_icon?: string;
  created_at: string;
  updated_at: string;
}

export interface Location {
  id: number;
  name: string;
  type: string;
  parent_id?: number;
}

export interface Category {
  id: number;
  name: string;
  slug: string;
  icon?: string;
  description?: string;
}

export interface LeaderboardEntry {
  rank: number;
  user_id: number;
  name: string;
  total_points: number;
  location_id?: number;
  location_name?: string;
}

export interface ApplicationPayload {
  full_name: string;
  email: string;
  phone: string;
  sample_title: string;
  experience_bio: string;
  location_id: number;
}

/* ── Fetch helpers ──────────────────────────────────────── */
export async function fetchPublishedArticles(): Promise<{ articles: Article[]; cacheHeader: string }> {
  try {
    const res = await fetch(`${API_BASE}/articles`, { cache: 'no-store' });
    const cacheHeader = res.headers.get('X-Cache') || 'LIVE';
    if (!res.ok) return { articles: [], cacheHeader };
    const data = await res.json();
    return { articles: Array.isArray(data) ? data : [], cacheHeader };
  } catch {
    return { articles: [], cacheHeader: 'ERROR' };
  }
}

export async function fetchArticleById(id: number): Promise<Article | null> {
  try {
    const res = await fetch(`${API_BASE}/articles/${id}`, { cache: 'no-store' });
    if (!res.ok) return null;
    return await res.json();
  } catch {
    return null;
  }
}

export async function fetchLocations(): Promise<Location[]> {
  try {
    const res = await fetch(`${API_BASE}/locations`, { cache: 'no-store' });
    if (!res.ok) return [];
    return await res.json();
  } catch {
    return [];
  }
}

export async function fetchCategories(): Promise<Category[]> {
  try {
    const res = await fetch(`${API_BASE}/categories`, { cache: 'no-store' });
    if (!res.ok) return [];
    return await res.json();
  } catch {
    return [];
  }
}

export async function fetchLeaderboard(): Promise<LeaderboardEntry[]> {
  try {
    const res = await fetch(`${API_BASE}/leaderboard`, { cache: 'no-store' });
    if (!res.ok) return [];
    return await res.json();
  } catch {
    return [];
  }
}

export async function submitJournalistApplication(payload: ApplicationPayload): Promise<{ ok: boolean; message: string }> {
  try {
    const res = await fetch(`${API_BASE}/journalist-applications`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || data.message || 'Submission failed');
    return { ok: true, message: data.message || 'Application submitted successfully.' };
  } catch (err: any) {
    return { ok: false, message: err.message };
  }
}

/* ── Image helpers ──────────────────────────────────────── */
const EDITORIAL_IMAGES = [
  'https://images.unsplash.com/photo-1504711434969-e33886168f5c?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1572949645841-094f3a9c4c94?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1526304640581-d334cdbbf45e?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1451187580459-43490279c0fa?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1585829365295-ab7cd400c167?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1495020689067-958852a7765e?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1585241645927-c7a8e5840c42?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1600880292203-757bb62b4baf?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1540575467063-178a50c2df87?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1607861716497-e65ab29fc7ac?auto=format&fit=crop&w=1200&q=80',
];

export function getArticleImage(id: number, thumbnailUrl?: string): string {
  if (thumbnailUrl && thumbnailUrl.trim()) {
    const url = thumbnailUrl.trim();
    if (url.startsWith('http://') || url.startsWith('https://') || url.startsWith('data:image/')) {
      return url;
    }
    if (url.startsWith('/')) {
      return `http://localhost:8080${url}`;
    }
    return `http://localhost:8080/${url}`;
  }
  return EDITORIAL_IMAGES[(id - 1) % EDITORIAL_IMAGES.length];
}

export function formatArticleContent(content?: string): string {
  if (!content) return '<p>কোনো তথ্য পাওয়া যায়নি।</p>';
  return content
    .replace(/<div class="ck-widget__resizer"[^>]*>[\s\S]*?<\/div>/gi, '')
    .replace(/<div class="ck-size-view"[^>]*>[\s\S]*?<\/div>/gi, '')
    .replace(/<span class="ck-file-dialog-button"[^>]*>[\s\S]*?<\/span>/gi, '')
    .replace(/<svg[^>]*>[\s\S]*?<\/svg>/gi, '')
    .replace(/src=["']\/(uploads\/[^"']+)["']/g, 'src="http://localhost:8080/$1"')
    .replace(/src=["'](uploads\/[^"']+)["']/g, 'src="http://localhost:8080/$1"');
}

/* ── Utility helpers ────────────────────────────────────── */
export function relTime(dateStr: string): string {
  const diff = Date.now() - new Date(dateStr).getTime();
  const min = Math.floor(diff / 60000);
  if (min < 1) return 'just now';
  if (min < 60) return `${min}m ago`;
  const hr = Math.floor(min / 60);
  if (hr < 24) return `${hr}h ago`;
  const d = Math.floor(hr / 24);
  if (d < 30) return `${d}d ago`;
  return new Date(dateStr).toLocaleDateString('en-BD', { day: 'numeric', month: 'short', year: 'numeric' });
}

export function fmtDate(dateStr: string): string {
  return new Date(dateStr).toLocaleDateString('en-BD', { day: 'numeric', month: 'long', year: 'numeric' });
}

export function initials(name: string): string {
  return (name || '?').split(' ').filter(Boolean).slice(0, 2).map(w => w[0]).join('').toUpperCase();
}

export function avatarGradient(name: string): string {
  const gradients = [
    'linear-gradient(135deg,#E11D48,#7C3AED)',
    'linear-gradient(135deg,#3B82F6,#6366F1)',
    'linear-gradient(135deg,#10B981,#14B8A6)',
    'linear-gradient(135deg,#F59E0B,#F97316)',
    'linear-gradient(135deg,#8B5CF6,#EC4899)',
  ];
  let h = 0;
  for (const c of name || '') h = c.charCodeAt(0) + (h << 5) - h;
  return gradients[Math.abs(h) % gradients.length];
}
