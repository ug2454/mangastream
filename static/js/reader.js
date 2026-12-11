// Page indicator — update as user scrolls
const pages = document.querySelectorAll('.reader-page');
const indicator = document.getElementById('pageIndicator');
const total = pages.length;

if (pages.length && indicator) {
  const observer = new IntersectionObserver(entries => {
    entries.forEach(entry => {
      if (entry.isIntersecting) {
        const idx = parseInt(entry.target.id.replace('page-', ''), 10) + 1;
        indicator.textContent = `${idx} / ${total}`;
      }
    });
  }, { threshold: 0.5 });

  pages.forEach(p => observer.observe(p));
}

// Click right side of image to go forward, left to go back
document.querySelectorAll('.page-img').forEach((img, i) => {
  img.addEventListener('click', e => {
    const rect = img.getBoundingClientRect();
    const x = e.clientX - rect.left;
    if (x > rect.width / 2) {
      // next page
      const next = document.getElementById(`page-${i + 1}`);
      if (next) next.scrollIntoView({ behavior: 'smooth', block: 'start' });
    } else {
      // prev page
      const prev = document.getElementById(`page-${i - 1}`);
      if (prev) prev.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
  });
});

// Keyboard navigation
document.addEventListener('keydown', e => {
  const current = [...pages].findIndex(p => {
    const r = p.getBoundingClientRect();
    return r.top >= 0 && r.top < window.innerHeight * 0.5;
  });
  if (e.key === 'ArrowDown' || e.key === 'ArrowRight') {
    const next = document.getElementById(`page-${current + 1}`);
    if (next) next.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }
  if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') {
    const prev = document.getElementById(`page-${current - 1}`);
    if (prev) prev.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }
});
