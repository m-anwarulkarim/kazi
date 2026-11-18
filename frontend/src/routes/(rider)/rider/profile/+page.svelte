<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		User,
		Bike,
		ShieldCheck,
		Star,
		Phone,
		Save,
		Camera,
		RefreshCw,
		MapPin,
		FileCheck,
		ShieldAlert,
		CheckCircle2,
		Wallet,
		Building2,
		Smartphone,
		ArrowUpRight,
		Landmark
	} from 'lucide-svelte';

	interface DriverProfile {
		id: string;
		user_id: string;
		vehicle_type?: string;
		vehicle_number?: string;
		license_number?: string;
		license_expiry?: string;
		nid_number?: string;
		nid_verified?: boolean;
		status: string;
		is_verified: boolean;
		rating_avg: number;
		rating_count: number;
		total_deliveries: number;
		total_earnings: number;
		sos_contact_name?: string;
		sos_contact_phone?: string;
		created_at: string;
		city?: { id: string; name: string };
		zone?: { id: string; name: string };
		user?: {
			id: string;
			full_name: string;
			phone: string;
			email?: string;
			avatar_url?: string;
		};
	}

	interface DriverPayoutAccount {
		default_method?: string;
		bkash_number?: string;
		nagad_number?: string;
		rocket_number?: string;
		bank_name?: string;
		bank_branch?: string;
		bank_account_number?: string;
		bank_account_name?: string;
		routing_number?: string;
	}

	const VEHICLE_OPTIONS = $derived([
		{ value: 'motorcycle', label: i18n.isBangla ? 'মোটরসাইকেল' : 'Motorcycle' },
		{ value: 'bicycle', label: i18n.isBangla ? 'সাইকেল' : 'Bicycle' },
		{ value: 'ev_bike', label: i18n.isBangla ? 'ইলেকট্রিক বাইক' : 'EV Bike' },
		{ value: 'car', label: i18n.isBangla ? 'কার' : 'Car' },
		{ value: 'ev_car', label: i18n.isBangla ? 'ইলেকট্রিক কার' : 'EV Car' },
		{ value: 'van', label: i18n.isBangla ? 'ভ্যান' : 'Van' },
		{ value: 'truck', label: i18n.isBangla ? 'ট্রাক' : 'Truck' }
	]);

	const PAYOUT_METHODS = $derived([
		{
			value: 'bkash',
			label: i18n.isBangla ? 'বিকাশ' : 'bKash',
			color: 'bg-pink-500',
			icon: Smartphone
		},
		{
			value: 'nagad',
			label: i18n.isBangla ? 'নগদ' : 'Nagad',
			color: 'bg-orange-500',
			icon: Smartphone
		},
		{
			value: 'rocket',
			label: i18n.isBangla ? 'রকেট' : 'Rocket',
			color: 'bg-purple-600',
			icon: Smartphone
		},
		{
			value: 'bank',
			label: i18n.isBangla ? 'ব্যাংক' : 'Bank',
			color: 'bg-blue-600',
			icon: Building2
		},
		{
			value: 'wallet',
			label: i18n.isBangla ? 'কাজী ওয়ালেট' : 'KAZI Wallet',
			color: 'bg-[#5B4DFF]',
			icon: Wallet
		}
	]);

	let driver = $state<DriverProfile | null>(null);
	let loading = $state(true);
	let saving = $state(false);
	let savingPayout = $state(false);
	let uploadingAvatar = $state(false);

	// Profile form fields
	let fullName = $state('');
	let vehicleType = $state('motorcycle');
	let vehicleNumber = $state('');
	let licenseNumber = $state('');
	let licenseExpiry = $state('');
	let nidNumber = $state('');
	let emergencyName = $state('');
	let emergencyPhone = $state('');

	// Payout account form fields
	let defaultMethod = $state('bkash');
	let bkashNumber = $state('');
	let nagadNumber = $state('');
	let rocketNumber = $state('');
	let bankName = $state('');
	let bankBranch = $state('');
	let bankAccountNumber = $state('');
	let bankAccountName = $state('');
	let routingNumber = $state('');

	function vehicleLabel(v?: string): string {
		const found = VEHICLE_OPTIONS.find((o) => o.value === (v || '').toLowerCase());
		return found ? found.label : v || (i18n.isBangla ? 'মোটরসাইকেল' : 'Motorcycle');
	}

	function syncAuthUser(updated: DriverProfile) {
		if (!updated.user || !auth.user) return;
		const nextUser = {
			...auth.user,
			full_name: updated.user.full_name || auth.user.full_name,
			avatar_url: updated.user.avatar_url ?? auth.user.avatar_url
		};
		auth.user = nextUser;
		if (typeof localStorage !== 'undefined') {
			localStorage.setItem('kazi_user', JSON.stringify(nextUser));
		}
	}

	function hydrateForm(d: DriverProfile) {
		fullName = d.user?.full_name ?? auth.user?.full_name ?? '';
		vehicleType = d.vehicle_type || 'motorcycle';
		vehicleNumber = d.vehicle_number ?? '';
		licenseNumber = d.license_number ?? '';
		licenseExpiry = d.license_expiry ? d.license_expiry.slice(0, 10) : '';
		nidNumber = d.nid_number ?? '';
		emergencyName = d.sos_contact_name ?? '';
		emergencyPhone = d.sos_contact_phone ?? '';
	}

	function hydratePayoutForm(p: DriverPayoutAccount) {
		defaultMethod = p.default_method || 'bkash';
		bkashNumber = p.bkash_number ?? '';
		nagadNumber = p.nagad_number ?? '';
		rocketNumber = p.rocket_number ?? '';
		bankName = p.bank_name ?? '';
		bankBranch = p.bank_branch ?? '';
		bankAccountNumber = p.bank_account_number ?? '';
		bankAccountName = p.bank_account_name ?? '';
		routingNumber = p.routing_number ?? '';
	}

	function normalizePhone(val: string): string {
		return val.trim().replace(/[\s-]/g, '');
	}

	function isValidBDPhone(val: string, allowRocket12 = false): boolean {
		const cleaned = normalizePhone(val);
		if (!cleaned) return true;
		const pattern = allowRocket12
			? /^(?:\+?88)?01[3-9]\d{8,9}$/
			: /^(?:\+?88)?01[3-9]\d{8}$/;
		return pattern.test(cleaned);
	}

	async function loadProfile() {
		loading = true;
		const [profileRes, payoutRes] = await Promise.allSettled([
			api.get<DriverProfile>('/logistics/drivers/profile'),
			api.get<DriverPayoutAccount>('/logistics/drivers/payout-accounts')
		]);

		if (profileRes.status === 'fulfilled' && profileRes.value.success && profileRes.value.data) {
			driver = profileRes.value.data;
			hydrateForm(profileRes.value.data);
		} else if (profileRes.status === 'rejected') {
			toast.error(
				i18n.isBangla
					? 'প্রোফাইল লোড করতে সমস্যা হয়েছে'
					: 'Failed to load profile'
			);
		}

		if (payoutRes.status === 'fulfilled' && payoutRes.value.success && payoutRes.value.data) {
			hydratePayoutForm(payoutRes.value.data);
		}

		loading = false;

		if (typeof window !== 'undefined' && window.location.hash === '#payout-accounts') {
			await tick();
			document.getElementById('payout-accounts')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
		}
	}

	async function saveProfile() {
		if (!fullName.trim()) {
			toast.error(i18n.isBangla ? 'আপনার পূর্ণ নাম লিখুন' : 'Please enter your full name');
			return;
		}
		try {
			saving = true;
			const res = await api.put<DriverProfile>('/logistics/drivers/profile', {
				full_name: fullName.trim(),
				vehicle_type: vehicleType,
				vehicle_number: vehicleNumber.trim(),
				license_number: licenseNumber.trim(),
				license_expiry: licenseExpiry.trim(),
				nid_number: nidNumber.trim(),
				emergency_name: emergencyName.trim(),
				emergency_phone: emergencyPhone.trim()
			});
			if (res.success) {
				if (res.data) {
					driver = res.data;
					hydrateForm(res.data);
					syncAuthUser(res.data);
				}
				toast.success(
					i18n.isBangla
						? 'রাইডার তথ্য সফলভাবে আপডেট করা হয়েছে'
						: 'Rider profile updated successfully'
				);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'আপডেট ব্যর্থ হয়েছে' : 'Update failed')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla
					? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে'
					: 'Server connection error'
			);
		} finally {
			saving = false;
		}
	}

	async function savePayoutAccounts() {
		const bn = i18n.isBangla;
		const cleanBkash = normalizePhone(bkashNumber);
		const cleanNagad = normalizePhone(nagadNumber);
		const cleanRocket = normalizePhone(rocketNumber);

		if (cleanBkash && !isValidBDPhone(cleanBkash, false)) {
			toast.error(
				bn
					? 'সঠিক ১১ ডিজিটের বিকাশ নম্বর দিন (যেমন: 017XXXXXXXX)'
					: 'Enter a valid 11-digit bKash number (e.g. 017XXXXXXXX)'
			);
			return;
		}
		if (cleanNagad && !isValidBDPhone(cleanNagad, false)) {
			toast.error(
				bn
					? 'সঠিক ১১ ডিজিটের নগদ নম্বর দিন (যেমন: 018XXXXXXXX)'
					: 'Enter a valid 11-digit Nagad number (e.g. 018XXXXXXXX)'
			);
			return;
		}
		if (cleanRocket && !isValidBDPhone(cleanRocket, true)) {
			toast.error(
				bn
					? 'সঠিক ১১ বা ১২ ডিজিটের রকেট নম্বর দিন (যেমন: 019XXXXXXXXX)'
					: 'Enter a valid 11 or 12-digit Rocket number (e.g. 019XXXXXXXXX)'
			);
			return;
		}

		if (defaultMethod === 'bkash' && !cleanBkash) {
			toast.error(
				bn
					? 'ডিফল্ট মাধ্যম বিকাশ হলে বিকাশ নম্বর দিতে হবে'
					: 'Please enter your bKash number for the selected default method'
			);
			return;
		}
		if (defaultMethod === 'nagad' && !cleanNagad) {
			toast.error(
				bn
					? 'ডিফল্ট মাধ্যম নগদ হলে নগদ নম্বর দিতে হবে'
					: 'Please enter your Nagad number for the selected default method'
			);
			return;
		}
		if (defaultMethod === 'rocket' && !cleanRocket) {
			toast.error(
				bn
					? 'ডিফল্ট মাধ্যম রকেট হলে রকেট নম্বর দিতে হবে'
					: 'Please enter your Rocket number for the selected default method'
			);
			return;
		}
		if (defaultMethod === 'bank' && (!bankName.trim() || !bankAccountNumber.trim())) {
			toast.error(
				bn
					? 'ডিফল্ট মাধ্যম ব্যাংক হলে ব্যাংকের নাম ও অ্যাকাউন্ট নম্বর দিন'
					: 'Please enter bank name and account number for the selected default method'
			);
			return;
		}

		try {
			savingPayout = true;
			const payload: DriverPayoutAccount = {
				default_method: defaultMethod,
				bkash_number: cleanBkash,
				nagad_number: cleanNagad,
				rocket_number: cleanRocket,
				bank_name: bankName.trim(),
				bank_branch: bankBranch.trim(),
				bank_account_number: bankAccountNumber.trim(),
				bank_account_name: bankAccountName.trim(),
				routing_number: routingNumber.trim()
			};

			const res = await api.put<DriverPayoutAccount>(
				'/logistics/drivers/payout-accounts',
				payload
			);

			if (res.success) {
				if (res.data) {
					hydratePayoutForm(res.data);
				}
				toast.success(
					bn
						? 'পেআউট ও ব্যাংক অ্যাকাউন্ট সফলভাবে সংরক্ষণ করা হয়েছে!'
						: 'Payout & bank accounts saved successfully!'
				);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(bn ? 'পেআউট অ্যাকাউন্ট সংরক্ষণ ব্যর্থ হয়েছে' : 'Failed to save payout accounts')
				);
			}
		} catch {
			toast.error(
				bn ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Server connection error'
			);
		} finally {
			savingPayout = false;
		}
	}

	async function handleAvatarUpload(event: Event) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		if (file.size > 5 * 1024 * 1024) {
			toast.error(
				i18n.isBangla
					? 'ছবির সাইজ ৫MB এর বেশি হতে পারবে না'
					: 'Image size must not exceed 5MB'
			);
			return;
		}
		try {
			uploadingAvatar = true;
			const formData = new FormData();
			formData.append('file', file);
			const uploadRes = await api.upload<{ url: string }>(
				'/upload?folder=avatars',
				formData
			);
			if (uploadRes.success && uploadRes.data?.url) {
				const newUrl = uploadRes.data.url;
				const saveRes = await api.put<DriverProfile>(
					'/logistics/drivers/profile',
					{ avatar_url: newUrl }
				);
				if (saveRes.success) {
					if (saveRes.data) {
						driver = saveRes.data;
						syncAuthUser(saveRes.data);
					}
					toast.success(
						i18n.isBangla
							? 'প্রোফাইল ছবি সফলভাবে সংরক্ষণ করা হয়েছে!'
							: 'Profile photo updated!'
					);
				} else {
					toast.error(
						saveRes.message ||
							saveRes.error ||
							(i18n.isBangla ? 'ছবি সংরক্ষণ ব্যর্থ হয়েছে' : 'Failed to save photo')
					);
				}
			} else {
				toast.error(
					uploadRes.message ||
						uploadRes.error ||
						(i18n.isBangla ? 'ছবি আপলোড ব্যর্থ' : 'Photo upload failed')
				);
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভার এরর' : 'Server error');
		} finally {
			uploadingAvatar = false;
			input.value = '';
		}
	}

	onMount(loadProfile);
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'রাইডার প্রোফাইল' : 'Rider Profile'} | KAZI Rider</title>
</svelte:head>

<div class="space-y-6 max-w-5xl">
	<div
		class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800"
	>
		<div>
			<h1
				class="text-2xl font-black text-slate-900 dark:text-slate-100 tracking-tight flex items-center gap-2.5"
			>
				<div
					class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-[#8A7FFF] flex items-center justify-center"
				>
					<User class="w-5 h-5" />
				</div>
				<span>
					{i18n.isBangla ? 'রাইডার প্রোফাইল ও ডকুমেন্টস' : 'Rider Profile & Documents'}
				</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{i18n.isBangla
					? 'ব্যক্তিগত পরিচিতি, ড্রাইভিং লাইসেন্স, এনআইডি, জরুরি যোগাযোগ এবং পেআউট অ্যাকাউন্ট'
					: 'Personal identity, driving license, NID, emergency contact & payout accounts'}
			</p>
		</div>

		<Button
			class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-10 px-5 gap-2 shadow-sm shadow-[#5B4DFF]/25 cursor-pointer"
			onclick={saveProfile}
			disabled={saving || loading || !driver}
		>
			<Save class="w-4 h-4" />
			<span>
				{saving
					? i18n.isBangla ? 'সংরক্ষণ হচ্ছে...' : 'Saving...'
					: i18n.isBangla ? 'প্রোফাইল আপডেট করুন' : 'Save Changes'}
			</span>
		</Button>
	</div>

	{#if loading}
		<div class="py-24 text-center">
			<div
				class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
			></div>
			<p class="text-xs font-semibold text-slate-500 dark:text-slate-400">
				{i18n.isBangla ? 'প্রোফাইল লোড হচ্ছে...' : 'Loading profile...'}
			</p>
		</div>
	{:else if driver}
		<!-- Profile Header Card -->
		<div
			class="p-6 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 shadow-xs flex flex-col sm:flex-row items-center sm:items-start gap-5"
		>
			<label
				class="relative w-20 h-20 rounded-2xl overflow-hidden bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white flex items-center justify-center text-2xl font-black shadow-md shadow-[#5B4DFF]/30 shrink-0 cursor-pointer group"
				title={i18n.isBangla ? 'ছবি পরিবর্তন করুন' : 'Change profile photo'}
			>
				<input
					type="file"
					accept="image/jpeg,image/png,image/webp"
					class="hidden"
					onchange={handleAvatarUpload}
				/>
				{#if driver.user?.avatar_url}
					<img
						src={driver.user.avatar_url}
						alt="Avatar"
						class="w-full h-full object-cover"
					/>
				{:else}
					<span>
						{(driver.user?.full_name || auth.user?.full_name || 'R')
							.charAt(0)
							.toUpperCase()}
					</span>
				{/if}
				<div
					class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity"
				>
					{#if uploadingAvatar}
						<RefreshCw class="w-5 h-5 text-white animate-spin" />
					{:else}
						<Camera class="w-5 h-5 text-white" />
					{/if}
				</div>
			</label>

			<div class="flex-1 text-center sm:text-left space-y-2">
				<div class="flex flex-wrap items-center justify-center sm:justify-start gap-2">
					<h2 class="text-lg font-bold text-slate-900 dark:text-slate-100">
						{driver.user?.full_name || auth.user?.full_name || (i18n.isBangla ? 'রাইডার' : 'Rider')}
					</h2>
					{#if driver.is_verified}
						<Badge
							class="bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/50 dark:text-emerald-300 dark:border-emerald-800/60 text-xs font-bold gap-1"
						>
							<ShieldCheck class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
							<span>{i18n.isBangla ? 'ভেরিফাইড রাইডার' : 'Verified Rider'}</span>
						</Badge>
					{:else}
						<a href="/rider/onboarding">
							<Badge
								class="bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/50 dark:text-amber-300 dark:border-amber-800/60 text-xs font-bold"
							>
								{i18n.isBangla ? 'ভেরিফিকেশন পেন্ডিং' : 'Verification Pending'}
							</Badge>
						</a>
					{/if}
					{#if driver.nid_verified}
						<Badge
							class="bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-950/50 dark:text-blue-300 dark:border-blue-800/60 text-[11px] font-bold gap-1"
						>
							<CheckCircle2 class="w-3 h-3" />
							<span>{i18n.isBangla ? 'NID ভেরিফাইড' : 'NID Verified'}</span>
						</Badge>
					{/if}
				</div>

				<p class="text-xs text-slate-500 dark:text-slate-400">
					{i18n.isBangla ? 'যুক্ত হয়েছেন:' : 'Joined:'}
					{new Date(driver.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US')} •
					{i18n.isBangla
						? `মোট ডেলিভারি: ${formatNumber(driver.total_deliveries)}টি`
						: `Total Deliveries: ${driver.total_deliveries}`}
				</p>

				<div class="flex flex-wrap items-center justify-center sm:justify-start gap-4 pt-1">
					<div class="flex items-center gap-1.5 text-xs text-slate-700 dark:text-slate-300 font-semibold">
						<Star class="w-4 h-4 fill-amber-400 text-amber-400" />
						<span>
							{formatNumber((driver.rating_avg ?? 0).toFixed(1))}
							{i18n.isBangla
								? `রেটিং (${formatNumber(driver.rating_count ?? 0)} রিভিউ)`
								: `Rating (${driver.rating_count ?? 0} reviews)`}
						</span>
					</div>
					<div class="flex items-center gap-1.5 text-xs text-slate-700 dark:text-slate-300 font-semibold">
						<Bike class="w-4 h-4 text-[#5B4DFF] dark:text-[#8A7FFF]" />
						<span>{vehicleLabel(driver.vehicle_type)}</span>
					</div>
					{#if driver.city?.name || driver.zone?.name}
						<div class="flex items-center gap-1.5 text-xs text-slate-700 dark:text-slate-300 font-semibold">
							<MapPin class="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
							<span>
								{[driver.zone?.name, driver.city?.name].filter(Boolean).join(', ')}
							</span>
						</div>
					{/if}
				</div>
			</div>
		</div>

		<!-- Editable Form Grid -->
		<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
			<!-- Personal & Emergency Contact -->
			<div
				class="p-6 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 shadow-xs space-y-4"
			>
				<div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
					<h3 class="text-sm font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
						<Phone class="w-4 h-4 text-[#5B4DFF] dark:text-[#8A7FFF]" />
						<span>{i18n.isBangla ? 'ব্যক্তিগত ও জরুরি যোগাযোগ' : 'Personal & Emergency Contact'}</span>
					</h3>
					<a
						href="/rider/sos"
						class="text-[11px] font-bold text-rose-600 dark:text-rose-400 hover:underline inline-flex items-center gap-1"
					>
						<ShieldAlert class="w-3.5 h-3.5" />
						{i18n.isBangla ? 'SOS প্যানেল' : 'SOS Panel'}
					</a>
				</div>

				<div>
					<label for="rider-fullname" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
						{i18n.isBangla ? 'পূর্ণ নাম' : 'Full Name'}
					</label>
					<Input
						id="rider-fullname"
						bind:value={fullName}
						placeholder={i18n.isBangla ? 'আপনার পূর্ণ নাম' : 'Your full name'}
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
					/>
				</div>

				<div>
					<label for="rider-phone" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
						{i18n.isBangla ? 'নিবন্ধিত মোবাইল নম্বর' : 'Registered Phone Number'}
					</label>
					<Input
						id="rider-phone"
						value={driver.user?.phone || auth.user?.phone || ''}
						disabled
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/50 border-slate-200/80 dark:border-slate-700 text-xs font-mono font-bold text-slate-800 dark:text-slate-300"
					/>
					<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1">
						{i18n.isBangla
							? 'লগইন এবং কাস্টমার যোগাযোগের মূল নম্বর'
							: 'Primary number used for sign-in and customer contact'}
					</p>
				</div>

				<div>
					<label for="rider-sos-name" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
						{i18n.isBangla ? 'জরুরি যোগাযোগের নাম' : 'Emergency Contact Name'}
					</label>
					<Input
						id="rider-sos-name"
						bind:value={emergencyName}
						placeholder={i18n.isBangla ? 'জরুরি ব্যক্তির নাম' : 'Contact person name'}
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
					/>
				</div>

				<div>
					<label for="rider-sos-phone" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
						{i18n.isBangla ? 'জরুরি যোগাযোগ নম্বর' : 'Emergency Contact Phone'}
					</label>
					<Input
						id="rider-sos-phone"
						bind:value={emergencyPhone}
						placeholder="+8801XXXXXXXXX"
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
					/>
					<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1">
						{i18n.isBangla
							? 'SOS অ্যালার্ট পাঠালে এই নম্বরে জরুরি নোটিফিকেশন পাঠানো হবে'
							: 'Notified by our safety response team whenever an SOS alert is triggered'}
					</p>
				</div>
			</div>

			<!-- Vehicle & License Credentials -->
			<div
				class="p-6 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 shadow-xs space-y-4"
			>
				<div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
					<h3 class="text-sm font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
						<Bike class="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
						<span>{i18n.isBangla ? 'যানবাহন ও লাইসেন্স নথিপত্র' : 'Vehicle & License Credentials'}</span>
					</h3>
					<a
						href="/rider/onboarding"
						class="text-[11px] font-bold text-[#5B4DFF] dark:text-[#8A7FFF] hover:underline inline-flex items-center gap-1"
					>
						<FileCheck class="w-3.5 h-3.5" />
						{i18n.isBangla ? 'ডকুমেন্টস' : 'KYC Docs'}
					</a>
				</div>

				<div>
					<label for="rider-veh-type" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
						{i18n.isBangla ? 'যানবাহনের ধরন' : 'Vehicle Type'}
					</label>
					<select
						id="rider-veh-type"
						bind:value={vehicleType}
						class="w-full h-10 px-3 rounded-xl bg-slate-50 dark:bg-slate-800/80 border border-slate-200/80 dark:border-slate-700 text-xs font-semibold text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25"
					>
						{#each VEHICLE_OPTIONS as opt}
							<option value={opt.value}>{opt.label}</option>
						{/each}
					</select>
				</div>

				<div>
					<label for="rider-veh-reg" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
						{i18n.isBangla ? 'যানবাহন রেজিস্ট্রেশন নম্বর' : 'Vehicle Registration Number'}
					</label>
					<Input
						id="rider-veh-reg"
						bind:value={vehicleNumber}
						placeholder={i18n.isBangla ? 'ঢাকা মেট্রো-হ-১২-৩৪৫৬' : 'Dhaka Metro-LA-12-3456'}
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs font-medium text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
					/>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					<div>
						<label for="rider-license" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
							{i18n.isBangla ? 'ড্রাইভিং লাইসেন্স নম্বর' : 'Driving License Number'}
						</label>
						<Input
							id="rider-license"
							bind:value={licenseNumber}
							placeholder="DL-XXXXXXXX"
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
						/>
					</div>
					<div>
						<label for="rider-license-exp" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
							{i18n.isBangla ? 'লাইসেন্স মেয়াদোত্তীর্ণ' : 'License Expiry'}
						</label>
						<Input
							id="rider-license-exp"
							type="date"
							bind:value={licenseExpiry}
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
						/>
					</div>
				</div>

				<div>
					<label for="rider-nid" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
						{i18n.isBangla ? 'জাতীয় পরিচয়পত্র (NID) নম্বর' : 'National ID (NID) Number'}
					</label>
					<Input
						id="rider-nid"
						bind:value={nidNumber}
						placeholder={i18n.isBangla ? '১০ বা ১৭ ডিজিট NID' : '10 or 17 digit NID'}
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
					/>
				</div>
			</div>
		</div>

		<!-- Payout & Bank Accounts Settings Card -->
		<section
			id="payout-accounts"
			class="scroll-mt-24 p-6 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 shadow-xs space-y-6"
		>
			<div
				class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 border-b border-slate-100 dark:border-slate-800"
			>
				<div class="flex items-start gap-3">
					<div
						class="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200/80 dark:border-emerald-800/60 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0"
					>
						<Wallet class="w-5 h-5" />
					</div>
					<div>
						<h3 class="text-base font-bold text-slate-900 dark:text-slate-100">
							{i18n.isBangla ? 'পেআউট ও ব্যাংক অ্যাকাউন্ট সেটিংস' : 'Payout & Bank Accounts'}
						</h3>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{i18n.isBangla
								? 'উপার্জন তাৎক্ষণিকভাবে উত্তোলনের জন্য আপনার ডিফল্ট মোবাইল ব্যাংকিং বা ব্যাংক অ্যাকাউন্ট সেট করুন'
								: 'Configure your default MFS or bank account for instant earnings withdrawals'}
						</p>
					</div>
				</div>

				<a href="/rider/cashout" class="self-start sm:self-auto shrink-0">
					<Button
						variant="outline"
						size="sm"
						class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700 text-xs font-bold h-9 px-3.5 gap-1.5 cursor-pointer"
					>
						<span>{i18n.isBangla ? 'ক্যাশআউট পেজে যান' : 'Go to Cashout'}</span>
						<ArrowUpRight class="w-3.5 h-3.5" />
					</Button>
				</a>
			</div>

			<!-- Default Payout Method Selector -->
			<div class="space-y-2.5">
				<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
					{i18n.isBangla ? 'ডিফল্ট পেআউট মাধ্যম নির্বাচন করুন' : 'Select Default Payout Method'}
				</span>
				<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-2.5">
					{#each PAYOUT_METHODS as method}
						{@const MethodIcon = method.icon}
						{@const selected = defaultMethod === method.value}
						<button
							type="button"
							onclick={() => (defaultMethod = method.value)}
							class="p-3 rounded-xl border-2 text-left transition-all flex items-center gap-2.5 cursor-pointer {selected
								? 'border-[#5B4DFF] bg-[#5B4DFF]/5 dark:bg-[#5B4DFF]/15 shadow-xs'
								: 'border-slate-200/80 dark:border-slate-700/80 bg-slate-50/50 dark:bg-slate-800/40 hover:border-slate-300 dark:hover:border-slate-600'}"
						>
							<div
								class="w-8 h-8 rounded-lg {method.color} text-white flex items-center justify-center shrink-0"
							>
								<MethodIcon class="w-4 h-4" />
							</div>
							<div class="min-w-0 flex-1">
								<div class="text-xs font-bold text-slate-900 dark:text-slate-100 truncate">
									{method.label}
								</div>
								{#if selected}
									<div class="text-[10px] font-bold text-[#5B4DFF] dark:text-[#8A7FFF]">
										{i18n.isBangla ? 'ডিফল্ট' : 'Default'}
									</div>
								{/if}
							</div>
						</button>
					{/each}
				</div>
			</div>

			<!-- Mobile Financial Services (MFS) Numbers -->
			<div
				class="p-4 rounded-xl bg-slate-50/70 dark:bg-slate-950/40 border border-slate-200/70 dark:border-slate-800 space-y-3"
			>
				<div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-200">
					<Smartphone class="w-4 h-4 text-[#5B4DFF] dark:text-[#8A7FFF]" />
					<span>{i18n.isBangla ? 'মোবাইল ব্যাংকিং (MFS) নম্বরসমূহ' : 'Mobile Banking (MFS) Numbers'}</span>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
					<div>
						<label
							for="payout-bkash"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{i18n.isBangla ? 'বিকাশ নম্বর' : 'bKash Number'}
						</label>
						<Input
							id="payout-bkash"
							type="tel"
							bind:value={bkashNumber}
							placeholder="017XXXXXXXX"
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100"
						/>
					</div>

					<div>
						<label
							for="payout-nagad"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{i18n.isBangla ? 'নগদ নম্বর' : 'Nagad Number'}
						</label>
						<Input
							id="payout-nagad"
							type="tel"
							bind:value={nagadNumber}
							placeholder="018XXXXXXXX"
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100"
						/>
					</div>

					<div>
						<label
							for="payout-rocket"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{i18n.isBangla ? 'রকেট নম্বর' : 'Rocket Number'}
						</label>
						<Input
							id="payout-rocket"
							type="tel"
							bind:value={rocketNumber}
							placeholder="019XXXXXXXXX"
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100"
						/>
					</div>
				</div>
			</div>

			<!-- Bank Account Details Subgroup -->
			<div
				class="p-4 rounded-xl bg-slate-50/70 dark:bg-slate-950/40 border border-slate-200/70 dark:border-slate-800 space-y-3"
			>
				<div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-200">
					<Landmark class="w-4 h-4 text-blue-600 dark:text-blue-400" />
					<span>{i18n.isBangla ? 'ব্যাংক অ্যাকাউন্ট তথ্য' : 'Bank Account Details'}</span>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<div>
						<label
							for="payout-bank-name"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{i18n.isBangla ? 'ব্যাংকের নাম' : 'Bank Name'}
						</label>
						<Input
							id="payout-bank-name"
							bind:value={bankName}
							placeholder={i18n.isBangla ? 'যেমন: ডাচ-বাংলা ব্যাংক / ব্র্যাক ব্যাংক' : 'e.g. Dutch-Bangla Bank / BRAC Bank'}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100"
						/>
					</div>

					<div>
						<label
							for="payout-bank-branch"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{i18n.isBangla ? 'শাখা / ব্রাঞ্চ' : 'Branch Name'}
						</label>
						<Input
							id="payout-bank-branch"
							bind:value={bankBranch}
							placeholder={i18n.isBangla ? 'যেমন: গুলশান / ধানমন্ডি শাখা' : 'e.g. Gulshan / Dhanmondi Branch'}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100"
						/>
					</div>

					<div>
						<label
							for="payout-bank-acc"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{i18n.isBangla ? 'অ্যাকাউন্ট নম্বর' : 'Account Number'}
						</label>
						<Input
							id="payout-bank-acc"
							bind:value={bankAccountNumber}
							placeholder="XXXXXXXXXXXXX"
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100"
						/>
					</div>

					<div>
						<label
							for="payout-bank-holder"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{i18n.isBangla ? 'অ্যাকাউন্ট হোল্ডারের নাম' : 'Account Holder Name'}
						</label>
						<Input
							id="payout-bank-holder"
							bind:value={bankAccountName}
							placeholder={i18n.isBangla ? 'ব্যাংক অ্যাকাউন্টে থাকা পূর্ণ নাম' : 'Full name as on bank account'}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100"
						/>
					</div>

					<div class="md:col-span-2 lg:col-span-1">
						<label
							for="payout-bank-routing"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{i18n.isBangla ? 'রাউটিং নম্বর' : 'Routing Number'}
						</label>
						<Input
							id="payout-bank-routing"
							bind:value={routingNumber}
							placeholder={i18n.isBangla ? '৯ ডিজিট রাউটিং নম্বর (ঐচ্ছিক)' : '9-digit routing number (optional)'}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100"
						/>
					</div>
				</div>
			</div>

			<!-- Save Payout Accounts Action Bar -->
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-1">
				<p class="text-[11px] text-slate-500 dark:text-slate-400">
					{i18n.isBangla
						? 'সংরক্ষিত অ্যাকাউন্টটি উপার্জন এবং ইনস্ট্যান্ট ক্যাশআউট পেজে স্বয়ংক্রিয়ভাবে প্রদর্শিত হবে।'
						: 'Your saved account will automatically appear on the Earnings and Instant Cashout pages.'}
				</p>

				<Button
					class="bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-xs font-bold h-10 px-5 gap-2 shadow-sm shadow-emerald-600/20 cursor-pointer shrink-0"
					onclick={savePayoutAccounts}
					disabled={savingPayout || loading}
				>
					{#if savingPayout}
						<RefreshCw class="w-4 h-4 animate-spin" />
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
		</section>
	{:else}
		<div
			class="p-16 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 text-center space-y-3 shadow-xs"
		>
			<User class="w-12 h-12 text-slate-300 dark:text-slate-700 mx-auto" />
			<p class="text-base font-bold text-slate-800 dark:text-slate-200">
				{i18n.isBangla ? 'রাইডার প্রোফাইল পাওয়া যায়নি' : 'Rider profile not found'}
			</p>
			<p class="text-xs text-slate-500 dark:text-slate-400">
				{i18n.isBangla
					? 'রাইডার হিসেবে যুক্ত হতে অনবোর্ডিং আবেদন সম্পন্ন করুন'
					: 'Complete your rider onboarding application to activate your profile'}
			</p>
			<div class="pt-1">
				<a href="/rider/onboarding">
					<Button
						class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold cursor-pointer"
					>
						{i18n.isBangla ? 'অনবোর্ডিং শুরু করুন' : 'Start Onboarding'}
					</Button>
				</a>
			</div>
		</div>
	{/if}
</div>
