// Search
const searchInput = document.getElementById('searchInput');
if (searchInput) {
  searchInput.addEventListener('input', function () {
    const q = this.value.toLowerCase();
    document.querySelectorAll('.manga-card').forEach(card => {
      const title = card.querySelector('.manga-title')?.textContent.toLowerCase() || '';
      const author = card.querySelector('.manga-author')?.textContent.toLowerCase() || '';
      card.classList.toggle('hidden', q.length > 0 && !title.includes(q) && !author.includes(q));
    });
  });
}
