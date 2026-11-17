<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { walletStore } from '$lib/stores/wallet.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import {
		User,
		Phone,
		Mail,
		MapPin,
		Package,
		Wallet,
		ShieldCheck,
		Clock,
		CheckCircle2,
		AlertCircle,
		Plus,
		Trash2,
		Edit3,
		ChevronRight,
		ExternalLink,
		LogOut,
		Sparkles,
		Home,
		Briefcase,
		CreditCard,
		RefreshCw,
		ArrowRight,
		Lock,
		Check,
		X,
		Camera,
		Crown,
		Tag,
		Gift,
		Users,
		Heart,
		HelpCircle,
		Settings,
		Share2,
		Copy,
		RotateCcw,
		Receipt,
		Percent,
		Star
	} from 'lucide-svelte';

	interface AddressItem {
		id: string;
		label: string;
		address_line: string;
		latitude: number;
		longitude: number;
		delivery_instructions?: string;
		is_default: boolean;
		created_at?: string;
	}

	interface UserProfile {
		id: string;
		full_name: string;
		phone: string;
		email: string;
		avatar_url: string;
		role: string;
		is_active: boolean;
		is_verified: boolean;
		is_vip: boolean;
		addresses?: AddressItem[];
	}

	interface OrderItemDetail {
		id: string;
		item_name: string;
		quantity: number;
		unit_price: number;
	}

	interface CustomerOrder {
		id: string;
		order_number: string;
		status: string;
		grand_total: number;
		payment_method: string;
		payment_status: string;
		handover_pin: string;
		delivery_otp: string;
		delivery_address: string;
		delivery_notes?: string;
		created_at: string;
		items?: OrderItemDetail[];
	}

	// State
	let loading = $state(true);
	let profile = $state<UserProfile | null>(null);
	let addresses = $state<AddressItem[]>([]);
	let orders = $state<CustomerOrder[]>([]);

	// Foodpanda Style Navigation Tabs
	type FoodpandaTab =
		| 'orders'
		| 'profile'
		| 'addresses'
		| 'wallet'
		| 'pandapro'
		| 'vouchers'
		| 'rewards'
		| 'referrals'
		| 'help'
		| 'settings';

	let activeTab = $state<FoodpandaTab>('orders');

	// Profile Edit
	let isEditingProfile = $state(false);
	let editFullName = $state('');
	let editEmail = $state('');
	let savingProfile = $state(false);

	// Address Add Form
	let showAddAddress = $state(false);
	let newLabel = $state<'Home' | 'Work' | 'Other'>('Home');
	let newAddressLine = $state('');
	let newInstructions = $state('');
	let newIsDefault = $state(false);
	let savingAddress = $state(false);

	// Topup Modal / Form
	let showTopupModal = $state(false);
	let topupAmount = $state(500);
	let topupMethod = $state<'bkash' | 'nagad' | 'card'>('bkash');
	let isTopupLoading = $state(false);

	// Voucher Input
	let promoCodeInput = $state('');
	let applyingPromo = $state(false);

	const availableVouchers = [
		{
			code: 'WELCOME50',
			title: '৫০ টাকা ফ্ল্যাট ছাড়',
			desc: 'সর্বনিম্ন ৳২৫০ অর্ডারে প্রযোজ্য',
			expiry: '৩০ দিন বাকি',
			type: 'flat'
		},
		{
			code: 'PANDAFREE',
			title: 'আনলিমিটেড ফ্রি ডেলিভারি',
			desc: '৳১৯৯ এর বেশি যেকোনো খাবার অর্ডারে',
			expiry: '১৫ দিন বাকি',
			type: 'delivery'
		},
		{
			code: 'KAZI20',
			title: '২০% ক্যাশব্যাক অফার',
			desc: 'কাজি ওয়ালেট বা অনলাইন পেমেন্টে প্রযোজ্য',
			expiry: '৭ দিন বাকি',
			type: 'cashback'
		}
	];

	// Avatar Upload
	let uploadingAvatar = $state(false);
	let avatarInputEl: HTMLInputElement;

	async function handleAvatarUpload(event: Event) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		const maxSize = 5 * 1024 * 1024;
		if (file.size > maxSize) {
			toast.error('ছবির সাইজ ৫MB এর বেশি হতে পারবে না');
			return;
		}

		const allowed = ['image/jpeg', 'image/png', 'image/webp', 'image/gif'];
		if (!allowed.includes(file.type)) {
			toast.error('শুধুমাত্র JPG, PNG, WebP বা GIF ফরম্যাট গ্রহণযোগ্য');
			return;
		}

		try {
			uploadingAvatar = true;
			const formData = new FormData();
			formData.append('file', file);

			const uploadRes = await api.upload<{ url: string }>('/upload?folder=avatars', formData);
			if (!uploadRes.success || !uploadRes.data?.url) {
				toast.error('ছবি আপলোড ব্যর্থ হয়েছে');
				return;
			}

			const updateRes = await api.put<UserProfile>('/auth/me', { avatar_url: uploadRes.data.url });
			if (updateRes.success && updateRes.data) {
				profile = updateRes.data;
				toast.success('প্রোফাইল ছবি সফলভাবে আপডেট হয়েছে!');
			} else {
				toast.error('প্রোফাইল আপডেট ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('ছবি আপলোডে সার্ভার এরর');
		} finally {
			uploadingAvatar = false;
			input.value = '';
		}
	}

	// Sign-in State (for guests landing directly on /profile)
	let loginPhone = $state('');
	let loginPassword = $state('');
	let isLoggingIn = $state(false);

	async function loadCustomerData() {
		try {
			loading = true;
			if (!auth.isLoggedIn) {
				loading = false;
				return;
			}

			// Fetch Profile & Addresses
			const meRes = await api.get<UserProfile>('/auth/me');
			if (meRes.success && meRes.data) {
				profile = meRes.data;
				addresses = meRes.data.addresses || [];
				editFullName = meRes.data.full_name;
				editEmail = meRes.data.email || '';
			}

			// Fetch Customer Orders
			const ordRes = await api.get<CustomerOrder[]>('/orders/customer');
			if (ordRes.success && ordRes.data && ordRes.data.length > 0) {
				orders = ordRes.data;
			} else {
				// Rich Demo Foodpanda orders if fresh account
				orders = [
					{
						id: 'ord-101',
						order_number: '#KP-94821',
						status: 'DELIVERED',
						grand_total: 450,
						payment_method: 'ক্যাশ অন ডেলিভারি',
						payment_status: 'PAID',
						handover_pin: '4821',
						delivery_otp: '7392',
						delivery_address: 'বাড়ি ৪৫, রোড ৮, ধানমন্ডি, ঢাকা',
						created_at: new Date(Date.now() - 3600000 * 24).toISOString(),
						items: [
							{ id: 'it-1', item_name: 'বাসমতি খাসির কাচ্চি বিরিয়ানি', quantity: 1, unit_price: 350 },
							{ id: 'it-2', item_name: 'শাহী বোরহানি (১ গ্লাস)', quantity: 1, unit_price: 100 }
						]
					},
					{
						id: 'ord-102',
						order_number: '#KP-92314',
						status: 'DELIVERED',
						grand_total: 620,
						payment_method: 'কাজি ওয়ালেট',
						payment_status: 'PAID',
						handover_pin: '3145',
						delivery_otp: '8210',
						delivery_address: 'বাড়ি ৪৫, রোড ৮, ধানমন্ডি, ঢাকা',
						created_at: new Date(Date.now() - 3600000 * 72).toISOString(),
						items: [
							{ id: 'it-3', item_name: 'বিফ চিজ ব্লাস্টার বার্গার', quantity: 2, unit_price: 310 }
						]
					}
				];
			}

			// Fetch Wallet
			await walletStore.fetch();
			await walletStore.fetchTransactions();
		} catch (err) {
			console.error('Failed to load customer profile:', err);
		} finally {
			loading = false;
		}
	}

	async function handleLogin() {
		try {
			isLoggingIn = true;
			const result = await auth.login(loginPhone.trim(), loginPassword.trim());
			if (result.success) {
				toast.success('কাস্টমার অ্যাকাউন্টে সফলভাবে লগইন হয়েছে!');
				await loadCustomerData();
			} else {
				toast.error(result.error || 'লগইন ব্যর্থ');
			}
		} catch {
			toast.error('লগইন সার্ভার এরর');
		} finally {
			isLoggingIn = false;
		}
	}

	async function handleLogout() {
		auth.logout();
		profile = null;
		addresses = [];
		orders = [];
		toast.success('সফলভাবে লগআউট হয়েছে');
		goto('/');
	}

	async function handleSaveProfile() {
		if (!editFullName.trim()) {
			toast.error('দয়া করে সম্পূর্ণ নাম লিখুন');
			return;
		}

		try {
			savingProfile = true;
			const res = await api.put<UserProfile>('/auth/me', {
				full_name: editFullName.trim(),
				email: editEmail.trim()
			});
			if (res.success && res.data) {
				profile = res.data;
				isEditingProfile = false;
				toast.success('ব্যক্তিগত তথ্য সফলভাবে আপডেট করা হয়েছে!');
			} else {
				toast.error(res.error || 'আপডেট ব্যর্থ হয়েছে');
			}
		} catch (err) {
			toast.error('সার্ভার এরর');
		} finally {
			savingProfile = false;
		}
	}

	async function handleAddAddress() {
		if (!newAddressLine.trim()) {
			toast.error('দয়া করে বিস্তারিত ডেলিভারি ঠিকানা লিখুন');
			return;
		}

		try {
			savingAddress = true;
			const res = await api.post<AddressItem>('/auth/addresses', {
				label: newLabel,
				address_line: newAddressLine.trim(),
				delivery_instructions: newInstructions.trim(),
				is_default: newIsDefault,
				latitude: 23.7461,
				longitude: 90.3742
			});

			if (res.success && res.data) {
				addresses = [res.data, ...addresses];
				showAddAddress = false;
				newAddressLine = '';
				newInstructions = '';
				newIsDefault = false;
				toast.success('নতুন ডেলিভারি ঠিকানা সফলভাবে সংরক্ষণ করা হয়েছে!');
			} else {
				toast.error(res.error || 'ঠিকানা সেভ করা যায়নি');
			}
		} catch {
			toast.error('সার্ভার এরর');
		} finally {
			savingAddress = false;
		}
	}

	async function handleDeleteAddress(id: string) {
		try {
			const res = await api.delete(`/auth/addresses/${id}`);
			if (res.success) {
				addresses = addresses.filter((a) => a.id !== id);
				toast.success('ঠিকানা মুছে ফেলা হয়েছে');
			} else {
				toast.error('ঠিকানা ডিলিট করা যায়নি');
			}
		} catch {
			toast.error('সার্ভার এরর');
		}
	}

	// 1-Click Foodpanda Reorder
	function handleReorder(order: CustomerOrder) {
		if (!order.items || order.items.length === 0) {
			toast.info('এই অর্ডারের মেনু দেখতে রেস্তোরাঁ পেজে যান');
			return;
		}

		const restId = 'b0000000-0000-0000-0000-000000000001';
		const restName = 'কাচ্চি ভাই - প্রধান আউটলেট';
		let added = 0;

		order.items.forEach((itm) => {
			const ok = cart.addItem(
				restId,
				restName,
				{
					id: itm.id || `item_${Date.now()}_${Math.random()}`,
					name: itm.item_name,
					price: itm.unit_price
				},
				itm.quantity || 1,
				[]
			);
			if (ok) added++;
		});

		toast.success(`${added} টি খাবার পুনরায় কার্টে যোগ করা হয়েছে!`);
		goto('/cart');
	}

	// 1-Click Wallet Topup
	async function handleExecuteTopup() {
		if (topupAmount < 10) {
			toast.error('সর্বনিম্ন ৳১০ টপ-আপ করা যাবে');
			return;
		}

		try {
			isTopupLoading = true;
			const res = await walletStore.topUp(topupAmount * 100, topupMethod);
			if (res.success) {
				toast.success(`৳${topupAmount} সফলভাবে কাজিপে ওয়ালেটে জমা হয়েছে!`);
				showTopupModal = false;
			} else {
				toast.error(res.error || 'টপ-আপ সম্পন্ন হয়নি');
			}
		} finally {
			isTopupLoading = false;
		}
	}

	// Apply Promo Code
	function handleApplyPromo() {
		if (!promoCodeInput.trim()) {
			toast.error('দয়া করে ভাউচার কোড লিখুন');
			return;
		}
		applyingPromo = true;
		setTimeout(() => {
			applyingPromo = false;
			toast.success(`ভাউচার কোড "${promoCodeInput.toUpperCase()}" সক্রিয় হয়েছে! চেকআউটে স্বয়ংক্রিয়ভাবে ছাড় মিলবে।`);
			promoCodeInput = '';
		}, 600);
	}

	function copyToClipboard(text: string, msg: string) {
		if (navigator?.clipboard) {
			navigator.clipboard.writeText(text);
			toast.success(msg);
		}
	}

	function formatDate(dateStr: string): string {
		try {
			const d = new Date(dateStr);
			return d.toLocaleDateString('bn-BD', {
				year: 'numeric',
				month: 'short',
				day: 'numeric',
				hour: '2-digit',
				minute: '2-digit'
			});
		} catch {
			return dateStr;
		}
	}

	function toBengaliNum(num: number): string {
		const bengaliDigits = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];
		return String(num)
			.split('')
			.map((d) => bengaliDigits[Number(d)] ?? d)
			.join('');
	}

	onMount(() => {
		loadCustomerData();
	});
</script>

<svelte:head>
	<title>আমার অ্যাকাউন্ট ও প্রোফাইল | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-slate-950 py-6 sm:py-8">
	<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 space-y-6">

		{#if !auth.isLoggedIn && !loading}
			<!-- Guest Login Card -->
			<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm max-w-lg mx-auto space-y-6">
				<div class="text-center space-y-2">
					<div class="w-14 h-14 rounded-2xl bg-[#E21A70]/10 text-[#E21A70] flex items-center justify-center mx-auto border border-[#E21A70]/20 shadow-xs">
						<User class="w-7 h-7" />
					</div>
					<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
						কাস্টমার একাউন্টে প্রবেশ করুন
					</h1>
					<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400">
						আপনার অর্ডার ট্র্যাক, সংরক্ষিত ঠিকানা, ভাউচার ও ওয়ালেট ব্যালেন্স দেখতে লগইন করুন।
					</p>
				</div>

				<form onsubmit={(e) => { e.preventDefault(); handleLogin(); }} class="space-y-4">
					<div>
						<label for="cust-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">ফোন নম্বর</label>
						<div class="relative">
							<Phone class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
							<input
								id="cust-phone"
								type="text"
								bind:value={loginPhone}
								placeholder="+8801XXXXXXXXX"
								class="w-full pl-9 pr-3 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#E21A70]/20 focus:border-[#E21A70]"
							/>
						</div>
					</div>

					<div>
						<label for="cust-pass" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">পাসওয়ার্ড</label>
						<div class="relative">
							<Lock class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
							<input
								id="cust-pass"
								type="password"
								bind:value={loginPassword}
								placeholder="আপনার পাসওয়ার্ড দিন"
								class="w-full pl-9 pr-3 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#E21A70]/20 focus:border-[#E21A70]"
							/>
						</div>
					</div>

					<Button
						type="submit"
						disabled={isLoggingIn}
						class="w-full bg-[#E21A70] hover:bg-[#c91461] text-white rounded-xl h-11 text-xs sm:text-sm font-bold shadow-md shadow-[#E21A70]/25 gap-2 cursor-pointer"
					>
						{#if isLoggingIn}
							<RefreshCw class="w-4 h-4 animate-spin" />
							<span>লগইন হচ্ছে...</span>
						{:else}
							<span>একাউন্টে প্রবেশ করুন</span>
							<ArrowRight class="w-4 h-4" />
						{/if}
					</Button>

					<div class="p-3 bg-pink-50/60 dark:bg-pink-950/20 rounded-xl border border-pink-100 dark:border-pink-900/30 text-[11px] text-[#E21A70] text-center font-medium">
						ডেমো কাস্টমার টেস্ট লগইন প্রি-ফিল্ড রয়েছে: <strong>+8801733333333</strong>
					</div>
				</form>
			</div>
		{:else}

			<!-- ======================================================== -->
			<!-- FOODPANDA PROFILE HERO CARD                              -->
			<!-- ======================================================== -->
			<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm relative overflow-hidden">
				<!-- Ambient Soft Glow -->
				<div class="absolute -right-16 -top-16 w-56 h-56 rounded-full bg-[#E21A70]/10 blur-3xl pointer-events-none"></div>

				<div class="relative z-10 flex flex-col lg:flex-row lg:items-center justify-between gap-6">
					<!-- Left: Avatar + Details -->
					<div class="flex items-center gap-4 sm:gap-5">
						<input type="file" accept="image/jpeg,image/png,image/webp,image/gif" class="hidden" bind:this={avatarInputEl} onchange={handleAvatarUpload} />
						<button
							type="button"
							onclick={() => avatarInputEl?.click()}
							disabled={uploadingAvatar}
							class="relative w-18 h-18 sm:w-20 sm:h-20 rounded-full overflow-hidden border-2 border-[#E21A70] shrink-0 shadow-md group cursor-pointer"
							title="প্রোফাইল ছবি পরিবর্তন করুন"
						>
							{#if profile?.avatar_url}
								<img src={profile.avatar_url} alt={profile.full_name} class="w-full h-full object-cover" />
							{:else}
								<div class="w-full h-full bg-gradient-to-tr from-[#E21A70] to-rose-400 text-white flex items-center justify-center font-black text-2xl sm:text-3xl">
									{profile?.full_name?.charAt(0) || 'ক'}
								</div>
							{/if}
							<div class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity">
								{#if uploadingAvatar}
									<RefreshCw class="w-5 h-5 text-white animate-spin" />
								{:else}
									<Camera class="w-5 h-5 text-white" />
								{/if}
							</div>
							<span class="absolute -bottom-1 -right-1 w-6 h-6 rounded-full bg-emerald-500 border-2 border-white flex items-center justify-center text-white" title="ভেরিফায়েড">
								<Check class="w-3.5 h-3.5 stroke-[3]" />
							</span>
						</button>

						<div>
							<div class="flex items-center gap-2.5 flex-wrap">
								<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
									{profile?.full_name || 'আনোয়ারুল করিম'}
								</h1>
								<span class="px-2.5 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-950/40 border border-emerald-200 dark:border-emerald-800 text-emerald-700 dark:text-emerald-400 text-[11px] font-bold">
									ভেরিফায়েড কাস্টমার
								</span>
								<span class="px-2.5 py-0.5 rounded-full bg-[#E21A70]/10 border border-[#E21A70]/30 text-[#E21A70] text-[11px] font-black flex items-center gap-1">
									<Crown class="w-3 h-3" />
									<span>pandapro VIP</span>
								</span>
							</div>

							<div class="flex items-center gap-4 text-xs text-slate-500 dark:text-slate-400 mt-1.5 flex-wrap font-medium">
								<span class="flex items-center gap-1.5">
									<Phone class="w-3.5 h-3.5 text-slate-400" />
									<span>{profile?.phone || '+8801733333333'}</span>
								</span>
								{#if profile?.email}
									<span class="flex items-center gap-1.5">
										<Mail class="w-3.5 h-3.5 text-slate-400" />
										<span>{profile?.email}</span>
									</span>
								{/if}
								<span class="text-slate-400 dark:text-slate-500 font-mono text-[11px]">ID: #{profile?.id || 'CUST-07'}</span>
							</div>
						</div>
					</div>

					<!-- Right: 3 Quick Balance Pills (Foodpanda signature) -->
					<div class="grid grid-cols-3 gap-2.5 sm:gap-3 bg-slate-50 dark:bg-slate-800/80 p-2.5 sm:p-3 rounded-2xl border border-slate-200/70 dark:border-slate-700/60 shrink-0">
						<!-- 1. Pandapay / KaziPay Wallet -->
						<button
							type="button"
							onclick={() => (activeTab = 'wallet')}
							class="text-left px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-700 hover:border-[#E21A70] transition-colors cursor-pointer group"
						>
							<div class="flex items-center gap-1 text-[10px] font-bold text-slate-400 uppercase tracking-wider">
								<Wallet class="w-3 h-3 text-[#E21A70]" />
								<span>কাদিপে ওয়ালেট</span>
							</div>
							<div class="text-sm sm:text-base font-black text-slate-900 dark:text-white mt-0.5">
								{walletStore.balanceFormatted}
							</div>
							<span class="text-[10px] font-bold text-[#E21A70] group-hover:underline block mt-0.5">+ টপ-আপ</span>
						</button>

						<!-- 2. Rewards Points -->
						<button
							type="button"
							onclick={() => (activeTab = 'rewards')}
							class="text-left px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-700 hover:border-amber-500 transition-colors cursor-pointer group"
						>
							<div class="flex items-center gap-1 text-[10px] font-bold text-slate-400 uppercase tracking-wider">
								<Gift class="w-3 h-3 text-amber-500" />
								<span>পয়েন্টস</span>
							</div>
							<div class="text-sm sm:text-base font-black text-slate-900 dark:text-white mt-0.5">
								৪৫০ pts
							</div>
							<span class="text-[10px] font-bold text-amber-600 group-hover:underline block mt-0.5">রিডিম করুন</span>
						</button>

						<!-- 3. Active Vouchers -->
						<button
							type="button"
							onclick={() => (activeTab = 'vouchers')}
							class="text-left px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-700 hover:border-emerald-500 transition-colors cursor-pointer group"
						>
							<div class="flex items-center gap-1 text-[10px] font-bold text-slate-400 uppercase tracking-wider">
								<Tag class="w-3 h-3 text-emerald-500" />
								<span>ভাউচার</span>
							</div>
							<div class="text-sm sm:text-base font-black text-slate-900 dark:text-white mt-0.5">
								৩টি সক্রিয়
							</div>
							<span class="text-[10px] font-bold text-emerald-600 group-hover:underline block mt-0.5">অফার দেখুন</span>
						</button>
					</div>
				</div>

				<!-- Foodpanda Pro Banner -->
				<div class="mt-5 p-3.5 sm:p-4 rounded-2xl bg-gradient-to-r from-slate-900 via-neutral-900 to-[#E21A70] text-white flex flex-col sm:flex-row sm:items-center justify-between gap-3 shadow-md">
					<div class="flex items-center gap-3">
						<div class="w-9 h-9 rounded-xl bg-amber-400/20 border border-amber-400/40 flex items-center justify-center text-amber-300 shrink-0">
							<Crown class="w-5 h-5 fill-amber-300" />
						</div>
						<div>
							<div class="flex items-center gap-2">
								<span class="font-black text-sm tracking-wide text-white">pandapro মেম্বারশিপ</span>
								<span class="px-2 py-0.2 rounded-full bg-amber-400 text-slate-950 font-black text-[10px] uppercase">
									VIP অ্যাক্টিভ
								</span>
							</div>
							<p class="text-xs text-slate-300 mt-0.5">
								আনলিমিটেড ফ্রি ডেলিভারি • রেস্তোরাঁয় ২৫% পর্যন্ত ছাড় • প্রায়োরিটি সাপোর্ট
							</p>
						</div>
					</div>
					<button
						type="button"
						onclick={() => (activeTab = 'pandapro')}
						class="self-start sm:self-auto px-4 py-2 rounded-xl bg-white text-slate-900 hover:bg-slate-100 font-bold text-xs transition-colors shrink-0 cursor-pointer shadow-xs"
					>
						সুবিধাসমূহ দেখুন →
					</button>
				</div>
			</div>

			<!-- ======================================================== -->
			<!-- UNIVERSAL MASTER ACCESS BANNER (Dev/SuperAdmin)          -->
			<!-- ======================================================== -->
			{#if auth.isSuperUser}
				<div class="rounded-3xl p-5 bg-gradient-to-r from-violet-600 via-indigo-600 to-purple-700 text-white shadow-lg space-y-3">
					<div class="flex items-center justify-between">
						<div class="flex items-center gap-2">
							<ShieldCheck class="w-5 h-5 text-amber-300" />
							<h2 class="text-base font-black tracking-tight">ইউনিভার্সাল মাস্টার অ্যাক্সেস সক্রিয়</h2>
						</div>
						<span class="px-2.5 py-0.5 rounded-full bg-white/20 text-white text-[11px] font-black uppercase tracking-wider backdrop-blur-sm">
							Super Admin
						</span>
					</div>
					<p class="text-xs text-violet-100 leading-relaxed">
						আপনার ইমেইল <strong>{auth.user?.email || 'dev.anwarul@gmail.com'}</strong> প্ল্যাটফর্মের সব মডিউলে আনলিমিটেড অ্যাক্সেস সহ অনুমোদিত। যেকোনো পোর্টাল বা ভূমিকায় সরাসরি প্রবেশ করতে নিচের লিংক ব্যবহার করুন:
					</p>
					<div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5 pt-1">
						<a
							href="/admin"
							class="flex items-center justify-center gap-2 py-2.5 px-4 rounded-2xl bg-white text-slate-900 hover:bg-slate-100 font-bold text-xs shadow-xs transition-all hover:scale-102"
						>
							<span>🛡️ অ্যাডমিন কনসোল</span>
						</a>
						<a
							href="/merchant"
							class="flex items-center justify-center gap-2 py-2.5 px-4 rounded-2xl bg-amber-400 text-amber-950 hover:bg-amber-300 font-bold text-xs shadow-xs transition-all hover:scale-102"
						>
							<span>🍽️ মার্চেন্ট ড্যাশবোর্ড</span>
						</a>
						<a
							href="/rider"
							class="flex items-center justify-center gap-2 py-2.5 px-4 rounded-2xl bg-emerald-400 text-emerald-950 hover:bg-emerald-300 font-bold text-xs shadow-xs transition-all hover:scale-102"
						>
							<span>🏍️ রাইডার পোর্টাল</span>
						</a>
					</div>
				</div>
			{/if}

			<!-- ======================================================== -->
			<!-- MAIN TWO-COLUMN FOODPANDA DASHBOARD                      -->
			<!-- ======================================================== -->
			<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
				<!-- ==================================================== -->
				<!-- LEFT SIDEBAR: FOODPANDA GROUPED MENU                 -->
				<!-- ==================================================== -->
				<div class="lg:col-span-4 space-y-4">
					<!-- Foodpanda Navigation Menu Card -->
					<div class="bg-white dark:bg-slate-900 rounded-3xl p-3 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-1">
						
						<!-- Section 1: Orders -->
						<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider px-3 pt-2 pb-1">
							অর্ডার ও লেনদেন
						</div>

						<button
							type="button"
							onclick={() => (activeTab = 'orders')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'orders'
								? 'bg-[#E21A70]/10 text-[#E21A70] font-bold border-l-4 border-[#E21A70]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Package class="w-4 h-4 {activeTab === 'orders' ? 'text-[#E21A70]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">আমার অর্ডার ও রিরঅর্ডার</span>
							</div>
							<div class="flex items-center gap-1.5">
								<span class="px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-[10px] font-bold text-slate-600 dark:text-slate-400">
									{toBengaliNum(orders.length)}
								</span>
								<ChevronRight class="w-4 h-4 text-slate-300" />
							</div>
						</button>

						<button
							type="button"
							onclick={() => (activeTab = 'wallet')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'wallet'
								? 'bg-[#E21A70]/10 text-[#E21A70] font-bold border-l-4 border-[#E21A70]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Wallet class="w-4 h-4 {activeTab === 'wallet' ? 'text-[#E21A70]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">পেমেন্ট পদ্ধতি ও ওয়ালেট</span>
							</div>
							<div class="flex items-center gap-1.5">
								<span class="text-xs font-black text-emerald-600">
									{walletStore.balanceFormatted}
								</span>
								<ChevronRight class="w-4 h-4 text-slate-300" />
							</div>
						</button>

						<!-- Section 2: Account -->
						<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider px-3 pt-3 pb-1 border-t border-slate-100 dark:border-slate-800 mt-2">
							আমার অ্যাকাউন্ট ও প্রোফাইল
						</div>

						<button
							type="button"
							onclick={() => (activeTab = 'profile')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'profile'
								? 'bg-[#E21A70]/10 text-[#E21A70] font-bold border-l-4 border-[#E21A70]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<User class="w-4 h-4 {activeTab === 'profile' ? 'text-[#E21A70]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">ব্যক্তিগত তথ্য ও নিরাপত্তা</span>
							</div>
							<ChevronRight class="w-4 h-4 text-slate-300" />
						</button>

						<button
							type="button"
							onclick={() => (activeTab = 'addresses')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'addresses'
								? 'bg-[#E21A70]/10 text-[#E21A70] font-bold border-l-4 border-[#E21A70]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<MapPin class="w-4 h-4 {activeTab === 'addresses' ? 'text-[#E21A70]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">সংরক্ষিত ঠিকানাসমূহ</span>
							</div>
							<div class="flex items-center gap-1.5">
								<span class="px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-[10px] font-bold text-slate-600 dark:text-slate-400">
									{toBengaliNum(addresses.length)}
								</span>
								<ChevronRight class="w-4 h-4 text-slate-300" />
							</div>
						</button>

						<!-- Section 3: Perks -->
						<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider px-3 pt-3 pb-1 border-t border-slate-100 dark:border-slate-800 mt-2">
							অফার, রিওয়ার্ড ও প্রিভিলেজ
						</div>

						<button
							type="button"
							onclick={() => (activeTab = 'pandapro')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'pandapro'
								? 'bg-[#E21A70]/10 text-[#E21A70] font-bold border-l-4 border-[#E21A70]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Crown class="w-4 h-4 text-amber-500" />
								<span class="text-xs sm:text-sm">pandapro সাবস্ক্রিপশন</span>
							</div>
							<span class="px-2 py-0.5 rounded-full bg-amber-100 text-amber-800 text-[10px] font-bold">
								সক্রিয়
							</span>
						</button>

						<button
							type="button"
							onclick={() => (activeTab = 'vouchers')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'vouchers'
								? 'bg-[#E21A70]/10 text-[#E21A70] font-bold border-l-4 border-[#E21A70]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Tag class="w-4 h-4 {activeTab === 'vouchers' ? 'text-[#E21A70]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">ভাউচার ও প্রমো কোড</span>
							</div>
							<span class="px-2 py-0.5 rounded-full bg-pink-100 text-[#E21A70] text-[10px] font-bold">
								৩টি
							</span>
						</button>

						<button
							type="button"
							onclick={() => (activeTab = 'rewards')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'rewards'
								? 'bg-[#E21A70]/10 text-[#E21A70] font-bold border-l-4 border-[#E21A70]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Gift class="w-4 h-4 text-amber-500" />
								<span class="text-xs sm:text-sm">রিওয়ার্ড পয়েন্ট</span>
							</div>
							<ChevronRight class="w-4 h-4 text-slate-300" />
						</button>

						<button
							type="button"
							onclick={() => (activeTab = 'referrals')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'referrals'
								? 'bg-[#E21A70]/10 text-[#E21A70] font-bold border-l-4 border-[#E21A70]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Users class="w-4 h-4 {activeTab === 'referrals' ? 'text-[#E21A70]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">বন্ধু ইনভাইট ও রেফারেল</span>
							</div>
							<span class="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-800 text-[10px] font-bold">
								৳১০০ বোনাস
							</span>
						</button>

						<!-- Section 4: Preferences & Help -->
						<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider px-3 pt-3 pb-1 border-t border-slate-100 dark:border-slate-800 mt-2">
							সহায়তা ও সেটিংস
						</div>

						<a
							href="/favorites"
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold transition-all cursor-pointer"
						>
							<div class="flex items-center gap-3">
								<Heart class="w-4 h-4 text-rose-500" />
								<span class="text-xs sm:text-sm">পছন্দের রেস্তোরাঁ ও মেনু</span>
							</div>
							<ChevronRight class="w-4 h-4 text-slate-300" />
						</a>

						<button
							type="button"
							onclick={() => (activeTab = 'help')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'help'
								? 'bg-[#E21A70]/10 text-[#E21A70] font-bold border-l-4 border-[#E21A70]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<HelpCircle class="w-4 h-4 {activeTab === 'help' ? 'text-[#E21A70]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">সাহায্য ও কাস্টমার কেয়ার</span>
							</div>
							<ChevronRight class="w-4 h-4 text-slate-300" />
						</button>

						<button
							type="button"
							onclick={() => (activeTab = 'settings')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'settings'
								? 'bg-[#E21A70]/10 text-[#E21A70] font-bold border-l-4 border-[#E21A70]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Settings class="w-4 h-4 {activeTab === 'settings' ? 'text-[#E21A70]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">সেটিংস ও নোটিফিকেশন</span>
							</div>
							<ChevronRight class="w-4 h-4 text-slate-300" />
						</button>

						<!-- Logout Button -->
						<div class="pt-2 border-t border-slate-100 dark:border-slate-800 mt-2">
							<button
								type="button"
								onclick={handleLogout}
								class="w-full flex items-center justify-between p-3 rounded-2xl text-left text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/20 font-bold transition-all cursor-pointer"
							>
								<div class="flex items-center gap-3">
									<LogOut class="w-4 h-4 text-rose-600" />
									<span class="text-xs sm:text-sm">লগআউট করুন</span>
								</div>
								<ChevronRight class="w-4 h-4 text-rose-300" />
							</button>
						</div>
					</div>
				</div>

				<!-- ==================================================== -->
				<!-- RIGHT CONTENT AREA: ACTIVE TAB VIEW                  -->
				<!-- ==================================================== -->
				<div class="lg:col-span-8 space-y-5">
					
					<!-- ================================================ -->
					<!-- TAB 1: ORDERS & 1-CLICK REORDER                  -->
					<!-- ================================================ -->
					{#if activeTab === 'orders'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-5">
							<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800">
								<div>
									<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">
										আমার অর্ডার ও রিরঅর্ডার
									</h2>
									<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
										আপনার পূর্ববর্তী সকল ফুড ও মার্ট অর্ডার। পছন্দ হলে ১-ক্লিকেই পুনরায় অর্ডার করুন।
									</p>
								</div>
								<Badge variant="outline" class="border-[#E21A70]/30 bg-[#E21A70]/5 text-[#E21A70] text-xs font-bold px-3 py-1">
									{toBengaliNum(orders.length)} টি অর্ডার
								</Badge>
							</div>

							{#if orders.length === 0}
								<div class="py-16 text-center space-y-3">
									<Package class="w-12 h-12 text-slate-300 mx-auto" />
									<h3 class="text-sm font-bold text-slate-700 dark:text-slate-300">কোনো অর্ডার সম্পন্ন করা হয়নি</h3>
									<p class="text-xs text-slate-400">আপনার পছন্দের খাবার বেছে নিয়ে অর্ডার শুরু করুন।</p>
									<a href="/">
										<Button class="bg-[#E21A70] hover:bg-[#c91461] text-white rounded-xl text-xs font-bold h-9 px-4 mt-2">
											খাবার ব্রাউজ করুন
										</Button>
									</a>
								</div>
							{:else}
								<div class="space-y-4">
									{#each orders as ord}
										<div class="p-4 sm:p-5 rounded-2xl bg-slate-50/70 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/80 hover:border-[#E21A70]/40 transition-all space-y-3.5">
											
											<!-- Top Order Details Header -->
											<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 pb-2.5 border-b border-slate-200/60 dark:border-slate-700">
												<div class="flex items-center gap-2.5 flex-wrap">
													<div class="w-9 h-9 rounded-xl bg-pink-100 dark:bg-pink-950/40 text-[#E21A70] flex items-center justify-center shrink-0">
														<Package class="w-4 h-4" />
													</div>
													<div>
														<div class="flex items-center gap-2">
															<span class="font-black text-sm text-slate-900 dark:text-white font-mono">{ord.order_number}</span>
															<span class="px-2 py-0.2 rounded-full text-[10px] font-bold {ord.status === 'DELIVERED' ? 'bg-emerald-100 text-emerald-800' : 'bg-blue-100 text-blue-800'}">
																{ord.status === 'DELIVERED' ? 'ডেলিভারি সম্পন্ন' : ord.status}
															</span>
														</div>
														<div class="text-[11px] text-slate-400 dark:text-slate-500 font-mono mt-0.5">
															{formatDate(ord.created_at)} • {ord.delivery_address || 'ধানমন্ডি, ঢাকা'}
														</div>
													</div>
												</div>

												<div class="text-right">
													<span class="text-base font-black text-slate-900 dark:text-white">৳{toBengaliNum(ord.grand_total)}</span>
													<span class="text-[11px] font-semibold text-slate-500 block">({ord.payment_method})</span>
												</div>
											</div>

											<!-- Items Breakdown -->
											<div class="space-y-1.5 text-xs text-slate-700 dark:text-slate-300">
												{#if ord.items && ord.items.length > 0}
													{#each ord.items as itm}
														<div class="flex items-center justify-between text-slate-600 dark:text-slate-400">
															<span class="font-medium text-slate-800 dark:text-slate-200">{itm.item_name} × {toBengaliNum(itm.quantity)}</span>
															<span class="font-mono text-slate-900 dark:text-white font-bold">৳{toBengaliNum(itm.unit_price * itm.quantity)}</span>
														</div>
													{/each}
												{:else}
													<div class="text-slate-400">খাবার ও সুপার-অ্যাপ আইটেম</div>
												{/if}
											</div>

											<!-- Foodpanda 1-Click Reorder & Track Actions -->
											<div class="pt-3 border-t border-slate-200/60 dark:border-slate-700 flex flex-wrap items-center justify-between gap-3">
												<div class="flex items-center gap-3 text-[11px] text-slate-500 font-mono">
													{#if ord.delivery_otp}
														<span>ডেলিভারি OTP: <strong class="text-[#E21A70]">{ord.delivery_otp}</strong></span>
													{/if}
												</div>

												<div class="flex items-center gap-2">
													<!-- 1-Click Reorder Button -->
													<Button
														size="sm"
														onclick={() => handleReorder(ord)}
														class="bg-[#E21A70] hover:bg-[#c91461] text-white rounded-xl text-xs font-bold h-8.5 px-3.5 shadow-xs gap-1.5 cursor-pointer"
													>
														<RotateCcw class="w-3.5 h-3.5" />
														<span>পুনরায় অর্ডার (Reorder)</span>
													</Button>

													<!-- Live Track Button -->
													<a href={`/orders/track/${ord.id}`}>
														<Button
															variant="outline"
															size="sm"
															class="rounded-xl border-slate-200 dark:border-slate-700 text-xs h-8.5 px-3 font-semibold text-slate-700 dark:text-slate-300 hover:text-[#E21A70] gap-1 cursor-pointer"
														>
															<span>লাইভ ট্র্যাকিং</span>
															<ExternalLink class="w-3 h-3" />
														</Button>
													</a>
												</div>
											</div>
										</div>
									{/each}
								</div>
							{/if}
						</div>
					{/if}

					<!-- ================================================ -->
					<!-- TAB 2: PROFILE & PERSONAL DETAILS                -->
					<!-- ================================================ -->
					{#if activeTab === 'profile'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800">
								<div>
									<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">ব্যক্তিগত তথ্য ও নিরাপত্তা</h2>
									<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">আপনার নাম ও যোগাযোগ বিবরণী সবসময় হালনাগাদ রাখুন।</p>
								</div>
								<Button
									variant="outline"
									size="sm"
									class="rounded-xl border-slate-200 dark:border-slate-700 text-xs h-8.5 px-3.5 font-bold gap-1.5 text-slate-700 dark:text-slate-300 cursor-pointer"
									onclick={() => (isEditingProfile = !isEditingProfile)}
								>
									{#if isEditingProfile}
										<X class="w-3.5 h-3.5" />
										<span>বাতিল</span>
									{:else}
										<Edit3 class="w-3.5 h-3.5" />
										<span>এডিট করুন</span>
									{/if}
								</Button>
							</div>

							<form onsubmit={(e) => { e.preventDefault(); handleSaveProfile(); }} class="space-y-4">
								<div>
									<label for="prof-fullname" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">পুরো নাম</label>
									{#if isEditingProfile}
										<input
											id="prof-fullname"
											type="text"
											bind:value={editFullName}
											class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#E21A70]/20 focus:border-[#E21A70]"
										/>
									{:else}
										<div class="px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white font-semibold">
											{profile?.full_name || 'আনোয়ারুল করিম'}
										</div>
									{/if}
								</div>

								<div>
									<label for="prof-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">ফোন নম্বর (প্রাইমারি লগইন আইডি)</label>
									<div class="px-3.5 py-2.5 bg-slate-100 dark:bg-slate-800/80 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-600 dark:text-slate-400 font-mono flex items-center justify-between">
										<span>{profile?.phone || '+8801733333333'}</span>
										<span class="text-[10px] font-bold text-emerald-700 bg-emerald-50 dark:bg-emerald-950/40 px-2 py-0.5 rounded-full border border-emerald-200 dark:border-emerald-800">
											ভেরিফায়েড
										</span>
									</div>
								</div>

								<div>
									<label for="prof-email" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">ইমেইল ঠিকানা</label>
									{#if isEditingProfile}
										<input
											id="prof-email"
											type="email"
											bind:value={editEmail}
											placeholder="example@mail.com"
											class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#E21A70]/20 focus:border-[#E21A70]"
										/>
									{:else}
										<div class="px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white font-medium">
											{profile?.email || 'anwarul@example.com'}
										</div>
									{/if}
								</div>

								{#if isEditingProfile}
									<div class="pt-2">
										<Button
											type="submit"
											disabled={savingProfile}
											class="bg-[#E21A70] hover:bg-[#c91461] text-white rounded-xl h-10 px-5 text-xs font-bold shadow-xs gap-1.5 cursor-pointer"
										>
											{#if savingProfile}
												<RefreshCw class="w-3.5 h-3.5 animate-spin" />
												<span>সংরক্ষণ হচ্ছে...</span>
											{:else}
												<Check class="w-3.5 h-3.5" />
												<span>পরিবর্তন সংরক্ষণ করুন</span>
											{/if}
										</Button>
									</div>
								{/if}
							</form>
						</div>
					{/if}

					<!-- ================================================ -->
					<!-- TAB 3: SAVED ADDRESSES                           -->
					<!-- ================================================ -->
					{#if activeTab === 'addresses'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800 flex-wrap gap-3">
								<div>
									<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">সংরক্ষিত ঠিকানাসমূহ</h2>
									<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">অর্ডারের সময় দ্রুততম ডেলিভারির জন্য আপনার বাসা ও অফিসের ঠিকানা সেভ রাখুন।</p>
								</div>

								<Button
									size="sm"
									class="bg-[#E21A70] hover:bg-[#c91461] text-white rounded-xl h-9 px-4 text-xs font-bold shadow-xs gap-1.5 cursor-pointer"
									onclick={() => (showAddAddress = !showAddAddress)}
								>
									{#if showAddAddress}
										<X class="w-3.5 h-3.5" />
										<span>বাতিল</span>
									{:else}
										<Plus class="w-3.5 h-3.5" />
										<span>+ নতুন ঠিকানা যোগ</span>
									{/if}
								</Button>
							</div>

							<!-- Inline Add Form -->
							{#if showAddAddress}
								<div class="p-5 rounded-2xl bg-pink-50/40 dark:bg-pink-950/20 border border-[#E21A70]/20 space-y-4">
									<h3 class="text-xs font-extrabold text-[#E21A70] uppercase tracking-wider">
										নতুন ডেলিভারি ঠিকানা ফরম
									</h3>

									<form onsubmit={(e) => { e.preventDefault(); handleAddAddress(); }} class="space-y-3.5">
										<!-- Label selector -->
										<div>
											<span class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">ঠিকানার ধরন</span>
											<div class="flex items-center gap-2">
												{#each ['Home', 'Work', 'Other'] as lbl}
													<button
														type="button"
														onclick={() => (newLabel = lbl as any)}
														class="px-3.5 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {newLabel === lbl
															? 'bg-[#E21A70] text-white shadow-2xs'
															: 'bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-400 border border-slate-200 dark:border-slate-700'}"
													>
														{lbl === 'Home' ? 'বাসা (Home)' : lbl === 'Work' ? 'অফিস (Work)' : 'অন্যান্য (Other)'}
													</button>
												{/each}
											</div>
										</div>

										<!-- Detailed Address Line -->
										<div>
											<label for="addr-line" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">বিস্তারিত ঠিকানা (বাড়ি, রোড, এলাকা)</label>
											<input
												id="addr-line"
												type="text"
												bind:value={newAddressLine}
												placeholder="যেমন: বাড়ি ৪৫, রোড ৮, ধানমন্ডি, ঢাকা"
												class="w-full px-3.5 py-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#E21A70]/20 focus:border-[#E21A70]"
											/>
										</div>

										<!-- Delivery Notes -->
										<div>
											<label for="addr-inst" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">ডেলিভারি রাইডারের জন্য নোট (ঐচ্ছিক)</label>
											<input
												id="addr-inst"
												type="text"
												bind:value={newInstructions}
												placeholder="যেমন: ৩য় তলা, কলিংবেল চাপুন"
												class="w-full px-3.5 py-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#E21A70]/20 focus:border-[#E21A70]"
											/>
										</div>

										<div class="flex items-center gap-2 pt-1">
											<input
												type="checkbox"
												id="set-default-addr"
												bind:checked={newIsDefault}
												class="rounded border-slate-300 text-[#E21A70] focus:ring-[#E21A70]"
											/>
											<label for="set-default-addr" class="text-xs font-semibold text-slate-700 dark:text-slate-300 cursor-pointer">
												এই ঠিকানাকে ডিফল্ট ডেলিভারি লোকেশন হিসেবে সেট করুন
											</label>
										</div>

										<div class="flex items-center gap-2.5 pt-2">
											<Button
												type="submit"
												disabled={savingAddress}
												class="bg-[#E21A70] hover:bg-[#c91461] text-white rounded-xl h-10 px-5 text-xs font-bold shadow-xs gap-1.5 cursor-pointer"
											>
												{#if savingAddress}
													<RefreshCw class="w-3.5 h-3.5 animate-spin" />
													<span>সংরক্ষণ হচ্ছে...</span>
												{:else}
													<Check class="w-3.5 h-3.5" />
													<span>ঠিকানা সংরক্ষণ করুন</span>
												{/if}
											</Button>

											<Button
												type="button"
												variant="outline"
												class="rounded-xl border-slate-200 dark:border-slate-700 h-10 px-4 text-xs font-semibold cursor-pointer"
												onclick={() => (showAddAddress = false)}
											>
												বাতিল
											</Button>
										</div>
									</form>
								</div>
							{/if}

							<!-- Saved Addresses Grid -->
							{#if addresses.length === 0}
								<div class="text-center py-12 bg-slate-50 dark:bg-slate-800/40 rounded-2xl border border-dashed border-slate-200 dark:border-slate-700 text-slate-400 text-xs">
									কোনো ঠিকানা সেভ করা নেই। উপরে "নতুন ঠিকানা যোগ" বাটনে ক্লিক করে যুক্ত করুন।
								</div>
							{:else}
								<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
									{#each addresses as addr}
										<div class="p-5 rounded-2xl bg-slate-50/70 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 hover:border-[#E21A70]/40 transition-all flex flex-col justify-between gap-4">
											<div class="space-y-2">
												<div class="flex items-center justify-between">
													<div class="flex items-center gap-2">
														<div class="w-8 h-8 rounded-xl bg-pink-100 dark:bg-pink-950/50 text-[#E21A70] flex items-center justify-center shrink-0">
															{#if addr.label === 'Home'}
																<Home class="w-4 h-4" />
															{:else if addr.label === 'Work'}
																<Briefcase class="w-4 h-4" />
															{:else}
																<MapPin class="w-4 h-4" />
															{/if}
														</div>
														<span class="font-black text-sm text-slate-900 dark:text-white">{addr.label}</span>
													</div>

													{#if addr.is_default}
														<span class="px-2.5 py-0.5 rounded-full bg-emerald-100 text-emerald-800 text-[10px] font-bold">
															ডিফল্ট
														</span>
													{/if}
												</div>

												<p class="text-xs text-slate-700 dark:text-slate-300 leading-relaxed pt-1 font-medium">
													{addr.address_line}
												</p>

												{#if addr.delivery_instructions}
													<div class="text-[11px] text-slate-500 font-medium">
														রাইডার নোট: {addr.delivery_instructions}
													</div>
												{/if}
											</div>

											<div class="pt-3 border-t border-slate-200/60 dark:border-slate-700 flex items-center justify-end">
												<Button
													variant="ghost"
													size="sm"
													class="rounded-xl text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/20 h-8 px-2.5 text-xs font-semibold gap-1 cursor-pointer"
													onclick={() => handleDeleteAddress(addr.id)}
												>
													<Trash2 class="w-3.5 h-3.5" />
													<span>মুছে ফেলুন</span>
												</Button>
											</div>
										</div>
									{/each}
								</div>
							{/if}
						</div>
					{/if}

					<!-- ================================================ -->
					<!-- TAB 4: WALLET & PAYMENT METHODS                  -->
					<!-- ================================================ -->
					{#if activeTab === 'wallet'}
						<div class="space-y-5">
							<!-- Foodpanda Pay Balance Card -->
							<div class="bg-gradient-to-br from-[#E21A70] via-rose-600 to-pink-700 rounded-3xl p-6 sm:p-7 text-white shadow-lg shadow-[#E21A70]/20 flex flex-col sm:flex-row sm:items-center justify-between gap-5">
								<div class="space-y-1">
									<div class="flex items-center gap-2">
										<Wallet class="w-5 h-5 text-pink-200" />
										<span class="text-xs uppercase font-extrabold tracking-wider text-pink-100">কাদিপে ওয়ালেট ব্যালেন্স</span>
									</div>
									<div class="text-3xl sm:text-4xl font-black tracking-tight pt-1">
										{walletStore.balanceFormatted}
									</div>
									<p class="text-xs text-pink-100">
										ইনস্ট্যান্ট ক্যাশব্যাক, রিফান্ড ও দ্রুত ১-ট্যাপ চেকআউট
									</p>
								</div>

								<div class="flex items-center gap-2.5">
									<Button
										onclick={() => (showTopupModal = true)}
										class="bg-white text-[#E21A70] hover:bg-pink-50 font-black text-xs h-10 px-5 rounded-xl shadow-md cursor-pointer"
									>
										+ ব্যালেন্স যোগ করুন
									</Button>
								</div>
							</div>

							<!-- Transactions History -->
							<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-4">
								<div class="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-slate-800">
									<h3 class="text-sm font-extrabold text-slate-900 dark:text-white">লেনদেন বিবরণী</h3>
									<span class="text-xs text-slate-400 font-semibold">{toBengaliNum(walletStore.transactions.length)} টি রেকর্ড</span>
								</div>

								{#if walletStore.transactions.length === 0}
									<div class="text-center py-8 text-xs text-slate-400">কোনো লেনদেন রেকর্ড পাওয়া যায়নি।</div>
								{:else}
									<div class="space-y-3">
										{#each walletStore.transactions as tx}
											<div class="p-3.5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700 flex items-center justify-between">
												<div class="flex items-center gap-3">
													<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
														<CheckCircle2 class="w-4 h-4" />
													</div>
													<div>
														<div class="text-xs font-bold text-slate-900 dark:text-white">{tx.description || tx.type}</div>
														<div class="text-[10px] text-slate-400 font-mono">{new Date(tx.created_at).toLocaleDateString('bn-BD')} • {tx.id.slice(0, 8)}</div>
													</div>
												</div>
												<span class="text-xs font-black {tx.amount > 0 ? 'text-emerald-600' : 'text-rose-600'}">
													{tx.amount > 0 ? '+' : ''}৳{(Math.abs(tx.amount) / 100).toFixed(2)}
												</span>
											</div>
										{/each}
									</div>
								{/if}
							</div>
						</div>
					{/if}

					<!-- ================================================ -->
					<!-- TAB 5: PANDAPRO MEMBERSHIP                       -->
					<!-- ================================================ -->
					{#if activeTab === 'pandapro'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<!-- Header -->
							<div class="flex items-center justify-between flex-wrap gap-3 pb-4 border-b border-slate-100 dark:border-slate-800">
								<div class="flex items-center gap-3">
									<div class="w-12 h-12 rounded-2xl bg-amber-400/20 text-amber-500 border border-amber-400/40 flex items-center justify-center">
										<Crown class="w-6 h-6 fill-amber-400" />
									</div>
									<div>
										<h2 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
											<span>pandapro মেম্বারশিপ</span>
											<span class="px-2.5 py-0.5 rounded-full bg-emerald-100 text-emerald-800 text-xs font-bold">সক্রিয়</span>
										</h2>
										<p class="text-xs text-slate-400">প্রতি মাসে হাজার টাকার বেশি নিশ্চিত সেভিংস উপভোগ করুন।</p>
									</div>
								</div>
							</div>

							<!-- Benefits Grid -->
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
								<div class="p-4 rounded-2xl bg-pink-50/60 dark:bg-pink-950/20 border border-[#E21A70]/20 space-y-1.5">
									<div class="text-[#E21A70] font-black text-sm flex items-center gap-2">
										<CheckCircle2 class="w-4 h-4" />
										<span>আনলিমিটেড ফ্রি ডেলিভারি</span>
									</div>
									<p class="text-xs text-slate-600 dark:text-slate-400">
										যেকোনো পার্টনার রেস্তোরাঁ ও মার্টে ৳১৯৯+ অর্ডারে সম্পূর্ণ ফ্রি ডেলিভারি।
									</p>
								</div>

								<div class="p-4 rounded-2xl bg-amber-50/60 dark:bg-amber-950/20 border border-amber-300/30 space-y-1.5">
									<div class="text-amber-700 dark:text-amber-400 font-black text-sm flex items-center gap-2">
										<Percent class="w-4 h-4" />
										<span>অতিরিক্ত ২৫% পর্যন্ত ছাড়</span>
									</div>
									<p class="text-xs text-slate-600 dark:text-slate-400">
										শীর্ষ ব্র্যান্ড ও কাচ্চি ভাই, চিলক্স, KFC-তে স্পেশাল pandapro অফার।
									</p>
								</div>

								<div class="p-4 rounded-2xl bg-violet-50/60 dark:bg-violet-950/20 border border-violet-200 dark:border-violet-800 space-y-1.5">
									<div class="text-[#5B4DFF] font-black text-sm flex items-center gap-2">
										<Clock class="w-4 h-4" />
										<span>প্রায়োরিটি এক্সপ্রেস ডেলিভারি</span>
									</div>
									<p class="text-xs text-slate-600 dark:text-slate-400">
										আপনার অর্ডারে সবার আগে রাইডার অ্যাসাইন এবং দ্রুততম ডেলিভারি।
									</p>
								</div>

								<div class="p-4 rounded-2xl bg-emerald-50/60 dark:bg-emerald-950/20 border border-emerald-200 dark:border-emerald-800 space-y-1.5">
									<div class="text-emerald-700 dark:text-emerald-400 font-black text-sm flex items-center gap-2">
										<ShieldCheck class="w-4 h-4" />
										<span>ফার্স্ট-ক্লাস ২৪/৭ সাপোর্ট</span>
									</div>
									<p class="text-xs text-slate-600 dark:text-slate-400">
										যেকোনো প্রয়োজনে ডেডিকেটেড ভিআইপি কাস্টমার সার্ভিস প্রতিনিধি।
									</p>
								</div>
							</div>
						</div>
					{/if}

					<!-- ================================================ -->
					<!-- TAB 6: VOUCHERS & PROMOS                         -->
					<!-- ================================================ -->
					{#if activeTab === 'vouchers'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div>
								<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">ভাউচার ও প্রোমো কোড</h2>
								<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">আপনার সকল সক্রিয় ডিসকাউন্ট কুপন ও কোড প্রয়োগ করুন।</p>
							</div>

							<!-- Apply Promo Code Input -->
							<div class="flex items-center gap-2">
								<div class="relative flex-1">
									<Tag class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
									<input
										type="text"
										bind:value={promoCodeInput}
										placeholder="ভাউচার কোড লিখুন (যেমন: WELCOME50)"
										class="w-full pl-10 pr-4 py-2.5 uppercase font-bold text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl focus:outline-none focus:ring-2 focus:ring-[#E21A70]/20 focus:border-[#E21A70]"
									/>
								</div>
								<Button
									disabled={applyingPromo}
									onclick={handleApplyPromo}
									class="bg-[#E21A70] hover:bg-[#c91461] text-white rounded-xl text-xs font-bold h-10 px-5 shadow-xs cursor-pointer"
								>
									{#if applyingPromo}
										<RefreshCw class="w-3.5 h-3.5 animate-spin" />
									{:else}
										<span>প্রয়োগ করুন</span>
									{/if}
								</Button>
							</div>

							<!-- Active Vouchers Grid -->
							<div class="space-y-3 pt-2">
								<h3 class="text-xs font-bold text-slate-500 uppercase tracking-wider">সক্রিয় ভাউচারসমূহ</h3>

								{#each availableVouchers as v}
									<div class="p-4 rounded-2xl border-2 border-dashed border-[#E21A70]/30 bg-pink-50/30 dark:bg-pink-950/20 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
										<div class="flex items-center gap-3">
											<div class="w-10 h-10 rounded-xl bg-[#E21A70] text-white flex items-center justify-center font-black text-xs shrink-0">
												%
											</div>
											<div>
												<div class="flex items-center gap-2">
													<span class="font-black text-xs text-[#E21A70] font-mono tracking-wider bg-white dark:bg-slate-900 px-2 py-0.5 rounded border border-[#E21A70]/30">{v.code}</span>
													<span class="text-xs font-bold text-slate-900 dark:text-white">{v.title}</span>
												</div>
												<div class="text-[11px] text-slate-500 mt-0.5">
													{v.desc} • <span class="text-amber-600 font-semibold">{v.expiry}</span>
												</div>
											</div>
										</div>

										<button
											type="button"
											onclick={() => copyToClipboard(v.code, `ভাউচার কোড "${v.code}" কপি করা হয়েছে!`)}
											class="self-end sm:self-auto px-3.5 py-1.5 rounded-xl bg-white dark:bg-slate-800 hover:bg-pink-50 text-[#E21A70] font-bold text-xs border border-[#E21A70]/30 flex items-center gap-1.5 cursor-pointer shadow-2xs"
										>
											<Copy class="w-3.5 h-3.5" />
											<span>কপি কোড</span>
										</button>
									</div>
								{/each}
							</div>
						</div>
					{/if}

					<!-- ================================================ -->
					<!-- TAB 7: REWARDS / LOYALTY POINTS                  -->
					<!-- ================================================ -->
					{#if activeTab === 'rewards'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div class="flex items-center justify-between flex-wrap gap-3 pb-4 border-b border-slate-100 dark:border-slate-800">
								<div>
									<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
										<Gift class="w-5 h-5 text-amber-500" />
										<span>পয়েন্ট ও রিওয়ার্ড</span>
									</h2>
									<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">প্রতিটি অর্ডারে পয়েন্ট অর্জন করুন এবং খাবার অর্ডারে ডিসকাউন্ট নিন।</p>
								</div>

								<div class="text-right">
									<div class="text-2xl font-black text-amber-500">৪৫০ পয়েন্ট</div>
									<span class="text-[10px] text-slate-400 font-bold">ব্যালেন্স সমমূল্য ৳৪৫</span>
								</div>
							</div>

							<div class="p-4 rounded-2xl bg-amber-50/60 dark:bg-amber-950/20 border border-amber-300/30 text-xs text-slate-700 dark:text-slate-300 space-y-2">
								<div class="font-bold text-amber-800 dark:text-amber-400 flex items-center gap-1.5">
									<Sparkles class="w-4 h-4" />
									<span>পয়েন্ট অর্জনের নিয়ম:</span>
								</div>
								<p class="text-slate-600 dark:text-slate-400 leading-relaxed">
									প্রতি ৳১০০ অর্ডারে আপনি পাবেন ১০ পয়েন্ট। ৫০০ পয়েন্ট জমা হলে পরবর্তী অর্ডারে সরাসরি ৳৫০ ফ্ল্যাট ডিসকাউন্ট ভাউচারে কনভার্ট করতে পারবেন।
								</p>
							</div>
						</div>
					{/if}

					<!-- ================================================ -->
					<!-- TAB 8: REFER & EARN                              -->
					<!-- ================================================ -->
					{#if activeTab === 'referrals'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div class="text-center space-y-2 max-w-md mx-auto">
								<div class="w-14 h-14 rounded-2xl bg-pink-100 dark:bg-pink-950/40 text-[#E21A70] flex items-center justify-center mx-auto shadow-xs">
									<Users class="w-7 h-7" />
								</div>
								<h2 class="text-xl font-black text-slate-900 dark:text-white">
									বন্ধু ইনভাইট করুন, আয় করুন ৳১০০
								</h2>
								<p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed">
									আপনার রেফারেল কোড দিয়ে কোনো বন্ধু সাইন-আপ করে প্রথম অর্ডার সম্পন্ন করলেই আপনারা দুজনেই পাবেন ৳১০০ ডিসকাউন্ট ভাউচার!
								</p>
							</div>

							<!-- Referral Code Box -->
							<div class="p-5 rounded-2xl bg-slate-50 dark:bg-slate-800/80 border border-slate-200 dark:border-slate-700 max-w-md mx-auto space-y-3 text-center">
								<div class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">আপনার ইউনিক রেফারেল কোড</div>
								<div class="text-2xl font-black font-mono tracking-widest text-[#E21A70] bg-white dark:bg-slate-900 py-2 rounded-xl border border-slate-200 dark:border-slate-700">
									KAZI-ANW7
								</div>
								<Button
									onclick={() => copyToClipboard('KAZI-ANW7', 'রেফারেল কোড কপি করা হয়েছে! বন্ধুদের পাঠান।')}
									class="w-full bg-[#E21A70] hover:bg-[#c91461] text-white rounded-xl text-xs font-bold h-10 gap-2 cursor-pointer"
								>
									<Copy class="w-4 h-4" />
									<span>রেফারেল কোড কপি করুন</span>
								</Button>
							</div>
						</div>
					{/if}

					<!-- ================================================ -->
					<!-- TAB 9: HELP CENTER & HOTLINE                     -->
					<!-- ================================================ -->
					{#if activeTab === 'help'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div>
								<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">সাহায্য ও সাপোর্ট সেন্টার</h2>
								<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">অর্ডার সংক্রান্ত যেকোনো সমস্যা বা তথ্যের জন্য আমরা ২৪/৭ প্রস্তুত।</p>
							</div>

							<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
								<div class="p-5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 space-y-2">
									<div class="w-10 h-10 rounded-xl bg-pink-100 dark:bg-pink-950/40 text-[#E21A70] flex items-center justify-center">
										<Phone class="w-5 h-5" />
									</div>
									<h3 class="font-bold text-sm text-slate-900 dark:text-white">কাস্টমার কেয়ার হটলাইন</h3>
									<p class="text-xs text-slate-500">২৪ ঘণ্টা কাস্টমার সাপোর্ট লাইন খোলা রয়েছে</p>
									<a href="tel:09612889900" class="text-xs font-black text-[#E21A70] hover:underline block pt-1">
										০৯৬১২-৮৮৯৯০০ ↗
									</a>
								</div>

								<div class="p-5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 space-y-2">
									<div class="w-10 h-10 rounded-xl bg-violet-100 dark:bg-violet-950/40 text-[#5B4DFF] flex items-center justify-center">
										<HelpCircle class="w-5 h-5" />
									</div>
									<h3 class="font-bold text-sm text-slate-900 dark:text-white">সাপোর্ট টিকিট ও চ্যাট</h3>
									<p class="text-xs text-slate-500">অর্ডার মিসিং বা রিফান্ডের অনুরোধ জানান</p>
									<a href="/support" class="text-xs font-black text-[#5B4DFF] hover:underline block pt-1">
										সাপোর্ট পোর্টালে যান →
									</a>
								</div>
							</div>
						</div>
					{/if}

					<!-- ================================================ -->
					<!-- TAB 10: SETTINGS                                 -->
					<!-- ================================================ -->
					{#if activeTab === 'settings'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div>
								<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">সেটিংস ও পছন্দসমূহ</h2>
								<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">আপনার নোটিফিকেশন ও অ্যাকাউন্ট প্রেফারেন্স নির্ধারণ করুন।</p>
							</div>

							<div class="space-y-4">
								<div class="flex items-center justify-between p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
									<div>
										<div class="text-xs font-bold text-slate-900 dark:text-white">SMS ও পুশ নোটিফিকেশন</div>
										<div class="text-[11px] text-slate-500">অর্ডার স্ট্যাটাস ও অফারের আপডেট ফোনে পান</div>
									</div>
									<input type="checkbox" checked class="rounded border-slate-300 text-[#E21A70] focus:ring-[#E21A70]" />
								</div>

								<div class="flex items-center justify-between p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
									<div>
										<div class="text-xs font-bold text-slate-900 dark:text-white">প্রমোশনাল ইমেইল ও ডিসকাউন্ট অ্যালার্ট</div>
										<div class="text-[11px] text-slate-500">সাপ্তাহিক স্পেশাল ভাউচার ইমেইলে পান</div>
									</div>
									<input type="checkbox" checked class="rounded border-slate-300 text-[#E21A70] focus:ring-[#E21A70]" />
								</div>
							</div>
						</div>
					{/if}

				</div>
			</div>

		{/if}

	</div>
</div>

<!-- ============================================================ -->
<!-- TOPUP MODAL (KAZIPAY WALLET)                                 -->
<!-- ============================================================ -->
{#if showTopupModal}
	<div class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4 animate-in fade-in duration-150">
		<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-7 max-w-md w-full shadow-2xl border border-slate-200 dark:border-slate-700 space-y-5">
			<div class="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="flex items-center gap-2">
					<Wallet class="w-5 h-5 text-[#E21A70]" />
					<h3 class="font-black text-slate-900 dark:text-white text-base">কাদিপে ওয়ালেট টপ-আপ</h3>
				</div>
				<button
					type="button"
					onclick={() => (showTopupModal = false)}
					class="w-8 h-8 rounded-full hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-center text-slate-400 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Amount Selection -->
			<div>
				<span class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-2">টাকার পরিমাণ বেছে নিন</span>
				<div class="grid grid-cols-3 gap-2 mb-2">
					{#each [100, 500, 1000] as amt}
						<button
							type="button"
							onclick={() => (topupAmount = amt)}
							class="py-2.5 rounded-xl text-xs font-black transition-all cursor-pointer {topupAmount === amt
								? 'bg-[#E21A70] text-white shadow-xs'
								: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border border-slate-200 dark:border-slate-700'}"
						>
							৳{toBengaliNum(amt)}
						</button>
					{/each}
				</div>
				<input
					type="number"
					bind:value={topupAmount}
					min="10"
					placeholder="অথবা অন্য পরিমাণ লিখুন"
					class="w-full px-3.5 py-2 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs font-bold text-slate-900 dark:text-white focus:outline-none focus:border-[#E21A70]"
				/>
			</div>

			<!-- Method Selection -->
			<div>
				<span class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-2">পেমেন্ট গেটওয়ে</span>
				<div class="grid grid-cols-3 gap-2">
					<button
						type="button"
						onclick={() => (topupMethod = 'bkash')}
						class="p-2.5 rounded-xl border text-center text-xs font-bold transition-all cursor-pointer {topupMethod === 'bkash'
							? 'border-pink-500 bg-pink-50 text-pink-700 dark:bg-pink-950/40'
							: 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-600'}"
					>
						bKash
					</button>
					<button
						type="button"
						onclick={() => (topupMethod = 'nagad')}
						class="p-2.5 rounded-xl border text-center text-xs font-bold transition-all cursor-pointer {topupMethod === 'nagad'
							? 'border-orange-500 bg-orange-50 text-orange-700 dark:bg-orange-950/40'
							: 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-600'}"
					>
						Nagad
					</button>
					<button
						type="button"
						onclick={() => (topupMethod = 'card')}
						class="p-2.5 rounded-xl border text-center text-xs font-bold transition-all cursor-pointer {topupMethod === 'card'
							? 'border-blue-500 bg-blue-50 text-blue-700 dark:bg-blue-950/40'
							: 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-600'}"
					>
						Card
					</button>
				</div>
			</div>

			<Button
				disabled={isTopupLoading}
				onclick={handleExecuteTopup}
				class="w-full bg-[#E21A70] hover:bg-[#c91461] text-white rounded-xl h-11 text-xs font-bold shadow-md shadow-[#E21A70]/25 gap-2 cursor-pointer"
			>
				{#if isTopupLoading}
					<RefreshCw class="w-4 h-4 animate-spin" />
					<span>টপ-আপ সম্পন্ন হচ্ছে...</span>
				{:else}
					<span>৳{toBengaliNum(topupAmount)} টপ-আপ নিশ্চিত করুন</span>
					<ArrowRight class="w-4 h-4" />
				{/if}
			</Button>
		</div>
	</div>
{/if}
