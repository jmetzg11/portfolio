(function () {
	for (const card of document.querySelectorAll('details.feed')) {
		card.addEventListener('toggle', () => {
			if (card.open && !card.dataset.loaded) {
				card.dataset.loaded = 'true';
				load(card, 0);
			}
		});
	}

	document.addEventListener('click', (e) => {
		const button = e.target.closest('button.more');
		if (!button) return;
		button.disabled = true;
		load(button.closest('details.feed'), button.dataset.cursor, button);
	});

	async function load(card, cursor, button) {
		const list = card.querySelector('.items');
		try {
			const res = await fetch(`/news/${card.dataset.id}?cursor=${cursor}`);
			if (!res.ok) throw new Error(res.status);
			const html = await res.text();
			if (button) {
				button.closest('li').remove();
			} else {
				list.innerHTML = '';
			}
			list.insertAdjacentHTML('beforeend', html);
		} catch {
			if (button) {
				button.disabled = false;
				button.textContent = 'Retry';
				return;
			}
			// Cleared so closing and reopening the card tries again.
			delete card.dataset.loaded;
			list.innerHTML = '<li class="status">Couldn’t load this feed.</li>';
		}
	}
})();
