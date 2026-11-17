import { toggleMode, setMode, mode } from 'mode-watcher';

class ThemeStore {
	get current(): 'light' | 'dark' | undefined {
		return mode.current;
	}

	get isDark(): boolean {
		if (typeof document !== 'undefined') {
			return document.documentElement.classList.contains('dark');
		}
		return mode.current === 'dark';
	}

	toggle() {
		toggleMode();
		if (typeof document !== 'undefined') {
			const isDark = document.documentElement.classList.contains('dark');
			if (isDark) {
				document.documentElement.classList.remove('dark');
				localStorage.setItem('mode-watcher-mode', 'light');
			} else {
				document.documentElement.classList.add('dark');
				localStorage.setItem('mode-watcher-mode', 'dark');
			}
		}
	}

	setLight() {
		setMode('light');
		if (typeof document !== 'undefined') {
			document.documentElement.classList.remove('dark');
			localStorage.setItem('mode-watcher-mode', 'light');
		}
	}

	setDark() {
		setMode('dark');
		if (typeof document !== 'undefined') {
			document.documentElement.classList.add('dark');
			localStorage.setItem('mode-watcher-mode', 'dark');
		}
	}

	setSystem() {
		setMode('system');
	}
}

export const theme = new ThemeStore();
