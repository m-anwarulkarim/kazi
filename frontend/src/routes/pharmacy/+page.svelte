<script lang="ts">
	import StorefrontVertical from '$lib/components/verticals/storefront-vertical.svelte';
	import VerticalAdsSlot from '$lib/components/ads/VerticalAdsSlot.svelte';
	import SeoHead from '$lib/components/shared/SeoHead.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
</script>

<SeoHead
	seoEntity="vertical"
	seoSlug="pharmacy"
	fallbackTitle={t('kazi_pharmacy_health_kazi_superapp')}
	fallbackDescription="Upload your prescription or order 100% genuine medicines 24/7 directly from verified pharmacies on KAZI."
	fallbackKeywords={['online pharmacy', 'medicine delivery', 'prescription upload', 'KAZI Pharmacy']}
/>

<div class="max-w-7xl mx-auto pt-3">
	<VerticalAdsSlot vertical="pharmacy" />
</div>

<StorefrontVertical
	vertical="pharmacy"
	title="KAZI Pharmacy — 24/7 Genuine Medicine"
	titleBn="KAZI Pharmacy — 24/7 Genuine Medicine"
	subtitle="Upload your prescription or order genuine medicines directly from verified pharmacies"
	subtitleBn="Upload your prescription or order genuine medicines directly from verified pharmacies"
	badgeText="100% Genuine Medicine Guarantee"
	badgeTextBn="100% Genuine Medicine Guarantee"
	accent="from-[#072B22] via-[#0C4235] to-[#051F19] border border-[#00EB79]/25"
	allowPrescription={true}
	categories={[
		{ key: 'emergency_injection', en: 'Emergency Injection (Clinic)', bn: '' },
		{ key: 'fever', en: 'Fever & Pain', bn: '' },
		{ key: 'gastric', en: 'Gastric', bn: '' },
		{ key: 'electrolyte', en: 'Electrolyte', bn: '' },
		{ key: 'hygiene', en: 'Hygiene', bn: '' },
		{ key: 'devices', en: 'Devices', bn: '' },
		{ key: 'vitamins', en: 'Vitamins', bn: '' }
	]}
/>
