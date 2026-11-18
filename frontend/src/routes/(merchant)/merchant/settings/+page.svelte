<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Settings,
		Store,
		Clock,
		Save,
		Building2,
		MapPin,
		Percent,
		Camera,
		ImagePlus,
		RefreshCw,
		Wallet,
		Landmark,
		Smartphone,
		ArrowUpRight,
		CheckCircle2,
		AlertCircle,
		Loader2
	} from 'lucide-svelte';

	interface RestaurantDetails {
		id: string;
		business_name: string;
		description: string;
		full_address: string;
		logo_url: string;
		cover_image_url?: string;
		banner_url?: string;
		prep_time_avg?: number;
		avg_prep_time?: number;
		min_order_amount?: number;
		config?: { min_order_amount?: number };
		auto_accept_orders?: boolean;
		commission_rate: number;
	}

	type PayoutMethod = 'bkash' | 'nagad' | 'rocket' | 'bank' | 'wallet';

	interface MerchantPayoutAccount {
		default_method?: string; // 'bkash' | 'nagad' | 'rocket' | 'bank' | 'wallet'
		bkash_number?: string;
		nagad_number?: string;
		rocket_number?: string;
		bank_name?: string;
		bank_branch?: string;
		bank_account_number?: string;
		bank_account_name?: string;
		routing_number?: string;
	}

	const PAYOUT_METHODS: {
		id: PayoutMethod;
		labelBn: string;
		labelEn: string;
		hintBn: string;
		hintEn: string;
		accent: string;
	}[] = [
		{
			id: 'bkash',
			labelBn: 'বিকাশ',
			labelEn: 'bKash',
			hintBn: '১১ ডিজিট নম্বর',
			hintEn: '11-digit MFS',
			accent: 'border-pink-500 bg-pink-50/80 text-pink-700 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/60'
		},
		{
			id: 'nagad',
			labelBn: 'নগদ',
			labelEn: 'Nagad',
			hintBn: '১১ ডিজিট নম্বর',
			hintEn: '11-digit MFS',
			accent: 'border-orange-500 bg-orange-50/80 text-orange-700 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/60'
		},
		{
			id: 'rocket',
			labelBn: 'রকেট',
			labelEn: 'Rocket',
			hintBn: '১১–১২ ডিজিট',
			hintEn: '11–12 digits',
			accent: 'border-purple-500 bg-purple-50/80 text-purple-700 dark:bg-purple-500/15 dark:text-purple-300 dark:border-purple-500/60'
		},
		{
			id: 'bank',
			labelBn: 'ব্যাংক ট্রান্সফার',
			labelEn: 'Bank Transfer',
			hintBn: 'সরাসরি ব্যাংক',
			hintEn: 'Direct EFT/NPSB',
			accent: 'border-indigo-500 bg-indigo-50/80 text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300 dark:border-indigo-500/60'
		},
		{
			id: 'wallet',
			labelBn: 'কাজী ওয়ালেট',
			labelEn: 'KAZI Wallet',
			hintBn: 'তাৎক্ষণিক ক্রেডিট',
			hintEn: 'Instant balance',
			accent: 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300 dark:border-violet-400/60'
		}
	];

	let merchantId = $state<string | null>(null);
	let restaurant = $state<RestaurantDetails | null>(null);
	let loading = $state(true);
	let saving = $state(false);
	let savingPayout = $state(false);
	let uploadingLogo = $state(false);
	let uploadingBanner = $state(false);
	let logoInputEl = $state<HTMLInputElement | null>(null);
	let bannerInputEl = $state<HTMLInputElement | null>(null);
	let prepTime = $state(25);
	let minOrder = $state(150);
	let autoAccept = $state(false);

	// Payout & Bank Account state
	let defaultMethod = $state<PayoutMethod>('bkash');
	let bkashNumber = $state('');
	let nagadNumber = $state('');
	let rocketNumber = $state('');
	let bankName = $state('');
	let bankBranch = $state('');
	let bankAccountNumber = $state('');
	let bankAccountName = $state('');
	let routingNumber = $state('');

	function normalizeDigits(val: string): string {
		return val.replace(/[\s-]/g, '').trim();
	}

	function isValidBd11(val: string): boolean {
		const cleaned = normalizeDigits(val);
		return /^01[3-9]\d{8}$/.test(cleaned);
	}

	function isValidRocket(val: string): boolean {
		const cleaned = normalizeDigits(val);
		return /^01[3-9]\d{8,9}$/.test(cleaned);
	}

	const bkashInvalid = $derived(
		bkashNumber.trim().length > 0 && !isValidBd11(bkashNumber)
	);
	const nagadInvalid = $derived(
		nagadNumber.trim().length > 0 && !isValidBd11(nagadNumber)
	);
	const rocketInvalid = $derived(
		rocketNumber.trim().length > 0 && !isValidRocket(rocketNumber)
	);

	function toValidPayoutMethod(val: string | undefined): PayoutMethod {
		const m = (val || '').toLowerCase();
		if (m === 'bkash' || m === 'nagad' || m === 'rocket' || m === 'bank' || m === 'wallet') {
			return m;
		}
		return 'bkash';
	}

	async function loadSettings() {
		try {
			loading = true;
			const [resResult, payoutResult] = await Promise.allSettled([
				api.get<RestaurantDetails>('/restaurants/my'),
				api.get<MerchantPayoutAccount>('/restaurants/my/payout-accounts')
			]);

			if (resResult.status === 'fulfilled' && resResult.value.success && resResult.value.data) {
				const data = resResult.value.data;
				merchantId = data.id;
				restaurant = {
					...data,
					banner_url: data.cover_image_url || data.banner_url || ''
				};
				prepTime = data.prep_time_avg ?? data.avg_prep_time ?? 25;
				minOrder = data.config?.min_order_amount ?? data.min_order_amount ?? 150;
				autoAccept = data.auto_accept_orders ?? false;
			} else if (resResult.status === 'rejected') {
				toast.error('সেটিংস লোড করতে সমস্যা হয়েছে');
			}

			if (
				payoutResult.status === 'fulfilled' &&
				payoutResult.value.success &&
				payoutResult.value.data
			) {
				const p = payoutResult.value.data;
				defaultMethod = toValidPayoutMethod(p.default_method);
				bkashNumber = p.bkash_number || '';
				nagadNumber = p.nagad_number || '';
				rocketNumber = p.rocket_number || '';
				bankName = p.bank_name || '';
				bankBranch = p.bank_branch || '';
				bankAccountNumber = p.bank_account_number || '';
				bankAccountName = p.bank_account_name || '';
				routingNumber = p.routing_number || '';
			}
		} catch {
			toast.error('সেটিংস লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function saveSettings() {
		if (!merchantId) return;
		try {
			saving = true;
			const [res1, res2] = await Promise.all([
				api.put(`/restaurants/${merchantId}`, {
					avg_prep_time: Number(prepTime) || 20,
					min_order_amount: Number(minOrder) || 0,
					auto_accept_orders: autoAccept
				}),
				api.put('/restaurants/my/settings', {
					auto_accept_orders: autoAccept
				})
			]);

			if (res1.success && res2.success) {
				toast.success('রেস্তোরাঁ কনফিগারেশন সফলভাবে সংরক্ষিত হয়েছে!');
			} else {
				toast.error(res1.error || res2.error || 'সেটিংস সংরক্ষণ ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		} finally {
			saving = false;
		}
	}

	async function savePayoutAccounts() {
		const bkash = normalizeDigits(bkashNumber);
		const nagad = normalizeDigits(nagadNumber);
		const rocket = normalizeDigits(rocketNumber);
		const bName = bankName.trim();
		const bBranch = bankBranch.trim();
		const bAccNum = bankAccountNumber.trim();
		const bAccName = bankAccountName.trim();
		const bRouting = routingNumber.trim();

		if (bkash && !isValidBd11(bkash)) {
			toast.error(
				i18n.isBangla
					? 'সঠিক ১১ ডিজিটের বিকাশ নম্বর দিন (যেমন: 017XXXXXXXX)'
					: 'Please enter a valid 11-digit bKash number (e.g. 017XXXXXXXX)'
			);
			return;
		}
		if (nagad && !isValidBd11(nagad)) {
			toast.error(
				i18n.isBangla
					? 'সঠিক ১১ ডিজিটের নগদ নম্বর দিন (যেমন: 018XXXXXXXX)'
					: 'Please enter a valid 11-digit Nagad number (e.g. 018XXXXXXXX)'
			);
			return;
		}
		if (rocket && !isValidRocket(rocket)) {
			toast.error(
				i18n.isBangla
					? 'সঠিক ১১–১২ ডিজিটের রকেট নম্বর দিন (যেমন: 017XXXXXXXXX)'
					: 'Please enter a valid 11–12 digit Rocket number'
			);
			return;
		}

		if (defaultMethod === 'bkash' && !bkash) {
			toast.error(
				i18n.isBangla
					? 'ডিফল্ট মাধ্যম বিকাশ নির্বাচন করেছেন — অনুগ্রহ করে বিকাশ নম্বর দিন'
					: 'bKash is selected as default — please enter your bKash number'
			);
			return;
		}
		if (defaultMethod === 'nagad' && !nagad) {
			toast.error(
				i18n.isBangla
					? 'ডিফল্ট মাধ্যম নগদ নির্বাচন করেছেন — অনুগ্রহ করে নগদ নম্বর দিন'
					: 'Nagad is selected as default — please enter your Nagad number'
			);
			return;
		}
		if (defaultMethod === 'rocket' && !rocket) {
			toast.error(
				i18n.isBangla
					? 'ডিফল্ট মাধ্যম রকেট নির্বাচন করেছেন — অনুগ্রহ করে রকেট নম্বর দিন'
					: 'Rocket is selected as default — please enter your Rocket number'
			);
			return;
		}
		if (defaultMethod === 'bank' && (!bName || !bAccNum)) {
			toast.error(
				i18n.isBangla
					? 'ব্যাংক ট্রান্সফারের জন্য ব্যাংকের নাম এবং অ্যাকাউন্ট নম্বর আবশ্যক'
					: 'Bank name and account number are required for Bank Transfer'
			);
			return;
		}

		try {
			savingPayout = true;
			const payload: MerchantPayoutAccount = {
				default_method: defaultMethod,
				bkash_number: bkash,
				nagad_number: nagad,
				rocket_number: rocket,
				bank_name: bName,
				bank_branch: bBranch,
				bank_account_number: bAccNum,
				bank_account_name: bAccName,
				routing_number: bRouting
			};

			const res = await api.put<MerchantPayoutAccount>('/restaurants/my/payout-accounts', payload);
			if (res.success) {
				bkashNumber = bkash;
				nagadNumber = nagad;
				rocketNumber = rocket;
				bankName = bName;
				bankBranch = bBranch;
				bankAccountNumber = bAccNum;
				bankAccountName = bAccName;
				routingNumber = bRouting;
				toast.success(
					i18n.isBangla
						? 'পেআউট ও ব্যাংক অ্যাকাউন্ট সফলভাবে সংরক্ষিত হয়েছে!'
						: 'Payout & bank accounts saved successfully!'
				);
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla
							? 'পেআউট অ্যাকাউন্ট সংরক্ষণ ব্যর্থ হয়েছে'
							: 'Failed to save payout accounts')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla
					? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে'
					: 'Unable to connect to the server'
			);
		} finally {
			savingPayout = false;
		}
	}

	async function handleImageUpload(event: Event, type: 'logo' | 'banner') {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !merchantId) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error('ছবির সাইজ ৫MB এর বেশি হতে পারবে না');
			return;
		}

		const allowed = ['image/jpeg', 'image/png', 'image/webp', 'image/gif'];
		if (!allowed.includes(file.type)) {
			toast.error('শুধুমাত্র JPG, PNG, WebP বা GIF ফরম্যাট গ্রহণযোগ্য');
			return;
		}

		const isLogo = type === 'logo';
		if (isLogo) uploadingLogo = true;
		else uploadingBanner = true;

		try {
			const folder = isLogo ? 'restaurants' : 'banners';
			const formData = new FormData();
			formData.append('file', file);

			const uploadRes = await api.upload<{ url: string }>(`/upload?folder=${folder}`, formData);
			if (!uploadRes.success || !uploadRes.data?.url) {
				toast.error('ছবি আপলোড ব্যর্থ হয়েছে');
				return;
			}

			const field = isLogo ? 'logo_url' : 'cover_image_url';
			const updateRes = await api.put<RestaurantDetails>(`/restaurants/${merchantId}`, {
				[field]: uploadRes.data.url
			});
			if (updateRes.success) {
				if (restaurant) {
					if (isLogo) restaurant.logo_url = uploadRes.data.url;
					else {
						restaurant.cover_image_url = uploadRes.data.url;
						restaurant.banner_url = uploadRes.data.url;
					}
				}
				toast.success(isLogo ? 'রেস্তোরাঁ লোগো আপডেট হয়েছে!' : 'ব্যানার ছবি আপডেট হয়েছে!');
			} else {
				toast.error(updateRes.error || 'আপডেট ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভার এরর');
		} finally {
			if (isLogo) uploadingLogo = false;
			else uploadingBanner = false;
			input.value = '';
		}
	}

	onMount(() => {
		loadSettings();
	});
</script>

<svelte:head>
	<title>
		{i18n.isBangla
			? 'রেস্তোরাঁ সেটিংস ও পেআউট অ্যাকাউন্ট | KAZI Merchant'
			: 'Store Settings & Payout Accounts | KAZI Merchant'}
	</title>
</svelte:head>

<div class="space-y-6 max-w-5xl pb-10">
	<!-- Page Header -->
	<div
		class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800"
	>
		<div>
			<h1
				class="text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5"
			>
				<div
					class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-400 flex items-center justify-center shrink-0"
				>
					<Settings class="w-5 h-5" />
				</div>
				<span>রেস্তোরাঁ অপারেশন ও সেটিংস</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				রান্না ও প্রস্তুতি সময়, মিনিমাম অর্ডার, স্বয়ংক্রিয় অর্ডার গ্রহণ এবং পেআউট অ্যাকাউন্ট কনফিগারেশন
			</p>
		</div>

		<Button
			class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-10 px-5 gap-2 shadow-sm shadow-[#5B4DFF]/25 cursor-pointer"
			onclick={saveSettings}
			disabled={saving || loading}
		>
			{#if saving}
				<Loader2 class="w-4 h-4 animate-spin" />
			{:else}
				<Save class="w-4 h-4" />
			{/if}
			<span>{saving ? 'সংরক্ষণ হচ্ছে...' : 'সেটিংস সংরক্ষণ করুন'}</span>
		</Button>
	</div>

	{#if loading}
		<div class="py-24 text-center">
			<div
				class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
			></div>
			<p class="text-xs font-semibold text-slate-500 dark:text-slate-400">সেটিংস লোড হচ্ছে...</p>
		</div>
	{:else if restaurant}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
			<!-- Store Info Card -->
			<div
				class="p-6 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs space-y-5"
			>
				<div
					class="flex items-center gap-2 text-sm font-bold text-slate-900 dark:text-white border-b border-slate-100 dark:border-slate-800 pb-3"
				>
					<Store class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400" />
					<span>রেস্তোরাঁ পরিচিতি ও ইনফো</span>
				</div>

				<!-- Logo & Banner Upload -->
				<input
					type="file"
					accept="image/jpeg,image/png,image/webp,image/gif"
					class="hidden"
					bind:this={logoInputEl}
					onchange={(e) => handleImageUpload(e, 'logo')}
				/>
				<input
					type="file"
					accept="image/jpeg,image/png,image/webp,image/gif"
					class="hidden"
					bind:this={bannerInputEl}
					onchange={(e) => handleImageUpload(e, 'banner')}
				/>

				<div class="flex items-start gap-4">
					<button
						type="button"
						onclick={() => logoInputEl?.click()}
						disabled={uploadingLogo}
						class="relative w-20 h-20 rounded-2xl overflow-hidden border-2 border-dashed border-slate-300 dark:border-slate-700 hover:border-[#5B4DFF] dark:hover:border-violet-400 transition-colors group cursor-pointer shrink-0"
					>
						{#if restaurant.logo_url}
							<img src={restaurant.logo_url} alt="লোগো" class="w-full h-full object-cover" />
						{:else}
							<div
								class="w-full h-full bg-slate-50 dark:bg-slate-800 flex items-center justify-center"
							>
								<Store class="w-6 h-6 text-slate-300 dark:text-slate-600" />
							</div>
						{/if}
						<div
							class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity"
						>
							{#if uploadingLogo}
								<RefreshCw class="w-4 h-4 text-white animate-spin" />
							{:else}
								<Camera class="w-4 h-4 text-white" />
							{/if}
						</div>
					</button>

					<button
						type="button"
						onclick={() => bannerInputEl?.click()}
						disabled={uploadingBanner}
						class="relative flex-1 h-20 rounded-2xl overflow-hidden border-2 border-dashed border-slate-300 dark:border-slate-700 hover:border-[#5B4DFF] dark:hover:border-violet-400 transition-colors group cursor-pointer"
					>
						{#if restaurant.banner_url}
							<img src={restaurant.banner_url} alt="ব্যানার" class="w-full h-full object-cover" />
						{:else}
							<div
								class="w-full h-full bg-slate-50 dark:bg-slate-800 flex flex-col items-center justify-center gap-1"
							>
								<ImagePlus class="w-5 h-5 text-slate-300 dark:text-slate-600" />
								<span class="text-[10px] text-slate-400 dark:text-slate-500 font-medium"
									>কভার ব্যানার আপলোড করুন</span
								>
							</div>
						{/if}
						<div
							class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity"
						>
							{#if uploadingBanner}
								<RefreshCw class="w-4 h-4 text-white animate-spin" />
							{:else}
								<ImagePlus class="w-4 h-4 text-white" />
							{/if}
						</div>
					</button>
				</div>
				<p class="text-[11px] text-slate-400 dark:text-slate-500">
					বাম দিকে লোগো (১:১ রেশিও), ডানে কভার ব্যানার (১৬:৯ রেশিও)। সর্বোচ্চ ৫MB।
				</p>

				<div class="space-y-1.5">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400 block"
						>রেস্তোরাঁর প্রাতিষ্ঠানিক নাম</span
					>
					<div
						class="text-sm font-bold text-slate-900 dark:text-white p-3 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200/60 dark:border-slate-800 flex items-center gap-2"
					>
						<Building2 class="w-4 h-4 text-slate-400 dark:text-slate-500 shrink-0" />
						<span>{restaurant.business_name}</span>
					</div>
				</div>

				<div class="space-y-1.5">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400 block"
						>ঠিকানা ও লোকেশন</span
					>
					<div
						class="text-xs text-slate-700 dark:text-slate-300 p-3 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200/60 dark:border-slate-800 flex items-center gap-2"
					>
						<MapPin class="w-4 h-4 text-slate-400 dark:text-slate-500 shrink-0" />
						<span>{restaurant.full_address || 'ধানমন্ডি, ঢাকা'}</span>
					</div>
				</div>

				<div class="space-y-1.5">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400 block"
						>প্ল্যাটফর্ম কমিশন রেট</span
					>
					<div
						class="text-xs font-mono font-bold text-emerald-700 dark:text-emerald-300 p-3 rounded-xl bg-emerald-50/60 dark:bg-emerald-500/15 border border-emerald-100 dark:border-emerald-500/30 flex items-center gap-2"
					>
						<Percent class="w-4 h-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
						<span>{restaurant.commission_rate}% (স্ট্যান্ডার্ড মার্চেন্ট পার্টনার টিয়ার)</span>
					</div>
				</div>
			</div>

			<!-- Operational Parameters -->
			<div
				class="p-6 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs space-y-5"
			>
				<div
					class="flex items-center gap-2 text-sm font-bold text-slate-900 dark:text-white border-b border-slate-100 dark:border-slate-800 pb-3"
				>
					<Clock class="w-4 h-4 text-amber-500" />
					<span>অপারেশন প্যারামিটার কনফিগারেশন</span>
				</div>

				<div>
					<label
						for="prep-time-input"
						class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1.5"
					>
						গড় রান্নার সময় (মিনিট)
					</label>
					<Input
						id="prep-time-input"
						type="number"
						bind:value={prepTime}
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-700 text-xs font-medium text-slate-900 dark:text-white focus:bg-white dark:focus:bg-slate-900 focus:border-[#5B4DFF]"
					/>
					<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1.5">
						গ্রাহকদের অ্যাপে আনুমানিক খাবার প্রস্তুত সময় এই অনুযায়ী ক্যালকুলেট হবে
					</p>
				</div>

				<div>
					<label
						for="min-order-input"
						class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1.5"
					>
						নূন্যতম অর্ডার পরিমাণ (৳)
					</label>
					<Input
						id="min-order-input"
						type="number"
						bind:value={minOrder}
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-700 text-xs font-medium text-slate-900 dark:text-white focus:bg-white dark:focus:bg-slate-900 focus:border-[#5B4DFF]"
					/>
					<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1.5">
						এই পরিমাণের নিচে কাস্টমার কার্ট চেকআউট করতে পারবে না
					</p>
				</div>

				<div
					class="pt-4 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-4"
				>
					<div>
						<div class="text-xs font-bold text-slate-900 dark:text-white">
							স্বয়ংক্রিয় অর্ডার গ্রহণ (Auto-Accept)
						</div>
						<div class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
							নতুন অর্ডার আসামাত্র তাৎক্ষণিক কিচেনে প্রসেসিং শুরু হবে
						</div>
					</div>
					<Switch checked={autoAccept} onCheckedChange={(v) => (autoAccept = v)} />
				</div>
			</div>
		</div>

		<!-- Payout & Bank Account Configuration Card -->
		<section
			id="payout-accounts"
			class="scroll-mt-24 p-6 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs space-y-6"
		>
			<div
				class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-slate-100 dark:border-slate-800 pb-4"
			>
				<div class="flex items-start gap-3">
					<div
						class="w-10 h-10 rounded-xl bg-emerald-500/10 dark:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0"
					>
						<Wallet class="w-5 h-5" />
					</div>
					<div>
						<h2 class="text-base font-black text-slate-900 dark:text-white">
							{i18n.isBangla
								? 'পেআউট ও ব্যাংক অ্যাকাউন্ট সেটিংস'
								: 'Payout & Bank Accounts'}
						</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{i18n.isBangla
								? 'দ্রুত পেআউট রিকোয়েস্টের জন্য আপনার ডিফল্ট মাধ্যম, এমএফএস নম্বর এবং ব্যাংক তথ্য সংরক্ষণ করুন'
								: 'Save your preferred payout method, MFS numbers, and bank account details for faster withdrawals'}
						</p>
					</div>
				</div>

				<a
					href="/merchant/payouts"
					class="inline-flex items-center justify-center gap-1.5 px-3.5 h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/80 text-xs font-bold text-slate-700 dark:text-slate-200 hover:border-[#5B4DFF] hover:text-[#5B4DFF] dark:hover:text-violet-300 transition-colors shrink-0"
				>
					<span>{i18n.isBangla ? 'পেআউট পেজে যান' : 'Go to Payouts'}</span>
					<ArrowUpRight class="w-3.5 h-3.5" />
				</a>
			</div>

			<!-- Default Payout Method Selector -->
			<div class="space-y-2.5">
				<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
					{i18n.isBangla ? 'ডিফল্ট পেআউট মাধ্যম নির্বাচন করুন' : 'Default Payout Method'}
				</span>
				<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-2.5">
					{#each PAYOUT_METHODS as method (method.id)}
						{@const isSelected = defaultMethod === method.id}
						<button
							type="button"
							aria-pressed={isSelected}
							onclick={() => (defaultMethod = method.id)}
							class="p-3 rounded-xl border-2 text-left transition-all cursor-pointer {isSelected
								? method.accent + ' shadow-xs'
								: 'border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 text-slate-700 dark:text-slate-300 hover:border-slate-300 dark:hover:border-slate-700'}"
						>
							<div class="flex items-center justify-between gap-1">
								<span class="text-xs font-extrabold truncate">
									{i18n.isBangla ? method.labelBn : method.labelEn}
								</span>
								{#if isSelected}
									<CheckCircle2 class="w-3.5 h-3.5 shrink-0" />
								{/if}
							</div>
							<p class="text-[10px] opacity-75 mt-1 truncate">
								{i18n.isBangla ? method.hintBn : method.hintEn}
							</p>
						</button>
					{/each}
				</div>
			</div>

			<!-- MFS Numbers Section -->
			<div class="space-y-3">
				<div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-200">
					<Smartphone class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400" />
					<span>
						{i18n.isBangla
							? 'মোবাইল ব্যাংকিং (MFS) অ্যাকাউন্ট নম্বর'
							: 'Mobile Financial Services (MFS) Numbers'}
					</span>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
					<!-- bKash -->
					<div class="space-y-1.5">
						<label
							for="payout-bkash-input"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center justify-between"
						>
							<span>{i18n.isBangla ? 'বিকাশ নম্বর (bKash)' : 'bKash Number'}</span>
							{#if defaultMethod === 'bkash'}
								<span
									class="text-[10px] font-bold px-1.5 py-0.5 rounded-md bg-pink-100 dark:bg-pink-500/20 text-pink-700 dark:text-pink-300"
								>
									{i18n.isBangla ? 'ডিফল্ট' : 'Default'}
								</span>
							{/if}
						</label>
						<Input
							id="payout-bkash-input"
							type="tel"
							inputmode="numeric"
							maxlength={14}
							placeholder="017XXXXXXXX"
							bind:value={bkashNumber}
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-950 font-mono text-xs text-slate-900 dark:text-white {bkashInvalid
								? 'border-rose-400 dark:border-rose-500 focus:border-rose-500'
								: 'border-slate-200 dark:border-slate-700 focus:border-[#5B4DFF]'}"
						/>
						{#if bkashInvalid}
							<p class="text-[11px] text-rose-600 dark:text-rose-400 flex items-center gap-1">
								<AlertCircle class="w-3 h-3 shrink-0" />
								<span>
									{i18n.isBangla
										? 'সঠিক ১১ ডিজিট BD নম্বর দিন (01X...)'
										: 'Enter a valid 11-digit BD number (01X...)'}
								</span>
							</p>
						{:else}
							<p class="text-[10px] text-slate-400 dark:text-slate-500">
								{i18n.isBangla ? '১১ ডিজিটের পার্সোনাল বা মার্চেন্ট নম্বর' : '11-digit personal or merchant number'}
							</p>
						{/if}
					</div>

					<!-- Nagad -->
					<div class="space-y-1.5">
						<label
							for="payout-nagad-input"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center justify-between"
						>
							<span>{i18n.isBangla ? 'নগদ নম্বর (Nagad)' : 'Nagad Number'}</span>
							{#if defaultMethod === 'nagad'}
								<span
									class="text-[10px] font-bold px-1.5 py-0.5 rounded-md bg-orange-100 dark:bg-orange-500/20 text-orange-700 dark:text-orange-300"
								>
									{i18n.isBangla ? 'ডিফল্ট' : 'Default'}
								</span>
							{/if}
						</label>
						<Input
							id="payout-nagad-input"
							type="tel"
							inputmode="numeric"
							maxlength={14}
							placeholder="018XXXXXXXX"
							bind:value={nagadNumber}
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-950 font-mono text-xs text-slate-900 dark:text-white {nagadInvalid
								? 'border-rose-400 dark:border-rose-500 focus:border-rose-500'
								: 'border-slate-200 dark:border-slate-700 focus:border-[#5B4DFF]'}"
						/>
						{#if nagadInvalid}
							<p class="text-[11px] text-rose-600 dark:text-rose-400 flex items-center gap-1">
								<AlertCircle class="w-3 h-3 shrink-0" />
								<span>
									{i18n.isBangla
										? 'সঠিক ১১ ডিজিট BD নম্বর দিন (01X...)'
										: 'Enter a valid 11-digit BD number (01X...)'}
								</span>
							</p>
						{:else}
							<p class="text-[10px] text-slate-400 dark:text-slate-500">
								{i18n.isBangla ? '১১ ডিজিটের নগদ অ্যাকাউন্ট নম্বর' : '11-digit Nagad account number'}
							</p>
						{/if}
					</div>

					<!-- Rocket -->
					<div class="space-y-1.5">
						<label
							for="payout-rocket-input"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center justify-between"
						>
							<span>{i18n.isBangla ? 'রকেট নম্বর (Rocket)' : 'Rocket Number'}</span>
							{#if defaultMethod === 'rocket'}
								<span
									class="text-[10px] font-bold px-1.5 py-0.5 rounded-md bg-purple-100 dark:bg-purple-500/20 text-purple-700 dark:text-purple-300"
								>
									{i18n.isBangla ? 'ডিফল্ট' : 'Default'}
								</span>
							{/if}
						</label>
						<Input
							id="payout-rocket-input"
							type="tel"
							inputmode="numeric"
							maxlength={15}
							placeholder="017XXXXXXXXX"
							bind:value={rocketNumber}
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-950 font-mono text-xs text-slate-900 dark:text-white {rocketInvalid
								? 'border-rose-400 dark:border-rose-500 focus:border-rose-500'
								: 'border-slate-200 dark:border-slate-700 focus:border-[#5B4DFF]'}"
						/>
						{#if rocketInvalid}
							<p class="text-[11px] text-rose-600 dark:text-rose-400 flex items-center gap-1">
								<AlertCircle class="w-3 h-3 shrink-0" />
								<span>
									{i18n.isBangla
										? 'সঠিক ১১–১২ ডিজিটের রকেট নম্বর দিন'
										: 'Enter a valid 11–12 digit Rocket number'}
								</span>
							</p>
						{:else}
							<p class="text-[10px] text-slate-400 dark:text-slate-500">
								{i18n.isBangla ? '১১ অথবা ১২ ডিজিটের রকেট নম্বর' : '11 or 12-digit Rocket number'}
							</p>
						{/if}
					</div>
				</div>
			</div>

			<!-- Bank Account Details Subgroup -->
			<div
				class="p-4 sm:p-5 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 space-y-4"
			>
				<div class="flex items-center justify-between gap-2">
					<div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-200">
						<Landmark class="w-4 h-4 text-indigo-600 dark:text-indigo-400" />
						<span>
							{i18n.isBangla
								? 'ব্যাংক অ্যাকাউন্ট তথ্য (EFT / NPSB ট্রান্সফার)'
								: 'Bank Account Details (EFT / NPSB Transfer)'}
						</span>
					</div>
					{#if defaultMethod === 'bank'}
						<span
							class="text-[10px] font-bold px-2 py-0.5 rounded-full bg-indigo-100 dark:bg-indigo-500/20 text-indigo-700 dark:text-indigo-300"
						>
							{i18n.isBangla ? 'ডিফল্ট মাধ্যম' : 'Default Method'}
						</span>
					{/if}
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
					<div class="space-y-1.5">
						<label
							for="payout-bank-name"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
						>
							{i18n.isBangla ? 'ব্যাংকের নাম' : 'Bank Name'}
						</label>
						<Input
							id="payout-bank-name"
							type="text"
							placeholder={i18n.isBangla ? 'যেমন: Dutch-Bangla Bank / City Bank' : 'e.g. Dutch-Bangla Bank'}
							bind:value={bankName}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-white focus:border-[#5B4DFF]"
						/>
					</div>

					<div class="space-y-1.5">
						<label
							for="payout-bank-branch"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
						>
							{i18n.isBangla ? 'শাখার নাম (Branch)' : 'Branch Name'}
						</label>
						<Input
							id="payout-bank-branch"
							type="text"
							placeholder={i18n.isBangla ? 'যেমন: ধানমন্ডি শাখা' : 'e.g. Dhanmondi Branch'}
							bind:value={bankBranch}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-white focus:border-[#5B4DFF]"
						/>
					</div>

					<div class="space-y-1.5">
						<label
							for="payout-bank-routing"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
						>
							{i18n.isBangla ? 'রাউটিং নম্বর (ঐচ্ছিক)' : 'Routing Number (Optional)'}
						</label>
						<Input
							id="payout-bank-routing"
							type="text"
							inputmode="numeric"
							placeholder="090261188"
							bind:value={routingNumber}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 font-mono text-xs text-slate-900 dark:text-white focus:border-[#5B4DFF]"
						/>
					</div>

					<div class="space-y-1.5 sm:col-span-1 lg:col-span-1">
						<label
							for="payout-bank-acc-num"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
						>
							{i18n.isBangla ? 'ব্যাংক অ্যাকাউন্ট নম্বর' : 'Bank Account Number'}
						</label>
						<Input
							id="payout-bank-acc-num"
							type="text"
							placeholder="1234567890123"
							bind:value={bankAccountNumber}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 font-mono text-xs text-slate-900 dark:text-white focus:border-[#5B4DFF]"
						/>
					</div>

					<div class="space-y-1.5 sm:col-span-2 lg:col-span-2">
						<label
							for="payout-bank-acc-name"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
						>
							{i18n.isBangla ? 'অ্যাকাউন্ট হোল্ডারের নাম' : 'Account Holder Name'}
						</label>
						<Input
							id="payout-bank-acc-name"
							type="text"
							placeholder={i18n.isBangla
								? 'ব্যাংকে নিবন্ধিত ব্যক্তি বা প্রতিষ্ঠানের নাম'
								: 'Registered account holder or business name'}
							bind:value={bankAccountName}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-white focus:border-[#5B4DFF]"
						/>
					</div>
				</div>
			</div>

			<!-- Footer Action Bar -->
			<div
				class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-2 border-t border-slate-100 dark:border-slate-800"
			>
				<p class="text-[11px] text-slate-500 dark:text-slate-400">
					{i18n.isBangla
						? 'সংরক্ষিত পেআউট অ্যাকাউন্ট আপনার পরবর্তী পেআউট রিকোয়েস্টে স্বয়ংক্রিয়ভাবে প্রি-ফিল হবে।'
						: 'Saved payout details will automatically pre-fill on your next payout request.'}
				</p>

				<div class="flex items-center gap-2 shrink-0">
					<a
						href="/merchant/payouts"
						class="inline-flex items-center justify-center gap-1.5 px-4 h-10 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700 transition-colors"
					>
						<span>{i18n.isBangla ? 'পেআউট পেজে যান' : 'Go to Payouts'}</span>
						<ArrowUpRight class="w-3.5 h-3.5" />
					</a>

					<Button
						type="button"
						onclick={savePayoutAccounts}
						disabled={savingPayout || loading}
						class="bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-xs font-bold h-10 px-5 gap-2 shadow-sm shadow-emerald-600/20 cursor-pointer"
					>
						{#if savingPayout}
							<Loader2 class="w-4 h-4 animate-spin" />
						{:else}
							<Save class="w-4 h-4" />
						{/if}
						<span>
							{savingPayout
								? i18n.isBangla
									? 'সংরক্ষণ হচ্ছে...'
									: 'Saving...'
								: i18n.isBangla
									? 'পেআউট অ্যাকাউন্ট সংরক্ষণ করুন'
									: 'Save Payout Accounts'}
						</span>
					</Button>
				</div>
			</div>
		</section>
	{/if}
</div>
