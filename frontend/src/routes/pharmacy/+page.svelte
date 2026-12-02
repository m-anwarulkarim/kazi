<script lang="ts">
	import StorefrontVertical from '$lib/components/verticals/storefront-vertical.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
</script>

<svelte:head>
	<title>{t('kazi_pharmacy_health_kazi_superapp')}</title>
</svelte:head>

<StorefrontVertical
	vertical="pharmacy"
	title="KAZI Pharmacy — 24/7 Genuine Medicine"
	titleBn="কাজী ফার্মেসি — ২৪/৭ জেনুইন মেডিসিন"
	subtitle="Upload your prescription or order genuine medicines directly from verified pharmacies"
	subtitleBn="প্রেসক্রিপশন আপলোড করে অথবা সরাসরি ভেরিফায়েড ফার্মেসি থেকে আসল ওষুধ অর্ডার করুন"
	badgeText="100% Genuine Medicine Guarantee"
	badgeTextBn="১০০% আসল ওষুধ গ্যারান্টি"
	accent="from-[#072B22] via-[#0C4235] to-[#051F19] border border-[#00EB79]/25"
	allowPrescription={true}
	categories={[
		{ key: 'emergency_injection', en: 'Emergency Injection (Clinic)', bn: 'জরুরি ইনজেকশন (ক্লিনিক)' },
		{ key: 'fever', en: 'Fever & Pain', bn: 'জ্বর ও ব্যথা' },
		{ key: 'gastric', en: 'Gastric', bn: 'গ্যাস্ট্রিক' },
		{ key: 'electrolyte', en: 'Electrolyte', bn: 'ইলেকট্রোলাইট' },
		{ key: 'hygiene', en: 'Hygiene', bn: 'হাইজিন' },
		{ key: 'devices', en: 'Devices', bn: 'ডিভাইস' },
		{ key: 'vitamins', en: 'Vitamins', bn: 'ভিটামিন' }
	]}
/>
