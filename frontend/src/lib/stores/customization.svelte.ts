import { setMode, mode } from 'mode-watcher';

export interface ThemePreset {
	id: string;
	name: string;
	nameBn: string;
	primary: string;
	primaryHover: string;
	accentBg: string;
	description: string;
	icon: string;
	tag: string;
}

export const THEME_PRESETS: ThemePreset[] = [
	{
		id: 'kazi-violet',
		name: 'KAZI Royal Violet',
		nameBn: 'কাজি রয়্যাল ভায়োলেট (ডিফল্ট)',
		primary: '#5B4DFF',
		primaryHover: '#4838F5',
		accentBg: '#ECEAFE',
		description: 'কাজি সুপার-অ্যাপের অফিসিয়াল ক্লাসিক ও আধুনিক ফিনটেক-ফুড বেগুনি থিম',
		icon: '👑',
		tag: 'Official'
	},
	{
		id: 'panda-pink',
		name: 'Panda Crimson / Hot Pink',
		nameBn: 'পান্ডা ক্রিমসন / হট পিঙ্ক',
		primary: '#E21A70',
		primaryHover: '#C2185B',
		accentBg: '#FCE7F3',
		description: 'জনপ্রিয় ফুড ও ডেলিভারি প্ল্যাটফর্মের মতো প্রাণবন্ত ও আকর্ষণীয় পিঙ্ক থিম',
		icon: '🌸',
		tag: 'Popular'
	},
	{
		id: 'emerald-swift',
		name: 'Emerald Grocery / Turbo',
		nameBn: 'টার্বো এমেরাল্ড গ্রিন / ফ্রেশ মার্ট',
		primary: '#10B981',
		primaryHover: '#059669',
		accentBg: '#D1FAE5',
		description: '১০-মিনিট সুপারমার্ট, গ্রোসারি, ফ্রেশ ভেজিটেবল ও অর্গানিক গ্রিন স্টাইল',
		icon: '⚡',
		tag: 'Grocery'
	},
	{
		id: 'ocean-blue',
		name: 'Cyber Ocean Blue',
		nameBn: 'সাইবার ওশান / নেভি ব্লু',
		primary: '#0284C7',
		primaryHover: '#0369A1',
		accentBg: '#E0F2FE',
		description: 'ক্লিন, প্রফেশনাল, কর্পোরেট ও টেক-ফোকাসড আধুনিক ব্লু লুক',
		icon: '🌊',
		tag: 'Modern'
	},
	{
		id: 'sunset-amber',
		name: 'Sunset Golden Amber',
		nameBn: 'সানসেট অ্যাম্বার / গোল্ডেন ফ্লেম',
		primary: '#F59E0B',
		primaryHover: '#D97706',
		accentBg: '#FEF3C7',
		description: 'বার্গার, পিজ্জা ও ফাস্টফুডের জন্য ক্ষুধাবর্ধক উষ্ণ গোল্ডেন অ্যাম্বার',
		icon: '🔥',
		tag: 'FastFood'
	},
	{
		id: 'midnight-indigo',
		name: 'Midnight Electric Indigo',
		nameBn: 'মিডনাইট ইলেকট্রিক ইন্ডিগো',
		primary: '#6366F1',
		primaryHover: '#4F46E5',
		accentBg: '#E0E7FF',
		description: 'অভিজাত ড্রিম ইন্ডিগো কালার—ডার্ক ও অ্যামোলেড মোডের সাথে অসাধারণ',
		icon: '🌌',
		tag: 'Luxury'
	},
	{
		id: 'ruby-rose',
		name: 'Ruby Passion Red',
		nameBn: 'রুবি প্যাশন রেড / সুপার ডিল',
		primary: '#F43F5E',
		primaryHover: '#E11D48',
		accentBg: '#FFE4E6',
		description: 'মেগা অফার, ডিসকাউন্ট ফ্লাশ সেল এবং স্পাইসি ফুড আইটেমের জন্য উপযুক্ত',
		icon: '💎',
		tag: 'Deals'
	},
	{
		id: 'teal-aurora',
		name: 'Teal Aurora Mint',
		nameBn: 'টিল অরোরা / সি-মিন্ট',
		primary: '#14B8A6',
		primaryHover: '#0D9488',
		accentBg: '#CCFBF1',
		description: 'চোখের জন্য শান্ত ও আরামদায়ক রিফ্রেশিং পেপারমিন্ট ও টিল ব্লেন্ড',
		icon: '🌿',
		tag: 'Fresh'
	}
];

export interface CustomizationSettings {
	themeId: string;
	primaryColor: string;
	primaryHoverColor: string;
	secondaryColor: string;
	tertiaryColor: string;
	accentBgColor: string;
	mode: 'light' | 'dark' | 'system';
	radius: 'sm' | 'md' | 'lg' | 'full';
	fontFamily: 'hind' | 'noto' | 'inter';
	enableGlow: boolean;
	glassIntensity: 'low' | 'medium' | 'high';
	dashboardStyle: 'classic' | 'professional';
	searchHints: string;
	checkoutLanguage: 'en' | 'bn' | 'it';
	lastSavedText: string;
	activeTab: 'appearanceColors' | 'themeViews' | 'pageViews' | 'themeDesigns';
}

const DEFAULT_SETTINGS: CustomizationSettings = {
	themeId: 'custom',
	primaryColor: '#c8007c',
	primaryHoverColor: '#a80068',
	secondaryColor: '#00c153',
	tertiaryColor: '#ff00ac',
	accentBgColor: '#fce7f3',
	mode: 'light',
	radius: 'xl' as any,
	fontFamily: 'hind',
	enableGlow: true,
	glassIntensity: 'medium',
	dashboardStyle: 'professional',
	searchHints: 'lipstick, foundation, face serum, moisturizer',
	checkoutLanguage: 'bn',
	lastSavedText: 'Nov 16, 2026, 5:48:05 PM',
	activeTab: 'appearanceColors'
};

const STORAGE_KEY = 'kazi_customization_v1';
const STYLE_TAG_ID = 'kazi-dynamic-theme-style';

class CustomizationStore {
	settings = $state<CustomizationSettings>({ ...DEFAULT_SETTINGS });
	isInitialized = $state(false);

	get currentPreset(): ThemePreset {
		return (
			THEME_PRESETS.find((p) => p.id === this.settings.themeId) ||
			THEME_PRESETS[0]
		);
	}

	get isCustomColor(): boolean {
		return !THEME_PRESETS.some((p) => p.primary.toLowerCase() === this.settings.primaryColor.toLowerCase());
	}

	init() {
		if (typeof window === 'undefined') return;
		try {
			const saved = localStorage.getItem(STORAGE_KEY);
			if (saved) {
				const parsed = JSON.parse(saved);
				this.settings = { ...DEFAULT_SETTINGS, ...parsed };
			}
		} catch {
			// ignore parse errors
		}
		this.applyToDOM();
		this.isInitialized = true;
	}

	setPreset(presetId: string) {
		const preset = THEME_PRESETS.find((p) => p.id === presetId);
		if (preset) {
			this.settings.themeId = preset.id;
			this.settings.primaryColor = preset.primary;
			this.settings.primaryHoverColor = preset.primaryHover;
			this.settings.accentBgColor = preset.accentBg;
			this.applyToDOM();
		}
	}

	setCustomColor(hex: string) {
		this.settings.themeId = 'custom';
		this.settings.primaryColor = hex;
		// Generate slight darker shade for hover
		this.settings.primaryHoverColor = adjustBrightness(hex, -20);
		this.settings.accentBgColor = adjustBrightness(hex, 160);
		this.applyToDOM();
	}

	setMode(newMode: 'light' | 'dark' | 'system') {
		this.settings.mode = newMode;
		setMode(newMode);
		if (typeof document !== 'undefined') {
			if (newMode === 'dark') {
				document.documentElement.classList.add('dark');
				localStorage.setItem('mode-watcher-mode', 'dark');
			} else if (newMode === 'light') {
				document.documentElement.classList.remove('dark');
				localStorage.setItem('mode-watcher-mode', 'light');
			} else {
				// system
				const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
				if (prefersDark) {
					document.documentElement.classList.add('dark');
				} else {
					document.documentElement.classList.remove('dark');
				}
				localStorage.setItem('mode-watcher-mode', 'system');
			}
		}
		this.save();
	}

	setRadius(radius: 'sm' | 'md' | 'lg' | 'full') {
		this.settings.radius = radius;
		this.applyToDOM();
	}

	setFontFamily(font: 'hind' | 'noto' | 'inter') {
		this.settings.fontFamily = font;
		this.applyToDOM();
	}

	setGlow(enabled: boolean) {
		this.settings.enableGlow = enabled;
		this.applyToDOM();
	}

	setGlassIntensity(intensity: 'low' | 'medium' | 'high') {
		this.settings.glassIntensity = intensity;
		this.applyToDOM();
	}

	applyToDOM() {
		if (typeof document === 'undefined') return;

		const root = document.documentElement;
		const { primaryColor, primaryHoverColor, secondaryColor, tertiaryColor, accentBgColor, radius, fontFamily } = this.settings;

		// 1. Set CSS Custom Properties on root
		root.style.setProperty('--color-primary', primaryColor);
		root.style.setProperty('--color-primary-hover', primaryHoverColor);
		root.style.setProperty('--color-secondary', secondaryColor || '#00c153');
		root.style.setProperty('--color-tertiary', tertiaryColor || '#ff00ac');
		root.style.setProperty('--color-ring', primaryColor);
		root.style.setProperty('--color-primary-light', accentBgColor);

		// 2. Set data attributes for global styling hooks
		root.setAttribute('data-kazi-theme', this.settings.themeId);
		root.setAttribute('data-theme-radius', radius || 'xl');
		root.setAttribute('data-theme-font', fontFamily || 'hind');

		// 3. Inject dynamic stylesheet to override hardcoded brand classes seamlessly
		let styleEl = document.getElementById(STYLE_TAG_ID) as HTMLStyleElement | null;
		if (!styleEl) {
			styleEl = document.createElement('style');
			styleEl.id = STYLE_TAG_ID;
			document.head.appendChild(styleEl);
		}

		styleEl.innerHTML = `
			:root {
				--color-primary: ${primaryColor} !important;
				--color-primary-hover: ${primaryHoverColor} !important;
				--color-secondary: ${secondaryColor || '#00c153'} !important;
				--color-tertiary: ${tertiaryColor || '#ff00ac'} !important;
				--color-ring: ${primaryColor} !important;
				--color-primary-light: ${accentBgColor} !important;
			}
			/* Dynamic override for brand primary elements */
			.bg-\\[\\#5B4DFF\\],
			.bg-\\[\\#5b4dff\\],
			[data-brand-primary="bg"] {
				background-color: ${primaryColor} !important;
			}
			.text-\\[\\#5B4DFF\\],
			.text-\\[\\#5b4dff\\],
			[data-brand-primary="text"] {
				color: ${primaryColor} !important;
			}
			.border-\\[\\#5B4DFF\\],
			.border-\\[\\#5b4dff\\],
			[data-brand-primary="border"] {
				border-color: ${primaryColor} !important;
			}
			.hover\\:bg-\\[\\#4838F5\\]:hover,
			.hover\\:bg-\\[\\#4838f5\\]:hover {
				background-color: ${primaryHoverColor} !important;
			}
			.hover\\:text-\\[\\#5B4DFF\\]:hover,
			.hover\\:text-\\[\\#5b4dff\\]:hover {
				color: ${primaryColor} !important;
			}
			.hover\\:border-\\[\\#5B4DFF\\]:hover,
			.hover\\:border-\\[\\#5b4dff\\]:hover {
				border-color: ${primaryColor} !important;
			}
			.focus\\:ring-\\[\\#5B4DFF\\]:focus,
			.focus\\:ring-\\[\\#5b4dff\\]:focus {
				--tw-ring-color: ${primaryColor} !important;
			}
		`;
	}

	save() {
		if (typeof window === 'undefined') return;
		try {
			const now = new Date();
			const formatted = now.toLocaleDateString('en-US', {
				month: 'short',
				day: 'numeric',
				year: 'numeric'
			}) + ', ' + now.toLocaleTimeString('en-US');
			this.settings.lastSavedText = formatted;
			localStorage.setItem(STORAGE_KEY, JSON.stringify(this.settings));
			this.applyToDOM();
		} catch (e) {
			console.error('Failed to save customization settings', e);
		}
	}

	resetToDefaults() {
		this.settings = { ...DEFAULT_SETTINGS };
		if (typeof window !== 'undefined') {
			try {
				localStorage.removeItem(STORAGE_KEY);
			} catch {}
		}
		this.setMode('light');
		this.applyToDOM();
	}
}

// Helper to lighten/darken hex color
function adjustBrightness(col: string, amt: number): string {
	let usePound = false;
	if (col[0] === '#') {
		col = col.slice(1);
		usePound = true;
	}
	if (col.length === 3) {
		col = col[0] + col[0] + col[1] + col[1] + col[2] + col[2];
	}
	const num = parseInt(col, 16);
	if (isNaN(num)) return '#5B4DFF';

	let r = (num >> 16) + amt;
	if (r > 255) r = 255;
	else if (r < 0) r = 0;

	let b = ((num >> 8) & 0x00ff) + amt;
	if (b > 255) b = 255;
	else if (b < 0) b = 0;

	let g = (num & 0x0000ff) + amt;
	if (g > 255) g = 255;
	else if (g < 0) g = 0;

	return (usePound ? '#' : '') + (g | (b << 8) | (r << 16)).toString(16).padStart(6, '0');
}

export const customization = new CustomizationStore();
