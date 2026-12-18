<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { userLocation } from "$lib/stores/location.svelte";
	import { onMount } from "svelte";
	import { toast } from "svelte-sonner";
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import { api } from "$lib/api";
	import { auth } from "$lib/stores/auth.svelte";
	import { i18n } from "$lib/i18n/index.svelte.js";
	import { cart } from "$lib/stores/cart.svelte";
	import { isFoodVertical } from "$lib/utils/food-vertical";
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
	let voucherCount = $state(0);
	let rewardsPoints = $state(0);

	const isBn = $derived(i18n.isBangla);

	// Active tab
	let activeTab = $state<FoodpandaTab>('orders');

	const tabTitles = $derived<Record<FoodpandaTab, string>>({
		orders: t('my_orders_reorder'),
		rides: t('my_rides_trip_history'),
		profile: t('profile_security'),
		wallet: t('payment_methods_wallet'),
		addresses: t('saved_addresses'),
		vouchers: t('vouchers_promo_codes'),
		rewards: t('points_rewards'),
		referrals: t('invite_friends_referrals'),
		help: t('help_support_center'),
		settings: t('settings_preferences')
	});

	const mobileTabs = $derived.by(() => [
		{ id: 'orders' as FoodpandaTab, label: t('orders'), icon: Package, badge: toBengaliNum(orders.length, isBn) },
		{ id: 'rides' as FoodpandaTab, label: t('rides'), icon: Car, badge: toBengaliNum(rides.length, isBn) },
		{ id: 'profile' as FoodpandaTab, label: t('profile'), icon: User },
		{ id: 'wallet' as FoodpandaTab, label: t('wallet'), icon: Wallet, badge: walletStore.balanceFormatted },
		{ id: 'addresses' as FoodpandaTab, label: t('addresses'), icon: MapPin, badge: toBengaliNum(addresses.length, isBn) },
		{ id: 'vouchers' as FoodpandaTab, label: t('vouchers'), icon: Tag, badge: voucherCount > 0 ? toBengaliNum(voucherCount, isBn) : undefined },
		{ id: 'rewards' as FoodpandaTab, label: t('points'), icon: Gift, badge: rewardsPoints > 0 ? toBengaliNum(rewardsPoints, isBn) : undefined },
		{ id: 'referrals' as FoodpandaTab, label: t('referral'), icon: Users },
		{ id: 'help' as FoodpandaTab, label: t('help'), icon: HelpCircle },
		{ id: 'settings' as FoodpandaTab, label: t('settings'), icon: Settings }
	]);

	function handleSelectTab(tab: FoodpandaTab) {
		activeTab = tab;
		goto(`?tab=${tab}`, { replace: true, reset: false });
	}

	// Profile Edit
	let isEditingProfile = $state(false);
	let editFullName = $state('');
	let editPhone = $state('');
	let editEmail = $state('');
	let editNextOfKinName = $state('');
	let editNextOfKinPhone = $state('');
	let savingProfile = $state(false);

	// Address Add Form
	let showAddAddress = $state(false);
	let newLabel = $state<'Home' | 'Work' | 'Other'>('Home');
	let newAddressLine = $state('');
	let newPostcode = $state('');
	let newState = $state('');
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
			toast.error(t('image_size_cannot_exceed_5mb'));
			return;
		}

		const allowed = ['image/jpeg', 'image/png', 'image/webp', 'image/gif'];
		if (!allowed.includes(file.type)) {
			toast.error(t('only_jpg_png_webp_or_gif_formats_are_supported'));
			return;
		}

		try {
			uploadingAvatar = true;
			const formData = new FormData();
			formData.append('file', file);

			const uploadRes = await api.upload<{ url: string }>('/upload?folder=avatars', formData);
			if (!uploadRes.success || !uploadRes.data?.url) {
				toast.error(t('image_upload_failed'));
				return;
			}

			const updateRes = await api.put<UserProfile>('/auth/me', { avatar_url: uploadRes.data.url });
			if (updateRes.success && updateRes.data) {
				profile = updateRes.data;
				toast.success(t('profile_picture_updated_successfully'));
			} else {
				toast.error(t('failed_to_update_profile'));
			}
		} catch {
			toast.error(t('server_error_uploading_image'));
		} finally {
			uploadingAvatar = false;
			input.value = '';
		}
	}

	// Sign-in State (for guests landing directly on /profile)
	let loginPhone = $state('');
	let loginPassword = $state('');
	let isLoggingIn = $state(false);

	let loyaltyPoints = $state(0);
	let activeVouchersCount = $state(0);
	let referralBonusPts = $state(0);

	async function loadCustomerData() {
		try {
			loading = true;
			if (!auth.isLoggedIn) {
				loading = false;
				return;
			}

			// Fetch live loyalty, claimed vouchers, and referral stats (non-blocking)
			void Promise.all([
				api.get<{ available_points?: number }>('/loyalty/overview').catch(() => null),
				api.get<Array<{ status?: string; used_at?: string | null }>>('/offers/my-claims').catch(() => null),
				api.get<{ total_points_earned?: number }>('/referrals/stats').catch(() => null)
			]).then(([loyRes, claimRes, refRes]) => {
				if (loyRes?.success && loyRes.data) {
					loyaltyPoints = Number(loyRes.data.available_points || 0);
				}
				if (claimRes?.success && Array.isArray(claimRes.data)) {
					activeVouchersCount = claimRes.data.filter((c) => !c.used_at && (!c.status || c.status === 'active' || c.status === 'claimed')).length;
				}
				if (refRes?.success && refRes.data) {
					referralBonusPts = Number(refRes.data.total_points_earned || 0);
				}
			});

			// Fetch Profile & Addresses
			const meRes = await api.get<UserProfile>('/auth/me');
			if (meRes.success && meRes.data) {
				profile = meRes.data;
				addresses = meRes.data.addresses || [];
				editFullName = meRes.data.full_name;
				editPhone = meRes.data.phone || '';
				editEmail = meRes.data.email || '';
				editNextOfKinName = meRes.data.next_of_kin_name || '';
				editNextOfKinPhone = meRes.data.next_of_kin_phone || '';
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

			// Fetch Wallet + Vouchers + Rewards in parallel
			const [, , vouchersRes, rewardsRes] = await Promise.all([
				walletStore.fetch(),
				walletStore.fetchTransactions(),
				api.get<any[]>('/vouchers/my').catch(() => ({ success: false, data: [] })),
				api.get<{ points?: number }>('/loyalty/points').catch(() => ({ success: false, data: null }))
			]);
			if (vouchersRes.success && Array.isArray(vouchersRes.data)) {
				voucherCount = vouchersRes.data.filter((v: any) => v.status === 'active' || !v.status).length;
			}
			if (rewardsRes.success && rewardsRes.data) {
				rewardsPoints = rewardsRes.data.points ?? 0;
			}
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
				toast.success(t('signed_in_successfully'));
				await loadCustomerData();
			} else {
				toast.error(result.error || (t('login_failed')));
			}
		} catch {
			toast.error(t('server_error_signing_in'));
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
		toast.success(t('logged_out_successfully'));
		goto('/');
	}

	async function handleSaveProfile() {
		if (!editFullName.trim()) {
			toast.error(t('please_enter_your_full_name'));
			return;
		}

		try {
			savingProfile = true;
			const res = await api.put<UserProfile>('/auth/me', {
				full_name: editFullName.trim(),
				phone: editPhone.trim(),
				email: editEmail.trim(),
				next_of_kin_name: editNextOfKinName.trim(),
				next_of_kin_phone: editNextOfKinPhone.trim()
			});
			if (res.success && res.data) {
				profile = res.data;
				isEditingProfile = false;
				toast.success(t('personal_information_updated_successfully'));
			} else {
				toast.error(res.error || (t('failed_to_update_profile')));
			}
		} catch (err) {
			toast.error(t('server_error'));
		} finally {
			savingProfile = false;
		}
	}

	async function handleAddAddress(payload?: any) {
		const addrText = (payload?.full_address ?? newAddressLine).trim();
		if (!addrText) {
			toast.error(t('please_enter_complete_delivery_address'));
			return;
		}

		try {
			savingAddress = true;
			const latVal = payload?.latitude != null ? payload.latitude : userLocation.lat;
			const lngVal = payload?.longitude != null ? payload.longitude : userLocation.lng;
			const res = await api.post<AddressItem>('/auth/addresses', {
				label: payload?.label ?? newLabel,
				full_address: addrText,
				city: payload?.city || undefined,
				floor_unit: payload?.floor_unit || undefined,
				building_name: payload?.building_name || undefined,
				landmark: payload?.landmark || undefined,
				safe_place_note: (payload?.safe_place_note ?? newInstructions).trim() || undefined,
				is_default: payload?.is_default ?? newIsDefault,
				latitude: latVal,
				longitude: lngVal,
				zip_code: (payload?.zip_code ?? newPostcode).trim() || undefined,
				state_code: (payload?.state_code ?? newState).trim() || undefined
			});

			if (res.success && res.data) {
				const added = res.data;
				addresses = added.is_default
					? [added, ...addresses.map((a) => ({ ...a, is_default: false }))]
					: [added, ...addresses];
				showAddAddress = false;
				newAddressLine = '';
				newPostcode = '';
				newState = '';
				newInstructions = '';
				newIsDefault = false;
				toast.success(t('new_delivery_address_saved_successfully'));
			} else {
				toast.error(res.error || (t('failed_to_save_address')));
			}
		} catch {
			toast.error(t('server_error'));
		} finally {
			savingAddress = false;
		}
	}

	async function handleUpdateAddress(id: string, payload: any) {
		if (!payload?.full_address?.trim()) {
			toast.error(t('please_enter_complete_delivery_address'));
			return;
		}
		try {
			savingAddress = true;
			const body: Record<string, unknown> = {
				label: payload.label,
				full_address: payload.full_address.trim(),
				city: payload.city || '',
				zip_code: payload.zip_code || '',
				state_code: payload.state_code || '',
				floor_unit: payload.floor_unit || '',
				building_name: payload.building_name || '',
				landmark: payload.landmark || '',
				safe_place_note: payload.safe_place_note || '',
				is_default: Boolean(payload.is_default)
			};
			if (payload.latitude != null && payload.longitude != null) {
				body.latitude = payload.latitude;
				body.longitude = payload.longitude;
			}
			const res = await api.put<AddressItem>(`/auth/addresses/${id}`, body);
			if (res.success && res.data) {
				const updated = res.data;
				addresses = addresses.map((a) => {
					if (a.id === id) return updated;
					return updated.is_default ? { ...a, is_default: false } : a;
				});
				showAddAddress = false;
				toast.success('Address updated successfully');
			} else {
				toast.error(res.message || 'Failed to update address');
			}
		} catch {
			toast.error(t('server_error'));
		} finally {
			savingAddress = false;
		}
	}

	async function handleSetDefaultAddress(id: string) {
		try {
			const res = await api.patch<AddressItem>(`/auth/addresses/${id}/default`, {});
			if (res.success) {
				addresses = addresses.map((a) => ({ ...a, is_default: a.id === id }));
				toast.success('Primary delivery address updated');
			} else {
				toast.error(res.message || 'Failed to set default address');
			}
		} catch {
			toast.error(t('server_error'));
		}
	}

	async function handleDeleteAddress(id: string) {
		try {
			const res = await api.delete(`/auth/addresses/${id}`);
			if (res.success) {
				addresses = addresses.filter((a) => a.id !== id);
				toast.success(t('address_deleted_successfully'));
			} else {
				toast.error(t('failed_to_delete_address'));
			}
		} catch {
			toast.error(t('server_error'));
		}
	}

	// 1-Click Reorder
	function handleReorder(order: CustomerOrder) {
		if (!order.items || order.items.length === 0) {
			toast.info(t('visit_the_restaurant_page_to_view_the_menu'));
			return;
		}

		const restId = 'b0000000-0000-0000-0000-000000000001';
		const restName = 'Kacchi Bhai - Main Outlet';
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
				[],
				[],
				undefined,
				undefined,
				undefined,
				isFoodVertical((order as any).business_type || (order as any).merchant_business_type || (order as any).vertical)
			);
			if (ok) added++;
		});

		toast.success(`${added} item(s) added back to cart!`);
		goto('/cart');
	}

	// 1-Click Wallet Topup
	async function handleExecuteTopup() {
		if (topupAmount < 10) {
			toast.error(t('ui_minimum_top_up_is_10'));
			return;
		}

		try {
			isTopupLoading = true;
			const res = await walletStore.topUp(topupAmount * 100, topupMethod);
			if (res.success) {
				if (res.gateway_url) {
					const gatewayName = topupMethod === 'bkash' ? (t('pm_bkash')) : (t('card_net_banking_sslcommerz'));
					toast.info(t('ui_redirecting_to', { p0: gatewayName }));
					window.location.href = res.gateway_url;
					return;
				}
				toast.success(res.pending
					? (`৳${topupAmount} top-up initiated — will reflect once payment is confirmed`)
					: (`৳${topupAmount} added to your KaziPay wallet successfully!`));
				showTopupModal = false;
			} else {
				toast.error(res.error || (t('topup_failed')));
			}
		} finally {
			isTopupLoading = false;
		}
	}

	// Apply Promo Code
	function handleApplyPromo() {
		if (!promoCodeInput.trim()) {
			toast.error(t('please_enter_a_voucher_code'));
			return;
		}
		applyingPromo = true;
		setTimeout(() => {
			applyingPromo = false;
			toast.success(t('ui_voucher_code_applied_discount_will_appear_', { p0: promoCodeInput.toUpperCase() }));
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

		const handleAccountSwitched = () => {
			loadCustomerData();
		};
		window.addEventListener('kazi:account-switched', handleAccountSwitched);
		return () => {
			window.removeEventListener('kazi:account-switched', handleAccountSwitched);
		};
	});
</script>

<svelte:head>
	<title>{t('my_account_profile_kazi_superapp')}</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-[#04110D] pt-4 sm:pt-7 pb-36 sm:pb-28">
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
				{loyaltyPoints}
				{activeVouchersCount}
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
					? { href: '/admin', label: t('open_admin_console') }
					: auth.isMerchant
						? { href: '/merchant', label: t('go_to_merchant_portal_161') }
						: { href: '/rider', label: t('go_to_rider_portal_162') }}
				<div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200/80 bg-white p-3.5 shadow-sm dark:border-slate-800 dark:bg-slate-900 sm:p-4">
					<p class="text-xs sm:text-sm font-bold text-slate-800 dark:text-slate-200">
						{t('your_work_tools_live_in_your_portal')}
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
						{loyaltyPoints}
						{referralBonusPts}
						onSelectTab={handleSelectTab}
					/>
				</div>

				<!-- Active Tab Content Area (Always visible on mobile & desktop!) -->
				<div class="lg:col-span-8 space-y-5">
					<OrdersTab {activeTab} {handleReorder} {orders} onSelectTab={handleSelectTab} />
					<RidesTab {activeTab} {rides} onRefreshRides={loadCustomerData} />
					<ProfileDetailsTab {activeTab} bind:editEmail bind:editFullName bind:editPhone bind:editNextOfKinName bind:editNextOfKinPhone {handleSaveProfile} bind:isEditingProfile {profile} {savingProfile} />
					<AddressesTab {activeTab} {addresses} {handleAddAddress} {handleUpdateAddress} {handleSetDefaultAddress} {handleDeleteAddress} bind:newAddressLine bind:newInstructions bind:newIsDefault bind:newLabel bind:newPostcode bind:newState {savingAddress} bind:showAddAddress />
					<WalletTab {activeTab} bind:showTopupModal />
					<VouchersTab {activeTab} {applyingPromo} {copyToClipboard} {handleApplyPromo} bind:promoCodeInput />
					<RewardsTab {activeTab} {loyaltyPoints} />
					<ReferralsTab {activeTab} />
					<HelpTab {activeTab} />
					<SettingsTab {activeTab} {handleLogout} />
				</div>
			</div>

		{/if}

	</div>
</div>

<TopupModal {handleExecuteTopup} {isTopupLoading} bind:showTopupModal bind:topupAmount bind:topupMethod />
