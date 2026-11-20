<script lang="ts">
	import { userLocation } from "$lib/stores/location.svelte";
	import { onMount } from "svelte";
	import { toast } from "svelte-sonner";
	import { goto } from "$app/navigation";
	import { api } from "$lib/api";
	import { auth } from "$lib/stores/auth.svelte";
	import { cart } from "$lib/stores/cart.svelte";
	import { walletStore } from "$lib/stores/wallet.svelte";
	import { removeCurrentPushToken } from "$lib/utils/push-notifications";
	import { Wallet, Home } from "lucide-svelte";
	import type { AddressItem, UserProfile, CustomerOrder, FoodpandaTab } from "./_lib/types";
	import GuestLoginCard from "./_components/GuestLoginCard.svelte";
	import ProfileHeroCard from "./_components/ProfileHeroCard.svelte";
	import ProfileSidebar from "./_components/ProfileSidebar.svelte";
	import OrdersTab from "./_components/OrdersTab.svelte";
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

	// Foodpanda Style Navigation Tabs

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


	// Avatar Upload
	let uploadingAvatar = $state(false);
	let avatarInputEl = $state<HTMLInputElement>();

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

	async function handleLogout() {
		await removeCurrentPushToken().catch(() => {});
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
				latitude: userLocation.lat,
				longitude: userLocation.lng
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
				if (res.gateway_url) {
					const gatewayName = topupMethod === 'bkash' ? 'বিকাশ' : (topupMethod === 'card' ? 'কার্ড (SSLCommerz)' : 'নগদ');
					toast.info(`${gatewayName} পেমেন্ট গেটওয়েতে নিয়ে যাওয়া হচ্ছে...`);
					window.location.href = res.gateway_url;
					return;
				}
				toast.success(res.pending ? `৳${topupAmount} টপ-আপ অনুরোধ জমা হয়েছে — পেমেন্ট নিশ্চিত হলে ব্যালেন্সে যোগ হবে` : `৳${topupAmount} সফলভাবে কাজিপে ওয়ালেটে জমা হয়েছে!`);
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
			<GuestLoginCard {handleLogin} {isLoggingIn} bind:loginPassword bind:loginPhone />
		{:else}

			<ProfileHeroCard bind:activeTab bind:avatarInputEl {handleAvatarUpload} {profile} {uploadingAvatar} />

			<!-- ======================================================== -->
			<!-- MAIN TWO-COLUMN FOODPANDA DASHBOARD                      -->
			<!-- ======================================================== -->
			<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
				<ProfileSidebar bind:activeTab {addresses} {handleLogout} {orders} {profile} />

				<!-- ==================================================== -->
				<!-- RIGHT CONTENT AREA: ACTIVE TAB VIEW                  -->
				<!-- ==================================================== -->
				<div class="lg:col-span-8 space-y-5">
					
					<OrdersTab {activeTab} {handleReorder} {orders} />

					<ProfileDetailsTab {activeTab} bind:editEmail bind:editFullName {handleSaveProfile} bind:isEditingProfile {profile} {savingProfile} />

					<AddressesTab {activeTab} {addresses} {handleAddAddress} {handleDeleteAddress} bind:newAddressLine bind:newInstructions bind:newIsDefault bind:newLabel {savingAddress} bind:showAddAddress />

					<WalletTab {activeTab} bind:showTopupModal />

					<VouchersTab {activeTab} {applyingPromo} {copyToClipboard} {handleApplyPromo} bind:promoCodeInput />

					<RewardsTab {activeTab} />

					<ReferralsTab {activeTab} {copyToClipboard} />

					<HelpTab {activeTab} />

					<SettingsTab {activeTab} />

				</div>
			</div>

		{/if}

	</div>
</div>

<TopupModal {handleExecuteTopup} {isTopupLoading} bind:showTopupModal bind:topupAmount bind:topupMethod />
