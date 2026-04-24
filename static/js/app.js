// ─── Scroll-reveal ────────────────────────────────────────────────────────────
const revealObserver = new IntersectionObserver(
  (entries) => entries.forEach(e => e.isIntersecting && e.target.classList.add('visible')),
  { threshold: 0.06, rootMargin: '0px 0px -30px 0px' }
);

document.querySelectorAll(
  '.timeline-item, .skill-category, .project-row, .edu-item, .cert-card'
).forEach(el => {
  el.classList.add('reveal');
  revealObserver.observe(el);
});

// ─── Skills: show top 3 per category ─────────────────────────────────────────
const SKILLS_VISIBLE = 3;

document.querySelectorAll('.skill-category').forEach(category => {
  const rows = category.querySelectorAll('.skill-row');
  if (rows.length <= SKILLS_VISIBLE) return;

  rows.forEach((row, i) => { if (i >= SKILLS_VISIBLE) row.classList.add('skill-hidden'); });

  const hidden = rows.length - SKILLS_VISIBLE;
  const btn = document.createElement('button');
  btn.className = 'skill-toggle';
  btn.textContent = `+ ${hidden} more`;

  let open = false;
  btn.addEventListener('click', () => {
    open = !open;
    rows.forEach((row, i) => { if (i >= SKILLS_VISIBLE) row.classList.toggle('skill-hidden', !open); });
    btn.textContent = open ? 'Show less' : `+ ${hidden} more`;
  });

  category.appendChild(btn);
});

// ─── Certificates: show first 6, toggle the rest ──────────────────────────────
const CERTS_VISIBLE = 6;
const certsGrid   = document.getElementById('certs-grid');
const certsToggle = document.getElementById('certs-toggle');

if (certsGrid && certsToggle) {
  const cards = certsGrid.querySelectorAll('.cert-card');
  if (cards.length > CERTS_VISIBLE) {
    cards.forEach((card, i) => { if (i >= CERTS_VISIBLE) card.classList.add('cert-hidden'); });
    const hidden = cards.length - CERTS_VISIBLE;
    certsToggle.textContent = `+ ${hidden} more`;
    certsToggle.style.display = 'block';

    let open = false;
    certsToggle.addEventListener('click', () => {
      open = !open;
      cards.forEach((card, i) => { if (i >= CERTS_VISIBLE) card.classList.toggle('cert-hidden', !open); });
      certsToggle.textContent = open ? 'Show less' : `+ ${hidden} more`;
    });
  }
}

// ─── Tech filter ──────────────────────────────────────────────────────────────
const filterChipsEl = document.getElementById('filter-chips');
const filterClearEl = document.getElementById('filter-clear');
const expEmptyEl    = document.getElementById('exp-empty');
const projEmptyEl   = document.getElementById('proj-empty');

// All filterable items (experience + projects only)
const filterables = [...document.querySelectorAll('[data-tags]')];

// Count tag frequency across all filterable items
const tagCount = {};
filterables.forEach(el => {
  el.dataset.tags.split(' ').filter(Boolean).forEach(tag => {
    tagCount[tag] = (tagCount[tag] || 0) + 1;
  });
});

// Show top 18 tags sorted by frequency
const TOP = 18;
const topTags = Object.entries(tagCount)
  .sort((a, b) => b[1] - a[1])
  .slice(0, TOP)
  .map(([tag]) => tag);

// Build chip buttons
topTags.forEach(tag => {
  const btn = document.createElement('button');
  btn.className = 'filter-chip';
  btn.dataset.tag = tag;
  btn.textContent = tag;
  filterChipsEl.appendChild(btn);
});

// Filter state
const activeTags = new Set();

function applyFilters() {
  const hasFilters = activeTags.size > 0;
  filterClearEl.style.display = hasFilters ? 'inline-block' : 'none';

  filterables.forEach(el => {
    if (!hasFilters) {
      el.classList.remove('filtered-out');
      return;
    }
    const elTags = new Set(el.dataset.tags.split(' ').filter(Boolean));
    const matches = [...activeTags].some(t => elTags.has(t)); // OR logic
    el.classList.toggle('filtered-out', !matches);
  });

  // Empty state per section
  const expItems  = document.querySelectorAll('#experience [data-tags]');
  const projItems = document.querySelectorAll('#projects [data-tags]');

  const expAllHidden  = [...expItems].every(el => el.classList.contains('filtered-out'));
  const projAllHidden = [...projItems].every(el => el.classList.contains('filtered-out'));

  if (expEmptyEl)  expEmptyEl.classList.toggle('visible',  hasFilters && expAllHidden);
  if (projEmptyEl) projEmptyEl.classList.toggle('visible', hasFilters && projAllHidden);
}

// Chip click — toggle active tag
filterChipsEl.addEventListener('click', e => {
  const btn = e.target.closest('.filter-chip');
  if (!btn) return;

  const tag = btn.dataset.tag;
  if (activeTags.has(tag)) {
    activeTags.delete(tag);
    btn.classList.remove('active');
  } else {
    activeTags.add(tag);
    btn.classList.add('active');
  }

  applyFilters();
});

// Clear all filters
filterClearEl.addEventListener('click', () => {
  activeTags.clear();
  filterChipsEl.querySelectorAll('.filter-chip').forEach(b => b.classList.remove('active'));
  applyFilters();
});
