import { toggleMode, setMode, mode } from 'mode-watcher';

class ThemeStore {
	get current(): 'light' | 'dark' | undefined {
		return mode.current;
	}

	get isDark(): boolean {
		return mode.current === 'dark';
	}

	toggle() {
		toggleMode();
	}

	setLight() {
		setMode('light');
	}

	setDark() {
		setMode('dark');
	}

	setSystem() {
		setMode('system');
	}
}

export const theme = new ThemeStore();
