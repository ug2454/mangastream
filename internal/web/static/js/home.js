// Genre filter
document.querySelectorAll('.filter-btn').forEach(btn => {
  btn.addEventListener('click', function () {
    document.querySelectorAll('.filter-btn').forEach(b => b.classList.remove('active'));
    this.classList.add('active');
    const filter = this.dataset.filter;
    document.querySelectorAll('.manga-card').forEach(card => {
      if (filter === 'all') {
        card.classList.remove('hidden');
      } else {
        const genres = card.dataset.genres || '';
        card.classList.toggle('hidden', !genres.includes(filter));
      }
    });
  });
});
