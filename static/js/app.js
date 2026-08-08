/* =========================================================
   JONOBARTA ADMIN — Complete SPA JavaScript Engine
   Modular: Auth, Router, ApiClient, Dashboard, Articles,
   Applications, Users, Taxonomy, Leaderboard, Editor
   ========================================================= */

'use strict';

/* ── GLOBAL STATE ──────────────────────────────────────── */
const State = {
  token:        null,
  user:         null,
  categories:   [],
  locations:    [],
  users:        [],
  articles:     [],        // admin all-articles cache
  myArticles:   [],        // journalist personal articles
  applications: [],
  leaderboard:  [],
  activePanel:  'dashboard',
  articleFilter:'all',
  userFilter:   'all',
  pendingRejectAppId: null,
  pendingRejectArticleId: null,
  quillEditor:  null,
  autosaveTimer: null,
  sidebarCollapsed: false,
};

const API = 'http://localhost:8080/api/v1';

/* ── API CLIENT ────────────────────────────────────────── */
const ApiClient = {
  async fetch(path, opts = {}) {
    const headers = { 'Content-Type': 'application/json', ...(opts.headers || {}) };
    if (State.token) headers['Authorization'] = `Bearer ${State.token}`;
    try {
      const res = await fetch(`${API}${path}`, { ...opts, headers });
      const cacheHeader = res.headers.get('X-Cache');
      if (cacheHeader) {
        const badge = document.getElementById('cacheStatusBadge');
        const lb = document.getElementById('leaderboardCacheBadge');
        if (badge) { badge.textContent = `Redis: ${cacheHeader}`; badge.className = `badge badge-${cacheHeader === 'HIT' ? 'green' : 'blue'}`; }
        if (lb) { lb.textContent = `Redis: ${cacheHeader}`; lb.className = `badge badge-${cacheHeader === 'HIT' ? 'green' : 'blue'}`; }
      }
      if (!res.ok) {
        let errMsg = `HTTP ${res.status}`;
        try { const j = await res.json(); errMsg = j.error || j.message || errMsg; } catch(_){}
        throw new Error(errMsg);
      }
      if (res.status === 204) return null;
      return await res.json();
    } catch(e) {
      throw e;
    }
  },

  get(path)           { return this.fetch(path, { method: 'GET' }); },
  post(path, body)    { return this.fetch(path, { method: 'POST', body: JSON.stringify(body) }); },
  delete(path)        { return this.fetch(path, { method: 'DELETE' }); },

  async uploadFile(file) {
    const fd = new FormData();
    fd.append('photo', file);
    const res = await fetch(`${API}/upload`, {
      method: 'POST',
      headers: { Authorization: `Bearer ${State.token}` },
      body: fd
    });
    if (!res.ok) throw new Error('Upload failed');
    return await res.json();
  }
};

/* ── TOAST SYSTEM ──────────────────────────────────────── */
const Toast = {
  show(title, msg = '', type = 'info', duration = 4000) {
    const icons = { success: '✅', error: '❌', warning: '⚠️', info: 'ℹ️' };
    const container = document.getElementById('toastContainer');
    const el = document.createElement('div');
    el.className = `toast ${type}`;
    el.innerHTML = `
      <span class="toast-icon">${icons[type] || 'ℹ️'}</span>
      <div class="toast-content">
        <div class="toast-title">${escHtml(title)}</div>
        ${msg ? `<div class="toast-msg">${escHtml(msg)}</div>` : ''}
      </div>
    `;
    container.appendChild(el);
    setTimeout(() => {
      el.classList.add('removing');
      el.addEventListener('animationend', () => el.remove());
    }, duration);
  },
  success(title, msg) { this.show(title, msg, 'success'); },
  error(title, msg)   { this.show(title, msg, 'error'); },
  warning(title, msg) { this.show(title, msg, 'warning'); },
  info(title, msg)    { this.show(title, msg, 'info'); }
};

/* ── UTILS ─────────────────────────────────────────────── */
function escHtml(s) {
  const d = document.createElement('div');
  d.textContent = String(s ?? '');
  return d.innerHTML;
}

function relTime(dateStr) {
  const diff = Date.now() - new Date(dateStr).getTime();
  const min = Math.floor(diff / 60000);
  if (min < 1)  return 'just now';
  if (min < 60) return `${min}m ago`;
  const hr = Math.floor(min / 60);
  if (hr < 24)  return `${hr}h ago`;
  const d = Math.floor(hr / 24);
  if (d < 30)   return `${d}d ago`;
  return new Date(dateStr).toLocaleDateString('en-BD', { day:'numeric', month:'short', year:'numeric' });
}

function fmtDate(dateStr) {
  if (!dateStr) return '—';
  return new Date(dateStr).toLocaleDateString('en-BD', { day:'numeric', month:'short', year:'numeric' });
}

function initials(name) {
  if (!name) return '?';
  return name.split(' ').filter(Boolean).slice(0, 2).map(w => w[0]).join('').toUpperCase();
}

function avatarColor(name) {
  const colors = [
    'linear-gradient(135deg,#3B82F6,#6366F1)',
    'linear-gradient(135deg,#10B981,#14B8A6)',
    'linear-gradient(135deg,#F59E0B,#F97316)',
    'linear-gradient(135deg,#8B5CF6,#EC4899)',
    'linear-gradient(135deg,#EF4444,#F97316)',
    'linear-gradient(135deg,#6366F1,#3B82F6)',
  ];
  let h = 0;
  for (const c of String(name || '')) h = c.charCodeAt(0) + (h << 5) - h;
  return colors[Math.abs(h) % colors.length];
}

function statusLabel(s) {
  const m = {
    draft: 'Draft', pending_thana: 'Pending Thana', pending_district: 'Pending District',
    pending_division: 'Pending Division', pending_admin: 'Pending Admin',
    published: 'Published', approved: 'Approved', rejected: 'Rejected'
  };
  return m[s] || s;
}

function roleBadgeClass(r) {
  const m = {
    admin: 'role-admin', district_manager: 'role-district_manager',
    thana_manager: 'role-thana_manager', journalist: 'role-journalist', reader: 'role-reader'
  };
  return 'badge ' + (m[r] || 'badge-gray');
}

function animateCounter(el, target) {
  const start = parseInt(el.textContent) || 0;
  const duration = 700;
  const step = (timestamp) => {
    if (!step.start) step.start = timestamp;
    const progress = Math.min((timestamp - step.start) / duration, 1);
    const eased = 1 - Math.pow(1 - progress, 3);
    el.textContent = Math.round(start + (target - start) * eased);
    if (progress < 1) requestAnimationFrame(step);
  };
  requestAnimationFrame(step);
}

/* ── MODAL SYSTEM ──────────────────────────────────────── */
function openModal(id) {
  const el = document.getElementById(id);
  if (el) el.classList.add('open');
}

function closeModal(id) {
  const el = document.getElementById(id);
  if (el) el.classList.remove('open');
}

/* ── SIDEBAR TOGGLE ────────────────────────────────────── */
function initSidebar() {
  const toggle = document.getElementById('sidebarToggle');
  const sidebar = document.getElementById('sidebar');
  const main = document.getElementById('mainContent');
  if (toggle) {
    toggle.addEventListener('click', () => {
      State.sidebarCollapsed = !State.sidebarCollapsed;
      sidebar.classList.toggle('collapsed', State.sidebarCollapsed);
      main.classList.toggle('sidebar-collapsed', State.sidebarCollapsed);
      toggle.textContent = State.sidebarCollapsed ? '▶' : '◀';
    });
  }
  // Mobile
  const mobileBtn = document.getElementById('mobileMenuBtn');
  if (window.innerWidth <= 1024 && mobileBtn) mobileBtn.style.display = 'block';
}

function toggleMobileSidebar() {
  const sidebar = document.getElementById('sidebar');
  const overlay = document.getElementById('mobileSidebarOverlay');
  sidebar.classList.toggle('mobile-open');
  overlay.style.display = sidebar.classList.contains('mobile-open') ? 'block' : 'none';
}

function closeMobileSidebar() {
  const sidebar = document.getElementById('sidebar');
  const overlay = document.getElementById('mobileSidebarOverlay');
  sidebar.classList.remove('mobile-open');
  overlay.style.display = 'none';
}

/* ── THEME TOGGLE ──────────────────────────────────────── */
function toggleTheme() {
  const html = document.documentElement;
  const isDark = html.getAttribute('data-theme') === 'dark';
  html.setAttribute('data-theme', isDark ? 'light' : 'dark');
  document.getElementById('themeToggle').textContent = isDark ? '🌙' : '☀️';
  localStorage.setItem('jb-theme', isDark ? 'light' : 'dark');
}

function loadTheme() {
  const saved = localStorage.getItem('jb-theme') || 'dark';
  document.documentElement.setAttribute('data-theme', saved);
  const btn = document.getElementById('themeToggle');
  if (btn) btn.textContent = saved === 'dark' ? '☀️' : '🌙';
}

/* ── ROUTER / NAVIGATION ───────────────────────────────── */
function navigate(panel) {
  // Hide all panels
  document.querySelectorAll('.panel').forEach(p => p.classList.remove('active'));
  // Deactivate all sidebar items
  document.querySelectorAll('.sidebar-item').forEach(i => i.classList.remove('active'));
  // Show target panel
  const panelEl = document.getElementById(`panel-${panel}`);
  if (panelEl) panelEl.classList.add('active');
  // Activate sidebar item
  const sidebarItem = document.querySelector(`.sidebar-item[data-panel="${panel}"]`);
  if (sidebarItem) sidebarItem.classList.add('active');

  // Update topbar title
  const titles = {
    dashboard: 'Dashboard', editor: 'Write Article', myarticles: 'My Articles',
    articledesk: 'Article Desk', applications: 'Applications Pipeline',
    users: 'User Management', taxonomy: 'Categories & Locations',
    leaderboard: 'Leaderboard', profile: 'My Profile'
  };
  document.getElementById('topbarTitle').textContent = titles[panel] || panel;
  State.activePanel = panel;
  closeMobileSidebar();

  // Load panel data
  switch(panel) {
    case 'dashboard':    loadDashboard(); break;
    case 'myarticles':  loadMyArticles(); break;
    case 'articledesk': loadArticleDesk(); break;
    case 'applications':loadApplications(); break;
    case 'users':       loadUsers(); break;
    case 'taxonomy':    loadTaxonomy(); break;
    case 'leaderboard': loadLeaderboard(); break;
    case 'profile':     loadProfile(); break;
    case 'editor':      initEditor(); break;
  }
}

/* ── AUTH MODULE ───────────────────────────────────────── */
function loginPreset(email, password) {
  document.getElementById('loginEmail').value = email;
  document.getElementById('loginPassword').value = password;
}

document.getElementById('loginForm').addEventListener('submit', async (e) => {
  e.preventDefault();
  const btn = document.getElementById('loginSubmitBtn');
  btn.disabled = true;
  btn.innerHTML = '<span style="opacity:0.7">Signing in…</span>';
  try {
    const data = await ApiClient.post('/auth/login', {
      email: document.getElementById('loginEmail').value,
      password: document.getElementById('loginPassword').value
    });
    State.token = data.token;
    State.user  = data.user;
    localStorage.setItem('jb-token', State.token);
    localStorage.setItem('jb-user', JSON.stringify(State.user));
    onLoginSuccess();
  } catch(err) {
    Toast.error('Login failed', err.message);
    btn.disabled = false;
    btn.innerHTML = '<span>Sign In</span>';
  }
});

function onLoginSuccess() {
  document.getElementById('loginScreen').classList.add('hidden');
  document.getElementById('appShell').classList.remove('hidden');
  setupRoleUI();
  loadBaseData();
  navigate('dashboard');
  initSidebar();
  Toast.success(`Welcome, ${State.user.name}!`, `Signed in as ${State.user.role.replace(/_/g,' ')}`);
}

function handleLogout() {
  State.token = null; State.user = null;
  localStorage.removeItem('jb-token'); localStorage.removeItem('jb-user');
  document.getElementById('appShell').classList.add('hidden');
  document.getElementById('loginScreen').classList.remove('hidden');
  document.getElementById('loginSubmitBtn').disabled = false;
  document.getElementById('loginSubmitBtn').innerHTML = '<span>Sign In</span>';
  Toast.info('Signed out', 'You have been logged out.');
}

function setupRoleUI() {
  const role = State.user?.role;
  const isAdmin = role === 'admin';
  const isStaff = role === 'admin' || role === 'district_manager' || role === 'thana_manager';
  const isJournalist = role === 'journalist' || role === 'admin';

  // Sidebar visibility
  document.getElementById('navWriteSection').style.display   = isJournalist ? '' : 'none';
  document.getElementById('navEditor').style.display          = isJournalist ? '' : 'none';
  document.getElementById('navMyArticles').style.display      = isJournalist ? '' : 'none';
  document.getElementById('navEditorialSection').style.display= isStaff ? '' : 'none';
  document.getElementById('navArticleDesk').style.display     = isStaff ? '' : 'none';
  document.getElementById('navApplications').style.display    = isStaff ? '' : 'none';
  document.getElementById('navAdminSection').style.display    = isAdmin ? '' : 'none';
  document.getElementById('navUsers').style.display           = isAdmin ? '' : 'none';
  document.getElementById('navTaxonomy').style.display        = isAdmin ? '' : 'none';

  // Topbar admin actions
  const dashAdmin = document.getElementById('dashboardAdminActions');
  if (dashAdmin) dashAdmin.style.display = isAdmin ? 'flex' : 'none';

  // Sidebar user info
  document.getElementById('sidebarAvatar').textContent = initials(State.user.name);
  document.getElementById('sidebarAvatar').style.background = avatarColor(State.user.name);
  document.getElementById('sidebarName').textContent = State.user.name;
  document.getElementById('sidebarRole').textContent = State.user.role.replace(/_/g, ' ');
}

/* ── BASE DATA LOADER ──────────────────────────────────── */
async function loadBaseData() {
  const [cats, locs] = await Promise.allSettled([
    ApiClient.get('/categories'),
    ApiClient.get('/locations')
  ]);
  if (cats.status === 'fulfilled') State.categories = cats.value || [];
  if (locs.status === 'fulfilled') State.locations = locs.value || [];
  populateCategorySelects();
  populateLocationSelects();
}

function populateCategorySelects() {
  const ids = ['editorCategory', 'adminArtCategory'];
  ids.forEach(id => {
    const sel = document.getElementById(id);
    if (!sel) return;
    sel.innerHTML = '<option value="">Select Category…</option>' +
      State.categories.map(c => `<option value="${c.id}">${c.icon || '📰'} ${escHtml(c.name)}</option>`).join('');
  });
}

function populateLocationSelects() {
  const ids = ['editorLocation', 'locParent', 'newUserLocation'];
  ids.forEach(id => {
    const sel = document.getElementById(id);
    if (!sel) return;
    const isParent = id === 'locParent';
    sel.innerHTML = (isParent ? '<option value="">No Parent</option>' : '<option value="">Select Location…</option>') +
      State.locations.map(l => `<option value="${l.id}">[${l.type}] ${escHtml(l.name)}</option>`).join('');
  });
}

/* ── DASHBOARD MODULE ──────────────────────────────────── */
async function loadDashboard() {
  try {
    const [articles, users, apps, leaderboard] = await Promise.allSettled([
      State.user?.role === 'admin'
        ? ApiClient.get('/admin/articles')
        : ApiClient.get('/articles'),
      State.user?.role === 'admin' ? ApiClient.get('/users') : Promise.resolve([]),
      State.user?.role !== 'reader' ? ApiClient.get('/journalist-applications/queue') : Promise.resolve([]),
      ApiClient.get('/leaderboard')
    ]);

    const artData = articles.status === 'fulfilled' ? (articles.value || []) : [];
    const usersData = users.status === 'fulfilled' ? (users.value || []) : [];
    const appsData = apps.status === 'fulfilled' ? (apps.value || []) : [];
    const lbData = leaderboard.status === 'fulfilled' ? (leaderboard.value || []) : [];

    if (State.user?.role === 'admin') {
      State.articles = artData;
      State.users = usersData;
    }
    State.applications = appsData;
    State.leaderboard = lbData;

    // Compute stats
    const total = artData.length;
    const published = artData.filter(a => a.status === 'published').length;
    const pending = artData.filter(a => a.status?.startsWith('pending')).length;
    const totalPoints = usersData.reduce((s,u) => s + (u.total_points || 0), 0);
    const pendingApps = appsData.filter(a => a.status?.startsWith('pending')).length;

    // Animate counters
    animateCounter(document.getElementById('statTotalArticles'), total);
    animateCounter(document.getElementById('statPublished'), published);
    animateCounter(document.getElementById('statPending'), pending);
    animateCounter(document.getElementById('statUsers'), usersData.length);
    animateCounter(document.getElementById('statPoints'), totalPoints);
    animateCounter(document.getElementById('statApps'), appsData.length);

    // Update pending badges
    document.getElementById('pendingBadge').textContent = pending;
    document.getElementById('appsBadge').textContent = pendingApps;

    // Activity feed (recent approval logs from articles)
    renderActivityFeed(artData.slice(0, 8));

    // Mini Leaderboard
    renderMiniLeaderboard(lbData.slice(0, 5));

    // Hide user/apps stat cards for journalists
    if (State.user?.role === 'journalist') {
      document.getElementById('statUsersCard')?.classList.add('hidden');
      document.getElementById('statAppsCard')?.classList.add('hidden');
    }

  } catch(err) {
    Toast.error('Dashboard load failed', err.message);
  }
}

function renderActivityFeed(articles) {
  const feed = document.getElementById('activityFeed');
  if (!articles.length) {
    feed.innerHTML = `<div class="empty-state"><div class="empty-state-icon">📭</div><h3>No recent activity</h3></div>`;
    return;
  }
  const icons = { published: '✅', rejected: '❌', pending_thana: '⏳', pending_district: '🔵', draft: '📋' };
  const colors = { published: 'green', rejected: 'red', pending_thana: 'amber', pending_district: 'blue', draft: 'blue' };
  feed.innerHTML = articles.slice(0, 8).map(a => `
    <div class="activity-item">
      <div class="activity-dot ${colors[a.status] || 'blue'}">${icons[a.status] || '📄'}</div>
      <div>
        <div class="activity-text">
          <strong>${escHtml(a.author_name || 'Someone')}</strong> 
          ${a.status === 'published' ? 'published' : `submitted to ${statusLabel(a.status)}`}:
          "${escHtml(a.title?.substring(0, 50))}${a.title?.length > 50 ? '…' : ''}"
        </div>
        <div class="activity-time">${relTime(a.updated_at || a.created_at)}</div>
      </div>
    </div>
  `).join('');
}

function renderMiniLeaderboard(entries) {
  const el = document.getElementById('miniLeaderboard');
  if (!entries.length) {
    el.innerHTML = `<div class="empty-state" style="padding: 2rem;"><div class="empty-state-icon">🏆</div><h3>No data yet</h3></div>`;
    return;
  }
  const medals = ['🥇','🥈','🥉'];
  el.innerHTML = entries.map((e, i) => `
    <div class="leaderboard-item">
      <div class="leaderboard-rank" style="color: ${i<3?'var(--amber)':'var(--text-muted)'};">${medals[i] || `#${e.rank}`}</div>
      <div class="leaderboard-avatar" style="background:${avatarColor(e.name)};">${initials(e.name)}</div>
      <div class="leaderboard-info">
        <div class="leaderboard-name">${escHtml(e.name)}</div>
        <div class="leaderboard-loc">${escHtml(e.location_name || '—')}</div>
      </div>
      <div class="leaderboard-points">+${e.total_points}</div>
    </div>
  `).join('');
}

/* ── EDITOR MODULE (CKEditor 5 Decoupled Document Editor) ── */
let _ckeditor = null;

async function initEditor() {
  // Already initialized — just restore any draft
  if (_ckeditor) {
    restoreEditorDraft();
    return;
  }

  try {
    _ckeditor = await DecoupledEditor.create(document.getElementById('editor-cke'), {
      toolbar: {
        items: [
          'undo', 'redo',
          '|', 'heading',
          '|', 'fontSize', 'fontColor', 'fontBackgroundColor',
          '|', 'bold', 'italic', 'underline', 'strikethrough',
          '|', 'alignment',
          '|', 'bulletedList', 'numberedList',
          '|', 'outdent', 'indent',
          '|', 'blockQuote', 'code', 'codeBlock',
          '|', 'link', 'imageUpload', 'insertTable', 'horizontalLine',
          '|', 'removeFormat'
        ],
        shouldNotGroupWhenFull: true
      },
      heading: {
        options: [
          { model: 'paragraph',  title: 'Normal text', class: 'ck-heading_paragraph'  },
          { model: 'heading1',   view: 'h1', title: 'Heading 1',  class: 'ck-heading_heading1'  },
          { model: 'heading2',   view: 'h2', title: 'Heading 2',  class: 'ck-heading_heading2'  },
          { model: 'heading3',   view: 'h3', title: 'Heading 3',  class: 'ck-heading_heading3'  },
          { model: 'heading4',   view: 'h4', title: 'Heading 4',  class: 'ck-heading_heading4'  },
        ]
      },
      fontSize: {
        options: [10, 12, 'default', 16, 18, 20, 24, 28, 36]
      },
      image: {
        toolbar: ['imageStyle:full', 'imageStyle:side', '|', 'toggleImageCaption', 'imageTextAlternative'],
        upload: { types: ['jpeg', 'png', 'gif', 'bmp', 'webp', 'svg+xml'] }
      },
      table: {
        contentToolbar: ['tableColumn', 'tableRow', 'mergeTableCells', 'tableCellProperties', 'tableProperties']
      },
      placeholder: 'Start writing your article here…  Use the toolbar above to add headings, bold/italic text, blockquotes, images, tables, and more.',
      language: 'en'
    });

    // ── Custom image upload adapter that uses our backend ──
    _ckeditor.plugins.get('FileRepository').createUploadAdapter = (loader) => ({
      upload: async () => {
        const file = await loader.file;
        const data  = await ApiClient.uploadFile(file);
        return { default: `http://localhost:8080${data.url}` };
      },
      abort: () => {}
    });

    // ── Inject CKEditor toolbar into our doc-cke-toolbar bar ──
    const toolbarEl = document.getElementById('ckeToolbarContainer');
    if (toolbarEl) {
      toolbarEl.appendChild(_ckeditor.ui.view.toolbar.element);
    }

    // ── Listen for content changes ──
    _ckeditor.model.document.on('change:data', () => {
      updateEditorStats();
      scheduleAutosave();
    });

    // ── Restore any saved draft ──
    restoreEditorDraft();

  } catch (err) {
    console.error('CKEditor init error:', err);
    Toast.error('Editor failed to load', err.message);
  }
}

function restoreEditorDraft() {
  const savedTitle   = localStorage.getItem('jb-draft-title');
  const savedContent = localStorage.getItem('jb-draft-content');
  if (savedTitle) {
    const ti = document.getElementById('editorTitle');
    if (ti) ti.value = savedTitle;
  }
  if (savedContent && _ckeditor) {
    _ckeditor.setData(savedContent);
    updateEditorStats();
  }
}

function getEditorHTML() {
  if (!_ckeditor) return '';
  return _ckeditor.getData().trim();
}

function updateEditorStats() {
  if (!_ckeditor) return;
  const text  = _ckeditor.getData().replace(/<[^>]*>/g, ' ').replace(/\s+/g,' ').trim();
  const words = text ? text.split(/\s+/).filter(w => w.length > 0).length : 0;
  const chars = text.length;
  const readTime = Math.max(1, Math.ceil(words / 200));

  // Mini-pill in the meta bar
  const pill = document.getElementById('docWordCountPill');
  if (pill) pill.textContent = `${words} word${words !== 1 ? 's' : ''}`;
}

/* ── AUTOSAVE ───────────────────────────────────────────── */
function scheduleAutosave() {
  clearTimeout(State.autosaveTimer);
  State.autosaveTimer = setTimeout(() => {
    const title   = document.getElementById('editorTitle')?.value || '';
    const content = getEditorHTML();
    if (title)   localStorage.setItem('jb-draft-title',   title);
    if (content) localStorage.setItem('jb-draft-content', content);
    const ind = document.getElementById('autosaveIndicator');
    if (ind) {
      ind.style.display = 'flex';
      setTimeout(() => { ind.style.display = 'none'; }, 3500);
    }
  }, 4000);
}

function clearEditorDraft() {
  if (!confirm('Clear draft? This cannot be undone.')) return;
  if (_ckeditor) _ckeditor.setData('');
  const ti = document.getElementById('editorTitle');
  if (ti) ti.value = '';
  localStorage.removeItem('jb-draft-title');
  localStorage.removeItem('jb-draft-content');
  updateEditorStats();
  Toast.info('Draft cleared');
}

async function uploadEditorPhoto() {
  // Trigger file picker — CKEditor's built-in imageUpload button also works
  // This function provides a fallback toolbar button outside the CKEditor toolbar
  const input  = document.createElement('input');
  input.type   = 'file';
  input.accept = 'image/*';
  input.onchange = async (e) => {
    const file = e.target.files[0];
    if (!file) return;
    try {
      Toast.info('Uploading photo…', file.name);
      const data = await ApiClient.uploadFile(file);
      const url  = `http://localhost:8080${data.url}`;
      if (_ckeditor) {
        _ckeditor.model.change(writer => {
          const imgElement = writer.createElement('imageBlock', { src: url });
          _ckeditor.model.insertContent(imgElement, _ckeditor.model.document.selection);
        });
      }
      Toast.success('Photo uploaded!', data.filename);
    } catch(err) {
      Toast.error('Upload failed', err.message);
    }
  };
  input.click();
}

async function saveDraft() {
  const title   = document.getElementById('editorTitle')?.value?.trim();
  const catId   = document.getElementById('editorCategory')?.value;
  const locId   = document.getElementById('editorLocation')?.value;
  const content = getEditorHTML();

  if (!title)   { Toast.warning('Title required',    'Please add a headline.'); return; }
  if (!locId)   { Toast.warning('Location required', 'Please select a location.'); return; }
  if (!content) { Toast.warning('Content required',  'Please write some content.'); return; }

  try {
    await ApiClient.post('/articles', {
      title,
      content,
      location_id: parseInt(locId),
      category_id: catId ? parseInt(catId) : undefined
    });
    localStorage.removeItem('jb-draft-title');
    localStorage.removeItem('jb-draft-content');
    Toast.success('Draft saved!', 'Article saved. You can submit it from My Articles.');
    navigate('myarticles');
  } catch(err) {
    Toast.error('Save failed', err.message);
  }
}

async function publishDraft() {
  const title   = document.getElementById('editorTitle')?.value?.trim();
  const catId   = document.getElementById('editorCategory')?.value;
  const locId   = document.getElementById('editorLocation')?.value;
  const content = getEditorHTML();

  if (!title)   { Toast.warning('Title required'); return; }
  if (!locId)   { Toast.warning('Location required'); return; }
  if (!content) { Toast.warning('Content required'); return; }

  try {
    const art = await ApiClient.post('/articles', {
      title, content,
      location_id: parseInt(locId),
      category_id: catId ? parseInt(catId) : undefined
    });

    if (State.user?.role === 'admin') {
      await ApiClient.post(`/articles/${art.id}/admin-publish`, { note: 'Admin direct publish' });
      Toast.success('Article published!', 'Visible on public portal.');
    } else {
      await ApiClient.post(`/articles/${art.id}/submit`, { note: 'Submitted to Thana Manager' });
      Toast.success('Article submitted!', 'Sent to Thana Manager for review.');
    }

    localStorage.removeItem('jb-draft-title');
    localStorage.removeItem('jb-draft-content');
    if (_ckeditor) _ckeditor.setData('');
    const ti = document.getElementById('editorTitle');
    if (ti) ti.value = '';
    navigate('myarticles');
  } catch(err) {
    Toast.error('Submit failed', err.message);
  }
}


/* ── MY ARTICLES MODULE ────────────────────────────────── */

let _myArticlesAll = [];
let _myArticlesFilter = 'all';

async function loadMyArticles() {
  try {
    const arts = await ApiClient.get('/user/articles');
    _myArticlesAll = arts || [];
    renderMyArticlesGrid();
  } catch(err) {
    Toast.error('Failed to load articles', err.message);
  }
}

function filterMyArticles(filter, btn) {
  _myArticlesFilter = filter;
  document.querySelectorAll('#panel-myarticles .filter-chip').forEach(b => b.classList.remove('active'));
  btn.classList.add('active');
  renderMyArticlesGrid();
}

function renderMyArticlesGrid() {
  const grid = document.getElementById('myArticlesGrid');
  const arts = _myArticlesFilter === 'all'
    ? _myArticlesAll
    : _myArticlesAll.filter(a => a.status === _myArticlesFilter);

  if (!arts.length) {
    grid.innerHTML = `<div class="empty-state"><div class="empty-state-icon">📄</div><h3>No articles found</h3><p>Try a different filter or write a new story.</p></div>`;
    return;
  }

  grid.innerHTML = arts.map(a => `
    <div class="article-card" data-status="${a.status}" onclick="openArticlePreview(${a.id})">
      <div class="article-card-title">${escHtml(a.title)}</div>
      <div class="article-card-meta">
        <span class="badge status-${a.status}">${statusLabel(a.status)}</span>
        ${a.category_name ? `<span class="badge badge-gray">${escHtml(a.category_name)}</span>` : ''}
        ${a.location_name ? `<span class="badge badge-gray">📍 ${escHtml(a.location_name)}</span>` : ''}
      </div>
      <div class="article-card-footer">
        <span class="article-card-date">${fmtDate(a.created_at)}</span>
        <div class="flex gap-1">
          ${a.status === 'draft' ? `<button class="btn btn-success btn-sm" onclick="event.stopPropagation(); submitArticle(${a.id})">Submit →</button>` : ''}
          ${a.status === 'draft' ? `<button class="btn btn-ghost btn-sm btn-icon" onclick="event.stopPropagation(); deleteMyArticle(${a.id})" title="Delete">🗑</button>` : ''}
        </div>
      </div>
    </div>
  `).join('');
}

async function submitArticle(id) {
  try {
    await ApiClient.post(`/articles/${id}/submit`, { note: 'Submitted to Thana Manager' });
    Toast.success('Submitted!', 'Article sent to Thana Manager review queue.');
    loadMyArticles();
  } catch(err) {
    Toast.error('Submit failed', err.message);
  }
}

async function deleteMyArticle(id) {
  if (!confirm('Delete this draft permanently?')) return;
  try {
    await ApiClient.delete(`/articles/${id}`);
    Toast.success('Deleted', 'Draft removed.');
    loadMyArticles();
  } catch(err) {
    Toast.error('Delete failed', err.message);
  }
}

/* ── ARTICLE DESK MODULE ───────────────────────────────── */
let _allArticles = [];
let _artTabFilter = 'all';
let _artSearchTerm = '';

async function loadArticleDesk() {
  const role = State.user?.role;
  const isAdmin = role === 'admin';

  document.getElementById('articleDeskTitle').textContent = isAdmin ? 'Article Control Desk' : 'Pending Review Queue';
  document.getElementById('articleDeskSub').textContent = isAdmin
    ? 'Full access: manage all articles, statuses, and direct publish.'
    : 'Articles pending your approval in your jurisdiction.';

  const adminBtn = document.getElementById('adminDirectPostBtn');
  if (adminBtn) adminBtn.style.display = isAdmin ? '' : 'none';

  try {
    const endpoint = isAdmin ? '/admin/articles' : '/dashboard/pending';
    const arts = await ApiClient.get(endpoint);
    _allArticles = arts || [];
    renderArticleDeskTable();
  } catch(err) {
    Toast.error('Failed to load articles', err.message);
  }
}

function switchArticleTab(tab, btn) {
  _artTabFilter = tab;
  document.querySelectorAll('#articleDeskTabs .tab-btn').forEach(b => b.classList.remove('active'));
  btn.classList.add('active');
  renderArticleDeskTable();
}

function filterAdminArticlesBySearch() {
  _artSearchTerm = document.getElementById('articleSearch')?.value?.toLowerCase() || '';
  renderArticleDeskTable();
}

function renderArticleDeskTable() {
  const role = State.user?.role;
  let arts = _artTabFilter === 'all'
    ? _allArticles
    : _allArticles.filter(a => a.status === _artTabFilter);

  if (_artSearchTerm) {
    arts = arts.filter(a =>
      a.title?.toLowerCase().includes(_artSearchTerm) ||
      a.author_name?.toLowerCase().includes(_artSearchTerm) ||
      a.location_name?.toLowerCase().includes(_artSearchTerm)
    );
  }

  const tbody = document.getElementById('articleDeskBody');

  if (!arts.length) {
    tbody.innerHTML = `<tr><td colspan="8" style="text-align:center; padding:3rem; color:var(--text-muted);">No articles found</td></tr>`;
    return;
  }

  tbody.innerHTML = arts.map(a => {
    const actions = buildArticleActions(a, role);
    return `
      <tr>
        <td style="font-family:'JetBrains Mono',monospace; font-size:0.78rem; color:var(--text-muted);">#${a.id}</td>
        <td>
          <div style="font-weight:700; color:var(--text-heading); cursor:pointer; max-width:280px;" onclick="openArticlePreview(${a.id}, ${JSON.stringify(a).replace(/"/g,'&quot;')})" title="${escHtml(a.title)}">
            ${escHtml(a.title?.substring(0,60))}${a.title?.length>60?'…':''}
          </div>
        </td>
        <td>
          <div class="table-cell-user">
            <div class="table-avatar" style="background:${avatarColor(a.author_name)};">${initials(a.author_name)}</div>
            <span style="font-size:0.85rem; font-weight:600;">${escHtml(a.author_name||'—')}</span>
          </div>
        </td>
        <td><span class="badge badge-gray">📍 ${escHtml(a.location_name||'—')}</span></td>
        <td><span class="badge badge-gray">${escHtml(a.category_name||'—')}</span></td>
        <td><span class="badge status-${a.status}">${statusLabel(a.status)}</span></td>
        <td style="font-size:0.78rem; color:var(--text-muted); font-family:'JetBrains Mono',monospace;">${fmtDate(a.created_at)}</td>
        <td>
          <div class="flex gap-1 flex-wrap">${actions}</div>
        </td>
      </tr>
    `;
  }).join('');
}

function buildArticleActions(a, role) {
  let html = '';
  if (role === 'thana_manager' && a.status === 'pending_thana') {
    html += `<button class="btn btn-success btn-sm" onclick="approveThana(${a.id})">✓ Approve</button>`;
    html += `<button class="btn btn-danger btn-sm" onclick="openRejectArticle(${a.id})">✗ Reject</button>`;
  }
  if (role === 'district_manager' && a.status === 'pending_district') {
    html += `<button class="btn btn-success btn-sm" onclick="approveDistrict(${a.id})">✓ Approve & +50pts</button>`;
    html += `<button class="btn btn-danger btn-sm" onclick="openRejectArticle(${a.id})">✗ Reject</button>`;
  }
  if (role === 'admin') {
    if (a.status !== 'published') {
      html += `<button class="btn btn-success btn-sm" onclick="adminPublish(${a.id})">🚀 Publish</button>`;
    }
    if (a.status !== 'rejected') {
      html += `<button class="btn btn-danger btn-sm" onclick="openRejectArticle(${a.id})">✗ Reject</button>`;
    }
    html += `<button class="btn btn-ghost btn-sm btn-icon" onclick="deleteArticle(${a.id})" title="Delete">🗑</button>`;
  }
  if (!html) html = `<span style="color:var(--text-muted); font-size:0.8rem;">—</span>`;
  return html;
}

// Article actions
async function approveThana(id) {
  try {
    await ApiClient.post(`/articles/${id}/approve-thana`, { note: 'Local facts verified by Thana desk.' });
    Toast.success('Approved to District', 'Article moves to District review.');
    loadArticleDesk();
  } catch(err) { Toast.error('Failed', err.message); }
}

async function approveDistrict(id) {
  try {
    await ApiClient.post(`/articles/${id}/approve-district`, { note: 'Approved for publication by District Manager.' });
    Toast.success('Published! +50 pts awarded', 'Article is now live on the public portal.');
    loadArticleDesk();
  } catch(err) { Toast.error('Failed', err.message); }
}

async function adminPublish(id) {
  try {
    await ApiClient.post(`/articles/${id}/admin-publish`, { note: 'Admin direct override publish.' });
    Toast.success('Published!', 'Article is now live.');
    loadArticleDesk();
  } catch(err) { Toast.error('Failed', err.message); }
}

function openRejectArticle(id) {
  State.pendingRejectArticleId = id;
  document.getElementById('rejectArticleNote').value = '';
  openModal('rejectArticleModal');
}

async function confirmRejectArticle() {
  const note = document.getElementById('rejectArticleNote').value.trim() || 'Rejected by editor.';
  try {
    await ApiClient.post(`/articles/${State.pendingRejectArticleId}/reject`, { note });
    Toast.warning('Article rejected', note);
    closeModal('rejectArticleModal');
    loadArticleDesk();
  } catch(err) { Toast.error('Failed', err.message); }
}

async function deleteArticle(id) {
  if (!confirm('Permanently delete this article?')) return;
  try {
    await ApiClient.delete(`/articles/${id}`);
    Toast.success('Deleted');
    loadArticleDesk();
  } catch(err) { Toast.error('Delete failed', err.message); }
}

/* Article Preview Modal */
async function openArticlePreview(id, articleData) {
  let art = articleData;
  if (!art) {
    art = (_allArticles.find(a => a.id === id) || _myArticlesAll.find(a => a.id === id));
  }
  if (!art) return;

  document.getElementById('articlePreviewTitle').textContent = art.title;
  document.getElementById('articlePreviewMeta').innerHTML = `
    <span class="badge status-${art.status}">${statusLabel(art.status)}</span>
    <span class="badge badge-gray">${escHtml(art.author_name || '—')}</span>
    <span class="badge badge-gray">📍 ${escHtml(art.location_name || '—')}</span>
    <span class="badge badge-gray">${fmtDate(art.created_at)}</span>
  `;
  document.getElementById('articlePreviewBody').innerHTML = art.content || '<em>No content available.</em>';

  // Action buttons for admin
  const actionsDiv = document.getElementById('articlePreviewActions');
  actionsDiv.innerHTML = '';
  if (State.user?.role === 'admin' && art.status !== 'published') {
    const pubBtn = document.createElement('button');
    pubBtn.className = 'btn btn-success';
    pubBtn.textContent = '🚀 Publish Now';
    pubBtn.onclick = () => { closeModal('articlePreviewModal'); adminPublish(art.id); };
    actionsDiv.appendChild(pubBtn);
  }

  openModal('articlePreviewModal');
}

/* ── APPLICATIONS PIPELINE MODULE ─────────────────────── */
async function loadApplications() {
  try {
    const apps = await ApiClient.get('/journalist-applications/queue');
    State.applications = apps || [];
    renderApplicationsPipeline();
  } catch(err) {
    Toast.error('Failed to load applications', err.message);
  }
}

function renderApplicationsPipeline() {
  const search = document.getElementById('appsSearch')?.value?.toLowerCase() || '';
  const apps = search
    ? State.applications.filter(a =>
        a.full_name?.toLowerCase().includes(search) ||
        a.email?.toLowerCase().includes(search) ||
        a.location_name?.toLowerCase().includes(search)
      )
    : State.applications;

  const stages = ['pending_thana', 'pending_district', 'pending_division', 'pending_admin', 'approved', 'rejected'];

  stages.forEach(stage => {
    const colApps = apps.filter(a => a.status === stage);
    const countEl = document.getElementById(`count-${stage === 'rejected' ? 'rejected-apps' : stage}`);
    const bodyEl = document.getElementById(`apps-${stage}`);

    if (countEl) countEl.textContent = colApps.length;
    if (!bodyEl) return;

    if (!colApps.length) {
      bodyEl.innerHTML = `<div class="empty-state" style="padding:1.5rem;"><div class="empty-state-icon" style="font-size:1.8rem;">📭</div><p style="font-size:0.8rem;">No applications</p></div>`;
      return;
    }

    bodyEl.innerHTML = colApps.map(app => renderAppCard(app, stage)).join('');
  });
}

function renderAppCard(app, stage) {
  const role = State.user?.role;
  const isAdmin = role === 'admin';
  const isThana = role === 'thana_manager';
  const isDistrict = role === 'district_manager';

  let actions = '';
  if (stage === 'pending_thana' && (isAdmin || isThana)) {
    actions += `<button class="btn btn-success btn-sm" onclick="advanceApp(${app.id},'thana')">✓ Approve Thana</button>`;
    actions += `<button class="btn btn-danger btn-sm" onclick="openRejectApp(${app.id},'${escHtml(app.full_name)}')">✗ Reject</button>`;
  }
  if (stage === 'pending_district' && (isAdmin || isDistrict)) {
    actions += `<button class="btn btn-success btn-sm" onclick="advanceApp(${app.id},'district')">✓ Approve District</button>`;
    actions += `<button class="btn btn-danger btn-sm" onclick="openRejectApp(${app.id},'${escHtml(app.full_name)}')">✗ Reject</button>`;
  }
  if (stage === 'pending_division' && isAdmin) {
    actions += `<button class="btn btn-success btn-sm" onclick="advanceApp(${app.id},'division')">✓ Approve Division</button>`;
    actions += `<button class="btn btn-danger btn-sm" onclick="openRejectApp(${app.id},'${escHtml(app.full_name)}')">✗ Reject</button>`;
  }
  if (stage === 'pending_admin' && isAdmin) {
    actions += `<button class="btn btn-primary btn-sm" onclick="advanceApp(${app.id},'admin')">🎉 Final Approve</button>`;
    actions += `<button class="btn btn-danger btn-sm" onclick="openRejectApp(${app.id},'${escHtml(app.full_name)}')">✗ Reject</button>`;
  }

  return `
    <div class="app-card" onclick="openAppDrawer(${app.id})">
      <div class="app-card-header">
        <div class="app-card-avatar" style="background:${avatarColor(app.full_name)};">${initials(app.full_name)}</div>
        <div>
          <div class="app-card-name">${escHtml(app.full_name)}</div>
          <div class="app-card-email">${escHtml(app.email)}</div>
        </div>
      </div>
      <div class="app-card-sample" title="${escHtml(app.sample_title)}">"${escHtml(app.sample_title)}"</div>
      <div class="app-card-meta">
        <span class="badge badge-gray" style="font-size:0.65rem;">📍 ${escHtml(app.location_name||'—')}</span>
        <span class="badge badge-gray" style="font-size:0.65rem;">📞 ${escHtml(app.phone||'—')}</span>
        <span class="badge badge-gray" style="font-size:0.65rem;">${relTime(app.created_at)}</span>
      </div>
      ${actions ? `<div class="app-card-actions" onclick="event.stopPropagation()">${actions}</div>` : ''}
    </div>
  `;
}

async function advanceApp(id, stage) {
  const endpoints = {
    thana: `/journalist-applications/${id}/approve-thana`,
    district: `/journalist-applications/${id}/approve-district`,
    division: `/journalist-applications/${id}/approve-division`,
    admin: `/journalist-applications/${id}/approve-admin`
  };
  const msgs = {
    thana: 'Thana approved — moved to District review.',
    district: 'District approved — moved to Division review.',
    division: 'Division approved — moved to Admin final review.',
    admin: '🎉 Journalist account created with 100 starting points!'
  };
  try {
    await ApiClient.post(endpoints[stage], {});
    Toast.success('Application advanced!', msgs[stage]);
    loadApplications();
  } catch(err) { Toast.error('Action failed', err.message); }
}

function openRejectApp(id, name) {
  State.pendingRejectAppId = id;
  document.getElementById('rejectAppName').textContent = name;
  document.getElementById('rejectReason').value = '';
  closeDrawer();
  openModal('rejectAppModal');
}

async function confirmRejectApp() {
  const reason = document.getElementById('rejectReason').value.trim();
  if (!reason) { Toast.warning('Please provide a rejection reason.'); return; }
  try {
    await ApiClient.post(`/journalist-applications/${State.pendingRejectAppId}/reject`, { note: reason });
    Toast.warning('Application rejected', reason);
    closeModal('rejectAppModal');
    loadApplications();
  } catch(err) { Toast.error('Failed', err.message); }
}

function openAppDrawer(id) {
  const app = State.applications.find(a => a.id === id);
  if (!app) return;
  const body = document.getElementById('appDrawerBody');
  body.innerHTML = `
    <div style="display:flex; align-items:center; gap:1rem; margin-bottom:1.5rem;">
      <div style="width:56px; height:56px; border-radius:50%; background:${avatarColor(app.full_name)}; display:grid; place-items:center; font-size:1.3rem; font-weight:800; color:#fff; flex-shrink:0;">${initials(app.full_name)}</div>
      <div>
        <div style="font-family:'Outfit',sans-serif; font-size:1.2rem; font-weight:800; color:var(--text-heading);">${escHtml(app.full_name)}</div>
        <span class="badge status-${app.status}" style="margin-top:0.3rem;">${statusLabel(app.status)}</span>
      </div>
    </div>
    <div style="display:grid; gap:1rem; margin-bottom:1.5rem;">
      <div>
        <div style="font-size:0.72rem; font-weight:700; text-transform:uppercase; color:var(--text-muted); margin-bottom:0.25rem;">Email</div>
        <div style="font-weight:600;">${escHtml(app.email)}</div>
      </div>
      <div>
        <div style="font-size:0.72rem; font-weight:700; text-transform:uppercase; color:var(--text-muted); margin-bottom:0.25rem;">Phone</div>
        <div style="font-weight:600;">${escHtml(app.phone)}</div>
      </div>
      <div>
        <div style="font-size:0.72rem; font-weight:700; text-transform:uppercase; color:var(--text-muted); margin-bottom:0.25rem;">Target Location</div>
        <div style="font-weight:600;">📍 ${escHtml(app.location_name||'—')}</div>
      </div>
      <div>
        <div style="font-size:0.72rem; font-weight:700; text-transform:uppercase; color:var(--text-muted); margin-bottom:0.25rem;">Applied</div>
        <div style="font-weight:600;">${fmtDate(app.created_at)}</div>
      </div>
    </div>
    <div style="margin-bottom:1.25rem;">
      <div style="font-size:0.72rem; font-weight:700; text-transform:uppercase; color:var(--text-muted); margin-bottom:0.5rem;">Sample Story Title</div>
      <div style="background:var(--bg-elevated); border:1px solid var(--border); border-radius:var(--r-md); padding:0.85rem; font-style:italic; color:var(--text-secondary);">"${escHtml(app.sample_title)}"</div>
    </div>
    <div style="margin-bottom:1.5rem;">
      <div style="font-size:0.72rem; font-weight:700; text-transform:uppercase; color:var(--text-muted); margin-bottom:0.5rem;">Experience & Bio</div>
      <div style="background:var(--bg-elevated); border:1px solid var(--border); border-radius:var(--r-md); padding:0.85rem; font-size:0.9rem; line-height:1.6; color:var(--text-secondary);">${escHtml(app.experience_bio)}</div>
    </div>
    ${app.rejection_reason ? `
    <div style="background:rgba(239,68,68,0.08); border:1px solid rgba(239,68,68,0.3); border-radius:var(--r-md); padding:0.85rem; margin-bottom:1rem;">
      <div style="font-size:0.72rem; font-weight:700; text-transform:uppercase; color:var(--red); margin-bottom:0.3rem;">Rejection Reason</div>
      <div style="font-size:0.875rem; color:var(--text-secondary);">${escHtml(app.rejection_reason)}</div>
    </div>
    ` : ''}
    <div style="display:flex; gap:0.75rem; flex-wrap:wrap; margin-top:1rem; padding-top:1rem; border-top:1px solid var(--border);">
      ${renderDrawerActions(app)}
    </div>
  `;
  document.getElementById('appDrawerBackdrop').classList.add('open');
  document.getElementById('appDrawer').classList.add('open');
}

function renderDrawerActions(app) {
  const role = State.user?.role;
  const isAdmin = role === 'admin';
  const stage = app.status;
  let html = '';
  if (stage === 'pending_thana' && (isAdmin || role === 'thana_manager')) {
    html += `<button class="btn btn-success" onclick="advanceApp(${app.id},'thana'); closeDrawer();">✓ Approve Thana</button>`;
    html += `<button class="btn btn-danger" onclick="openRejectApp(${app.id},'${escHtml(app.full_name)}')">✗ Reject</button>`;
  }
  if (stage === 'pending_district' && (isAdmin || role === 'district_manager')) {
    html += `<button class="btn btn-success" onclick="advanceApp(${app.id},'district'); closeDrawer();">✓ Approve District</button>`;
    html += `<button class="btn btn-danger" onclick="openRejectApp(${app.id},'${escHtml(app.full_name)}')">✗ Reject</button>`;
  }
  if (stage === 'pending_division' && isAdmin) {
    html += `<button class="btn btn-success" onclick="advanceApp(${app.id},'division'); closeDrawer();">✓ Approve Division</button>`;
    html += `<button class="btn btn-danger" onclick="openRejectApp(${app.id},'${escHtml(app.full_name)}')">✗ Reject</button>`;
  }
  if (stage === 'pending_admin' && isAdmin) {
    html += `<button class="btn btn-primary" onclick="advanceApp(${app.id},'admin'); closeDrawer();">🎉 Final Approve & Create Account</button>`;
    html += `<button class="btn btn-danger" onclick="openRejectApp(${app.id},'${escHtml(app.full_name)}')">✗ Reject</button>`;
  }
  return html || `<span style="color:var(--text-muted); font-size:0.85rem;">No actions available for your role.</span>`;
}

function closeDrawer() {
  document.getElementById('appDrawerBackdrop').classList.remove('open');
  document.getElementById('appDrawer').classList.remove('open');
}

/* ── USER MANAGEMENT MODULE ────────────────────────────── */
let _usersAll = [];
let _usersRoleFilter = 'all';

async function loadUsers() {
  try {
    const users = await ApiClient.get('/users');
    _usersAll = users || [];
    State.users = _usersAll;
    renderUsersTable();
  } catch(err) { Toast.error('Failed to load users', err.message); }
}

function filterUsers(role, btn) {
  _usersRoleFilter = role;
  document.querySelectorAll('#panel-users .filter-chip').forEach(b => b.classList.remove('active'));
  btn.classList.add('active');
  renderUsersTable();
}

function renderUsersTable() {
  const search = document.getElementById('usersSearch')?.value?.toLowerCase() || '';
  let users = _usersRoleFilter === 'all'
    ? _usersAll
    : _usersAll.filter(u => u.role === _usersRoleFilter);

  if (search) {
    users = users.filter(u =>
      u.name?.toLowerCase().includes(search) ||
      u.email?.toLowerCase().includes(search)
    );
  }

  const tbody = document.getElementById('usersTableBody');
  if (!users.length) {
    tbody.innerHTML = `<tr><td colspan="7" style="text-align:center;padding:3rem;color:var(--text-muted);">No users found</td></tr>`;
    return;
  }

  tbody.innerHTML = users.map(u => `
    <tr>
      <td>
        <div class="table-cell-user">
          <div class="table-avatar" style="background:${avatarColor(u.name)};">${initials(u.name)}</div>
          <div class="table-cell-user-info">
            <div class="table-cell-user-name">${escHtml(u.name)}</div>
            <div class="table-cell-user-sub">${escHtml(u.email)}</div>
          </div>
        </div>
      </td>
      <td>
        <select class="${roleBadgeClass(u.role)}" onchange="updateUserRole(${u.id}, this.value, this)" style="border:none; background:transparent; font-size:0.7rem; font-weight:700; text-transform:uppercase; cursor:pointer; outline:none;">
          <option value="journalist" ${u.role==='journalist'?'selected':''}>JOURNALIST</option>
          <option value="thana_manager" ${u.role==='thana_manager'?'selected':''}>THANA MGR</option>
          <option value="district_manager" ${u.role==='district_manager'?'selected':''}>DISTRICT MGR</option>
          <option value="admin" ${u.role==='admin'?'selected':''}>ADMIN</option>
          <option value="reader" ${u.role==='reader'?'selected':''}>READER</option>
        </select>
      </td>
      <td><span class="badge badge-gray">📍 ${escHtml(u.location_id ? 'Assigned' : 'None')}</span></td>
      <td>
        <span style="font-family:'Outfit',sans-serif; font-weight:800; font-size:1rem; color:var(--green);">+${u.total_points}</span>
      </td>
      <td>
        <select class="badge ${u.status==='active'?'badge-green':u.status==='suspended'?'badge-amber':'badge-red'}" onchange="updateUserStatus(${u.id}, this.value, this)" style="border:none; background:transparent; font-size:0.7rem; font-weight:700; text-transform:uppercase; cursor:pointer; outline:none;">
          <option value="active" ${u.status==='active'?'selected':''}>ACTIVE</option>
          <option value="suspended" ${u.status==='suspended'?'selected':''}>SUSPENDED</option>
          <option value="banned" ${u.status==='banned'?'selected':''}>BANNED</option>
        </select>
      </td>
      <td style="font-size:0.78rem; color:var(--text-muted); font-family:'JetBrains Mono',monospace;">${fmtDate(u.created_at)}</td>
      <td>
        <button class="btn btn-danger btn-sm btn-icon" onclick="deleteUser(${u.id})" title="Delete user">🗑</button>
      </td>
    </tr>
  `).join('');
}

async function updateUserRole(id, newRole, sel) {
  try {
    await ApiClient.post('/users/role', { user_id: id, role: newRole });
    Toast.success('Role updated', `User role set to ${newRole.replace(/_/g,' ')}.`);
    // Update badge class
    sel.className = roleBadgeClass(newRole);
    loadUsers();
  } catch(err) {
    Toast.error('Failed to update role', err.message);
    loadUsers();
  }
}

async function updateUserStatus(id, newStatus, sel) {
  try {
    await ApiClient.post('/users/status', { user_id: id, status: newStatus });
    const colors = { active: 'badge-green', suspended: 'badge-amber', banned: 'badge-red' };
    sel.className = `badge ${colors[newStatus] || 'badge-gray'}`;
    Toast.success('Status updated', `Account set to ${newStatus}.`);
  } catch(err) {
    Toast.error('Failed to update status', err.message);
  }
}

async function deleteUser(id) {
  if (!confirm('Permanently delete this user account?')) return;
  try {
    await ApiClient.delete(`/users/${id}`);
    Toast.success('User deleted');
    loadUsers();
  } catch(err) { Toast.error('Delete failed', err.message); }
}

function openAddUserDrawer() {
  populateLocationSelects();
  document.getElementById('userDrawerBackdrop').classList.add('open');
  document.getElementById('userDrawer').classList.add('open');
}

function closeUserDrawer() {
  document.getElementById('userDrawerBackdrop').classList.remove('open');
  document.getElementById('userDrawer').classList.remove('open');
}

async function submitAddUser(e) {
  e.preventDefault();
  const locVal = document.getElementById('newUserLocation').value;
  try {
    await ApiClient.post('/users', {
      name:        document.getElementById('newUserName').value.trim(),
      email:       document.getElementById('newUserEmail').value.trim(),
      password:    document.getElementById('newUserPassword').value,
      role:        document.getElementById('newUserRole').value,
      location_id: locVal ? parseInt(locVal) : null
    });
    Toast.success('User created!', 'New account provisioned.');
    closeUserDrawer();
    document.getElementById('addUserForm').reset();
    loadUsers();
  } catch(err) { Toast.error('Create failed', err.message); }
}

/* ── TAXONOMY MODULE ───────────────────────────────────── */
async function loadTaxonomy() {
  const [cats, locs] = await Promise.allSettled([
    ApiClient.get('/categories'),
    ApiClient.get('/locations')
  ]);
  if (cats.status === 'fulfilled') {
    State.categories = cats.value || [];
    renderCategoriesTable();
    populateCategorySelects();
  }
  if (locs.status === 'fulfilled') {
    State.locations = locs.value || [];
    renderLocationsTable();
    populateLocationSelects();
  }
}

function renderCategoriesTable() {
  const tbody = document.getElementById('categoriesBody');
  if (!State.categories.length) {
    tbody.innerHTML = `<tr><td colspan="5" style="text-align:center;padding:2rem;color:var(--text-muted);">No categories yet</td></tr>`;
    return;
  }
  tbody.innerHTML = State.categories.map(c => `
    <tr>
      <td style="font-size:1.4rem; text-align:center;">${c.icon || '📰'}</td>
      <td style="font-weight:700; color:var(--text-heading);">${escHtml(c.name)}</td>
      <td><span class="badge badge-gray" style="font-family:'JetBrains Mono',monospace;">${escHtml(c.slug)}</span></td>
      <td style="color:var(--text-muted); font-size:0.85rem; max-width:200px;">${escHtml(c.description||'—')}</td>
      <td>
        <button class="btn btn-danger btn-sm btn-icon" onclick="deleteCategory(${c.id})" title="Delete">🗑</button>
      </td>
    </tr>
  `).join('');
}

function renderLocationsTable() {
  const tbody = document.getElementById('locationsBody');
  if (!State.locations.length) {
    tbody.innerHTML = `<tr><td colspan="3" style="text-align:center;padding:2rem;color:var(--text-muted);">No locations yet</td></tr>`;
    return;
  }

  const locById = Object.fromEntries(State.locations.map(l => [l.id, l]));
  const levelIcon = { division: '🌐', district: '🏙️', thana: '🏘️' };
  const levelColor = { division: 'badge-purple', district: 'badge-blue', thana: 'badge-amber' };
  const indent = { division: '0', district: '1rem', thana: '2rem' };

  tbody.innerHTML = State.locations.map(l => `
    <tr>
      <td style="padding-left: calc(1.25rem + ${indent[l.type] || '0'});">
        ${levelIcon[l.type] || '📍'} <strong>${escHtml(l.name)}</strong>
      </td>
      <td><span class="badge ${levelColor[l.type] || 'badge-gray'}">${l.type}</span></td>
      <td style="color:var(--text-muted); font-size:0.85rem;">${l.parent_id ? escHtml(locById[l.parent_id]?.name || `#${l.parent_id}`) : '—'}</td>
    </tr>
  `).join('');
}

function openCategoryModal() { openModal('categoryModal'); }
function openLocationModal()  { populateLocationSelects(); openModal('locationModal'); }

async function submitCategory(e) {
  e.preventDefault();
  try {
    await ApiClient.post('/categories', {
      name: document.getElementById('catName').value.trim(),
      slug: document.getElementById('catSlug').value.trim(),
      icon: document.getElementById('catIcon').value.trim() || '📰',
      description: document.getElementById('catDesc').value.trim()
    });
    Toast.success('Category created!');
    closeModal('categoryModal');
    document.getElementById('categoryForm').reset();
    loadTaxonomy();
  } catch(err) { Toast.error('Failed', err.message); }
}

async function submitLocation(e) {
  e.preventDefault();
  const parentVal = document.getElementById('locParent').value;
  try {
    await ApiClient.post('/locations', {
      name: document.getElementById('locName').value.trim(),
      type: document.getElementById('locType').value,
      parent_id: parentVal ? parseInt(parentVal) : null
    });
    Toast.success('Location created!');
    closeModal('locationModal');
    document.getElementById('locationForm').reset();
    loadTaxonomy();
  } catch(err) { Toast.error('Failed', err.message); }
}

async function deleteCategory(id) {
  if (!confirm('Delete this category?')) return;
  try {
    await ApiClient.delete(`/categories/${id}`);
    Toast.success('Category deleted');
    loadTaxonomy();
  } catch(err) { Toast.error('Delete failed', err.message); }
}

/* ── LEADERBOARD MODULE ────────────────────────────────── */
async function loadLeaderboard() {
  try {
    const data = await ApiClient.get('/leaderboard');
    State.leaderboard = data || [];
    renderLeaderboardTable();
    renderPodium();
  } catch(err) { Toast.error('Failed to load leaderboard', err.message); }
}

function renderLeaderboardTable() {
  const tbody = document.getElementById('leaderboardTableBody');
  if (!State.leaderboard.length) {
    tbody.innerHTML = `<tr><td colspan="5" style="text-align:center;padding:3rem;color:var(--text-muted);">No entries yet</td></tr>`;
    return;
  }
  const max = State.leaderboard[0]?.total_points || 1;
  const medals = ['🥇','🥈','🥉'];

  tbody.innerHTML = State.leaderboard.map((e, i) => `
    <tr>
      <td>
        <span style="font-family:'Outfit',sans-serif; font-weight:800; font-size:${i<3?'1.2rem':'1rem'}; color:${i<3?'var(--amber)':'var(--text-muted)'};">
          ${medals[i] || `#${e.rank}`}
        </span>
      </td>
      <td>
        <div class="table-cell-user">
          <div class="table-avatar" style="background:${avatarColor(e.name)};">${initials(e.name)}</div>
          <span style="font-weight:700;">${escHtml(e.name)}</span>
        </div>
      </td>
      <td><span class="badge badge-gray">📍 ${escHtml(e.location_name||'—')}</span></td>
      <td>
        <span style="font-family:'Outfit',sans-serif; font-weight:800; font-size:1.1rem; color:var(--green);">+${e.total_points}</span>
      </td>
      <td style="min-width:140px;">
        <div class="leaderboard-bar-wrap">
          <div class="leaderboard-bar" style="width:${Math.round((e.total_points/max)*100)}%;"></div>
        </div>
      </td>
    </tr>
  `).join('');
}

function renderPodium() {
  const el = document.getElementById('leaderboardPodium');
  const top = State.leaderboard.slice(0, 3);
  if (!top.length) { el.innerHTML = `<div class="empty-state" style="padding:2rem;"><h3>No data</h3></div>`; return; }
  const medals = ['🥇','🥈','🥉'];
  const gradients = [
    'linear-gradient(135deg,#F59E0B,#F97316)',
    'linear-gradient(135deg,#94A3B8,#64748B)',
    'linear-gradient(135deg,#CD7C33,#A0522D)'
  ];
  el.innerHTML = top.map((e, i) => `
    <div class="leaderboard-item" style="padding:1rem; border-bottom: 1px solid var(--border);">
      <span style="font-size:1.6rem;">${medals[i]}</span>
      <div class="leaderboard-avatar" style="background:${gradients[i]}; width:44px; height:44px; font-size:1.1rem;">
        ${initials(e.name)}
      </div>
      <div class="leaderboard-info">
        <div class="leaderboard-name">${escHtml(e.name)}</div>
        <div class="leaderboard-loc">📍 ${escHtml(e.location_name||'—')}</div>
      </div>
      <div class="leaderboard-points">+${e.total_points}</div>
    </div>
  `).join('');
}

/* ── PROFILE MODULE ────────────────────────────────────── */
async function loadProfile() {
  try {
    const [profile, arts, ledger] = await Promise.allSettled([
      ApiClient.get('/user/profile'),
      ApiClient.get('/user/articles'),
      ApiClient.get('/user/ledger')
    ]);

    const user = profile.status === 'fulfilled' ? profile.value : State.user;
    const artsList = arts.status === 'fulfilled' ? (arts.value || []) : [];
    const ledgerList = ledger.status === 'fulfilled' ? (ledger.value || []) : [];

    // Hero
    document.getElementById('profileAvatarLg').textContent = initials(user.name);
    document.getElementById('profileAvatarLg').style.background = avatarColor(user.name);
    document.getElementById('profileName').textContent = user.name;
    document.getElementById('profileEmail').textContent = user.email;
    document.getElementById('profilePoints').textContent = `+${user.total_points || 0}`;
    document.getElementById('profileRoleBadge').className = `badge ${roleBadgeClass(user.role).split(' ')[1] || 'badge-blue'}`;
    document.getElementById('profileRoleBadge').textContent = user.role?.replace(/_/g,' ') || '—';

    // Stats
    const published = artsList.filter(a => a.status === 'published').length;
    const pending   = artsList.filter(a => a.status?.startsWith('pending')).length;
    const rejected  = artsList.filter(a => a.status === 'rejected').length;
    animateCounter(document.getElementById('profTotalArts'), artsList.length);
    animateCounter(document.getElementById('profPublished'), published);
    animateCounter(document.getElementById('profPending'),   pending);
    animateCounter(document.getElementById('profRejected'),  rejected);

    // Ledger
    const ledgerEl = document.getElementById('profileLedger');
    if (!ledgerList.length) {
      ledgerEl.innerHTML = `<div class="empty-state"><div class="empty-state-icon">🌟</div><h3>No transactions yet</h3></div>`;
    } else {
      ledgerEl.innerHTML = ledgerList.map(l => `
        <div class="ledger-item">
          <div class="ledger-points ${l.points < 0 ? 'negative' : ''}">
            ${l.points > 0 ? '+' : ''}${l.points}
          </div>
          <div class="ledger-reason">${escHtml(l.reason)}</div>
          <div class="ledger-date">${fmtDate(l.created_at)}</div>
        </div>
      `).join('');
    }
  } catch(err) {
    Toast.error('Failed to load profile', err.message);
  }
}

/* ── ADMIN ACTIONS ─────────────────────────────────────── */
async function flushCache() {
  if (!confirm('Flush all Redis caches? This will cause cache misses until articles are re-requested.')) return;
  try {
    await ApiClient.post('/admin/flush-cache', {});
    Toast.success('Cache flushed!', 'All Redis caches have been cleared.');
  } catch(err) { Toast.error('Flush failed', err.message); }
}

/* ── INIT ──────────────────────────────────────────────── */
function init() {
  loadTheme();

  // Try restore session
  const savedToken = localStorage.getItem('jb-token');
  const savedUser  = localStorage.getItem('jb-user');
  if (savedToken && savedUser) {
    try {
      State.token = savedToken;
      State.user  = JSON.parse(savedUser);
      onLoginSuccess();
      return;
    } catch(_) {
      localStorage.removeItem('jb-token');
      localStorage.removeItem('jb-user');
    }
  }

  // Show login screen
  document.getElementById('loginScreen').classList.remove('hidden');
  document.getElementById('appShell').classList.add('hidden');

  // Responsive sidebar
  window.addEventListener('resize', () => {
    const mobileBtn = document.getElementById('mobileMenuBtn');
    if (mobileBtn) mobileBtn.style.display = window.innerWidth <= 1024 ? 'block' : 'none';
  });
}

// Category slug auto-fill
document.getElementById('catName')?.addEventListener('input', (e) => {
  const slugEl = document.getElementById('catSlug');
  if (slugEl && !slugEl.dataset.manual) {
    slugEl.value = e.target.value.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');
  }
});
document.getElementById('catSlug')?.addEventListener('input', (e) => {
  e.target.dataset.manual = 'true';
});

// Start app
init();
