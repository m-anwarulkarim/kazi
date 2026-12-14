import { t } from '$lib/i18n/index.svelte.js';
export interface AdStyleToken {
	ctaClass: string;
	badgeClass: string;
	imageFilter: string;
	overlayGradient: string;
	cardClass: string;
	defaultBadge: string;
}

export const AD_STYLE_TOKENS: Record<string, AdStyleToken> = {
	flash_urgency: {
		ctaClass: 'bg-gradient-to-r from-rose-600 to-orange-600 text-white shadow-sm',
		badgeClass: 'bg-rose-600 text-white',
		imageFilter: 'contrast(1.08) saturate(1.18) brightness(1.02)',
		overlayGradient: 'from-black/80 via-rose-950/25 to-transparent',
		cardClass: 'border-rose-200/80',
		defaultBadge: 'FLASH DEAL'
	},
	minimal_premium: {
		ctaClass: 'bg-slate-900 text-white shadow-sm',
		badgeClass: 'bg-slate-900 text-white',
		imageFilter: 'contrast(1.04) saturate(1.02)',
		overlayGradient: 'from-slate-950/80 via-slate-900/20 to-transparent',
		cardClass: 'border-slate-200',
		defaultBadge: 'SIGNATURE'
	},
	craving_story: {
		ctaClass: 'bg-amber-500 text-slate-950 font-black shadow-sm',
		badgeClass: 'bg-amber-500 text-slate-950',
		imageFilter: 'saturate(1.22) contrast(1.06) sepia(0.06)',
		overlayGradient: 'from-stone-950/85 via-amber-950/20 to-transparent',
		cardClass: 'border-amber-200/80',
		defaultBadge: 'FRESHLY MADE'
	},
	social_proof: {
		ctaClass: 'bg-emerald-600 text-white shadow-sm',
		badgeClass: 'bg-emerald-600 text-white',
		imageFilter: 'brightness(1.04) saturate(1.12)',
		overlayGradient: 'from-emerald-950/80 via-black/20 to-transparent',
		cardClass: 'border-emerald-200/80',
		defaultBadge: 'TOP RATED'
	},
	value_combo: {
		ctaClass: 'bg-indigo-600 text-white shadow-sm',
		badgeClass: 'bg-indigo-600 text-white',
		imageFilter: 'contrast(1.05) saturate(1.15)',
		overlayGradient: 'from-indigo-950/80 via-black/20 to-transparent',
		cardClass: 'border-indigo-200/80',
		defaultBadge: 'BEST VALUE'
	},
	bold_spotlight: {
		ctaClass: 'bg-[#00EB79] text-slate-950 font-black shadow-sm',
		badgeClass: 'bg-[#00EB79] text-slate-950',
		imageFilter: 'contrast(1.1) saturate(1.15) brightness(1.03)',
		overlayGradient: 'from-slate-950/85 via-cyan-950/20 to-transparent',
		cardClass: 'border-emerald-300/70',
		defaultBadge: 'SPONSORED'
	}
};

export function getAdStyleToken(stylePreset?: string | null): AdStyleToken {
	return AD_STYLE_TOKENS[stylePreset || 'flash_urgency'] || AD_STYLE_TOKENS.flash_urgency;
}

export interface AdNavTarget {
	cta_link?: string | null;
	merchant_slug?: string | null;
	merchant_id?: string | null;
}

/**
 * Resolves the destination URL when a user clicks a sponsored ad banner or card.
 * Legacy/default `cta_link` values like `'/food'`, `'/'`, `'#'`, or non-existent
 * `'/food/<slug>'` paths are normalized to the merchant's store page (`/restaurants/<slug-or-id>`)
 * so users can browse the menu and place an order directly.
 */
export function resolveAdHref(ad: AdNavTarget): string {
	const merchantRef = (ad.merchant_slug || ad.merchant_id || '').trim();
	const rawLink = (ad.cta_link || '').trim();

	if (rawLink) {
		const lower = rawLink.toLowerCase();
		if (lower.startsWith('javascript:') || lower.startsWith('data:') || lower.startsWith('vbscript:')) {
			return merchantRef ? `/restaurants/${merchantRef}` : '/food';
		}
		if (/^https?:\/\//i.test(rawLink)) {
			return rawLink;
		}
		const normalized = rawLink.replace(/\/+$/, '') || '/';
		if (normalized.startsWith('/food/')) {
			const slug = normalized.slice('/food/'.length).trim() || merchantRef;
			return slug ? `/restaurants/${slug}` : '/food';
		}
		if (normalized.startsWith('/store/') || normalized.startsWith('/stores/')) {
			const idOrSlug = (ad.merchant_id || '').trim() || normalized.replace(/^\/stores?\//, '').trim() || merchantRef;
			return idOrSlug ? `/restaurants/${idOrSlug}` : '/food';
		}
		const isGenericHome = normalized === '/' || normalized === '#' || normalized === '/food';
		if (!isGenericHome) {
			return normalized.startsWith('/') ? normalized : `/${normalized}`;
		}
	}

	return merchantRef ? `/restaurants/${merchantRef}` : '/food';
}

export function resolveAdCtaText(ctaText: string | undefined | null, isBn: boolean): string {
	const trimmed = (ctaText || '').trim();
	if (!trimmed) {
		return t('ui_order_now');
	}
	if (trimmed === 'Order Now' || trimmed.endsWith('(Order Now)')) {
		return t('ui_order_now');
	}
	return trimmed;
}
