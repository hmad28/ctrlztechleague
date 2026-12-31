const browser = typeof window !== 'undefined';

export type Theme = 'light' | 'dark';

const STORAGE_KEY = 'takarin_theme';

let current = $state<Theme>('light');
let initialized = false;

function applyTheme(next: Theme): void {
	if (!browser) return;
	const root = document.documentElement;
	root.classList.toggle('dark', next === 'dark');
	root.dataset.theme = next;
	const meta = document.querySelector('meta[name="theme-color"]');
	if (meta) {
		meta.setAttribute('content', next === 'dark' ? '#0B1220' : '#2563EB');
	}
}

export const theme = {
	get mode(): Theme {
		return current;
	},
	set mode(next: Theme) {
		setTheme(next);
	}
};

export function initTheme(): void {
	if (!browser || initialized) return;
	initialized = true;

	const saved = localStorage.getItem(STORAGE_KEY);
	current = saved === 'dark' ? 'dark' : 'light';
	applyTheme(current);
}

export function setTheme(next: Theme): void {
	current = next;
	if (browser) {
		localStorage.setItem(STORAGE_KEY, next);
		applyTheme(next);
	}
}

export function toggleTheme(): void {
	setTheme(current === 'dark' ? 'light' : 'dark');
}
