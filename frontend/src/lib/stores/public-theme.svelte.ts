import { setMode, mode as watchedMode } from 'mode-watcher';
import { untrack } from 'svelte';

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

		untrack(() => {
			if (isStandalonePortal) {
				if (root.hasAttribute('data-public-theme')) root.removeAttribute('data-public-theme');
				if (root.getAttribute('data-portal') !== 'true') root.setAttribute('data-portal', 'true');
				if (root.getAttribute('data-theme') !== 'light') root.setAttribute('data-theme', 'light');
				if (root.classList.contains('dark')) root.classList.remove('dark');
				try {
					if (watchedMode.current !== 'light') setMode('light');
					if (localStorage.getItem('mode-watcher-mode') !== 'light') {
						localStorage.setItem('mode-watcher-mode', 'light');
					}
				} catch {}
				return;
			}

			if (root.hasAttribute('data-portal')) root.removeAttribute('data-portal');
			if (this.mode === 'dark') {
				if (root.getAttribute('data-public-theme') !== 'obsidian') root.setAttribute('data-public-theme', 'obsidian');
				if (root.getAttribute('data-theme') !== 'dark') root.setAttribute('data-theme', 'dark');
				if (!root.classList.contains('dark')) root.classList.add('dark');
				try {
					if (watchedMode.current !== 'dark') setMode('dark');
				} catch {}
			} else {
				if (root.getAttribute('data-public-theme') !== 'light') root.setAttribute('data-public-theme', 'light');
				if (root.getAttribute('data-theme') !== 'light') root.setAttribute('data-theme', 'light');
				if (root.classList.contains('dark')) root.classList.remove('dark');
				try {
					if (watchedMode.current !== 'light') setMode('light');
				} catch {}
			}
		});
	}
}

export const publicTheme = new PublicThemeStore();

