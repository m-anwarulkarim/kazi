import { setMode, mode as watchedMode } from 'mode-watcher';
import { untrack } from 'svelte';

/**
 * Portal theming (Admin / Merchant / Rider).
 *
 * One registry drives everything: the switcher UI, the localStorage validation and the
 * attributes written to <html>. To add a theme (e.g. a solid "dark"), add one entry here and
 * one `html[data-portal-theme='<id>']` token block in routes/layout.css - nothing else changes.
 *
 * The public site has its own, separate store (public-theme.svelte.ts) and its own storage key,
 * so changing a portal theme never touches the customer-facing theme and vice versa.
 */
export interface PortalThemeDef {
	id: string;
	label: string;
	/** Drives `color-scheme` / `data-theme` so native controls and scrollbars match. */
	scheme: 'light' | 'dark';
	/**
	 * Whether Tailwind's `dark:` variants should be active. Glass is a token remap on top of the
	 * light markup, so it stays false; a future solid-dark theme would set this to true.
	 */
	darkClass: boolean;
}

export const PORTAL_THEMES = [
	{ id: 'light', label: 'Light', scheme: 'light', darkClass: false },
	{ id: 'glass', label: 'Glass', scheme: 'dark', darkClass: false },
	{ id: 'aurora', label: 'Aurora', scheme: 'light', darkClass: false }
] as const satisfies readonly PortalThemeDef[];

export type PortalThemeId = (typeof PORTAL_THEMES)[number]['id'];

export const PORTAL_THEME_KEY = 'kazi-portal-theme-v1';
export const DEFAULT_PORTAL_THEME: PortalThemeId = 'light';

const byId = new Map<string, PortalThemeDef>(PORTAL_THEMES.map((t) => [t.id, t]));

export function isPortalThemeId(value: unknown): value is PortalThemeId {
	return typeof value === 'string' && byId.has(value);
}

function setAttr(el: HTMLElement, name: string, value: string) {
	if (el.getAttribute(name) !== value) el.setAttribute(name, value);
}

class PortalThemeStore {
	current = $state<PortalThemeId>(DEFAULT_PORTAL_THEME);
	initialized = $state(false);

	get def(): PortalThemeDef {
		return byId.get(this.current) ?? byId.get(DEFAULT_PORTAL_THEME)!;
	}

	get isLight(): boolean {
		return this.current === 'light';
	}

	get isGlass(): boolean {
		return this.current === 'glass';
	}

	get isAurora(): boolean {
		return this.current === 'aurora';
	}

	/** Themes that render the animated backdrop scene (Light is flat and pays nothing). */
	get hasScene(): boolean {
		return this.current === 'glass' || this.current === 'aurora';
	}

	/** Idempotent: reads the saved choice once and keeps tabs in sync. */
	init() {
		if (this.initialized || typeof window === 'undefined') return;
		try {
			const saved = localStorage.getItem(PORTAL_THEME_KEY);
			if (isPortalThemeId(saved)) this.current = saved;
		} catch {
			// storage blocked: stay on the default
		}
		window.addEventListener('storage', (e) => {
			if (e.key === PORTAL_THEME_KEY && isPortalThemeId(e.newValue)) {
				this.current = e.newValue;
				this.apply();
			}
		});
		this.initialized = true;
	}

	set(next: PortalThemeId) {
		if (!isPortalThemeId(next)) return;
		this.current = next;
		try {
			localStorage.setItem(PORTAL_THEME_KEY, next);
		} catch {
			// ignore storage errors
		}
		this.crossfade();
		this.apply();
	}

	/**
	 * Flags <html> for ~400ms so layout.css cross-fades colours instead of snapping. It is a
	 * short-lived attribute on purpose: a permanent `transition: all` would tax every repaint.
	 */
	private crossfadeTimer: ReturnType<typeof setTimeout> | undefined;
	private crossfade() {
		if (typeof document === 'undefined') return;
		const root = document.documentElement;
		root.setAttribute('data-theme-transition', '');
		clearTimeout(this.crossfadeTimer);
		this.crossfadeTimer = setTimeout(() => root.removeAttribute('data-theme-transition'), 400);
	}

	/** Writes the current theme onto <html>. Safe to call as often as you like. */
	apply() {
		if (typeof document === 'undefined') return;
		this.init();
		untrack(() => {
			const root = document.documentElement;
			const def = this.def;
			setAttr(root, 'data-portal', 'true');
			setAttr(root, 'data-portal-theme', def.id);
			setAttr(root, 'data-theme', def.scheme);
			root.removeAttribute('data-public-theme');
			root.classList.toggle('dark', def.darkClass);
			try {
				// mode-watcher is shared with the public site; keep it neutral while in a portal.
				const want = def.darkClass ? 'dark' : 'light';
				if (watchedMode.current !== want) setMode(want);
				if (localStorage.getItem('mode-watcher-mode') !== want) {
					localStorage.setItem('mode-watcher-mode', want);
				}
			} catch {
				// ignore
			}
		});
	}

	/** Called when leaving the portals so the public theme starts from a clean root. */
	release() {
		if (typeof document === 'undefined') return;
		untrack(() => {
			const root = document.documentElement;
			root.removeAttribute('data-portal');
			root.removeAttribute('data-portal-theme');
		});
	}
}

export const portalTheme = new PortalThemeStore();
