<script lang="ts">
	import { userLocation } from "$lib/stores/location.svelte";
	import { onMount } from "svelte";
	import { toast } from "svelte-sonner";
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import { api } from "$lib/api";
	import { auth } from "$lib/stores/auth.svelte";
	import { i18n } from "$lib/i18n/index.svelte.js";
	import { cart } from "$lib/stores/cart.svelte";
	import { walletStore } from "$lib/stores/wallet.svelte";
	import { removeCurrentPushToken } from "$lib/utils/push-notifications";
	import { Wallet, Package, MapPin, Tag, User, Gift, Users, HelpCircle, Settings, Car } from "lucide-svelte";
	import { toBengaliNum } from "./_lib/profile-data";
	import type { AddressItem, UserProfile, CustomerOrder, FoodpandaTab, RideTrip } from "./_lib/types";
	import GuestLoginCard from "./_components/GuestLoginCard.svelte";
	import ProfileHeroCard from "./_components/ProfileHeroCard.svelte";
	import ProfileSidebar from "./_components/ProfileSidebar.svelte";
	import OrdersTab from "./_components/OrdersTab.svelte";
	import RidesTab from "./_components/RidesTab.svelte";
	import ProfileDetailsTab from "./_components/ProfileDetailsTab.svelte";
	import AddressesTab from "./_components/AddressesTab.svelte";
	import WalletTab from "./_components/WalletTab.svelte";
	import VouchersTab from "./_components/VouchersTab.svelte";
	import RewardsTab from "./_components/RewardsTab.svelte";
	import ReferralsTab from "./_components/ReferralsTab.svelte";
	import HelpTab from "./_components/HelpTab.svelte";
	import SettingsTab from "./_components/SettingsTab.svelte";
	import TopupModal from "./_components/TopupModal.svelte";

	// State
	let loading = $state(true);
	let profile = $state<UserProfile | null>(null);
	let addresses = $state<AddressItem[]>([]);
	let orders = $state<CustomerOrder[]>([]);
	let rides = $state<RideTrip[]>([]);

	const isBn = $derived(i18n.isBangla);

	// Active tab
	let activeTab = $state<FoodpandaTab>('orders');

	const tabTitles = $derived<Record<FoodpandaTab, string>>({
		orders: isBn ? 'আমার অর্ডার ও রিঅর্ডার' : 'My Orders & Reorder',
		rides: isBn ? 'আমার রাইডস ও ট্রিপ হিস্ট্রি' : 'My Rides & Trip History',
		profile: isBn ? 'ব্যক্তিগত তথ্য ও নিরাপত্তা' : 'Profile & Security',
		wallet: isBn ? 'পেমেন্ট পদ্ধতি ও ওয়ালেট' : 'Payment Methods & Wallet',
		addresses: isBn ? 'সংরক্ষিত ঠিকানাসমূহ' : 'Saved Addresses',
		vouchers: isBn ? 'ভাউচার ও প্রমো কোড' : 'Vouchers & Promo Codes',
		rewards: isBn ? 'পয়েন্ট ও রিওয়ার্ড' : 'Points & Rewards',
		referrals: isBn ? 'বন্ধু ইনভাইট ও রেফারেল' : 'Invite Friends & Referrals',
		help: isBn ? 'সাহায্য ও সাপোর্ট সেন্টার' : 'Help & Support Center',
		settings: isBn ? 'সেটিংস ও পছন্দসমূহ' : 'Settings & Preferences'
	});

	const mobileTabs = $derived.by(() => [
		{ id: 'orders' as FoodpandaTab, label: isBn ? 'অর্ডার' : 'Orders', icon: Package, badge: toBengaliNum(orders.length, isBn) },
		{ id: 'rides' as FoodpandaTab, label: isBn ? 'রাইডস' : 'Rides', icon: Car, badge: toBengaliNum(rides.length, isBn) },
		{ id: 'profile' as FoodpandaTab, label: isBn ? 'তথ্য' : 'Profile', icon: User },
		{ id: 'wallet' as FoodpandaTab, label: isBn ? 'ওয়ালেট' : 'Wallet', icon: Wallet, badge: walletStore.balanceFormatted },
		{ id: 'addresses' as FoodpandaTab, label: isBn ? 'ঠিকানা' : 'Addresses', icon: MapPin, badge: toBengaliNum(addresses.length, isBn) },
		{ id: 'vouchers' as FoodpandaTab, label: isBn ? 'ভাউচার' : 'Vouchers', icon: Tag, badge: isBn ? '৩টি' : '3' },
		{ id: 'rewards' as FoodpandaTab, label: isBn ? 'পয়েন্টস' : 'Points', icon: Gift, badge: isBn ? '৪৫০' : '450' },
		{ id: 'referrals' as FoodpandaTab, label: isBn ? 'রেফারেল' : 'Referral', icon: Users },
		{ id: 'help' as FoodpandaTab, label: isBn ? 'সহায়তা' : 'Help', icon: HelpCircle },
		{ id: 'settings' as FoodpandaTab, label: isBn ? 'সেটিংস' : 'Settings', icon: Settings }
	]);

	function handleSelectTab(tab: FoodpandaTab) {
		activeTab = tab;
		if (typeof window !== 'undefined') {
			// update URL without page reload
			const url = new URL(window.location.href);
			url.searchParams.set('tab', tab);
			window.history.replaceState({}, '', url.toString());
		}
	}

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
	let topupMethod = $state<'bkash' | 'card'>('bkash');
	let isTopupLoading = $state(false);

	// Voucher Input
	let promoCodeInput = $state('');
	let applyingPromo = $state(false);

	// Avatar Upload
	let uploadingAvatar = $state(false);
	let avatarInputEl = $state<HTMLInputElement>();

	async function handleAvatarUpload(event: Event) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		const maxSize = 5 * 1024 * 1024;
		if (file.size > maxSize) {
			toast.error(isBn ? 'ছবির সাইজ ৫MB এর বেশি হতে পারবে না' : 'Image size cannot exceed 5MB');
			return;
		}

		const allowed = ['image/jpeg', 'image/png', 'image/webp', 'image/gif'];
		if (!allowed.includes(file.type)) {
			toast.error(isBn ? 'শুধুমাত্র JPG, PNG, WebP বা GIF ফরম্যাট গ্রহণযোগ্য' : 'Only JPG, PNG, WebP or GIF formats are supported');
			return;
		}

		try {
			uploadingAvatar = true;
			const formData = new FormData();
			formData.append('file', file);

			const uploadRes = await api.upload<{ url: string }>('/upload?folder=avatars', formData);
			if (!uploadRes.success || !uploadRes.data?.url) {
				toast.error(isBn ? 'ছবি আপলোড ব্যর্থ হয়েছে' : 'Image upload failed');
				return;
			}

			const updateRes = await api.put<UserProfile>('/auth/me', { avatar_url: uploadRes.data.url });
			if (updateRes.success && updateRes.data) {
				profile = updateRes.data;
				toast.success(isBn ? 'প্রোফাইল ছবি সফলভাবে আপডেট হয়েছে!' : 'Profile picture updated successfully!');
			} else {
				toast.error(isBn ? 'প্রোফাইল আপডেট ব্যর্থ হয়েছে' : 'Failed to update profile');
			}
		} catch {
			toast.error(isBn ? 'ছবি আপলোডে সার্ভার এরর' : 'Server error uploading image');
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

			// Fetch Customer Orders & Rides in parallel
			const [ordRes, ridesRes] = await Promise.all([
				api.get<CustomerOrder[]>('/orders/customer'),
				api.get<RideTrip[]>('/logistics/rides/history?limit=25').catch(() => ({ success: false, data: [] }))
			]);
			if (ordRes.success && ordRes.data) {
				orders = ordRes.data;
			}
			if (ridesRes.success && Array.isArray(ridesRes.data)) {
				rides = ridesRes.data;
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
				toast.success(isBn ? 'কাস্টমার অ্যাকাউন্টে সফলভাবে লগইন হয়েছে!' : 'Signed in successfully!');
				await loadCustomerData();
			} else {
				toast.error(result.error || (isBn ? 'লগইন ব্যর্থ' : 'Login failed'));
			}
		} catch {
			toast.error(isBn ? 'লগইন সার্ভার এরর' : 'Server error signing in');
		} finally {
			isLoggingIn = false;
		}
	}

	async function handleLogout() {
		await removeCurrentPushToken().catch(() => {});
		auth.logout();
		profile = null;
		addresses = [];
		orders = [];
		rides = [];
		toast.success(isBn ? 'সফলভাবে লগআউট হয়েছে' : 'Logged out successfully');
		goto('/');
	}

	async function handleSaveProfile() {
		if (!editFullName.trim()) {
			toast.error(isBn ? 'দয়া করে সম্পূর্ণ নাম লিখুন' : 'Please enter your full name');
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
				toast.success(isBn ? 'ব্যক্তিগত তথ্য সফলভাবে আপডেট করা হয়েছে!' : 'Personal information updated successfully!');
			} else {
				toast.error(res.error || (isBn ? 'আপডেট ব্যর্থ হয়েছে' : 'Failed to update profile'));
			}
		} catch (err) {
			toast.error(isBn ? 'সার্ভার এরর' : 'Server error');
		} finally {
			savingProfile = false;
		}
	}

	async function handleAddAddress() {
		if (!newAddressLine.trim()) {
			toast.error(isBn ? 'দয়া করে বিস্তারিত ডেলিভারি ঠিকানা লিখুন' : 'Please enter complete delivery address');
			return;
		}

		try {
			savingAddress = true;
			const res = await api.post<AddressItem>('/auth/addresses', {
				label: newLabel,
				address_line: newAddressLine.trim(),
				delivery_instructions: newInstructions.trim(),
				is_default: newIsDefault,
				latitude: userLocation.lat,
				longitude: userLocation.lng
			});

			if (res.success && res.data) {
				addresses = [res.data, ...addresses];
				showAddAddress = false;
				newAddressLine = '';
				newInstructions = '';
				newIsDefault = false;
				toast.success(isBn ? 'নতুন ডেলিভারি ঠিকানা সফলভাবে সংরক্ষণ করা হয়েছে!' : 'New delivery address saved successfully!');
			} else {
				toast.error(res.error || (isBn ? 'ঠিকানা সেভ করা যায়নি' : 'Failed to save address'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভার এরর' : 'Server error');
		} finally {
			savingAddress = false;
		}
	}

	async function handleDeleteAddress(id: string) {
		try {
			const res = await api.delete(`/auth/addresses/${id}`);
			if (res.success) {
				addresses = addresses.filter((a) => a.id !== id);
				toast.success(isBn ? 'ঠিকানা মুছে ফেলা হয়েছে' : 'Address deleted successfully');
			} else {
				toast.error(isBn ? 'ঠিকানা ডিলিট করা যায়নি' : 'Failed to delete address');
			}
		} catch {
			toast.error(isBn ? 'সার্ভার এরর' : 'Server error');
		}
	}

	// 1-Click Reorder
	function handleReorder(order: CustomerOrder) {
		if (!order.items || order.items.length === 0) {
			toast.info(isBn ? 'এই অর্ডারের মেনু দেখতে রেস্তোরাঁ পেজে যান' : 'Visit the restaurant page to view the menu');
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

		toast.success(isBn ? `${toBengaliNum(added, isBn)} টি খাবার পুনরায় কার্টে যোগ করা হয়েছে!` : `${added} item(s) added back to cart!`);
		goto('/cart');
	}

	// 1-Click Wallet Topup
	async function handleExecuteTopup() {
		if (topupAmount < 10) {
			toast.error(isBn ? 'সর্বনিম্ন ৳১০ টপ-আপ করা যাবে' : 'Minimum top-up is ৳10');
			return;
		}

		try {
			isTopupLoading = true;
			const res = await walletStore.topUp(topupAmount * 100, topupMethod);
			if (res.success) {
				if (res.gateway_url) {
					const gatewayName = topupMethod === 'bkash' ? (isBn ? 'বিকাশ' : 'bKash') : (isBn ? 'কার্ড / মোবাইল ব্যাংকিং (SSLCommerz)' : 'Card / Net Banking (SSLCommerz)');
					toast.info(isBn ? `${gatewayName} পেমেন্ট গেটওয়েতে নিয়ে যাওয়া হচ্ছে...` : `Redirecting to ${gatewayName}...`);
					window.location.href = res.gateway_url;
					return;
				}
				toast.success(res.pending
					? (isBn ? `৳${toBengaliNum(topupAmount, isBn)} টপ-আপ অনুরোধ জমা হয়েছে — পেমেন্ট নিশ্চিত হলে ব্যালেন্সে যোগ হবে` : `৳${topupAmount} top-up initiated — will reflect once payment is confirmed`)
					: (isBn ? `৳${toBengaliNum(topupAmount, isBn)} সফলভাবে কাজিপে ওয়ালেটে জমা হয়েছে!` : `৳${topupAmount} added to your KaziPay wallet successfully!`));
				showTopupModal = false;
			} else {
				toast.error(res.error || (isBn ? 'টপ-আপ সম্পন্ন হয়নি' : 'Top-up failed'));
			}
		} finally {
			isTopupLoading = false;
		}
	}

	// Apply Promo Code
	function handleApplyPromo() {
		if (!promoCodeInput.trim()) {
			toast.error(isBn ? 'দয়া করে ভাউচার কোড লিখুন' : 'Please enter a voucher code');
			return;
		}
		applyingPromo = true;
		setTimeout(() => {
			applyingPromo = false;
			toast.success(isBn
				? `ভাউচার কোড "${promoCodeInput.toUpperCase()}" সক্রিয় হয়েছে! চেকআউটে স্বয়ংক্রিয়ভাবে ছাড় মিলবে।`
				: `Voucher code "${promoCodeInput.toUpperCase()}" applied! Discount will appear at checkout.`);
			promoCodeInput = '';
		}, 600);
	}

	function copyToClipboard(text: string, msg: string) {
		if (navigator?.clipboard) {
			navigator.clipboard.writeText(text);
			toast.success(msg);
		}
	}

	onMount(() => {
		const qTab = page.url.searchParams.get('tab') as FoodpandaTab;
		if (qTab && tabTitles[qTab]) {
			activeTab = qTab;
		}
		loadCustomerData();
	});
</script>

<svelte:head>
	<title>{isBn ? 'আমার অ্যাকাউন্ট ও প্রোফাইল | KAZI SuperApp' : 'My Account & Profile | KAZI SuperApp'}</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-[#04110D] py-3 sm:py-7 pb-36 sm:pb-28">
	<div class="max-w-7xl mx-auto px-3.5 sm:px-6 lg:px-8 space-y-3.5 sm:space-y-6">

		{#if !auth.isLoggedIn && !loading}
			<GuestLoginCard {handleLogin} {isLoggingIn} bind:loginPassword bind:loginPhone />
		{:else}

			<!-- 1. PROFILE HERO CARD (Compact, Responsive Header) -->
			<ProfileHeroCard
				bind:activeTab
				bind:avatarInputEl
				{handleAvatarUpload}
				{profile}
				{uploadingAvatar}
				onSelectTab={handleSelectTab}
			/>

			<!-- 2. MOBILE STICKY SEGMENTED TAB BAR (Mobile < lg only) -->
			<div class="lg:hidden sticky top-[57px] z-20 -mx-3.5 px-3.5 py-2 bg-slate-50/95 dark:bg-[#04110D]/95 backdrop-blur-md border-y border-slate-200/80 dark:border-white/10 shadow-xs">
				<div class="flex items-center gap-1.5 overflow-x-auto no-scrollbar py-0.5">
					{#each mobileTabs as tab}
						{@const TabIcon = tab.icon}
						<button
							type="button"
							onclick={() => handleSelectTab(tab.id)}
							class="shrink-0 flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer select-none active:scale-95 {activeTab === tab.id
								? 'bg-[#00EB79] text-[#04110D] shadow-sm font-black'
								: 'bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-300 border border-slate-200/80 dark:border-slate-800 hover:border-[#00EB79]/40'}"
						>
							<TabIcon class="w-3.5 h-3.5 {activeTab === tab.id ? 'text-[#04110D]' : 'text-[#00EB79]'}" />
							<span>{tab.label}</span>
							{#if tab.badge}
								<span class="px-1.5 py-0.2 rounded-full text-[9px] font-bold {activeTab === tab.id ? 'bg-[#04110D]/15 text-[#04110D]' : 'bg-emerald-500/10 text-[#00EB79]'}">
									{tab.badge}
								</span>
							{/if}
						</button>
					{/each}
				</div>
			</div>

			<!-- 3. ROLE BANNER FOR WORKERS (Admin / Merchant / Rider) -->
			{#if auth.user?.role && auth.user?.role !== 'customer'}
				{@const isBn = i18n.isBangla}
				{@const portal = auth.user?.role === 'admin' || auth.user?.role === 'super_admin'
					? { href: '/admin', label: isBn ? 'অ্যাডমিন কনসোল খুলুন' : 'Open admin console' }
					: auth.isMerchant
						? { href: '/merchant', label: isBn ? 'মার্চেন্ট পোর্টালে যান' : 'Go to merchant portal' }
						: { href: '/rider', label: isBn ? 'রাইডার পোর্টালে যান' : 'Go to rider portal' }}
				<div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200/80 bg-white p-3.5 shadow-sm dark:border-slate-800 dark:bg-slate-900 sm:p-4">
					<p class="text-xs sm:text-sm font-bold text-slate-800 dark:text-slate-200">
						{isBn ? 'আপনার কাজের প্যানেল আলাদা পোর্টালে' : 'Your work tools live in your portal'}
					</p>
					<a href={portal.href} class="inline-flex items-center gap-1.5 rounded-xl bg-[#5B4DFF] px-3.5 py-2 text-xs font-bold text-white shadow-xs hover:bg-[#4838F5]">{portal.label} →</a>
				</div>
			{/if}

			<!-- 4. MAIN LAYOUT (Desktop: 2-column | Mobile: Direct Tab Content) -->
			<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
				<!-- Desktop Sidebar (Hidden on mobile < lg) -->
				<div class="hidden lg:block lg:col-span-4 space-y-4">
					<ProfileSidebar
						bind:activeTab
						{addresses}
						{handleLogout}
						{orders}
						{profile}
						{rides}
						onSelectTab={handleSelectTab}
					/>
				</div>

				<!-- Active Tab Content Area (Always visible on mobile & desktop!) -->
				<div class="lg:col-span-8 space-y-5">
					<OrdersTab {activeTab} {handleReorder} {orders} onSelectTab={handleSelectTab} />
					<RidesTab {activeTab} {rides} onRefreshRides={loadCustomerData} />
					<ProfileDetailsTab {activeTab} bind:editEmail bind:editFullName {handleSaveProfile} bind:isEditingProfile {profile} {savingProfile} />
					<AddressesTab {activeTab} {addresses} {handleAddAddress} {handleDeleteAddress} bind:newAddressLine bind:newInstructions bind:newIsDefault bind:newLabel {savingAddress} bind:showAddAddress />
					<WalletTab {activeTab} bind:showTopupModal />
					<VouchersTab {activeTab} {applyingPromo} {copyToClipboard} {handleApplyPromo} bind:promoCodeInput />
					<RewardsTab {activeTab} />
					<ReferralsTab {activeTab} {copyToClipboard} />
					<HelpTab {activeTab} />
					<SettingsTab {activeTab} {handleLogout} />
				</div>
			</div>

		{/if}

	</div>
</div>

<TopupModal {handleExecuteTopup} {isTopupLoading} bind:showTopupModal bind:topupAmount bind:topupMethod />
