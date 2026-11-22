<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { errorCode, errorText, tr } from '../_lib/format';
	import { merchantStore } from '../_lib/merchant.svelte';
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
		Loader2,
		Trash2,
		Star,
		Lock,
		Info,
		Printer
	} from 'lucide-svelte';
	import { silentAutoPrint, generateTestKOT } from '$lib/utils/print';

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
		config?: { min_order_amount?: number; needs_location?: boolean };
		location?: { lat: number; lng: number };
		auto_accept_orders?: boolean;
		auto_print_orders?: boolean;
		auto_print_format?: 'kot' | 'receipt' | 'both';
		auto_print_copies?: number;
		commission_rate: number;
		is_featured?: boolean;
		status?: string;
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
	// null = the field is empty = "clear this value" (sent deliberately as 0 / "")
	let prepTime = $state<number | null>(null);
	let minOrder = $state<number | null>(null);
	let description = $state('');
	let autoAccept = $state(false);
	let autoPrint = $state(false);
	let autoPrintFormat = $state<'kot' | 'receipt' | 'both'>('kot');
	let autoPrintCopies = $state<number>(1);
	let testPrinting = $state(false);
	/** values as loaded from the server, so only what really changed is sent */
	let saved = $state({
		prepTime: 0,
		minOrder: 0,
		description: '',
		autoAccept: false,
		autoPrint: false,
		autoPrintFormat: 'kot' as 'kot' | 'receipt' | 'both',
		autoPrintCopies: 1
	});
	let formErrors = $state<{ prep?: string; min?: string; desc?: string }>({});
	const DESC_MAX = 5000;
	const dirty = $derived(
		(prepTime ?? 0) !== saved.prepTime ||
			(minOrder ?? 0) !== saved.minOrder ||
			description.trim() !== saved.description ||
			autoAccept !== saved.autoAccept ||
			autoPrint !== saved.autoPrint ||
			autoPrintFormat !== saved.autoPrintFormat ||
			autoPrintCopies !== saved.autoPrintCopies
	);
	const storeStatus = $derived(String(restaurant?.status ?? merchantStore.profile?.status ?? '').toLowerCase());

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
				const prep = Number(data.prep_time_avg ?? data.avg_prep_time ?? 0) || 0;
					const min = Number(data.config?.min_order_amount ?? data.min_order_amount ?? 0) || 0;
				prepTime = prep > 0 ? prep : null;
				minOrder = min > 0 ? min : null;
				description = (data.description ?? '').trim();
				autoAccept = data.auto_accept_orders ?? false;
				autoPrint = data.auto_print_orders ?? false;
				autoPrintFormat = (data.auto_print_format as 'kot' | 'receipt' | 'both') || 'kot';
				autoPrintCopies = Number(data.auto_print_copies ?? 1) || 1;
				saved = {
					prepTime: prep,
					minOrder: min,
					description,
					autoAccept: data.auto_accept_orders ?? false,
					autoPrint: data.auto_print_orders ?? false,
					autoPrintFormat: (data.auto_print_format as 'kot' | 'receipt' | 'both') || 'kot',
					autoPrintCopies: Number(data.auto_print_copies ?? 1) || 1
				};
			} else if (resResult.status === 'rejected') {
				toast.error(errorText(resResult.reason, tr('Could not load settings', 'সেটিংস লোড করতে সমস্যা হয়েছে')));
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
			toast.error(tr('Could not load settings', 'সেটিংস লোড করতে সমস্যা হয়েছে'));
		} finally {
			loading = false;
		}
	}

	function validateOps(): boolean {
		const e: { prep?: string; min?: string; desc?: string } = {};
		const prep = prepTime ?? 0;
		if (!Number.isFinite(prep) || prep < 0 || prep > 600 || !Number.isInteger(prep))
			e.prep = tr('Enter whole minutes between 1 and 600 (or leave empty to clear)', '১ থেকে ৬০০ এর মধ্যে পূর্ণ মিনিট দিন (অথবা মুছতে ফাঁকা রাখুন)');
		const min = minOrder ?? 0;
		if (!Number.isFinite(min) || min < 0 || min > 10_000_000)
			e.min = tr('Enter a valid amount (or leave empty for no minimum)', 'সঠিক পরিমাণ দিন (অথবা ন্যূনতম না চাইলে ফাঁকা রাখুন)');
		if (description.length > DESC_MAX) e.desc = tr(`Maximum ${DESC_MAX} characters`, `সর্বোচ্চ ${DESC_MAX} অক্ষর`);
		formErrors = e;
		return !e.prep && !e.min && !e.desc;
	}

	async function saveSettings() {
		if (!merchantId || saving || !dirty) return;
		if (!validateOps()) return;
		// Only changed fields are sent. 0 / "" are deliberate "clear" values (the backend uses pointer fields).
		const body: Record<string, unknown> = {};
		if ((prepTime ?? 0) !== saved.prepTime) body.avg_prep_time = prepTime ?? 0;
		if ((minOrder ?? 0) !== saved.minOrder) body.min_order_amount = minOrder ?? 0;
		if (description.trim() !== saved.description) body.description = description.trim();
		if (autoAccept !== saved.autoAccept) body.auto_accept_orders = autoAccept;
		if (autoPrint !== saved.autoPrint) body.auto_print_orders = autoPrint;
		if (autoPrintFormat !== saved.autoPrintFormat) body.auto_print_format = autoPrintFormat;
		if (autoPrintCopies !== saved.autoPrintCopies) body.auto_print_copies = autoPrintCopies;
		// NOTE: `is_featured` is never sent: only an admin may change it (403 admin_only_field).
		try {
			saving = true;
			await api.put(`/restaurants/${merchantId}`, body);
			saved = {
				prepTime: prepTime ?? 0,
				minOrder: minOrder ?? 0,
				description: description.trim(),
				autoAccept,
				autoPrint,
				autoPrintFormat,
				autoPrintCopies
			};
			description = description.trim();
			merchantStore.patch({
				auto_accept_orders: autoAccept,
				auto_print_orders: autoPrint,
				auto_print_format: autoPrintFormat,
				auto_print_copies: autoPrintCopies
			});
			toast.success(
				body.auto_print_orders === true
					? tr('Saved. Auto-print is now active for new orders.', 'সংরক্ষিত। নতুন অর্ডারে স্বয়ংক্রিয় প্রিন্ট চালু হয়েছে।')
					: body.auto_accept_orders === true
					? tr('Saved. New orders are now accepted automatically.', 'সংরক্ষিত। নতুন অর্ডার এখন স্বয়ংক্রিয়ভাবে গ্রহণ হবে।')
					: tr('Settings saved', 'সেটিংস সংরক্ষিত হয়েছে')
			);
		} catch (e) {
			const code = errorCode(e);
			if (code === 'admin_only_field') {
				toast.error(tr('Only the platform admin can feature a store. Contact support.', 'শুধু অ্যাডমিন স্টোর ফিচার্ড করতে পারেন। সাপোর্টে যোগাযোগ করুন।'));
			} else if (code === 'status_locked') {
				toast.error(errorText(e, tr('The store status cannot be changed right now', 'স্টোরের স্ট্যাটাস এখন পরিবর্তন করা যাবে না')));
			} else {
				toast.error(errorText(e, tr('Could not save settings', 'সেটিংস সংরক্ষণ ব্যর্থ হয়েছে')));
			}
		} finally {
			saving = false;
		}
	}

	async function runTestPrint() {
		try {
			testPrinting = true;
			const sampleHtml = generateTestKOT(restaurant?.business_name || merchantStore.profile?.name || 'KAZI POS');
			await silentAutoPrint(sampleHtml, { title: 'KAZI Test Print', copies: autoPrintCopies });
			toast.success(tr('Test print command sent to thermal printer!', 'থার্মাল প্রিন্টারে টেস্ট প্রিন্ট পাঠানো হয়েছে!'));
		} catch (e) {
			toast.error(tr('Could not trigger test print', 'টেস্ট প্রিন্ট ট্রিগার করা যায়নি'));
		} finally {
			testPrinting = false;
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
			toast.error(tr('Image must be 5 MB or smaller', 'ছবির সাইজ ৫MB এর বেশি হতে পারবে না'));
			input.value = '';
			return;
		}

		const allowed = ['image/jpeg', 'image/png', 'image/webp', 'image/gif'];
		if (!allowed.includes(file.type)) {
			toast.error(tr('Only JPG, PNG, WebP or GIF images are accepted', 'শুধুমাত্র JPG, PNG, WebP বা GIF ফরম্যাট গ্রহণযোগ্য'));
			input.value = '';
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
				toast.error(tr('Image upload failed', 'ছবি আপলোড ব্যর্থ হয়েছে'));
				return;
			}
			await setImage(isLogo ? 'logo_url' : 'cover_image_url', uploadRes.data.url);
			toast.success(isLogo ? tr('Store logo updated', 'রেস্তোরাঁ লোগো আপডেট হয়েছে!') : tr('Cover banner updated', 'ব্যানার ছবি আপডেট হয়েছে!'));
		} catch (e) {
			toast.error(errorText(e, tr('Could not update the image', 'ছবি আপডেট ব্যর্থ হয়েছে')));
		} finally {
			if (isLogo) uploadingLogo = false;
			else uploadingBanner = false;
			input.value = '';
		}
	}

	/** Persist a logo / cover URL ("" clears it) and mirror it to the page and the shared merchant store. */
	async function setImage(field: 'logo_url' | 'cover_image_url', url: string) {
		if (!merchantId) return;
		await api.put(`/restaurants/${merchantId}`, { [field]: url });
		if (restaurant) {
			if (field === 'logo_url') restaurant.logo_url = url;
			else {
				restaurant.cover_image_url = url;
				restaurant.banner_url = url;
			}
		}
		merchantStore.patch(field === 'logo_url' ? { logo_url: url } : { cover_image_url: url });
	}

	let removing = $state<'logo' | 'banner' | null>(null);
	async function removeImage(type: 'logo' | 'banner') {
		if (removing) return;
		removing = type;
		try {
			await setImage(type === 'logo' ? 'logo_url' : 'cover_image_url', '');
			toast.success(type === 'logo' ? tr('Logo removed', 'লোগো সরানো হয়েছে') : tr('Banner removed', 'ব্যানার সরানো হয়েছে'));
		} catch (e) {
			toast.error(errorText(e, tr('Could not remove the image', 'ছবি সরানো যায়নি')));
		} finally {
			removing = null;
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
				<span>{tr('Store operations & settings', 'রেস্তোরাঁ অপারেশন ও সেটিংস')}</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{tr('Prep time, minimum order, auto-accept and payout accounts', 'রান্না ও প্রস্তুতি সময়, মিনিমাম অর্ডার, স্বয়ংক্রিয় অর্ডার গ্রহণ এবং পেআউট অ্যাকাউন্ট কনফিগারেশন')}
			</p>
		</div>

		<Button
			class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-10 px-5 gap-2 shadow-sm shadow-[#5B4DFF]/25 cursor-pointer"
			onclick={saveSettings}
			disabled={saving || loading || !dirty}
		>
			{#if saving}
				<Loader2 class="w-4 h-4 animate-spin" />
			{:else}
				<Save class="w-4 h-4" />
			{/if}
			<span>{saving ? tr('Saving…', 'সংরক্ষণ হচ্ছে...') : dirty ? tr('Save settings', 'সেটিংস সংরক্ষণ করুন') : tr('No changes', 'কোনো পরিবর্তন নেই')}</span>
		</Button>
	</div>

	{#if storeStatus === 'pending'}
		<div class="p-4 rounded-2xl bg-amber-50 border border-amber-200 text-xs text-amber-900 flex items-start gap-2" role="status">
			<Info class="w-4 h-4 shrink-0 mt-0.5" aria-hidden="true" />
			{tr('Your store is awaiting admin approval. You can open or close it once it is approved.', 'আপনার স্টোর অ্যাডমিনের অনুমোদনের অপেক্ষায় আছে। অনুমোদন পেলে স্টোর খুলতে বা বন্ধ করতে পারবেন।')}
		</div>
	{:else if storeStatus === 'suspended'}
		<div class="p-4 rounded-2xl bg-rose-50 border border-rose-200 text-xs text-rose-800 flex items-start gap-2" role="alert">
			<Lock class="w-4 h-4 shrink-0 mt-0.5" aria-hidden="true" />
			{tr('Your store is suspended. Contact support to reactivate it.', 'আপনার স্টোর স্থগিত করা হয়েছে। পুনরায় চালু করতে সাপোর্টে যোগাযোগ করুন।')}
		</div>
	{/if}

	{#if restaurant?.config?.needs_location || (!restaurant?.location?.lat && !restaurant?.location?.lng)}
		<div class="p-4 rounded-2xl bg-amber-50 dark:bg-amber-950/40 border border-amber-300 dark:border-amber-700 text-xs text-amber-900 dark:text-amber-200 flex items-start gap-3 shadow-sm" role="alert">
			<AlertCircle class="w-5 h-5 shrink-0 text-amber-600 dark:text-amber-400 mt-0.5" aria-hidden="true" />
			<div class="space-y-1">
				<p class="font-bold text-sm text-amber-950 dark:text-amber-100">
					{tr('Add your store location so customers and riders can find you', 'আপনার স্টোরের লোকেশন যুক্ত করুন যেন কাস্টমার ও রাইডাররা আপনাকে সহজেই খুঁজে পায়')}
				</p>
				<p class="text-amber-800 dark:text-amber-300">
					{tr('Your store needs an accurate map location to appear in nearby search results and calculate delivery distances.', 'কাছাকাছি সার্চে স্টোর দৃশ্যমান করতে এবং ডেলিভারি দূরত্ব ও ভাড়া সঠিকভাবে নির্ধারণে সঠিক লোকেশন প্রয়োজন।')}
				</p>
			</div>
		</div>
	{/if}

	{#if loading}
		<div class="py-24 text-center">
			<div
				class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
			></div>
			<p class="text-xs font-semibold text-slate-500 dark:text-slate-400" role="status">{tr('Loading settings…', 'সেটিংস লোড হচ্ছে...')}</p>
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
					<span>{tr('Restaurant profile & info', 'রেস্তোরাঁ পরিচিতি ও ইনফো')}</span>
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
						aria-label={tr('Upload store logo', 'লোগো আপলোড করুন')}
						class="relative w-20 h-20 rounded-2xl overflow-hidden border-2 border-dashed border-slate-300 dark:border-slate-700 hover:border-[#5B4DFF] dark:hover:border-violet-400 transition-colors group cursor-pointer shrink-0"
					>
						{#if restaurant.logo_url}
							<img src={restaurant.logo_url} alt={tr('Store logo', 'লোগো')} class="w-full h-full object-cover" />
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
						aria-label={tr('Upload cover banner', 'কভার ব্যানার আপলোড করুন')}
						class="relative flex-1 h-20 rounded-2xl overflow-hidden border-2 border-dashed border-slate-300 dark:border-slate-700 hover:border-[#5B4DFF] dark:hover:border-violet-400 transition-colors group cursor-pointer"
					>
						{#if restaurant.banner_url}
							<img src={restaurant.banner_url} alt={tr('Cover banner', 'ব্যানার')} class="w-full h-full object-cover" />
						{:else}
							<div
								class="w-full h-full bg-slate-50 dark:bg-slate-800 flex flex-col items-center justify-center gap-1"
							>
								<ImagePlus class="w-5 h-5 text-slate-300 dark:text-slate-600" />
								<span class="text-[10px] text-slate-400 dark:text-slate-500 font-medium"
									>{tr('Upload cover banner', 'কভার ব্যানার আপলোড করুন')}</span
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
					{tr('Logo on the left (1:1 ratio), cover banner on the right (16:9 ratio). Maximum 5 MB.', 'বাম দিকে লোগো (১:১ রেশিও), ডানে কভার ব্যানার (১৬:৯ রেশিও)। সর্বোচ্চ ৫MB।')}
				</p>
				{#if restaurant.logo_url || restaurant.banner_url}
					<div class="flex flex-wrap gap-2">
						{#if restaurant.logo_url}
							<button
								type="button"
								onclick={() => removeImage('logo')}
								disabled={removing !== null}
								class="inline-flex items-center gap-1.5 px-3 min-h-10 rounded-xl border border-rose-200 text-rose-600 hover:bg-rose-50 text-[11px] font-bold cursor-pointer disabled:opacity-50"
								aria-label={tr('Remove store logo', 'লোগো সরান')}
							>
								<Trash2 class="w-3.5 h-3.5" aria-hidden="true" />{tr('Remove logo', 'লোগো সরান')}
							</button>
						{/if}
						{#if restaurant.banner_url}
							<button
								type="button"
								onclick={() => removeImage('banner')}
								disabled={removing !== null}
								class="inline-flex items-center gap-1.5 px-3 min-h-10 rounded-xl border border-rose-200 text-rose-600 hover:bg-rose-50 text-[11px] font-bold cursor-pointer disabled:opacity-50"
								aria-label={tr('Remove cover banner', 'ব্যানার সরান')}
							>
								<Trash2 class="w-3.5 h-3.5" aria-hidden="true" />{tr('Remove banner', 'ব্যানার সরান')}
							</button>
						{/if}
					</div>
				{/if}

				<div class="space-y-1.5">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400 block"
						>{tr('Business / Store Name', 'রেস্তোরাঁর প্রাতিষ্ঠানিক নাম')}</span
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
						>{tr('Address & Location', 'ঠিকানা ও লোকেশন')}</span
					>
					<div
						class="text-xs text-slate-700 dark:text-slate-300 p-3 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200/60 dark:border-slate-800 flex items-center gap-2"
					>
						<MapPin class="w-4 h-4 text-slate-400 dark:text-slate-500 shrink-0" />
						<span>{restaurant.full_address || (i18n.isBangla ? 'ধানমন্ডি, ঢাকা' : 'Dhanmondi, Dhaka')}</span>
					</div>
				</div>

				<div class="space-y-1.5">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400 block"
						>{tr('Platform Commission Rate', 'প্ল্যাটফর্ম কমিশন রেট')}</span
					>
					<div
						class="text-xs font-mono font-bold text-emerald-700 dark:text-emerald-300 p-3 rounded-xl bg-emerald-50/60 dark:bg-emerald-500/15 border border-emerald-100 dark:border-emerald-500/30 flex items-center gap-2"
					>
						<Percent class="w-4 h-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
						<span>{restaurant.commission_rate}% ({tr('Standard Merchant Partner Tier', 'স্ট্যান্ডার্ড মার্চেন্ট পার্টনার টিয়ার')})</span>
					</div>
				</div>
			</div>

			<!-- Operational Parameters -->
			<div class="p-6 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs space-y-5">
				<div class="flex items-center gap-2 text-sm font-bold text-slate-900 dark:text-white border-b border-slate-100 dark:border-slate-800 pb-3">
					<Clock class="w-4 h-4 text-amber-500" />
					<span>{tr('Operations', 'অপারেশন প্যারামিটার কনফিগারেশন')}</span>
				</div>

				<div>
					<label for="prep-time-input" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1.5">
						{tr('Average prep time (minutes)', 'গড় রান্নার সময় (মিনিট)')}
					</label>
					<input
						id="prep-time-input"
						type="number"
						min="0"
						max="600"
						step="1"
						inputmode="numeric"
						bind:value={prepTime}
						oninput={() => (formErrors = { ...formErrors, prep: undefined })}
						aria-invalid={formErrors.prep ? 'true' : undefined}
						aria-describedby="prep-time-help"
						placeholder={tr('Not set', 'সেট করা নেই')}
						class="w-full h-11 px-3 rounded-xl bg-slate-50 dark:bg-slate-950 border text-sm font-medium text-slate-900 dark:text-white focus:bg-white dark:focus:bg-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 {formErrors.prep ? 'border-rose-400' : 'border-slate-200 dark:border-slate-700'}"
					/>
					<p id="prep-time-help" class="text-[11px] mt-1.5 {formErrors.prep ? 'text-rose-600 font-semibold' : 'text-slate-400 dark:text-slate-500'}">
						{formErrors.prep ??
							tr(
								'Customers see an estimated prep time based on this. Leave empty to clear it.',
								'গ্রাহকরা এই সময় অনুযায়ী আনুমানিক প্রস্তুতির সময় দেখবেন। মুছতে ফাঁকা রাখুন।'
							)}
					</p>
				</div>

				<div>
					<label for="min-order-input" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1.5">
						{tr('Minimum order amount (৳)', 'নূন্যতম অর্ডার পরিমাণ (৳)')}
					</label>
					<input
						id="min-order-input"
						type="number"
						min="0"
						step="0.01"
						inputmode="decimal"
						bind:value={minOrder}
						oninput={() => (formErrors = { ...formErrors, min: undefined })}
						aria-invalid={formErrors.min ? 'true' : undefined}
						aria-describedby="min-order-help"
						placeholder={tr('No minimum', 'কোনো ন্যূনতম নেই')}
						class="w-full h-11 px-3 rounded-xl bg-slate-50 dark:bg-slate-950 border text-sm font-medium text-slate-900 dark:text-white focus:bg-white dark:focus:bg-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 {formErrors.min ? 'border-rose-400' : 'border-slate-200 dark:border-slate-700'}"
					/>
					<p id="min-order-help" class="text-[11px] mt-1.5 {formErrors.min ? 'text-rose-600 font-semibold' : 'text-slate-400 dark:text-slate-500'}">
						{formErrors.min ??
							tr(
								'Customers cannot check out below this amount. Leave empty for no minimum.',
								'এই পরিমাণের নিচে কাস্টমার চেকআউট করতে পারবে না। ন্যূনতম না চাইলে ফাঁকা রাখুন।'
							)}
					</p>
				</div>

				<div>
					<label for="desc-input" class="text-xs text-slate-700 dark:text-slate-300 font-bold flex items-center justify-between mb-1.5">
						<span>{tr('Store description', 'রেস্তোরাঁর বিবরণ')}</span>
						<span class="font-mono text-[10px] font-semibold {description.length > DESC_MAX ? 'text-rose-600' : 'text-slate-400'}">{description.length}/{DESC_MAX}</span>
					</label>
					<textarea
						id="desc-input"
						rows="3"
						bind:value={description}
						oninput={() => (formErrors = { ...formErrors, desc: undefined })}
						aria-invalid={formErrors.desc ? 'true' : undefined}
						aria-describedby="desc-help"
						placeholder={tr('Tell customers about your store', 'গ্রাহকদের আপনার স্টোর সম্পর্কে জানান')}
						class="w-full px-3 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-950 border text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 {formErrors.desc ? 'border-rose-400' : 'border-slate-200 dark:border-slate-700'}"
					></textarea>
					<div class="flex items-center justify-between gap-2 mt-1.5">
						<p id="desc-help" class="text-[11px] {formErrors.desc ? 'text-rose-600 font-semibold' : 'text-slate-400 dark:text-slate-500'}">
							{formErrors.desc ?? tr('Empty the box and save to remove the description.', 'বিবরণ মুছতে বক্স খালি করে সংরক্ষণ করুন।')}
						</p>
						{#if description}
							<button type="button" onclick={() => (description = '')} class="text-[11px] font-bold text-rose-600 hover:underline cursor-pointer min-h-8 shrink-0">
								{tr('Clear', 'মুছুন')}
							</button>
						{/if}
					</div>
				</div>

				<div class="pt-4 border-t border-slate-100 dark:border-slate-800 space-y-2">
					<div class="flex items-center justify-between gap-4">
						<div>
							<div id="auto-accept-label" class="text-xs font-bold text-slate-900 dark:text-white">
								{tr('Auto-accept orders', 'স্বয়ংক্রিয় অর্ডার গ্রহণ (Auto-Accept)')}
							</div>
							<div id="auto-accept-help" class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
								{tr(
									'New orders are confirmed instantly; online-payment orders are confirmed after the payment succeeds.',
									'নতুন অর্ডার সঙ্গে সঙ্গে নিশ্চিত হবে; অনলাইন পেমেন্টের অর্ডার পেমেন্ট সফল হওয়ার পর নিশ্চিত হবে।'
								)}
							</div>
						</div>
						<Switch checked={autoAccept} onCheckedChange={(v) => (autoAccept = v)} aria-labelledby="auto-accept-label" aria-describedby="auto-accept-help" />
					</div>
					{#if autoAccept}
						<p class="text-[11px] text-amber-800 bg-amber-50 border border-amber-200 rounded-xl px-3 py-2 flex items-start gap-1.5">
							<Info class="w-3.5 h-3.5 shrink-0 mt-0.5" aria-hidden="true" />
							{tr(
								'You will still hear the new-order sound and can cancel an order from the dashboard.',
								'আপনি তবুও নতুন অর্ডারের সাউন্ড শুনবেন এবং ড্যাশবোর্ড থেকে অর্ডার বাতিল করতে পারবেন।'
							)}
						</p>
					{/if}
				</div>

				<!-- Thermal Printer & Auto-Print Settings -->
				<div class="pt-4 border-t border-slate-100 dark:border-slate-800 space-y-3">
					<div class="flex items-center justify-between gap-4">
						<div class="space-y-0.5">
							<div class="flex items-center gap-2">
								<Printer class="w-4 h-4 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
								<div id="auto-print-label" class="text-xs font-bold text-slate-900 dark:text-white">
									{tr('Auto-Print Orders (POS / KOT)', 'স্বয়ংক্রিয় রসিদ ও কিচেন টিকিট প্রিন্ট (Auto-Print)')}
								</div>
								{#if autoPrint}
									<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-full text-[10px] font-black bg-emerald-100 text-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300">
										<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
										{tr('Active', 'চালু')}
									</span>
								{/if}
							</div>
							<div id="auto-print-help" class="text-[11px] text-slate-500 dark:text-slate-400">
								{tr(
									'Automatically prints kitchen ticket (KOT) or customer receipt when a new order arrives.',
									'নতুন অর্ডার আসামাত্রই কাউন্টার বা কিচেনের থার্মাল প্রিন্টারে স্বয়ংক্রিয়ভাবে টিকিট প্রিন্ট হবে।'
								)}
							</div>
						</div>
						<Switch checked={autoPrint} onCheckedChange={(v) => (autoPrint = v)} aria-labelledby="auto-print-label" aria-describedby="auto-print-help" />
					</div>

					{#if autoPrint}
						<div class="p-3.5 rounded-2xl bg-slate-50/80 dark:bg-slate-900/60 border border-slate-200/80 dark:border-slate-800 space-y-3.5 transition-all">
							<!-- Format Selector -->
							<div>
								<div class="text-[11px] font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
									{tr('Print Format', 'প্রিন্ট ফরম্যাট')}
								</div>
								<div class="grid grid-cols-3 gap-2">
									<button
										type="button"
										onclick={() => (autoPrintFormat = 'kot')}
										class="px-2.5 py-2 rounded-xl text-xs font-semibold border text-center transition-all cursor-pointer {autoPrintFormat === 'kot'
											? 'bg-emerald-600 text-white border-emerald-600 shadow-xs'
											: 'bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-slate-300'}"
									>
										<div class="font-bold">KOT</div>
										<div class="text-[10px] opacity-80">{tr('Kitchen Ticket', 'রান্নাঘর টিকিট')}</div>
									</button>
									<button
										type="button"
										onclick={() => (autoPrintFormat = 'receipt')}
										class="px-2.5 py-2 rounded-xl text-xs font-semibold border text-center transition-all cursor-pointer {autoPrintFormat === 'receipt'
											? 'bg-emerald-600 text-white border-emerald-600 shadow-xs'
											: 'bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-slate-300'}"
									>
										<div class="font-bold">{tr('Receipt', 'রসিদ')}</div>
										<div class="text-[10px] opacity-80">{tr('Customer Bill', 'গ্রাহক রসিদ')}</div>
									</button>
									<button
										type="button"
										onclick={() => (autoPrintFormat = 'both')}
										class="px-2.5 py-2 rounded-xl text-xs font-semibold border text-center transition-all cursor-pointer {autoPrintFormat === 'both'
											? 'bg-emerald-600 text-white border-emerald-600 shadow-xs'
											: 'bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-slate-300'}"
									>
										<div class="font-bold">{tr('Both', 'উভয়')}</div>
										<div class="text-[10px] opacity-80">{tr('KOT + Receipt', 'KOT ও রসিদ')}</div>
									</button>
								</div>
							</div>

							<!-- Copies & Test Print Row -->
							<div class="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-slate-200/60 dark:border-slate-800/80">
								<div class="flex items-center gap-2">
									<span class="text-[11px] font-semibold text-slate-700 dark:text-slate-300">
										{tr('Copies per order:', 'প্রতি অর্ডারে কপি:')}
									</span>
									<div class="inline-flex rounded-lg border border-slate-200 dark:border-slate-700 p-0.5 bg-white dark:bg-slate-800">
										<button
											type="button"
											onclick={() => (autoPrintCopies = 1)}
											class="px-2.5 py-0.5 text-xs font-bold rounded-md transition-all cursor-pointer {autoPrintCopies === 1
												? 'bg-emerald-600 text-white shadow-xs'
												: 'text-slate-600 dark:text-slate-400 hover:text-slate-900'}"
										>
											১টি
										</button>
										<button
											type="button"
											onclick={() => (autoPrintCopies = 2)}
											class="px-2.5 py-0.5 text-xs font-bold rounded-md transition-all cursor-pointer {autoPrintCopies === 2
												? 'bg-emerald-600 text-white shadow-xs'
												: 'text-slate-600 dark:text-slate-400 hover:text-slate-900'}"
										>
											২টি
										</button>
									</div>
								</div>

								<!-- Test Print Button -->
								<Button
									type="button"
									variant="outline"
									size="sm"
									onclick={runTestPrint}
									disabled={testPrinting}
									class="h-8 text-xs font-bold border-emerald-300 text-emerald-800 dark:text-emerald-300 dark:border-emerald-800 hover:bg-emerald-50 dark:hover:bg-emerald-950/40 rounded-xl"
								>
									{#if testPrinting}
										<Loader2 class="w-3.5 h-3.5 animate-spin mr-1.5" />
									{:else}
										<Printer class="w-3.5 h-3.5 mr-1.5" />
									{/if}
									{tr('Test Print', 'টেস্ট প্রিন্ট পাঠান')}
								</Button>
							</div>

							<!-- Kiosk Mode Help Box -->
							<div class="p-2.5 rounded-xl bg-blue-50/70 dark:bg-blue-950/30 border border-blue-200/80 dark:border-blue-900/60 text-[11px] text-blue-900 dark:text-blue-300 space-y-1">
								<div class="font-bold flex items-center gap-1.5">
									<Info class="w-3.5 h-3.5 text-blue-600 dark:text-blue-400 shrink-0" />
									<span>{tr('Silent POS Printing (Chrome Kiosk Mode):', 'সাইলেন্ট পিওএস প্রিন্টিং (ক্রোম কিয়স্ক মোড):')}</span>
								</div>
								<p class="text-[10.5px] text-blue-800/90 dark:text-blue-300/90 leading-relaxed">
									{tr(
										'To print tickets directly without showing print dialogs on your POS device, launch Google Chrome with the command below:',
										'কাউন্টারের থার্মাল প্রিন্টারে কোনো প্রিন্ট ডায়লগ ছাড়াই সরাসরি প্রিন্ট করতে Google Chrome এই কমান্ডে ওপেন করুন:'
									)}
								</p>
								<code class="block font-mono text-[10px] bg-white/80 dark:bg-slate-900 px-2 py-1 rounded-md text-blue-950 dark:text-blue-200 border border-blue-200 dark:border-blue-800 select-all overflow-x-auto">
									chrome.exe --kiosk --kiosk-printing http://localhost:3000/merchant/orders
								</code>
							</div>
						</div>
					{/if}
				</div>

				<div class="pt-4 border-t border-slate-100 dark:border-slate-800">
					<div class="flex items-center gap-2 text-xs font-bold text-slate-900 dark:text-white">
						<Star class="w-4 h-4 text-amber-500" aria-hidden="true" />
						<span>{tr('Featured placement', 'ফিচার্ড প্লেসমেন্ট')}</span>
						<span class="ml-auto inline-flex items-center gap-1 text-[10px] font-black px-2 py-0.5 rounded-full {restaurant.is_featured ? 'bg-amber-100 text-amber-800' : 'bg-slate-100 text-slate-500'}">
							<Lock class="w-3 h-3" aria-hidden="true" />
							{restaurant.is_featured ? tr('Featured', 'ফিচার্ড') : tr('Not featured', 'ফিচার্ড নয়')}
						</span>
					</div>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
						{tr('Contact admin to feature your store. This cannot be changed here.', 'আপনার স্টোর ফিচার্ড করতে অ্যাডমিনের সাথে যোগাযোগ করুন। এখান থেকে পরিবর্তন করা যায় না।')}
					</p>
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
