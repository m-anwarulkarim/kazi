import { api } from '$lib/api';

export interface HeroShowcaseItem {
	id: string;
	kind: 'category' | 'product' | 'custom';
	title: string;
	subtitle: string;
	image_url: string;
	href: string;
	country_code: string;
	active: boolean;
}

export interface HeroAIPrompt {
	id: string;
	text: string;
	text_bn: string;
	send_prompt: string;
	active: boolean;
}

export interface HeroShowcaseConfig {
	enabled: boolean;
	initial_delay_seconds: number;
	interval_seconds: number;
	duration_seconds: number;
	items: HeroShowcaseItem[];
	ai_prompt_enabled: boolean;
	ai_prompt_initial_delay_seconds: number;
	ai_prompt_interval_seconds: number;
	ai_prompt_display_seconds: number;
	ai_prompts: HeroAIPrompt[];
}

class HeroShowcaseStore {
	config = $state<HeroShowcaseConfig | null>(null);
	loadedCountry = $state<string>('');
	loading = $state(false);

	async load(countryCode: string, force = false) {
		const cc = (countryCode || '').toUpperCase();
		if (!force && this.config && this.loadedCountry === cc) return;
		if (this.loading) return;
		this.loading = true;
		try {
			const qs = cc ? `?country=${encodeURIComponent(cc)}` : '';
			const res = await api.get<HeroShowcaseConfig>(`/public/hero-showcase${qs}`);
			if (res.success && res.data) {
				this.config = res.data;
				this.loadedCountry = cc;
			}
		} catch {
			// graceful fallback — keep UI quiet if offline
		} finally {
			this.loading = false;
		}
	}
}

export const heroShowcaseStore = new HeroShowcaseStore();
