import { setMode, mode as watchedMode } from 'mode-watcher';

export type PublicThemeMode = 'dark' | 'light';

const PUBLIC_THEME_KEY = 'kazi-public-theme-v1';

class PublicThemeStore {
	mode = $state<PublicThemeMode>('dark');
	initialized = $state(false);

	get isDark(): boolean {
		return this.mode === 'dark';
	}

	get isLight(): boolean {
		return this.mode === 'light';
	}

	init() {
		if (typeof window === 'undefined') return;
		try {
			const saved = localStorage.getItem(PUBLIC_THEME_KEY);
			if (saved === 'light' || saved === 'dark') {
				this.mode = saved;
			} else {
				this.mode = 'dark';
				localStorage.setItem(PUBLIC_THEME_KEY, 'dark');
			}
		} catch {
			this.mode = 'dark';
		}
		this.initialized = true;
	}

	set(next: PublicThemeMode) {
		this.mode = next;
		if (typeof window !== 'undefined') {
			try {
				localStorage.setItem(PUBLIC_THEME_KEY, next);
			} catch {
				// ignore storage errors
			}
		}
		this.applyToDocument(false);
	}

	toggle(): PublicThemeMode {
		const next: PublicThemeMode = this.mode === 'dark' ? 'light' : 'dark';
		this.set(next);
		return next;
	}

	applyToDocument(isStandalonePortal: boolean) {
		if (typeof document === 'undefined') return;
		const root = document.documentElement;

		if (isStandalonePortal) {
			root.removeAttribute('data-public-theme');
			root.setAttribute('data-portal', 'true');
			root.setAttribute('data-theme', 'light');
			// Admin, Merchant & Rider portals use a unified crisp light surface with soft borders
			root.classList.remove('dark');
			if (watchedMode.current !== 'light') setMode('light');
			try {
				localStorage.setItem('mode-watcher-mode', 'light');
			} catch {}
			return;
		}

		root.removeAttribute('data-portal');
		if (this.mode === 'dark') {
			root.setAttribute('data-public-theme', 'obsidian');
			root.setAttribute('data-theme', 'dark');
			root.classList.add('dark');
			if (watchedMode.current !== 'dark') setMode('dark');
		} else {
			root.setAttribute('data-public-theme', 'light');
			root.setAttribute('data-theme', 'light');
			root.classList.remove('dark');
			if (watchedMode.current !== 'light') setMode('light');
		}
	}
}

export const publicTheme = new PublicThemeStore();
