import { setMode, mode as watchedMode } from 'mode-watcher';
import { untrack } from 'svelte';
import { portalTheme } from './portal-theme.svelte';

/**
 * Customer-site theming. One registry drives the switcher UI, the saved-value validation and the
 * attributes written to <html> - to add a theme add one entry here and its CSS block, nothing else.
 *
 * `attr` is the value of html[data-public-theme]; `scheme` drives color-scheme / data-theme and the
 * `dark` class (Tailwind `dark:` variants + shadcn tokens). Aurora is a light-scheme theme: it
 * reuses the Light theme's brand remap and layers frosted glass on top (see portal-aurora.css).
 */
export const PUBLIC_THEMES = [
	{ id: 'light', label: 'Light', attr: 'light', scheme: 'light' },
	{ id: 'dark', label: 'Dark', attr: 'obsidian', scheme: 'dark' },
	{ id: 'glass', label: 'Glass', attr: 'glass', scheme: 'dark' },
	{ id: 'aurora', label: 'Aurora', attr: 'aurora', scheme: 'light' }
] as const;

export type PublicThemeMode = (typeof PUBLIC_THEMES)[number]['id'];
export type PublicThemeDef = (typeof PUBLIC_THEMES)[number];

const PUBLIC_THEME_KEY = 'kazi-public-theme-v2';
const DEFAULT_PUBLIC_THEME: PublicThemeMode = 'light';

export function isPublicThemeId(value: unknown): value is PublicThemeMode {
	return PUBLIC_THEMES.some((t) => t.id === value);
}

const def = (id: PublicThemeMode): PublicThemeDef => PUBLIC_THEMES.find((t) => t.id === id) ?? PUBLIC_THEMES[0];

function setAttr(el: HTMLElement, name: string, value: string) {
	if (el.getAttribute(name) !== value) el.setAttribute(name, value);
}

class PublicThemeStore {
	mode = $state<PublicThemeMode>(DEFAULT_PUBLIC_THEME);
	initialized = $state(false);

	get def(): PublicThemeDef {
		return def(this.mode);
	}

	get isDark(): boolean {
		return this.mode === 'dark';
	}

	get isLight(): boolean {
		return this.mode === 'light';
	}

	get isGlass(): boolean {
		return this.mode === 'glass';
	}

	get isAurora(): boolean {
		return this.mode === 'aurora';
	}

	/** Themes that mount the backdrop scene (Dark and Light are flat and pay nothing). */
	get hasScene(): boolean {
		return this.mode === 'glass' || this.mode === 'aurora';
	}

	init() {
		if (typeof window === 'undefined') return;
		try {
			const saved = localStorage.getItem(PUBLIC_THEME_KEY);
			if (isPublicThemeId(saved)) {
				this.mode = saved;
			} else {
				this.mode = DEFAULT_PUBLIC_THEME;
				localStorage.setItem(PUBLIC_THEME_KEY, DEFAULT_PUBLIC_THEME);
			}
		} catch {
			this.mode = DEFAULT_PUBLIC_THEME;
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
		const ids = PUBLIC_THEMES.map((t) => t.id);
		const next = ids[(ids.indexOf(this.mode) + 1) % ids.length];
		this.set(next);
		return next;
	}

	applyToDocument(isStandalonePortal: boolean) {
		if (typeof document === 'undefined') return;
		const root = document.documentElement;

		untrack(() => {
			if (isStandalonePortal) {
				// Portals have their own theme; never force the public one onto them.
				portalTheme.apply();
				return;
			}

			portalTheme.release();
			const d = this.def;
			const isDark = d.scheme === 'dark';
			setAttr(root, 'data-public-theme', d.attr);
			setAttr(root, 'data-theme', d.scheme);
			root.classList.toggle('dark', isDark);
			try {
				const want = isDark ? 'dark' : 'light';
				setMode(want);
				// Re-assert class after mode-watcher sync so dark/light never desyncs
				root.classList.toggle('dark', isDark);
			} catch {}
		});
	}
}

export const publicTheme = new PublicThemeStore();
