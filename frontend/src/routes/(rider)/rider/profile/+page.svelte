<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import AddressMapPicker from '$lib/components/map/AddressMapPicker.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import InviteWidget from '$lib/components/shared/invite-widget.svelte';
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
		vehicle_brand?: string;
		vehicle_model?: string;
		vehicle_color?: string;
		license_number?: string;
		license_expiry?: string;
		nid_number?: string;
		nid_verified?: boolean;
		address?: string;
		landmark?: string;
		postcode?: string;
		city_name?: string;
		country_code?: string;
		base_lat?: number;
		base_lng?: number;
		base_radius_m?: number;
		base_zone_name?: string;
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
		{ value: 'motorcycle', label: t('motorcycle') },
		{ value: 'bicycle', label: t('bicycle') },
		{ value: 'ev_bike', label: t('ev_bike') },
		{ value: 'car', label: t('car') },
		{ value: 'ev_car', label: t('ev_car') },
		{ value: 'van', label: t('van') },
		{ value: 'truck', label: t('truck') }
	]);

	const PAYOUT_METHODS = $derived([
		{
			value: 'bkash',
			label: t('pm_bkash'),
			color: 'bg-pink-500',
			icon: Smartphone
		},
		{
			value: 'nagad',
			label: t('pm_nagad'),
			color: 'bg-orange-500',
			icon: Smartphone
		},
		{
			value: 'rocket',
			label: t('pm_rocket'),
			color: 'bg-purple-600',
			icon: Smartphone
		},
		{
			value: 'bank',
			label: t('bank'),
			color: 'bg-blue-600',
			icon: Building2
		},
		{
			value: 'wallet',
			label: t('ref_method_wallet'),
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
	let phone = $state('');
	let email = $state('');
	let address = $state('');
	let landmark = $state('');
	let postcode = $state('');
	let cityName = $state('');
	let baseLat = $state<number | null>(null);
	let baseLng = $state<number | null>(null);
	let baseRadiusM = $state('4828');
	let vehicleType = $state('motorcycle');
	let vehicleNumber = $state('');
	let vehicleBrand = $state('');
	let vehicleModel = $state('');
	let vehicleColor = $state('');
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
		return found ? found.label : v || (t('motorcycle'));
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
		phone = d.user?.phone ?? auth.user?.phone ?? '';
		email = d.user?.email ?? auth.user?.email ?? '';
		address = d.address ?? d.base_zone_name ?? '';
		landmark = d.landmark ?? '';
		postcode = d.postcode ?? '';
		cityName = d.city_name ?? d.city?.name ?? '';
		baseLat = d.base_lat != null ? Number(d.base_lat) : null;
		baseLng = d.base_lng != null ? Number(d.base_lng) : null;
		baseRadiusM = d.base_radius_m ? String(d.base_radius_m) : '4828';
		vehicleType = d.vehicle_type || 'motorcycle';
		vehicleNumber = d.vehicle_number ?? '';
		vehicleBrand = d.vehicle_brand ?? '';
		vehicleModel = d.vehicle_model ?? '';
		vehicleColor = d.vehicle_color ?? '';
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
				t('failed_to_load_profile')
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
			toast.error(t('please_enter_your_full_name'));
			return;
		}
		try {
			saving = true;
			const payload: Record<string, unknown> = {
				full_name: fullName.trim(),
				phone: phone.trim(),
				email: email.trim(),
				address: address.trim(),
				landmark: landmark.trim(),
				postcode: postcode.trim().toUpperCase(),
				city_name: cityName.trim(),
				vehicle_type: vehicleType,
				vehicle_number: vehicleNumber.trim(),
				vehicle_brand: vehicleBrand.trim(),
				vehicle_model: vehicleModel.trim(),
				vehicle_color: vehicleColor.trim(),
				license_number: licenseNumber.trim(),
				license_expiry: licenseExpiry.trim(),
				nid_number: nidNumber.trim(),
				emergency_name: emergencyName.trim(),
				emergency_phone: emergencyPhone.trim()
			};
			if (baseLat != null && baseLng != null && Number.isFinite(baseLat) && Number.isFinite(baseLng)) {
				payload.base_lat = baseLat;
				payload.base_lng = baseLng;
			}
			const rad = parseInt(baseRadiusM, 10);
			if (Number.isFinite(rad) && rad > 0) {
				payload.base_radius_m = rad;
			}
			const res = await api.put<DriverProfile>('/logistics/drivers/profile', payload);
			if (res.success) {
				if (res.data) {
					driver = res.data;
					hydrateForm(res.data);
					syncAuthUser(res.data);
				}
				toast.success(
					t('rider_profile_updated_successfully')
				);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(t('update_failed'))
				);
			}
		} catch {
			toast.error(
				t('server_connection_error')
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
				t('enter_a_valid_11digit_bkash_number_eg_017xxxxxxxx')
			);
			return;
		}
		if (cleanNagad && !isValidBDPhone(cleanNagad, false)) {
			toast.error(
				t('enter_a_valid_11digit_nagad_number_eg_018xxxxxxxx')
			);
			return;
		}
		if (cleanRocket && !isValidBDPhone(cleanRocket, true)) {
			toast.error(
				t('enter_a_valid_11_or_12digit_rocket_number_eg_019xx')
			);
			return;
		}

		if (defaultMethod === 'bkash' && !cleanBkash) {
			toast.error(
				t('please_enter_your_bkash_number_for_the_selected_de')
			);
			return;
		}
		if (defaultMethod === 'nagad' && !cleanNagad) {
			toast.error(
				t('please_enter_your_nagad_number_for_the_selected_de')
			);
			return;
		}
		if (defaultMethod === 'rocket' && !cleanRocket) {
			toast.error(
				t('please_enter_your_rocket_number_for_the_selected_d')
			);
			return;
		}
		if (defaultMethod === 'bank' && (!bankName.trim() || !bankAccountNumber.trim())) {
			toast.error(
				t('please_enter_bank_name_and_account_number_for_the')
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
					t('payout_bank_accounts_saved_successfully')
				);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(t('failed_to_save_payout_accounts'))
				);
			}
		} catch {
			toast.error(
				t('server_connection_error')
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
				t('image_size_must_not_exceed_5mb')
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
						t('profile_photo_updated')
					);
				} else {
					toast.error(
						saveRes.message ||
							saveRes.error ||
							(t('failed_to_save_photo'))
					);
				}
			} else {
				toast.error(
					uploadRes.message ||
						uploadRes.error ||
						(t('photo_upload_failed'))
				);
			}
		} catch {
			toast.error(t('server_error'));
		} finally {
			uploadingAvatar = false;
			input.value = '';
		}
	}

	onMount(loadProfile);
</script>

<svelte:head>
	<title>{t('rider_profile')} | KAZI Rider</title>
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
					{t('rider_profile_documents')}
				</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{t('personal_identity_driving_license_nid_emergency_co')}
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
					? t('saving')
					: t('save_changes')}
			</span>
		</Button>
	</div>

	<InviteWidget role="rider" compact />

	{#if loading}
		<div class="py-24 text-center">
			<div
				class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
			></div>
			<p class="text-xs font-semibold text-slate-500 dark:text-slate-400">
				{t('loading_profile')}
			</p>
		</div>
	{:else if driver}
		<!-- Profile Header Card -->
		<div
			class="p-6 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 shadow-xs flex flex-col sm:flex-row items-center sm:items-start gap-5"
		>
			<label
				class="relative w-20 h-20 rounded-2xl overflow-hidden bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white flex items-center justify-center text-2xl font-black shadow-md shadow-[#5B4DFF]/30 shrink-0 cursor-pointer group"
				title={t('change_profile_photo')}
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
						{driver.user?.full_name || auth.user?.full_name || (t('ord_rider_assigned_label'))}
					</h2>
					{#if driver.is_verified}
						<Badge
							class="bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/50 dark:text-emerald-300 dark:border-emerald-800/60 text-xs font-bold gap-1"
						>
							<ShieldCheck class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
							<span>{t('verified_rider')}</span>
						</Badge>
					{:else}
						<a href="/rider/onboarding">
							<Badge
								class="bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/50 dark:text-amber-300 dark:border-amber-800/60 text-xs font-bold"
							>
								{t('verification_pending')}
							</Badge>
						</a>
					{/if}
					{#if driver.nid_verified}
						<Badge
							class="bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-950/50 dark:text-blue-300 dark:border-blue-800/60 text-[11px] font-bold gap-1"
						>
							<CheckCircle2 class="w-3 h-3" />
							<span>{t('nid_verified')}</span>
						</Badge>
					{/if}
				</div>

				<p class="text-xs text-slate-500 dark:text-slate-400">
					{t('joined')}
					{new Date(driver.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US')} •
					{t('ui_total_deliveries', { p0: driver.total_deliveries })}
				</p>

				<div class="flex flex-wrap items-center justify-center sm:justify-start gap-4 pt-1">
					<div class="flex items-center gap-1.5 text-xs text-slate-700 dark:text-slate-300 font-semibold">
						<Star class="w-4 h-4 fill-amber-400 text-amber-400" />
						<span>
							{formatNumber((driver.rating_avg ?? 0).toFixed(1))}
							{`Rating (${driver.rating_count ?? 0} reviews)`}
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
						<span>{t('personal_emergency_contact')}</span>
					</h3>
					<a
						href="/rider/sos"
						class="text-[11px] font-bold text-rose-600 dark:text-rose-400 hover:underline inline-flex items-center gap-1"
					>
						<ShieldAlert class="w-3.5 h-3.5" />
						{t('sos_panel')}
					</a>
				</div>

				<div>
					<label for="rider-fullname" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
						{t('full_name')}
					</label>
					<Input
						id="rider-fullname"
						bind:value={fullName}
						placeholder={t('your_full_name')}
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
					/>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					<div>
						<label for="rider-phone" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
							{t('registered_phone_number')}
						</label>
						<Input
							id="rider-phone"
							bind:value={phone}
							placeholder={getCountryPlaceholders(country.code, country.current).phone}
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs font-mono font-bold text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
						/>
					</div>
					<div>
						<label for="rider-email" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
							Email Address
						</label>
						<Input
							id="rider-email"
							type="email"
							bind:value={email}
							placeholder="rider@example.com"
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
						/>
					</div>
				</div>

				<div>
					<label for="rider-sos-name" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
						{t('emergency_contact_name')}
					</label>
					<Input
						id="rider-sos-name"
						bind:value={emergencyName}
						placeholder={t('contact_person_name')}
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
					/>
				</div>

				<div>
					<label for="rider-sos-phone" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
						{t('emergency_contact_phone')}
					</label>
					<Input
						id="rider-sos-phone"
						bind:value={emergencyPhone}
						placeholder={getCountryPlaceholders(country.code, country.current).phone}
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
					/>
					<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1">
						{t('notified_by_our_safety_response_team_whenever_an_s')}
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
						<span>{t('vehicle_license_credentials')}</span>
					</h3>
					<a
						href="/rider/onboarding"
						class="text-[11px] font-bold text-[#5B4DFF] dark:text-[#8A7FFF] hover:underline inline-flex items-center gap-1"
					>
						<FileCheck class="w-3.5 h-3.5" />
						{t('kyc_docs')}
					</a>
				</div>

				<div>
					<label for="rider-veh-type" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
						{t('vehicle_type')}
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
						{t('vehicle_registration_number')}
					</label>
					<Input
						id="rider-veh-reg"
						bind:value={vehicleNumber}
						placeholder={getCountryPlaceholders(country.code, country.current).vehicleExample}
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs font-medium text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
					/>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
					<div>
						<label for="rider-veh-brand" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
							Vehicle Brand
						</label>
						<Input
							id="rider-veh-brand"
							bind:value={vehicleBrand}
							placeholder="Honda, Yamaha..."
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
						/>
					</div>
					<div>
						<label for="rider-veh-model" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
							Vehicle Model
						</label>
						<Input
							id="rider-veh-model"
							bind:value={vehicleModel}
							placeholder="CB150, Activa..."
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
						/>
					</div>
					<div>
						<label for="rider-veh-color" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
							Color
						</label>
						<Input
							id="rider-veh-color"
							bind:value={vehicleColor}
							placeholder="Black, Red..."
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
						/>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					<div>
						<label for="rider-license" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1">
							{t('driving_license_number')}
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
							{t('license_expiry')}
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
						{t('national_id_nid_number')}
					</label>
					<Input
						id="rider-nid"
						bind:value={nidNumber}
						placeholder={t('10_or_17_digit_nid')}
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
					/>
				</div>
			</div>
		</div>

		<!-- Address & Working Location Card -->
		<section
			class="p-6 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 shadow-xs space-y-4"
		>
			<div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
				<h3 class="text-sm font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
					<MapPin class="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
					<span>Address & Working Location</span>
				</h3>
				<div class="flex items-center gap-2">
					<span class="text-[11px] font-semibold text-slate-500">Working Radius (m):</span>
					<Input
						type="number"
						bind:value={baseRadiusM}
						class="w-24 h-8 text-xs font-mono rounded-lg bg-slate-50 dark:bg-slate-800"
					/>
				</div>
			</div>
			<AddressMapPicker
				bind:address
				bind:postcode
				bind:city={cityName}
				bind:lat={baseLat}
				bind:lng={baseLng}
				countryCode={driver.country_code || country.code}
			/>
			<div>
				<label for="rider-landmark" class="inline-flex items-center gap-1.5 text-xs text-slate-700 dark:text-slate-300 font-bold mb-1">
					<MapPin class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
					<span>Landmark</span>
				</label>
				<Input
					id="rider-landmark"
					bind:value={landmark}
					maxlength={255}
					placeholder="e.g. Opposite City Bank / Next to Tube Station"
					class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/80 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:bg-white dark:focus:bg-slate-800"
				/>
			</div>
		</section>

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
							{t('payout_bank_accounts')}
						</h3>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{t('configure_your_default_mfs_or_bank_account_for_ins')}
						</p>
					</div>
				</div>

				<a href="/rider/cashout" class="self-start sm:self-auto shrink-0">
					<Button
						variant="outline"
						size="sm"
						class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700 text-xs font-bold h-9 px-3.5 gap-1.5 cursor-pointer"
					>
						<span>{t('go_to_cashout')}</span>
						<ArrowUpRight class="w-3.5 h-3.5" />
					</Button>
				</a>
			</div>

			<!-- Default Payout Method Selector -->
			<div class="space-y-2.5">
				<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
					{t('select_default_payout_method')}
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
										{t('default')}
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
					<span>{t('mobile_banking_mfs_numbers')}</span>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
					<div>
						<label
							for="payout-bkash"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{t('bkash_number')}
						</label>
						<Input
							id="payout-bkash"
							type="tel"
							bind:value={bkashNumber}
							placeholder={getCountryPlaceholders(country.code, country.current).phone}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100"
						/>
					</div>

					<div>
						<label
							for="payout-nagad"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{t('nagad_number')}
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
							{t('rocket_number')}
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
					<span>{t('bank_account_details')}</span>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<div>
						<label
							for="payout-bank-name"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{t('bank_name')}
						</label>
						<Input
							id="payout-bank-name"
							bind:value={bankName}
							placeholder={t('eg_dutchbangla_bank_brac_bank')}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100"
						/>
					</div>

					<div>
						<label
							for="payout-bank-branch"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{t('branch_name')}
						</label>
						<Input
							id="payout-bank-branch"
							bind:value={bankBranch}
							placeholder={`e.g. ${getCountryPlaceholders(country.code, country.current).area} Branch`}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100"
						/>
					</div>

					<div>
						<label
							for="payout-bank-acc"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{t('paymentMethods.accountNumber')}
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
							{t('account_holder_name_126')}
						</label>
						<Input
							id="payout-bank-holder"
							bind:value={bankAccountName}
							placeholder={t('full_name_as_on_bank_account')}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100"
						/>
					</div>

					<div class="md:col-span-2 lg:col-span-1">
						<label
							for="payout-bank-routing"
							class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1"
						>
							{t('routing_number')}
						</label>
						<Input
							id="payout-bank-routing"
							bind:value={routingNumber}
							placeholder={t('9digit_routing_number_optional')}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200/80 dark:border-slate-700 text-xs font-mono text-slate-900 dark:text-slate-100"
						/>
					</div>
				</div>
			</div>

			<!-- Save Payout Accounts Action Bar -->
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-1">
				<p class="text-[11px] text-slate-500 dark:text-slate-400">
					{t('your_saved_account_will_automatically_appear_on_th')}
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
							? t('saving')
							: t('save_payout_accounts')}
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
				{t('rider_profile_not_found')}
			</p>
			<p class="text-xs text-slate-500 dark:text-slate-400">
				{t('complete_your_rider_onboarding_application_to_acti')}
			</p>
			<div class="pt-1">
				<a href="/rider/onboarding">
					<Button
						class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold cursor-pointer"
					>
						{t('start_onboarding')}
					</Button>
				</a>
			</div>
		</div>
	{/if}
</div>
