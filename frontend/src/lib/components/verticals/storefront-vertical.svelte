<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import SmartProductImage from '$lib/components/shared/SmartProductImage.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Zap,
		ShoppingBag,
		Clock,
		Star,
		Upload,
		Search,
		Store,
		CheckCircle2,
		MapPin,
		Pill,
		Package,
		ArrowRight,
		X
	} from 'lucide-svelte';

	interface CategoryOption {
		key: string;
		en: string;
		bn: string;
	}

	let {
		vertical,
		title,
		titleBn = '',
		subtitle,
		subtitleBn = '',
		badgeText,
		badgeTextBn = '',
		accent = 'from-[#072B1F] via-[#0B3D2C] to-[#062218]',
		allowPrescription = false,
		categories = [] as Array<string | CategoryOption>,
		initialCategory = 'all'
	}: {
		vertical: 'turbo_mart' | 'grocery' | 'pharmacy' | 'retail' | string;
		title: string;
		titleBn?: string;
		subtitle: string;
		subtitleBn?: string;
		badgeText: string;
		badgeTextBn?: string;
		accent?: string;
		allowPrescription?: boolean;
		categories?: Array<string | CategoryOption>;
		initialCategory?: string;
	} = $props();

	let isBn = $derived(i18n.isBangla);
	let displayTitle = $derived(isBn && titleBn ? titleBn : title);
	let displaySubtitle = $derived(isBn && subtitleBn ? subtitleBn : subtitle);
	let displayBadge = $derived(isBn && badgeTextBn ? badgeTextBn : badgeText);

	let stores = $state<any[]>([]);
	let loading = $state(true);
	let loadingProducts = $state(false);
	let query = $state('');
	let selectedCat = $state(initialCategory);
	let uploadingRx = $state(false);
	let scanningRx = $state(false);
	let rxUrl = $state('');
	let rxDigitalText = $state('');
	let rxOrderOpen = $state(false);
	let rxOrderStoreId = $state('');
	let rxOrderAddress = $state('');
	let rxOrderNotes = $state('');
	let rxGuestName = $state('');
	let rxGuestPhone = $state('');
	let submittingRxOrder = $state(false);
	let brokenImages = $state<Record<string, boolean>>({});
	let verticalPausedInCountry = $state(false);

	interface PharmacyProduct {
		id: string;
		name: string;
		description: string;
		price: number;
		imageUrl: string;
		categoryName: string;
		categorySlug: string;
		storeId: string;
		storeSlug: string;
		storeName: string;
		isAvailable: boolean;
	}

	let pharmacyProducts = $state<PharmacyProduct[]>([]);

	interface CuratedItem {
		id: string;
		name: string;
		nameBn: string;
		unit: string;
		unitBn: string;
		price: number;
		catKey: string;
		catEn: string;
		catBn: string;
	}

	const CURATED_ITEMS: Record<string, CuratedItem[]> = {
		turbo_mart: [
			{ id: 'tm-1', name: 'Aarong Pasteurized Milk', nameBn: 'আড়ং পাস্তুরিত দুধ', unit: '1 Litre', unitBn: '১ লিটার', price: 95, catKey: 'dairy', catEn: 'Dairy', catBn: 'ডেইরি' },
			{ id: 'tm-2', name: 'Fresh Brown Bread', nameBn: 'ফ্রেশ ব্রাউন ব্রেড', unit: '400 g', unitBn: '৪০০ গ্রাম', price: 85, catKey: 'bakery', catEn: 'Bakery', catBn: 'বেকারি' },
			{ id: 'tm-3', name: 'Farm Fresh Eggs (12 pcs)', nameBn: 'দেশি ডিম (১২ পিস)', unit: '1 Dozen', unitBn: '১ ডজন', price: 165, catKey: 'dairy', catEn: 'Dairy', catBn: 'ডেইরি' },
			{ id: 'tm-4', name: 'Coca-Cola Zero', nameBn: 'কোকাকোলা জিরো', unit: '1.25 Litre', unitBn: '১.২৫ লিটার', price: 90, catKey: 'drinks', catEn: 'Drinks', catBn: 'পানীয়' },
			{ id: 'tm-5', name: 'PRAN Potato Crackers (4 Pack)', nameBn: 'প্রাণ পটেটো ক্র্যাকার্স (৪ প্যাক)', unit: 'Combo', unitBn: 'কম্বো', price: 80, catKey: 'snacks', catEn: 'Snacks', catBn: 'স্ন্যাকস' },
			{ id: 'tm-6', name: 'Miniket Premium Rice', nameBn: 'মিনিকেট প্রিমিয়াম চাল', unit: '5 kg', unitBn: '৫ কেজি', price: 390, catKey: 'essentials', catEn: 'Essentials', catBn: 'নিত্যপণ্য' },
			{ id: 'tm-7', name: 'Fresh Local Tomato & Cucumber', nameBn: 'তাজা দেশি টমেটো ও শসা', unit: '1 kg', unitBn: '১ কেজি', price: 90, catKey: 'vegetables', catEn: 'Vegetables', catBn: 'সবজি' },
			{ id: 'tm-8', name: 'Lux Soap & Sunsilk Shampoo Combo', nameBn: 'লাক্স সাবান ও সানসিল্ক শ্যাম্পু কম্বো', unit: 'Combo', unitBn: 'কম্বো', price: 220, catKey: 'personal_care', catEn: 'Personal Care', catBn: 'পার্সোনাল কেয়ার' }
		],
		grocery: [
			{ id: 'gr-1', name: 'Fresh Local Red Onion', nameBn: 'টাটকা দেশি পেঁয়াজ', unit: '1 kg', unitBn: '১ কেজি', price: 95, catKey: 'vegetables', catEn: 'Vegetables', catBn: 'সবজি' },
			{ id: 'gr-2', name: 'Rui Fish (Cut & Cleaned)', nameBn: 'রুই মাছ (কাটা ও পরিষ্কার)', unit: '1 kg', unitBn: '১ কেজি', price: 380, catKey: 'fish_meat', catEn: 'Fish & Meat', catBn: 'মাছ ও মাংস' },
			{ id: 'gr-3', name: 'Sonali Chicken (Dressed)', nameBn: 'সোনালি মুরগি (ড্রেসড)', unit: '1 kg', unitBn: '১ কেজি', price: 340, catKey: 'fish_meat', catEn: 'Fish & Meat', catBn: 'মাছ ও মাংস' },
			{ id: 'gr-4', name: 'Fresh Tomato & Green Chili', nameBn: 'তাজা টমেটো ও কাঁচামরিচ', unit: '1 kg', unitBn: '১ কেজি', price: 110, catKey: 'vegetables', catEn: 'Vegetables', catBn: 'সবজি' },
			{ id: 'gr-5', name: 'Seasonal Ripe Mango / Fruits', nameBn: 'দেশি পাকা আম / মৌসুমি ফল', unit: '1 kg', unitBn: '১ কেজি', price: 180, catKey: 'fruits', catEn: 'Fruits', catBn: 'ফলমূল' },
			{ id: 'gr-6', name: 'Pure Mustard Oil', nameBn: 'খাঁটি সরিষার তেল', unit: '1 Litre', unitBn: '১ লিটার', price: 290, catKey: 'oil_spices', catEn: 'Oil & Spices', catBn: 'তেল ও মসলা' }
		],
		retail: [
			{ id: 'rt-1', name: 'Household Essentials Bundle', nameBn: 'দৈনন্দিন ঘরোয়া প্যাক', unit: 'Combo', unitBn: 'কম্বো', price: 250, catKey: 'super_store', catEn: 'Super Store', catBn: 'সুপার স্টোর' },
			{ id: 'rt-2', name: 'Everyday Value Pack', nameBn: 'সাশ্রয়ী ভ্যালু প্যাক', unit: 'Value', unitBn: 'ভ্যালু', price: 120, catKey: 'pound_store', catEn: 'Pound Store', catBn: 'পাউন্ড স্টোর' },
			{ id: 'rt-3', name: 'Quick Snacks & Drinks', nameBn: 'স্ন্যাকস ও পানীয়', unit: 'Pack', unitBn: 'প্যাক', price: 95, catKey: 'corner_shop', catEn: 'Corner Shop', catBn: 'কর্নার শপ' },
			{ id: 'rt-4', name: 'Kitchen & Cleaning Kit', nameBn: 'কিচেন ও ক্লিনিং কিট', unit: 'Set', unitBn: 'সেট', price: 320, catKey: 'super_store', catEn: 'Super Store', catBn: 'সুপার স্টোর' }
		],
		pharmacy: []
	};

	let normalizedCats = $derived<CategoryOption[]>(
		categories.map((c) =>
			typeof c === 'string' ? { key: c.toLowerCase(), en: c, bn: c } : c
		)
	);

	let displayCats = $derived.by<CategoryOption[]>(() => {
		if (vertical !== 'pharmacy' || pharmacyProducts.length === 0) {
			return normalizedCats;
		}
		const merged = [...normalizedCats];
		const seen = new Set(
			merged.flatMap((c) => [c.key.toLowerCase(), c.en.toLowerCase()])
		);
		for (const p of pharmacyProducts) {
			const catKey = (p.categorySlug || p.categoryName).toLowerCase();
			const catNameLower = p.categoryName.toLowerCase();
			if (catKey && !seen.has(catKey) && !seen.has(catNameLower)) {
				seen.add(catKey);
				seen.add(catNameLower);
				merged.push({ key: catKey, en: p.categoryName, bn: p.categoryName });
			}
		}
		return merged;
	});

	let items = $derived(
		(CURATED_ITEMS[vertical] || []).filter((i) => {
			const matchCat = selectedCat === 'all' || i.catKey === selectedCat || i.catEn.toLowerCase() === selectedCat;
			const q = query.trim().toLowerCase();
			const matchQ = !q || i.name.toLowerCase().includes(q) || i.nameBn.toLowerCase().includes(q);
			return matchCat && matchQ;
		})
	);

	let filteredPharmacyProducts = $derived(
		pharmacyProducts.filter((p) => {
			const catLower = selectedCat.toLowerCase();
			const matchCat =
				catLower === 'all' ||
				p.categorySlug === catLower ||
				p.categoryName.toLowerCase() === catLower ||
				p.categoryName.toLowerCase().includes(catLower) ||
				p.name.toLowerCase().includes(catLower);
			const q = query.trim().toLowerCase();
			const matchQ =
				!q ||
				p.name.toLowerCase().includes(q) ||
				p.description.toLowerCase().includes(q) ||
				p.storeName.toLowerCase().includes(q) ||
				p.categoryName.toLowerCase().includes(q);
			return matchCat && matchQ;
		})
	);

	let lastCoords = '';

	async function loadPharmacyProducts(loadedStores: any[]) {
		if (vertical !== 'pharmacy' || loadedStores.length === 0) {
			pharmacyProducts = [];
			return;
		}
		loadingProducts = true;
		try {
			const targetStores = loadedStores.slice(0, 8);
			const results = await Promise.allSettled(
				targetStores.map(async (st) => {
					const res = await api.get<any[]>(`/restaurants/${st.id}/menu`);
					return { store: st, categories: res.success && Array.isArray(res.data) ? res.data : [] };
				})
			);
			const collected: PharmacyProduct[] = [];
			const seenIds = new Set<string>();
			for (const r of results) {
				if (r.status !== 'fulfilled') continue;
				const { store, categories: cats } = r.value;
				const storeName = store.business_name || store.name || displayTitle;
				const storeSlug = store.slug || store.id;
				for (const cat of cats) {
					const prods = Array.isArray(cat.products)
						? cat.products
						: Array.isArray(cat.items)
							? cat.items
							: [];
					const catName = cat.name || (isBn ? 'ওষুধ' : 'Medicine');
					const catSlug = (cat.slug || catName).toLowerCase();
					for (const p of prods) {
						if (!p?.id || seenIds.has(p.id)) continue;
						seenIds.add(p.id);
						const rawImg = p.image_url || p.image_urls?.[0] || '';
						collected.push({
							id: p.id,
							name: p.name || '',
							description: p.description || '',
							price: Math.round((p.price || 0) / 100),
							imageUrl: mediaUrl(rawImg),
							categoryName: catName,
							categorySlug: catSlug,
							storeId: store.id,
							storeSlug,
							storeName,
							isAvailable: p.is_available !== false
						});
					}
				}
			}
			pharmacyProducts = collected;
		} finally {
			loadingProducts = false;
		}
	}

	async function loadStores() {
		loading = true;
		try {
			const lat = userLocation.lat;
			const lng = userLocation.lng;
			const bt = vertical === 'turbo_mart' ? 'grocery_mart' : vertical;
			const cc = encodeURIComponent((country.code || 'BD').toUpperCase());
			const city = encodeURIComponent(userLocation.areaName || '');
			const res = await api.get<any[]>(`/restaurants/nearby?lat=${lat}&lng=${lng}&business_type=${encodeURIComponent(bt)}&country=${cc}&city=${city}`);
			if (res.success && Array.isArray(res.data)) {
				stores = res.data;
				if (vertical === 'pharmacy') {
					await loadPharmacyProducts(res.data);
				}
			}
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		const lat = userLocation.lat;
		const lng = userLocation.lng;
		const cc = country.code || 'BD';
		const city = userLocation.areaName || '';
		const key = `${lat.toFixed(4)},${lng.toFixed(4)}_${cc}_${city}_${vertical}`;
		if (key !== lastCoords) {
			lastCoords = key;
			loadStores();
		}
	});

	function quickAdd(item: CuratedItem) {
		const targetRestId = stores[0]?.id || 'b0000000-0000-0000-0000-000000000099';
		const label = isBn ? item.nameBn : item.name;
		cart.addItem(targetRestId, displayTitle, { id: item.id, name: label, price: item.price }, 1, []);
		toast.success(isBn ? `"${label}" কার্টে যোগ হয়েছে!` : `"${label}" added to cart!`);
	}

	function addPharmacyProduct(p: PharmacyProduct) {
		if (!p.isAvailable) {
			toast.error(isBn ? 'এই পণ্যটি বর্তমানে স্টকে নেই' : 'This item is currently out of stock');
			return;
		}
		const ok = cart.addItem(
			p.storeId,
			p.storeName,
			{ id: p.id, name: p.name, price: p.price, image: p.imageUrl },
			1,
			[]
		);
		if (ok) {
			toast.success(isBn ? `"${p.name}" কার্টে যোগ হয়েছে!` : `"${p.name}" added to cart!`);
		}
	}

	function markImageBroken(key: string) {
		brokenImages = { ...brokenImages, [key]: true };
	}

	async function handleRxUpload(e: Event) {
		const input = e.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploadingRx = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=prescriptions', fd);
			if (res.success && res.data?.url) {
				rxUrl = res.data.url;
				if (typeof localStorage !== 'undefined') {
					localStorage.setItem('kazi_uploaded_rx', JSON.stringify({ url: rxUrl, digital: '' }));
				}
				toast.success(
					t('prescription_uploaded_our_licensed_pharmacist_will')
				);
				scanningRx = true;
				try {
					const scanRes = await api.post<{ digital_text?: string }>('/ai/scan-prescription', { image_url: rxUrl });
					if (scanRes.success && scanRes.data?.digital_text) {
						rxDigitalText = scanRes.data.digital_text;
						if (typeof localStorage !== 'undefined') {
							localStorage.setItem('kazi_uploaded_rx', JSON.stringify({ url: rxUrl, digital: rxDigitalText }));
						}
					}
				} catch {
					// non-fatal
				} finally {
					scanningRx = false;
				}
			}
		} catch {
			toast.error(t('prescription_upload_failed'));
		} finally {
			uploadingRx = false;
			input.value = '';
		}
	}

	function removeRxImage() {
		rxUrl = '';
		rxDigitalText = '';
		rxOrderOpen = false;
		if (typeof localStorage !== 'undefined') {
			localStorage.removeItem('kazi_uploaded_rx');
		}
		toast.info(isBn ? 'প্রেসক্রিপশন ছবি মুছে ফেলা হয়েছে' : 'Prescription image removed');
	}

	function openRxOrderModal() {
		if (!rxUrl) return;
		if (!rxOrderStoreId || !stores.some((s) => s.id === rxOrderStoreId)) {
			rxOrderStoreId = stores[0]?.id || '';
		}
		if (!rxOrderAddress.trim()) {
			rxOrderAddress = userLocation.address || userLocation.areaName || '';
		}
		rxOrderOpen = true;
	}

	async function submitRxOrder(e: Event) {
		e.preventDefault();
		if (!rxUrl) return;
		const targetMerchant = rxOrderStoreId || stores[0]?.id;
		if (!targetMerchant) {
			toast.error(
				isBn
					? 'আপনার এলাকায় এই মুহূর্তে কোনো ভেরিফায়েড ফার্মেসি পাওয়া যায়নি'
					: 'No verified pharmacy is currently available in your area'
			);
			return;
		}
		if (!rxOrderAddress.trim()) {
			toast.error(isBn ? 'ডেলিভারি ঠিকানা লিখুন' : 'Please enter your delivery address');
			return;
		}
		if (!auth.isLoggedIn && !rxGuestPhone.trim()) {
			toast.error(isBn ? 'আপনার মোবাইল নম্বর দিন' : 'Please enter your phone number');
			return;
		}

		submittingRxOrder = true;
		try {
			const payload: Record<string, unknown> = {
				merchant_id: targetMerchant,
				order_type: 'delivery',
				items: [],
				prescription_url: rxUrl,
				prescription_digital: rxDigitalText,
				delivery_address: rxOrderAddress.trim(),
				delivery_lat: userLocation.lat,
				delivery_lng: userLocation.lng,
				special_instructions:
					rxOrderNotes.trim() ||
					'Prescription medicine order — pharmacist to review & confirm price',
				payment_method: 'cod'
			};
			if (!auth.isLoggedIn) {
				payload.customer_name = rxGuestName.trim() || 'Guest Customer';
				payload.customer_phone = rxGuestPhone.trim();
			}

			const res = await api.post<{
				id: string;
				order_number: string;
				access_token?: string;
				refresh_token?: string;
				user?: any;
			}>('/orders', payload);

			if (res.success && res.data) {
				if (res.data.access_token && res.data.user) {
					auth.setSession({
						access_token: res.data.access_token,
						refresh_token: res.data.refresh_token,
						user: res.data.user
					});
				}
				rxOrderOpen = false;
				rxUrl = '';
				rxDigitalText = '';
				if (typeof localStorage !== 'undefined') {
					localStorage.removeItem('kazi_uploaded_rx');
				}
				toast.success(
					isBn
						? `প্রেসক্রিপশন অর্ডার #${res.data.order_number || ''} পাঠানো হয়েছে! ফার্মাসিস্ট যাচাই করে কনফার্ম করবেন।`
						: `Prescription order #${res.data.order_number || ''} placed! A pharmacist will review and confirm.`
				);
				await goto(`/orders/${res.data.id}`);
			} else {
				toast.error(
					res.error ||
						(isBn ? 'প্রেসক্রিপশন অর্ডার করা যায়নি' : 'Could not place prescription order')
				);
			}
		} catch (err: any) {
			toast.error(
				err?.message ||
					(isBn ? 'প্রেসক্রিপশন অর্ডার করতে সমস্যা হয়েছে' : 'Failed to submit prescription order')
			);
		} finally {
			submittingRxOrder = false;
		}
	}

	onMount(async () => {
		if (typeof localStorage !== 'undefined') {
			try {
				const raw = localStorage.getItem('kazi_uploaded_rx');
				if (raw) {
					const parsed = JSON.parse(raw);
					if (parsed?.url) rxUrl = parsed.url;
					if (parsed?.digital) rxDigitalText = parsed.digital;
				}
			} catch {
				// ignore
			}
		}
		try {
			const vis = await api.get<{ rules?: Array<{ vertical: string; country: string; enabled: boolean }> }>('/ai/vertical-visibility');
			if (vis.success && vis.data?.rules) {
				const code = (country.code || 'BD').toUpperCase();
				const match = vis.data.rules.find((r) => r.vertical === vertical && (r.country === code || r.country === 'ALL'));
				if (match && match.enabled === false) {
					verticalPausedInCountry = true;
				}
			}
		} catch {
			// default enabled
		}
		await loadStores();
	});
</script>

<div class="max-w-7xl mx-auto px-4 py-8 space-y-8">
	<!-- Hero Banner -->
	<div class="relative overflow-hidden rounded-3xl bg-gradient-to-r {accent} text-white p-7 sm:p-12 shadow-xl flex flex-col md:flex-row md:items-center justify-between gap-8">
		{#if vertical === 'pharmacy'}
			<div
				class="absolute inset-0 bg-cover bg-center opacity-20 pointer-events-none"
				style="background-image: url('https://images.unsplash.com/photo-1587854692152-cbe660dbde88?auto=format&fit=crop&w=1600&q=80');"
			></div>
			<div class="absolute inset-0 bg-gradient-to-r from-[#041813]/95 via-[#072B22]/85 to-[#041813]/75 pointer-events-none"></div>
		{/if}
		<div class="relative z-10 space-y-4 max-w-2xl">
			<Badge class="bg-[#00EB79]/20 text-[#00EB79] border-[#00EB79]/30 text-xs font-bold px-3 py-1">
				<Zap class="w-3.5 h-3.5 mr-1.5" /> {displayBadge}
			</Badge>
			<h1 class="text-3xl sm:text-5xl font-black tracking-tight leading-tight">{displayTitle}</h1>
			<p class="text-sm sm:text-base text-white/85 leading-relaxed">{displaySubtitle}</p>
			{#if vertical === 'pharmacy'}
				<div class="flex flex-wrap items-center gap-2.5 pt-1 text-xs font-bold text-emerald-100">
					<span class="px-3 py-1.5 rounded-xl bg-white/10 border border-white/10 backdrop-blur-sm">⚡ {isBn ? '২৪/৭ এক্সপ্রেস ডেলিভারি' : '24/7 Express Delivery'}</span>
					<span class="px-3 py-1.5 rounded-xl bg-white/10 border border-white/10 backdrop-blur-sm">🔒 {isBn ? 'এনক্রিপ্টেড প্রেসক্রিপশন প্রাইভেসি' : 'Encrypted Prescription Privacy'}</span>
					<span class="px-3 py-1.5 rounded-xl bg-white/10 border border-white/10 backdrop-blur-sm">🏥 {isBn ? 'ভেরিফায়েড ফার্মেসি' : 'Verified Pharmacies'}</span>
				</div>
			{/if}
		</div>
		{#if allowPrescription}
			<div class="relative z-10 flex flex-col sm:flex-row md:flex-col gap-3 shrink-0">
				<label class="px-6 py-4 rounded-2xl bg-[#00EB79] hover:bg-[#00d46d] text-[#04110D] font-black text-xs sm:text-sm flex items-center justify-center gap-2 shadow-lg shadow-[#00EB79]/20 cursor-pointer transition-all">
					<input type="file" accept="image/*,.pdf" class="hidden" onchange={handleRxUpload} />
					<Upload class="w-4 h-4" />
					<span>
						{uploadingRx
							? t('uploading')
							: rxUrl
								? t('prescription_uploaded')
								: t('upload_prescription')}
					</span>
				</label>
			</div>
		{/if}
	</div>

	{#if verticalPausedInCountry}
		<div class="p-6 rounded-2xl bg-amber-50 border border-amber-200 text-amber-900 text-center space-y-1">
			<p class="text-sm font-black">{isBn ? 'এই সার্ভিসটি বর্তমানে আপনার এলাকায় অ্যাডমিন কর্তৃক সাময়িকভাবে বন্ধ রাখা হয়েছে' : 'This service is currently paused in your region by Admin'}</p>
			<p class="text-xs opacity-80">{isBn ? 'অনুগ্রহ করে অন্য ক্যাটাগরি দেখুন বা পরে চেষ্টা করুন।' : 'Please check back later or switch region.'}</p>
		</div>
	{/if}

	{#if rxUrl}
		<div class="p-4 rounded-2xl bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800 space-y-3">
			<div class="flex flex-col sm:flex-row sm:items-center gap-4">
				<a href={rxUrl} target="_blank" rel="noopener noreferrer" class="w-24 h-24 rounded-xl overflow-hidden border border-emerald-300 bg-white shrink-0 block shadow-xs">
					<img src={rxUrl} alt="Prescription preview" class="w-full h-full object-cover" />
				</a>
				<div class="flex-1 min-w-0 space-y-1.5">
					<div class="flex items-center gap-2 text-emerald-800 dark:text-emerald-300 text-xs font-bold">
						<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" />
						<span>{t('your_prescription_has_been_safely_received_a_verif')}</span>
					</div>
					{#if scanningRx}
						<p class="text-[11px] text-emerald-700/80 animate-pulse">
							{isBn ? 'এআই দিয়ে প্রেসক্রিপশন ডিজিটাল টেক্সটে রূপান্তর হচ্ছে...' : 'Digitizing prescription with AI...'}
						</p>
					{:else if rxDigitalText}
						<div class="text-[11px] text-slate-700 dark:text-slate-200 bg-white/80 dark:bg-slate-900/70 border border-emerald-200/80 rounded-xl p-2.5 whitespace-pre-line max-h-28 overflow-y-auto">
							{rxDigitalText}
						</div>
					{/if}
				</div>
				<div class="flex flex-wrap sm:flex-col gap-2 shrink-0">
					<button
						type="button"
						onclick={openRxOrderModal}
						class="px-4 py-2.5 rounded-xl bg-[#00EB79] hover:bg-[#00d46d] text-[#04110D] text-xs font-black cursor-pointer transition-all shadow-md shadow-[#00EB79]/20 flex items-center justify-center gap-1.5"
					>
						<ShoppingBag class="w-3.5 h-3.5" />
						<span>{isBn ? 'ওষুধ অর্ডার করুন' : 'Order Prescription'}</span>
					</button>
					<label class="px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-emerald-300 text-emerald-700 dark:text-emerald-300 text-[11px] font-bold cursor-pointer hover:bg-emerald-100/60 text-center">
						<input type="file" accept="image/*,.pdf" class="hidden" onchange={handleRxUpload} />
						{isBn ? 'ছবি বদলান' : 'Edit / Replace'}
					</label>
					<button
						type="button"
						onclick={removeRxImage}
						class="px-3 py-2 rounded-xl bg-rose-50 border border-rose-200 text-rose-600 text-[11px] font-bold cursor-pointer hover:bg-rose-100"
					>
						{isBn ? 'মুছে ফেলুন' : 'Delete'}
					</button>
				</div>
			</div>
		</div>
	{/if}

	<!-- Search & Category Filter -->
	<div class="flex flex-col sm:flex-row gap-3 items-stretch sm:items-center justify-between">
		<div class="relative flex-1 max-w-md">
			<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
			<input
				bind:value={query}
				placeholder={t('search_products')}
				class="w-full h-11 pl-10 pr-4 rounded-2xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm"
			/>
		</div>
		<div class="flex items-center gap-2 overflow-x-auto pb-1">
			<button
				type="button"
				onclick={() => (selectedCat = 'all')}
				class="px-3.5 py-1.5 rounded-full text-xs font-bold shrink-0 cursor-pointer transition-all {selectedCat === 'all'
					? 'bg-[#00EB79] text-[#04110D]'
					: 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
			>
				{t('ref_tab_all')}
			</button>
			{#each displayCats as cat}
				<button
					type="button"
					onclick={() => (selectedCat = cat.key)}
					class="px-3.5 py-1.5 rounded-full text-xs font-bold shrink-0 cursor-pointer transition-all {selectedCat === cat.key
						? 'bg-[#00EB79] text-[#04110D]'
						: 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
				>
					{isBn ? cat.bn : cat.en}
				</button>
			{/each}
		</div>
	</div>

	{#if vertical === 'pharmacy'}
		<!-- Real Pharmacy Products Grid -->
		<div class="space-y-4">
			<div class="flex items-center justify-between gap-2">
				<h2 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Pill class="w-5 h-5 text-[#00EB79]" />
					{isBn ? 'ফার্মেসি মেডিসিন ও পণ্য' : 'Pharmacy Medicines & Products'}
				</h2>
				{#if filteredPharmacyProducts.length > 0}
					<span class="text-xs font-semibold text-slate-500 dark:text-slate-400">
						{filteredPharmacyProducts.length} {isBn ? 'টি পণ্য' : 'items'}
					</span>
				{/if}
			</div>

			{#if loading || loadingProducts}
				<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-4">
					{#each Array(10) as _}
						<div class="rounded-2xl border border-slate-200/80 dark:border-white/10 bg-white dark:bg-slate-900 overflow-hidden animate-pulse">
							<div class="h-36 bg-slate-200 dark:bg-white/10"></div>
							<div class="p-3.5 space-y-2.5">
								<div class="h-3 bg-slate-200 dark:bg-white/10 rounded w-1/2"></div>
								<div class="h-4 bg-slate-200 dark:bg-white/10 rounded w-5/6"></div>
								<div class="h-3 bg-slate-200 dark:bg-white/10 rounded w-2/3"></div>
								<div class="h-8 bg-slate-200 dark:bg-white/10 rounded-xl mt-2"></div>
							</div>
						</div>
					{/each}
				</div>
			{:else if filteredPharmacyProducts.length > 0}
				<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-4">
					{#each filteredPharmacyProducts as prod (prod.id)}
						{@const prodImgKey = `prod-${prod.id}`}
						{@const hasProdImg = Boolean(prod.imageUrl) && !brokenImages[prodImgKey]}
						<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 hover:border-[#00EB79]/50 hover:shadow-md transition-all overflow-hidden flex flex-col justify-between group {prod.isAvailable ? '' : 'opacity-65'}">
							<a
								href="/restaurants/{prod.storeSlug}?product={prod.id}"
								class="block relative h-36 w-full overflow-hidden"
							>
								<SmartProductImage
									src={hasProdImg ? prod.imageUrl : ''}
									alt={prod.name}
									mode="smart"
									fallbackIcon={vertical === 'pharmacy' ? 'pill' : 'bag'}
									class="w-full h-full"
									imgClass="group-hover:scale-105"
									onerror={() => markImageBroken(prodImgKey)}
								/>
								<Badge
									variant="outline"
									class="absolute top-2.5 left-2.5 bg-white/90 dark:bg-slate-950/85 backdrop-blur-md border-slate-200/80 dark:border-white/10 text-[10px] font-bold text-slate-700 dark:text-slate-200 max-w-[80%] truncate"
								>
									{prod.categoryName}
								</Badge>
								{#if !prod.isAvailable}
									<Badge class="absolute top-2.5 right-2.5 bg-rose-500/90 text-white border-0 text-[10px] font-bold">
										{isBn ? 'স্টক আউট' : 'Out of stock'}
									</Badge>
								{/if}
							</a>

							<CardContent class="p-3.5 flex flex-col justify-between flex-1 space-y-3">
								<div class="space-y-1">
									<a href="/restaurants/{prod.storeSlug}?product={prod.id}" class="block">
										<h3 class="font-bold text-xs sm:text-sm text-slate-900 dark:text-white leading-snug line-clamp-2 group-hover:text-[#00EB79] transition-colors">
											{prod.name}
										</h3>
									</a>
									<a
										href="/restaurants/{prod.storeSlug}"
										class="inline-flex items-center gap-1 text-[11px] text-slate-500 dark:text-slate-400 hover:text-emerald-600 dark:hover:text-emerald-400 transition-colors max-w-full"
									>
										<Store class="w-3 h-3 shrink-0 text-emerald-500" />
										<span class="truncate">{prod.storeName}</span>
									</a>
								</div>

								<div class="flex items-center justify-between gap-2 pt-2 border-t border-slate-100 dark:border-white/10">
									<span class="font-black text-sm text-[#00EB79] font-mono">{formatPrice(prod.price)}</span>
									<Button
										size="sm"
										disabled={!prod.isAvailable}
										onclick={() => addPharmacyProduct(prod)}
										class="h-8 px-2.5 rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-[11px] font-bold cursor-pointer disabled:opacity-50"
									>
										<ShoppingBag class="w-3 h-3 mr-1" /> {t('add')}
									</Button>
								</div>
							</CardContent>
						</Card>
					{/each}
				</div>
			{:else}
				<div class="rounded-2xl border border-dashed border-slate-200 dark:border-white/10 bg-white/60 dark:bg-white/[0.02] p-8 text-center space-y-2">
					<Package class="w-8 h-8 text-emerald-500/70 mx-auto" />
					<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
						{isBn ? 'কোনো ফার্মেসি পণ্য পাওয়া যায়নি' : 'No pharmacy products found'}
					</p>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{query || selectedCat !== 'all'
							? (isBn ? 'অন্য ক্যাটাগরি বা সার্চ দিয়ে চেষ্টা করুন।' : 'Try clearing your search or selecting another category.')
							: (isBn ? 'নিকটস্থ ভেরিফায়েড ফার্মেসি থেকে সরাসরি অর্ডার করতে নিচের স্টোর দেখুন।' : 'Browse verified pharmacies below to order or upload a prescription.')}
					</p>
				</div>
			{/if}
		</div>
	{:else}
		<!-- Express Items Grid -->
		<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-4">
			{#each items as item}
				<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 hover:border-[#00EB79]/50 transition-all">
					<CardContent class="p-4 flex flex-col justify-between h-full space-y-3">
						<div>
							<Badge variant="outline" class="text-[10px] mb-2">{isBn ? item.catBn : item.catEn}</Badge>
							<h3 class="font-bold text-xs text-slate-900 dark:text-white leading-snug">{isBn ? item.nameBn : item.name}</h3>
							<p class="text-[11px] text-slate-400 mt-0.5">{isBn ? item.unitBn : item.unit}</p>
						</div>
						<div class="flex items-center justify-between pt-2 border-t border-slate-100 dark:border-white/10">
							<span class="font-black text-sm text-[#00EB79] font-mono">{formatPrice(item.price)}</span>
							<Button size="sm" onclick={() => quickAdd(item)} class="h-8 px-2.5 rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-[11px] font-bold cursor-pointer">
								<ShoppingBag class="w-3 h-3 mr-1" /> {t('add')}
							</Button>
						</div>
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}

	<!-- Partner Stores Nearby -->
	{#if stores.length > 0}
		<div class="space-y-4">
			<div class="flex items-center justify-between gap-2">
				<h2 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Store class="w-5 h-5 text-[#00EB79]" />
					{t('verified_stores_nearby')}
				</h2>
				<span class="text-xs font-semibold text-slate-500 dark:text-slate-400">
					{stores.length} {isBn ? 'টি স্টোর' : 'stores'}
				</span>
			</div>
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
				{#each stores.slice(0, 9) as st}
					{@const coverUrl = mediaUrl(st.cover_image_url || st.banner_url || st.logo_url)}
					{@const logoSrc = mediaUrl(st.logo_url)}
					{@const coverKey = `store-cover-${st.id}`}
					{@const logoKey = `store-logo-${st.id}`}
					{@const hasCover = Boolean(coverUrl) && !brokenImages[coverKey]}
					{@const hasLogo = Boolean(logoSrc) && !brokenImages[logoKey]}
					<a href="/{vertical === 'pharmacy' ? 'pharmacy/store' : 'restaurants'}/{st.slug || st.id}" class="block group">
						<Card class="rounded-3xl border-slate-200/80 dark:border-white/10 hover:border-[#00EB79]/50 hover:shadow-lg transition-all overflow-hidden h-full flex flex-col justify-between bg-white dark:bg-slate-900/90">
							<!-- Top Cover / Banner -->
							<div class="relative h-40 w-full overflow-hidden bg-gradient-to-br from-teal-600 via-emerald-700 to-emerald-950">
								{#if hasCover}
									<img
										src={coverUrl}
										alt={st.business_name || st.name}
										class="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
										onerror={() => markImageBroken(coverKey)}
									/>
								{:else}
									<div class="w-full h-full flex items-center justify-center bg-gradient-to-br from-teal-500/30 via-emerald-600/30 to-emerald-950/60">
										{#if vertical === 'pharmacy'}
											<Pill class="w-12 h-12 text-white/45" />
										{:else}
											<Store class="w-12 h-12 text-white/45" />
										{/if}
									</div>
								{/if}
								<div class="absolute inset-0 bg-gradient-to-t from-slate-950/80 via-slate-950/15 to-transparent pointer-events-none"></div>

								<!-- Delivery ETA & Verified Badges -->
								<div class="absolute top-3 left-3 flex items-center gap-1.5 pointer-events-none">
									<Badge class="bg-black/65 backdrop-blur-md text-white border-0 text-[10px] font-bold">
										<Clock class="w-3 h-3 text-emerald-400 mr-1" />
										{isBn ? `${st.prep_time_avg || 20} মিনিট` : `${st.prep_time_avg || 20} min`}
									</Badge>
									{#if st.distance_km != null && Number.isFinite(Number(st.distance_km))}
										<Badge class="bg-black/55 backdrop-blur-md text-white border-0 text-[10px] font-bold">
											{Number(st.distance_km).toFixed(1)} km
										</Badge>
									{/if}
								</div>

								<!-- Rating Pill -->
								<div class="absolute top-3 right-3 flex items-center gap-1 px-2 py-1 rounded-xl bg-black/65 backdrop-blur-md text-amber-400 text-xs font-bold">
									<Star class="w-3.5 h-3.5 fill-amber-400 text-amber-400" />
									<span>{st.rating_avg ? Number(st.rating_avg).toFixed(1) : t('new_3')}</span>
								</div>
							</div>

							<CardContent class="p-4 space-y-3 flex-1 flex flex-col justify-between">
								<div class="flex items-start gap-3">
									<!-- Store Logo Badge -->
									<div class="w-11 h-11 rounded-2xl overflow-hidden border border-slate-200 dark:border-white/15 bg-emerald-50 dark:bg-emerald-950/60 flex items-center justify-center shrink-0 shadow-xs">
										{#if hasLogo}
											<img
												src={logoSrc}
												alt={st.business_name || st.name}
												class="w-full h-full object-cover"
												onerror={() => markImageBroken(logoKey)}
											/>
										{:else if vertical === 'pharmacy'}
											<Pill class="w-5 h-5 text-emerald-600 dark:text-emerald-400" />
										{:else}
											<Store class="w-5 h-5 text-emerald-600 dark:text-emerald-400" />
										{/if}
									</div>

									<div class="min-w-0 flex-1">
										<h3 class="font-black text-sm sm:text-base text-slate-900 dark:text-white truncate group-hover:text-[#00EB79] transition-colors">
											{st.business_name || st.name}
										</h3>
										<p class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1 mt-0.5 truncate">
											<MapPin class="w-3 h-3 shrink-0 text-emerald-500" />
											<span class="truncate">{st.full_address || st.city || 'Dhaka, Bangladesh'}</span>
										</p>
									</div>
								</div>

								<div class="flex items-center justify-between pt-2 border-t border-slate-100 dark:border-white/10 text-[11px]">
									<span class="text-emerald-600 dark:text-emerald-400 font-semibold flex items-center gap-1">
										<Clock class="w-3 h-3" />
										{isBn ? `${st.prep_time_avg || 20} মিনিটে ডেলিভারি` : `${st.prep_time_avg || 20} min delivery`}
									</span>
									<span class="font-bold text-slate-700 dark:text-slate-200 inline-flex items-center gap-1 group-hover:text-[#00EB79] transition-colors">
										{isBn ? 'স্টোর দেখুন' : 'Visit Store'}
										<ArrowRight class="w-3 h-3" />
									</span>
								</div>
							</CardContent>
						</Card>
					</a>
				{/each}
			</div>
		</div>
	{/if}
</div>

{#if rxOrderOpen}
	<div
		class="fixed inset-0 z-50 bg-black/70 backdrop-blur-xs flex items-center justify-center p-4"
		role="dialog"
		aria-modal="true"
		aria-label={isBn ? 'প্রেসক্রিপশন অর্ডার করুন' : 'Order Prescription Medicines'}
	>
		<div class="w-full max-w-lg rounded-3xl bg-white dark:bg-[#081A14] border border-slate-200 dark:border-[#00EB79]/25 shadow-2xl overflow-hidden">
			<div class="flex items-center justify-between px-5 py-4 border-b border-slate-200 dark:border-white/10">
				<div class="flex items-center gap-2.5">
					<div class="w-9 h-9 rounded-xl bg-[#00EB79]/15 text-[#00EB79] flex items-center justify-center">
						<Pill class="w-5 h-5" />
					</div>
					<div>
						<h3 class="text-base font-black text-slate-900 dark:text-white">
							{isBn ? 'প্রেসক্রিপশন অনুযায়ী ওষুধ অর্ডার' : 'Order Prescription Medicines'}
						</h3>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{isBn
								? 'ফার্মাসিস্ট প্রেসক্রিপশন যাচাই করে ওষুধের দাম ও ডেলিভারি কনফার্ম করবেন'
								: 'A verified pharmacist will review your prescription & confirm medicine pricing'}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (rxOrderOpen = false)}
					class="p-2 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-white hover:bg-slate-100 dark:hover:bg-white/10 cursor-pointer"
					aria-label="Close"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<form onsubmit={submitRxOrder} class="p-5 space-y-4 max-h-[80vh] overflow-y-auto">
				{#if rxDigitalText}
					<div class="rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 p-3 space-y-1">
						<p class="text-[11px] font-bold text-emerald-600 dark:text-[#00EB79]">
							{isBn ? 'প্রেসক্রিপশনের ওষুধসমূহ:' : 'Detected Medicines:'}
						</p>
						<div class="text-xs text-slate-700 dark:text-slate-200 whitespace-pre-line max-h-28 overflow-y-auto">
							{rxDigitalText}
						</div>
					</div>
				{/if}

				<div class="space-y-1.5">
					<label for="rx-store-select" class="block text-xs font-bold text-slate-700 dark:text-slate-200">
						{isBn ? 'ভেরিফায়েড ফার্মেসি নির্বাচন করুন' : 'Select Verified Pharmacy'}
					</label>
					{#if stores.length > 0}
						<select
							id="rx-store-select"
							bind:value={rxOrderStoreId}
							class="w-full h-11 px-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0D261D] text-sm text-slate-900 dark:text-white"
						>
							{#each stores as st (st.id)}
								<option value={st.id}>
									{st.business_name || st.name} {st.city ? `— ${st.city}` : ''}
								</option>
							{/each}
						</select>
					{:else}
						<p class="text-xs text-amber-600 dark:text-amber-400 bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-800 rounded-xl px-3 py-2.5">
							{isBn
								? 'আপনার বর্তমান লোকেশনে কোনো ভেরিফায়েড ফার্মেসি পাওয়া যায়নি। দয়া করে উপরে থেকে লোকেশন পরিবর্তন করুন।'
								: 'No verified pharmacy found near your current location. Please adjust your delivery location.'}
						</p>
					{/if}
				</div>

				<div class="space-y-1.5">
					<label for="rx-delivery-address" class="block text-xs font-bold text-slate-700 dark:text-slate-200">
						{isBn ? 'ডেলিভারি ঠিকানা' : 'Delivery Address'}
					</label>
					<input
						id="rx-delivery-address"
						type="text"
						required
						bind:value={rxOrderAddress}
						placeholder={isBn ? 'বাসা, রোড ও এলাকার নাম লিখুন' : 'House, road and area details'}
						class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0D261D] text-sm text-slate-900 dark:text-white"
					/>
				</div>

				{#if !auth.isLoggedIn}
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<div class="space-y-1.5">
							<label for="rx-guest-name" class="block text-xs font-bold text-slate-700 dark:text-slate-200">
								{isBn ? 'আপনার নাম' : 'Your Name'}
							</label>
							<input
								id="rx-guest-name"
								type="text"
								bind:value={rxGuestName}
								placeholder={isBn ? 'নাম লিখুন' : 'Full name'}
								class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0D261D] text-sm text-slate-900 dark:text-white"
							/>
						</div>
						<div class="space-y-1.5">
							<label for="rx-guest-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-200">
								{isBn ? 'মোবাইল নম্বর *' : 'Phone Number *'}
							</label>
							<input
								id="rx-guest-phone"
								type="tel"
								required
								bind:value={rxGuestPhone}
								placeholder="01XXXXXXXXX"
								class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0D261D] text-sm text-slate-900 dark:text-white"
							/>
						</div>
					</div>
				{/if}

				<div class="space-y-1.5">
					<label for="rx-order-notes" class="block text-xs font-bold text-slate-700 dark:text-slate-200">
						{isBn ? 'অতিরিক্ত নির্দেশনা (ঐচ্ছিক)' : 'Instructions for Pharmacist (Optional)'}
					</label>
					<textarea
						id="rx-order-notes"
						rows="2"
						bind:value={rxOrderNotes}
						placeholder={isBn ? 'যেমন: সব ওষুধ ফুল কোর্স দিন, বা পাঠানোর আগে কল করবেন' : 'e.g., Send full course, or call to confirm price before dispatch'}
						class="w-full p-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0D261D] text-sm text-slate-900 dark:text-white resize-none"
					></textarea>
				</div>

				<div class="flex items-center justify-between gap-3 pt-2">
					<span class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">
						{isBn ? 'পেমেন্ট: ক্যাশ অন ডেলিভারি (COD)' : 'Payment: Cash on Delivery'}
					</span>
					<div class="flex items-center gap-2">
						<button
							type="button"
							onclick={() => (rxOrderOpen = false)}
							class="px-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-xs font-bold text-slate-600 dark:text-slate-300 cursor-pointer"
						>
							{isBn ? 'বাতিল' : 'Cancel'}
						</button>
						<button
							type="submit"
							disabled={submittingRxOrder || stores.length === 0}
							class="px-5 py-2.5 rounded-xl bg-[#00EB79] hover:bg-[#00d46d] disabled:opacity-50 text-[#04110D] text-xs font-black cursor-pointer transition-all"
						>
							{submittingRxOrder
								? isBn
									? 'পাঠানো হচ্ছে...'
									: 'Submitting...'
								: isBn
									? 'প্রেসক্রিপশন অর্ডার কনফার্ম করুন'
									: 'Confirm Prescription Order'}
						</button>
					</div>
				</div>
			</form>
		</div>
	</div>
{/if}
