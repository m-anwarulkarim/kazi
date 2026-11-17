<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { walletStore } from '$lib/stores/wallet.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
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
		Camera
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

	// Active Tab Navigation
	type TabKey = 'overview' | 'info' | 'addresses' | 'orders' | 'wallet';
	let activeTab = $state<TabKey>('overview');

	// Profile Edit In-Page Form
	let isEditingProfile = $state(false);
	let editFullName = $state('');
	let editEmail = $state('');
	let savingProfile = $state(false);

	// Address Add In-Page Form (100% No-Popup Policy)
	let showAddAddress = $state(false);
	let newLabel = $state<'Home' | 'Office' | 'Other'>('Home');
	let newAddressLine = $state('');
	let newInstructions = $state('');
	let newIsDefault = $state(false);
	let savingAddress = $state(false);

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

	// Sign-in State
	let loginPhone = $state('');
	let loginPassword = $state('');
	let isLoggingIn = $state(false);

	// Google Sign-In State
	let isGoogleLoggingIn = $state(false);
	let showGoogleAccountModal = $state(false);
	let customGoogleEmail = $state('');
	let customGoogleName = $state('');

	async function performGoogleLogin(email: string, fullName: string, avatarUrl?: string) {
		try {
			isGoogleLoggingIn = true;
			const res = await api.post<{ access_token: string; refresh_token?: string; user?: any }>('/auth/google', {
				email: email.trim(),
				full_name: fullName.trim(),
				avatar_url: avatarUrl || ''
			});
			if (res.success && res.data?.access_token) {
				auth.setTokens(res.data.access_token, res.data.refresh_token);
				showGoogleAccountModal = false;
				toast.success(`Google অ্যাকাউন্ট (${email}) দিয়ে সফলভাবে লগইন হয়েছে!`);
				await loadCustomerData();
			} else {
				toast.error(res.error || 'Google লগইন সম্পন্ন করা যায়নি');
			}
		} catch {
			toast.error('Google লগইন সার্ভার এরর');
		} finally {
			isGoogleLoggingIn = false;
		}
	}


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
			if (ordRes.success && ordRes.data) {
				orders = ordRes.data;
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

	function handleLogout() {
		auth.logout();
		profile = null;
		addresses = [];
		orders = [];
		toast.info('অ্যাকাউন্ট থেকে সফলভাবে লগআউট করা হয়েছে।');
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
		} catch (err) {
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
		} catch (err) {
			toast.error('সার্ভার এরর');
		}
	}

	onMount(() => {
		loadCustomerData();
	});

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

	// Calculate Total Spent
	const totalSpent = $derived(() => {
		return orders.reduce((sum, o) => sum + (o.grand_total || 0), 0);
	});
</script>

<svelte:head>
	<title>আমার কাস্টমার প্রোফাইল | KAZI SuperApp</title>
</svelte:head>

<div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-6">
	{#if !auth.isLoggedIn && !loading}
		<!-- Customer Guest/Login Card (100% No-Popup Inline Sign-in) -->
		<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 shadow-xs max-w-xl mx-auto space-y-6">
			<div class="text-center space-y-2">
				<div class="w-14 h-14 rounded-2xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center mx-auto border border-violet-100 shadow-2xs">
					<User class="w-7 h-7" />
				</div>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
					কাস্টমার একাউন্টে লগইন করুন
				</h1>
				<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 max-w-md mx-auto">
					আপনার প্রোফাইল, সংরক্ষিত ডেলিভারি ঠিকানা, ওয়ালেট ব্যালেন্স এবং অর্ডার হিস্টোরি দেখতে লগইন করুন।
				</p>
			</div>

			<!-- 1-Click Google Sign-In Button -->
			<div class="space-y-3">
				<button
					type="button"
					onclick={() => (showGoogleAccountModal = true)}
					disabled={isGoogleLoggingIn}
					class="w-full h-11 px-4 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 text-slate-800 text-xs sm:text-sm font-bold flex items-center justify-center gap-3 transition-all shadow-2xs hover:shadow-xs active:scale-98 cursor-pointer disabled:opacity-70"
				>
					{#if isGoogleLoggingIn}
						<RefreshCw class="w-4 h-4 animate-spin text-[#5B4DFF]" />
						<span>Google লগইন যাচাই হচ্ছে...</span>
					{:else}
						<svg class="w-4 h-4 shrink-0" viewBox="0 0 24 24">
							<path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" />
							<path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" />
							<path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.06H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.94l2.85-2.22.81-.63z" />
							<path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.06l3.66 2.84c.87-2.6 3.3-4.52 6.16-4.52z" />
						</svg>
						<span>Google দিয়ে লগইন করুন</span>
					{/if}
				</button>

				<!-- Divider -->
				<div class="relative flex items-center justify-center">
					<div class="border-t border-slate-200/80 w-full"></div>
					<span class="bg-white dark:bg-slate-900 px-3 text-[11px] font-semibold text-slate-400 dark:text-slate-500 shrink-0">অথবা ফোন নম্বর দিয়ে</span>
				</div>
			</div>

			<form onsubmit={(e) => { e.preventDefault(); handleLogin(); }} class="space-y-4">
				<div>
					<label for="cust-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">ফোন নম্বর</label>
					<div class="relative">
						<Phone class="w-4 h-4 text-slate-400 dark:text-slate-500 absolute left-3 top-1/2 -translate-y-1/2" />
						<input
							id="cust-phone"
							type="text"
							bind:value={loginPhone}
							placeholder="+8801XXXXXXXXX"
							class="w-full pl-9 pr-3 py-2 bg-slate-50 dark:bg-slate-800 border border-slate-200/80 rounded-xl text-xs sm:text-sm text-slate-800 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
						/>
					</div>
				</div>

				<div>
					<label for="cust-pass" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">পাসওয়ার্ড</label>
					<div class="relative">
						<Lock class="w-4 h-4 text-slate-400 dark:text-slate-500 absolute left-3 top-1/2 -translate-y-1/2" />
						<input
							id="cust-pass"
							type="password"
							bind:value={loginPassword}
							placeholder="পাসওয়ার্ড দিন"
							class="w-full pl-9 pr-3 py-2 bg-slate-50 dark:bg-slate-800 border border-slate-200/80 rounded-xl text-xs sm:text-sm text-slate-800 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
						/>
					</div>
				</div>

				<Button
					type="submit"
					disabled={isLoggingIn}
					class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-11 text-xs sm:text-sm font-bold shadow-md shadow-[#5B4DFF]/25 gap-2"
				>
					{#if isLoggingIn}
						<RefreshCw class="w-4 h-4 animate-spin" />
						<span>লগইন হচ্ছে...</span>
					{:else}
						<span>একাউন্টে প্রবেশ করুন</span>
						<ArrowRight class="w-4 h-4" />
					{/if}
				</Button>

				<div class="p-3 bg-violet-50/60 rounded-xl border border-violet-100 text-[11px] text-violet-800 text-center font-medium">
					ডেমো কাস্টমার টেস্ট লগইন প্রি-ফিল্ড রয়েছে: <strong>+8801733333333</strong>
				</div>
			</form>
		</div>
	{:else}
		<!-- 1. Top Hero Profile Header Card -->
		<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-7 border border-slate-200/80 shadow-xs flex flex-col lg:flex-row lg:items-center justify-between gap-6">
			<!-- Avatar & Identity Info -->
			<div class="flex items-center gap-4">
				<input type="file" accept="image/jpeg,image/png,image/webp,image/gif" class="hidden" bind:this={avatarInputEl} onchange={handleAvatarUpload} />
				<button
					type="button"
					onclick={() => avatarInputEl?.click()}
					disabled={uploadingAvatar}
					class="relative w-16 h-16 rounded-2xl overflow-hidden border border-violet-300 shrink-0 shadow-md shadow-[#5B4DFF]/20 group cursor-pointer"
				>
					{#if profile?.avatar_url}
						<img src={profile.avatar_url} alt={profile.full_name} class="w-full h-full object-cover" />
					{:else}
						<div class="w-full h-full bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white flex items-center justify-center font-black text-2xl">
							{profile?.full_name?.charAt(0) || 'A'}
						</div>
					{/if}
					<div class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity">
						{#if uploadingAvatar}
							<RefreshCw class="w-5 h-5 text-white animate-spin" />
						{:else}
							<Camera class="w-5 h-5 text-white" />
						{/if}
					</div>
					{#if profile?.is_verified}
						<span class="absolute -bottom-1 -right-1 w-5 h-5 rounded-full bg-emerald-500 border-2 border-white flex items-center justify-center text-white" title="ভেরিফায়েড কাস্টমার">
							<Check class="w-3 h-3 stroke-[3]" />
						</span>
					{/if}
				</button>

				<div>
					<div class="flex items-center gap-2.5 flex-wrap">
						<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
							{profile?.full_name || 'কাস্টমার প্রোফাইল'}
						</h1>
						<span class="px-2.5 py-0.5 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-700 text-xs font-bold">
							ভেরিফায়েড কাস্টমার
						</span>
						{#if profile?.is_vip}
							<span class="px-2.5 py-0.5 rounded-full bg-amber-50 border border-amber-200 text-amber-700 text-xs font-bold flex items-center gap-1">
								<Sparkles class="w-3 h-3" />
								<span>VIP Member</span>
							</span>
						{/if}
					</div>

					<div class="flex items-center gap-4 text-xs text-slate-500 dark:text-slate-400 mt-1 flex-wrap font-medium">
						<span class="flex items-center gap-1">
							<Phone class="w-3.5 h-3.5 text-slate-400 dark:text-slate-500" />
							<span>{profile?.phone || '+8801733333333'}</span>
						</span>
						{#if profile?.email}
							<span class="flex items-center gap-1">
								<Mail class="w-3.5 h-3.5 text-slate-400 dark:text-slate-500" />
								<span>{profile?.email}</span>
							</span>
						{/if}
						<span class="text-slate-400 dark:text-slate-500 font-mono text-[11px]">ID: #CUST-{profile?.id || '7'}</span>
					</div>
				</div>
			</div>

			<!-- Top Right Action Controls -->
			<div class="flex items-center gap-2.5 self-start lg:self-center flex-wrap">
				<Button
					variant="outline"
					size="sm"
					class="rounded-xl border-slate-200/80 h-9 px-3.5 text-xs font-semibold text-slate-700 dark:text-slate-300 hover:text-slate-900 gap-1.5 shadow-2xs"
					onclick={() => loadCustomerData()}
				>
					<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
					<span>রিফ্রেশ</span>
				</Button>

				<Button
					variant="ghost"
					size="sm"
					class="rounded-xl text-rose-600 hover:text-rose-700 hover:bg-rose-50 h-9 px-3 text-xs font-semibold gap-1.5"
					onclick={handleLogout}
				>
					<LogOut class="w-3.5 h-3.5" />
					<span>লগআউট</span>
				</Button>
			</div>
		</div>

		<!-- 2. Four Quick Stats Overview Cards -->
		<div class="grid grid-cols-2 sm:grid-cols-4 gap-3 sm:gap-4">
			<!-- Total Orders -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl p-4 sm:p-5 border border-slate-200/80 shadow-xs flex items-center justify-between">
				<div>
					<div class="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">মোট অর্ডার</div>
					<div class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white mt-1">{orders.length}</div>
					<div class="text-[10px] text-blue-600 font-semibold mt-0.5">সুপার-অ্যাপ অর্ডারস</div>
				</div>
				<div class="w-10 h-10 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center shrink-0">
					<Package class="w-5 h-5" />
				</div>
			</div>

			<!-- Total Spent -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl p-4 sm:p-5 border border-slate-200/80 shadow-xs flex items-center justify-between">
				<div>
					<div class="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">মোট খরচ</div>
					<div class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white mt-1">৳{totalSpent().toLocaleString('en-US')}</div>
					<div class="text-[10px] text-emerald-600 font-semibold mt-0.5">লাইফটাইম ভ্যালু (LTV)</div>
				</div>
				<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
					<CreditCard class="w-5 h-5" />
				</div>
			</div>

			<!-- Saved Addresses -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl p-4 sm:p-5 border border-slate-200/80 shadow-xs flex items-center justify-between">
				<div>
					<div class="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">সেভ করা ঠিকানা</div>
					<div class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white mt-1">{addresses.length}</div>
					<div class="text-[10px] text-violet-600 font-semibold mt-0.5">হোম ও অফিস লোকেশন</div>
				</div>
				<div class="w-10 h-10 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center shrink-0">
					<MapPin class="w-5 h-5" />
				</div>
			</div>

			<!-- Wallet Balance -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl p-4 sm:p-5 border border-slate-200/80 shadow-xs flex items-center justify-between">
				<div>
					<div class="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">কাজি ওয়ালেট</div>
					<div class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white mt-1">{walletStore.balanceFormatted}</div>
					<div class="text-[10px] text-amber-600 font-semibold mt-0.5">রিফান্ড ক্রেডিট ব্যালেন্স</div>
				</div>
				<div class="w-10 h-10 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center shrink-0">
					<Wallet class="w-5 h-5" />
				</div>
			</div>
		</div>

		<!-- 3. Modern In-Page Tabs (100% No-Popup Experience) -->
		<div class="flex items-center gap-1.5 p-1 bg-slate-100/90 rounded-2xl border border-slate-200/60 overflow-x-auto text-xs font-semibold">
			<button
				type="button"
				onclick={() => (activeTab = 'overview')}
				class="px-4 py-2 rounded-xl transition-all whitespace-nowrap {activeTab === 'overview'
					? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white font-bold shadow-2xs'
					: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
			>
				ওভারভিউ (Overview)
			</button>

			<button
				type="button"
				onclick={() => (activeTab = 'info')}
				class="px-4 py-2 rounded-xl transition-all whitespace-nowrap {activeTab === 'info'
					? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white font-bold shadow-2xs'
					: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
			>
				ব্যক্তিগত তথ্য (Profile Info)
			</button>

			<button
				type="button"
				onclick={() => (activeTab = 'addresses')}
				class="px-4 py-2 rounded-xl transition-all whitespace-nowrap {activeTab === 'addresses'
					? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white font-bold shadow-2xs'
					: 'text-slate-600 dark:text-slate-400 hover:text-slate-900'}"
			>
				ডেলিভারি ঠিকানা ({addresses.length})
			</button>

			<button
				type="button"
				onclick={() => (activeTab = 'orders')}
				class="px-4 py-2 rounded-xl transition-all whitespace-nowrap {activeTab === 'orders'
					? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white font-bold shadow-2xs'
					: 'text-slate-600 dark:text-slate-400 hover:text-slate-900'}"
			>
				অর্ডার হিস্টোরি ({orders.length})
			</button>

			<button
				type="button"
				onclick={() => (activeTab = 'wallet')}
				class="px-4 py-2 rounded-xl transition-all whitespace-nowrap {activeTab === 'wallet'
					? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white font-bold shadow-2xs'
					: 'text-slate-600 dark:text-slate-400 hover:text-slate-900'}"
			>
				কাজি ওয়ালেট ({walletStore.balanceFormatted})
			</button>
		</div>

		<!-- 4. Tab 1: Overview Dashboard Content -->
		{#if activeTab === 'overview'}
			<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
				<!-- Recent Active Orders Column (2 cols on lg) -->
				<div class="lg:col-span-2 space-y-4">
					<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 border border-slate-200/80 shadow-xs space-y-4">
						<div class="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-slate-800">
							<div class="flex items-center gap-2">
								<Package class="w-4 h-4 text-[#5B4DFF]" />
								<h2 class="text-sm font-bold text-slate-900 dark:text-white">সাম্প্রতিক অর্ডারসমূহ</h2>
							</div>
							<button
								type="button"
								onclick={() => (activeTab = 'orders')}
								class="text-xs font-semibold text-[#5B4DFF] hover:underline flex items-center gap-1"
							>
								<span>সব দেখুন</span>
								<ArrowRight class="w-3 h-3" />
							</button>
						</div>

						{#if orders.length === 0}
							<div class="text-center py-8 text-xs text-slate-400 dark:text-slate-500">
								এখনো কোনো অর্ডার সম্পন্ন করা হয়নি।
							</div>
						{:else}
							<div class="space-y-3">
								{#each orders.slice(0, 3) as ord}
									<div class="p-4 rounded-2xl bg-slate-50/70 dark:bg-slate-800 border border-slate-200/70 hover:border-violet-300 transition-all flex flex-col sm:flex-row sm:items-center justify-between gap-3">
										<div class="space-y-1">
											<div class="flex items-center gap-2 flex-wrap">
												<span class="font-extrabold text-xs text-slate-900 dark:text-white font-mono">{ord.order_number}</span>
												<span class="px-2 py-0.5 rounded-full text-[10px] font-bold {ord.status === 'DELIVERED' ? 'bg-emerald-50 text-emerald-700 border border-emerald-200' : 'bg-blue-50 text-blue-700 border border-blue-200'}">
													{ord.status}
												</span>
											</div>
											<div class="text-[11px] text-slate-500 dark:text-slate-400">
												{ord.items && ord.items.length > 0 ? ord.items.map(i => `${i.item_name} (x${i.quantity})`).join(', ') : 'খাবার আইটেম'}
											</div>
											<div class="text-[10px] text-slate-400 dark:text-slate-500 font-mono">
												{formatDate(ord.created_at)}
											</div>
										</div>

										<div class="flex items-center gap-3 self-end sm:self-auto">
											<span class="text-sm font-black text-slate-900 dark:text-white">৳{ord.grand_total}</span>
											<a href={`/orders/track/${ord.id}`}>
												<Button variant="outline" size="sm" class="rounded-xl border-slate-200/80 text-xs h-8 px-3 font-semibold gap-1 text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF]">
													<span>ট্র্যাকিং</span>
													<ExternalLink class="w-3 h-3 text-slate-400 dark:text-slate-500" />
												</Button>
											</a>
										</div>
									</div>
								{/each}
							</div>
						{/if}
					</div>

					<!-- Primary Delivery Address Preview -->
					<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 border border-slate-200/80 shadow-xs space-y-3">
						<div class="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-slate-800">
							<div class="flex items-center gap-2">
								<MapPin class="w-4 h-4 text-emerald-600" />
								<h2 class="text-sm font-bold text-slate-900 dark:text-white">ডিফল্ট ডেলিভারি লোকেশন</h2>
							</div>
							<button
								type="button"
								onclick={() => (activeTab = 'addresses')}
								class="text-xs font-semibold text-[#5B4DFF] hover:underline"
							>
								ম্যানেজ ঠিকানা
							</button>
						</div>

						{#if addresses.length > 0}
							{@const primaryAddr = addresses.find(a => a.is_default) || addresses[0]}
							<div class="flex items-start gap-3 p-3.5 bg-slate-50 dark:bg-slate-800 rounded-2xl border border-slate-200/70">
								<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-700 flex items-center justify-center shrink-0 mt-0.5">
									{#if primaryAddr.label === 'Home'}
										<Home class="w-4 h-4" />
									{:else if primaryAddr.label === 'Office'}
										<Briefcase class="w-4 h-4" />
									{:else}
										<MapPin class="w-4 h-4" />
									{/if}
								</div>
								<div>
									<div class="flex items-center gap-2">
										<span class="text-xs font-extrabold text-slate-900 dark:text-white">{primaryAddr.label}</span>
										<span class="px-2 py-0.5 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-700 text-[10px] font-bold">
											ডিফল্ট
										</span>
									</div>
									<div class="text-xs text-slate-600 dark:text-slate-400 mt-1">{primaryAddr.address_line}</div>
									{#if primaryAddr.delivery_instructions}
										<div class="text-[11px] text-slate-400 dark:text-slate-500 mt-0.5">
											নোট: {primaryAddr.delivery_instructions}
										</div>
									{/if}
								</div>
							</div>
						{:else}
							<div class="text-xs text-slate-400 dark:text-slate-500 py-3">
								কোনো ডেলিভারি ঠিকানা সেভ করা নেই।
							</div>
						{/if}
					</div>
				</div>

				<!-- Right Side: Account Security & Kazi Perks (1 col) -->
				<div class="space-y-4">
					<!-- Account Status & Trust -->
					<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 border border-slate-200/80 shadow-xs space-y-4">
						<div class="flex items-center gap-2 pb-3 border-b border-slate-100 dark:border-slate-800">
							<ShieldCheck class="w-4 h-4 text-emerald-600" />
							<h3 class="text-sm font-bold text-slate-900 dark:text-white">অ্যাকাউন্ট ভেরিফিকেশন ও নিরাপত্তা</h3>
						</div>

						<div class="space-y-3 text-xs">
							<div class="flex items-center justify-between">
								<span class="text-slate-500 dark:text-slate-400">মোবাইল OTP ভেরিফিকেশন</span>
								<span class="font-bold text-emerald-600 flex items-center gap-1">
									<CheckCircle2 class="w-3.5 h-3.5" />
									<span>ভেরিফায়েড</span>
								</span>
							</div>

							<div class="flex items-center justify-between">
								<span class="text-slate-500 dark:text-slate-400">কুরিয়ার ডেলিভারি রেটিং</span>
								<span class="font-bold text-blue-600">১০০% সাকসেস রেট</span>
							</div>

							<div class="flex items-center justify-between">
								<span class="text-slate-500 dark:text-slate-400">পেমেন্ট মেথড প্রোটেকশন</span>
								<span class="font-bold text-slate-800">256-bit SSL সিকিউরড</span>
							</div>
						</div>

						<div class="p-3 bg-slate-50 dark:bg-slate-800 rounded-2xl border border-slate-200/70 text-[11px] text-slate-600 dark:text-slate-400 leading-relaxed">
							আপনার অ্যাকাউন্ট কাজি সুপার-অ্যাপের ডেডিকেটেড হাইপার-লোকাল সিকিউরিটি ফিল্টার দ্বারা সুরক্ষিত।
						</div>
					</div>

					<!-- Wallet Quick Balance -->
					<div class="bg-gradient-to-br from-[#5B4DFF]/10 to-indigo-50/50 rounded-3xl p-6 border border-violet-200/80 space-y-3">
						<div class="flex items-center justify-between">
							<span class="text-xs font-bold text-[#5B4DFF]">কাজি ওয়ালেট ব্যালেন্স</span>
							<Wallet class="w-4 h-4 text-[#5B4DFF]" />
						</div>
						<div class="text-2xl font-black text-slate-900 dark:text-white">{walletStore.balanceFormatted}</div>
						<p class="text-[11px] text-slate-600 dark:text-slate-400">
							যেকোনো অর্ডারে ওয়ালেট ব্যালেন্স থেকে অটোমেটিক পেমেন্ট কেটে নেওয়া যাবে।
						</p>
						<button
							type="button"
							onclick={() => (activeTab = 'wallet')}
							class="text-xs font-bold text-[#5B4DFF] hover:underline flex items-center gap-1 pt-1"
						>
							<span>লেনদেন বিবরণী দেখুন</span>
							<ChevronRight class="w-3.5 h-3.5" />
						</button>
					</div>
				</div>
			</div>
		{/if}

		<!-- 5. Tab 2: Personal Profile Info Form -->
		{#if activeTab === 'info'}
			<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-7 border border-slate-200/80 shadow-xs space-y-6 max-w-2xl">
				<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800">
					<div>
						<h2 class="text-base font-extrabold text-slate-900 dark:text-white">ব্যক্তিগত তথ্য ও প্রোফাইল</h2>
						<p class="text-xs text-slate-400 dark:text-slate-500 mt-0.5">আপনার নাম ও যোগাযোগ বিবরণী আপডেট রাখুন।</p>
					</div>
					<Button
						variant="outline"
						size="sm"
						class="rounded-xl border-slate-200/80 text-xs h-8 px-3 font-semibold text-slate-700 dark:text-slate-300 gap-1.5"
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
								class="w-full px-3.5 py-2 bg-slate-50 dark:bg-slate-800 border border-slate-200/80 rounded-xl text-xs sm:text-sm text-slate-800 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
							/>
						{:else}
							<div class="px-3.5 py-2.5 bg-slate-50/70 dark:bg-slate-800 border border-slate-200/60 rounded-xl text-xs sm:text-sm text-slate-800 font-semibold">
								{profile?.full_name || 'দেওয়া হয়নি'}
							</div>
						{/if}
					</div>

					<div>
						<label for="prof-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">ফোন নম্বর (লগইন আইডি)</label>
						<div class="px-3.5 py-2.5 bg-slate-100/70 border border-slate-200/60 rounded-xl text-xs sm:text-sm text-slate-600 dark:text-slate-400 font-mono flex items-center justify-between">
							<span>{profile?.phone || '+8801733333333'}</span>
							<span class="text-[10px] font-bold text-emerald-700 bg-emerald-50 px-2 py-0.5 rounded-full border border-emerald-200">
								ভেরিফায়েড
							</span>
						</div>
					</div>

					<div>
						<label for="prof-email" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">ইমেইল অ্যাড্রেস</label>
						{#if isEditingProfile}
							<input
								id="prof-email"
								type="email"
								bind:value={editEmail}
								placeholder="example@mail.com"
								class="w-full px-3.5 py-2 bg-slate-50 dark:bg-slate-800 border border-slate-200/80 rounded-xl text-xs sm:text-sm text-slate-800 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
							/>
						{:else}
							<div class="px-3.5 py-2.5 bg-slate-50/70 dark:bg-slate-800 border border-slate-200/60 rounded-xl text-xs sm:text-sm text-slate-800 font-medium">
								{profile?.email || 'কোনো ইমেইল যুক্ত করা নেই'}
							</div>
						{/if}
					</div>

					{#if isEditingProfile}
						<div class="pt-2 flex items-center gap-3">
							<Button
								type="submit"
								disabled={savingProfile}
								class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-5 text-xs font-bold shadow-xs gap-1.5"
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

		<!-- 6. Tab 3: Address Book & In-Page Add Form (100% No-Popup) -->
		{#if activeTab === 'addresses'}
			<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-7 border border-slate-200/80 shadow-xs space-y-6">
				<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800 flex-wrap gap-3">
					<div>
						<h2 class="text-base font-extrabold text-slate-900 dark:text-white">ডেলিভারি ঠিকানা ও লোকেশন</h2>
						<p class="text-xs text-slate-400 dark:text-slate-500 mt-0.5">অর্ডারের সময় দ্রুত ডেলিভারির জন্য ঠিকানা সংরক্ষণ করে রাখুন।</p>
					</div>

					<Button
						size="sm"
						class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-9 px-4 text-xs font-bold shadow-xs gap-1.5"
						onclick={() => (showAddAddress = !showAddAddress)}
					>
						{#if showAddAddress}
							<X class="w-3.5 h-3.5" />
							<span>ফরম বন্ধ করুন</span>
						{:else}
							<Plus class="w-3.5 h-3.5" />
							<span>নতুন ঠিকানা যোগ করুন</span>
						{/if}
					</Button>
				</div>

				<!-- Inline Add Address Form (Expands in-page without any popup) -->
				{#if showAddAddress}
					<div class="p-5 rounded-2xl bg-violet-50/40 border border-violet-200/80 space-y-4 animate-in fade-in duration-200">
						<h3 class="text-xs font-extrabold text-violet-900 uppercase tracking-wider">
							নতুন ডেলিভারি ঠিকানা ফরম
						</h3>

						<form onsubmit={(e) => { e.preventDefault(); handleAddAddress(); }} class="space-y-3.5">
							<!-- Label selector -->
							<div>
								<span class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">ঠিকানার ধরন</span>
								<div class="flex items-center gap-2">
									{#each ['Home', 'Office', 'Other'] as lbl}
										<button
											type="button"
											onclick={() => (newLabel = lbl as any)}
											class="px-3.5 py-1.5 rounded-xl text-xs font-bold transition-all {newLabel === lbl
												? 'bg-[#5B4DFF] text-white shadow-2xs'
												: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-400 border border-slate-200/80 hover:bg-slate-50 dark:hover:bg-slate-800'}"
										>
											{lbl === 'Home' ? 'বাসা (Home)' : lbl === 'Office' ? 'অফিস (Office)' : 'অন্যান্য'}
										</button>
									{/each}
								</div>
							</div>

							<!-- Detailed Address Line -->
							<div>
								<label for="addr-line" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">বিস্তারিত ঠিকানা (বাসা, রোড, এলাকা, জেলা)</label>
								<input
									id="addr-line"
									type="text"
									bind:value={newAddressLine}
									placeholder="যেমন: বাড়ি ১২, রোড ৭, ধানমন্ডি, ঢাকা"
									class="w-full px-3.5 py-2 bg-white dark:bg-slate-900 border border-slate-200/80 rounded-xl text-xs sm:text-sm text-slate-800 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
								/>
							</div>

							<!-- Delivery Notes -->
							<div>
								<label for="addr-inst" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">ডেলিভারি ম্যানের জন্য নির্দেশিকা (ঐচ্ছিক)</label>
								<input
									id="addr-inst"
									type="text"
									bind:value={newInstructions}
									placeholder="যেমন: লিফটের ৩, কলিংবেল চাপুন বা দারোয়ান মামার কাছে দিন"
									class="w-full px-3.5 py-2 bg-white dark:bg-slate-900 border border-slate-200/80 rounded-xl text-xs sm:text-sm text-slate-800 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
								/>
							</div>

							<div class="flex items-center gap-2 pt-1">
								<input
									type="checkbox"
									id="set-default-addr"
									bind:checked={newIsDefault}
									class="rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF]"
								/>
								<label for="set-default-addr" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
									এই ঠিকানাকে ডিফল্ট ডেলিভারি লোকেশন হিসেবে সেট করুন
								</label>
							</div>

							<div class="flex items-center gap-2.5 pt-2">
								<Button
									type="submit"
									disabled={savingAddress}
									class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-5 text-xs font-bold shadow-xs gap-1.5"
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
									class="rounded-xl border-slate-200/80 h-10 px-4 text-xs font-semibold text-slate-700 dark:text-slate-300"
									onclick={() => (showAddAddress = false)}
								>
									বাতিল
								</Button>
							</div>
						</form>
					</div>
				{/if}

				<!-- Addresses List Grid -->
				{#if addresses.length === 0}
					<div class="text-center py-10 bg-slate-50/50 dark:bg-slate-800 rounded-2xl border border-dashed border-slate-200 dark:border-slate-700 text-slate-400 dark:text-slate-500 text-xs">
						কোনো ঠিকানা সংরক্ষিত নেই। "নতুন ঠিকানা যোগ করুন" বাটনে ক্লিক করে যোগ করুন।
					</div>
				{:else}
					<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
						{#each addresses as addr}
							<div class="p-5 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 hover:border-violet-300 transition-all flex flex-col justify-between gap-4">
								<div class="space-y-2">
									<div class="flex items-center justify-between">
										<div class="flex items-center gap-2">
											<div class="w-8 h-8 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center shrink-0">
												{#if addr.label === 'Home'}
													<Home class="w-4 h-4" />
												{:else if addr.label === 'Office'}
													<Briefcase class="w-4 h-4" />
												{:else}
													<MapPin class="w-4 h-4" />
												{/if}
											</div>
											<span class="font-extrabold text-sm text-slate-900 dark:text-white">{addr.label}</span>
										</div>

										{#if addr.is_default}
											<span class="px-2.5 py-0.5 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-700 text-[10px] font-bold">
												ডিফল্ট
											</span>
										{/if}
									</div>

									<p class="text-xs text-slate-700 dark:text-slate-300 leading-relaxed pt-1">
										{addr.address_line}
									</p>

									{#if addr.delivery_instructions}
										<div class="text-[11px] text-slate-400 dark:text-slate-500 font-medium">
											নির্দেশনা: {addr.delivery_instructions}
										</div>
									{/if}
								</div>

								<div class="pt-3 border-t border-slate-100 dark:border-slate-800 flex items-center justify-end gap-2">
									<Button
										variant="ghost"
										size="sm"
										class="rounded-xl text-rose-600 hover:text-rose-700 hover:bg-rose-50 h-8 px-2.5 text-xs font-semibold gap-1"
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

		<!-- 7. Tab 4: Order History List -->
		{#if activeTab === 'orders'}
			<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-7 border border-slate-200/80 shadow-xs space-y-5">
				<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800">
					<div>
						<h2 class="text-base font-extrabold text-slate-900 dark:text-white">আমার সকল অর্ডার</h2>
						<p class="text-xs text-slate-400 dark:text-slate-500 mt-0.5">আপনার বিগত ও চলমান সকল খাদ্য ও কুরিয়ার পার্সেল অর্ডার।</p>
					</div>
					<Badge variant="outline" class="border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 text-xs font-bold px-3 py-1">
						{orders.length} টি মোট অর্ডার
					</Badge>
				</div>

				{#if orders.length === 0}
					<div class="text-center py-12 text-slate-400 dark:text-slate-500 text-xs">
						কোনো অর্ডার পাওয়া যায়নি।
					</div>
				{:else}
					<div class="space-y-4">
						{#each orders as ord}
							<div class="p-5 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 hover:border-violet-300 transition-all space-y-3.5">
								<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 pb-2.5 border-b border-slate-100 dark:border-slate-800">
									<div class="flex items-center gap-2.5 flex-wrap">
										<span class="font-extrabold text-sm text-slate-900 dark:text-white font-mono">{ord.order_number}</span>
										<span class="px-2.5 py-0.5 rounded-full text-[10px] font-bold {ord.status === 'DELIVERED' ? 'bg-emerald-50 text-emerald-700 border border-emerald-200' : 'bg-blue-50 text-blue-700 border border-blue-200'}">
											{ord.status}
										</span>
										<span class="text-[11px] text-slate-400 dark:text-slate-500 font-mono">
											{formatDate(ord.created_at)}
										</span>
									</div>

									<div class="flex items-center gap-3">
										<span class="text-sm font-black text-slate-900 dark:text-white">৳{ord.grand_total}</span>
										<span class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 uppercase">({ord.payment_method})</span>
									</div>
								</div>

								<!-- Items List -->
								<div class="text-xs text-slate-700 dark:text-slate-300 space-y-1">
									{#if ord.items && ord.items.length > 0}
										{#each ord.items as itm}
											<div class="flex items-center justify-between text-slate-600 dark:text-slate-400">
												<span>{itm.item_name} × {itm.quantity}</span>
												<span class="font-mono text-slate-900 dark:text-white">৳{itm.unit_price * itm.quantity}</span>
											</div>
										{/each}
									{:else}
										<div class="text-slate-400 dark:text-slate-500">খাবার ও সুপার-অ্যাপ আইটেম</div>
									{/if}
								</div>

								<!-- Security Codes & Tracking Action -->
								<div class="pt-3 border-t border-slate-100 dark:border-slate-800 flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-xs">
									<div class="flex items-center gap-4 text-slate-500 dark:text-slate-400 font-mono text-[11px]">
										{#if ord.delivery_otp}
											<span>ডেলিভারি OTP: <strong class="text-[#5B4DFF] font-bold">{ord.delivery_otp}</strong></span>
										{/if}
										{#if ord.handover_pin}
											<span>হ্যান্ডওভার PIN: <strong class="text-slate-900 dark:text-white font-bold">{ord.handover_pin}</strong></span>
										{/if}
									</div>

									<a href={`/orders/track/${ord.id}`}>
										<Button
											variant="outline"
											size="sm"
											class="rounded-xl border-slate-200/80 text-xs h-8 px-3 font-semibold text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] gap-1.5"
										>
											<span>লাইভ ট্র্যাকিং ম্যাপ</span>
											<ExternalLink class="w-3 h-3 text-slate-400 dark:text-slate-500" />
										</Button>
									</a>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		{/if}

		<!-- 8. Tab 5: Kazi Wallet & Refunds -->
		{#if activeTab === 'wallet'}
			<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
				<!-- Wallet Balance Card (1 col) -->
				<div class="bg-gradient-to-br from-[#5B4DFF] to-indigo-700 rounded-3xl p-6 text-white space-y-4 shadow-lg shadow-[#5B4DFF]/20 flex flex-col justify-between">
					<div class="space-y-1">
						<div class="flex items-center justify-between">
							<span class="text-xs uppercase font-extrabold tracking-wider text-white/80">কাজি ক্যাশ ব্যালেন্স</span>
							<Wallet class="w-5 h-5 text-white/90" />
						</div>
						<div class="text-3xl font-black tracking-tight pt-2">{walletStore.balanceFormatted}</div>
						<div class="text-xs text-white/70">ইনস্ট্যান্ট রিফান্ড ও ক্যাশব্যাক ক্রেডিট</div>
					</div>

					<div class="pt-4 border-t border-white/10 text-[11px] text-white/80 leading-relaxed">
						যেকোনো অর্ডারের সময় ওয়ালেট ব্যালেন্স থেকে অটোমেটিক পেমেন্ট কেটে নেওয়া যাবে।
					</div>
				</div>

				<!-- Transactions History Card (2 cols) -->
				<div class="lg:col-span-2 bg-white dark:bg-slate-900 rounded-3xl p-6 border border-slate-200/80 shadow-xs space-y-4">
					<div class="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-slate-800">
						<h3 class="text-sm font-extrabold text-slate-900 dark:text-white">ওয়ালেট লেনদেন বিবরণী</h3>
						<span class="text-xs text-slate-400 dark:text-slate-500 font-semibold">{walletStore.transactions.length} টি রেকর্ড</span>
					</div>

					<div class="space-y-3">
						{#each walletStore.transactions as tx}
							<div class="p-3.5 rounded-2xl bg-slate-50/70 dark:bg-slate-800 border border-slate-200/60 flex items-center justify-between">
								<div class="flex items-center gap-3">
									<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
										<CheckCircle2 class="w-4 h-4" />
									</div>
									<div>
										<div class="text-xs font-bold text-slate-900 dark:text-white">{tx.description || tx.type}</div>
										<div class="text-[10px] text-slate-400 dark:text-slate-500 font-mono">{new Date(tx.created_at).toLocaleDateString('bn-BD')} • {tx.id.slice(0, 8)}</div>
									</div>
								</div>
								<span class="text-xs font-black {tx.amount > 0 ? 'text-emerald-600' : 'text-rose-600'}">
									{tx.amount > 0 ? '+' : ''}৳{(Math.abs(tx.amount) / 100).toFixed(2)}
								</span>
							</div>
						{/each}
					</div>
				</div>
			</div>
		{/if}
	{/if}

	<!-- Google One-Click Account Picker Modal -->
	{#if showGoogleAccountModal}
		<div class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4">
			<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-7 max-w-md w-full shadow-2xl border border-slate-200/90 space-y-5">
				<!-- Header -->
				<div class="flex items-start justify-between">
					<div class="flex items-center gap-3">
						<div class="w-10 h-10 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200/80 flex items-center justify-center shadow-2xs">
							<svg class="w-5 h-5 shrink-0" viewBox="0 0 24 24">
								<path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" />
								<path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" />
								<path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.06H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.94l2.85-2.22.81-.63z" />
								<path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.06l3.66 2.84c.87-2.6 3.3-4.52 6.16-4.52z" />
							</svg>
						</div>
						<div>
							<h3 class="font-bold text-slate-900 dark:text-white text-base">Google দিয়ে সাইন-ইন</h3>
							<p class="text-xs text-slate-500 dark:text-slate-400">KAZI SuperApp-এ চালিয়ে যেতে অ্যাকাউন্ট বেছে নিন</p>
						</div>
					</div>
					<button
						type="button"
						onclick={() => (showGoogleAccountModal = false)}
						class="w-8 h-8 rounded-full hover:bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-slate-400 dark:text-slate-500 hover:text-slate-600 transition-colors cursor-pointer"
					>
						<X class="w-4 h-4" />
					</button>
				</div>

					<!-- Google Account Login -->
					<div class="space-y-3">
					<div class="space-y-2">
						<input
							type="email"
							bind:value={customGoogleEmail}
							placeholder="আপনার ইমেইল (যেমন: yourname@gmail.com)"
							class="w-full px-3 py-2 bg-slate-50 dark:bg-slate-800 border border-slate-200/80 rounded-xl text-xs text-slate-800 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
						/>
						<input
							type="text"
							bind:value={customGoogleName}
							placeholder="আপনার পূর্ণ নাম (ঐচ্ছিক)"
							class="w-full px-3 py-2 bg-slate-50 dark:bg-slate-800 border border-slate-200/80 rounded-xl text-xs text-slate-800 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
						/>
					</div>
					<Button
						type="button"
						disabled={!customGoogleEmail.trim() || isGoogleLoggingIn}
						onclick={() => performGoogleLogin(customGoogleEmail, customGoogleName || customGoogleEmail.split('@')[0])}
						class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 text-xs font-bold shadow-md shadow-[#5B4DFF]/25 gap-2 cursor-pointer"
					>
						{#if isGoogleLoggingIn}
							<RefreshCw class="w-3.5 h-3.5 animate-spin" />
							<span>সাইন-ইন হচ্ছে...</span>
						{:else}
							<span>এই Google অ্যাকাউন্ট দিয়ে প্রবেশ করুন</span>
							<ArrowRight class="w-3.5 h-3.5" />
						{/if}
					</Button>
				</div>
			</div>
		</div>
	{/if}
</div>
