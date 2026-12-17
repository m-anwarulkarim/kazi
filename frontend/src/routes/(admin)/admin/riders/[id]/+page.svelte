<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { managedRider } from '$lib/stores/managed-rider.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import InlineEditableField from '$lib/components/shared/InlineEditableField.svelte';
	import AddressMapPicker from '$lib/components/map/AddressMapPicker.svelte';
	import ImageLightbox, { type LightboxItem } from '$lib/components/onboarding/ImageLightbox.svelte';
	import DeleteRiderModal from '../../fleet/live-map/_components/DeleteRiderModal.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Bike,
		ArrowLeft,
		RefreshCw,
		Radio,
		Power,
		Ban,
		PauseCircle,
		KeyRound,
		Trash2,
		Star,
		PackageCheck,
		ShieldCheck,
		MapPin,
		Truck,
		FileCheck,
		PhoneCall,
		Landmark,
		User,
		Save,
		Sparkles,
		Pencil,
		X,
		Camera,
		Upload,
		Loader2
	} from 'lucide-svelte';

	interface BankAccountData {
		bank_name?: string;
		account_holder_name?: string;
		account_number?: string;
		routing_number?: string;
		mfs_number?: string;
		[key: string]: unknown;
	}

	interface DriverDetail {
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
		country_id?: string | null;
		country_code?: string;
		zone_id?: string | null;
		home_zone_id?: string | null;
		fleet_type?: string;
		merchant_id?: string | null;
		max_weight_kg?: number;
		base_lat?: number | null;
		base_lng?: number | null;
		base_radius_m?: number | null;
		base_zone_name?: string;
		sos_contact_name?: string;
		sos_contact_phone?: string;
		bank_account?: BankAccountData | string | null;
		documents?: Record<string, string> | string | null;
		status: string;
		is_verified: boolean;
		rating_avg?: number;
		total_deliveries?: number;
		city?: { id: string; name: string };
		zone?: { id: string; name: string };
		user?: { id?: string; full_name?: string; phone?: string; email?: string; avatar_url?: string };
	}

	interface CountryOption {
		id: string;
		code: string;
		name: string;
	}

	interface ZoneOption {
		id: string;
		name: string;
	}

	interface StoreOption {
		id: string;
		name?: string;
		business_name?: string;
		store_name?: string;
	}

	const VEHICLE_OPTIONS = [
		{ value: 'bicycle', label: 'Bicycle' },
		{ value: 'ev_bike', label: 'EV Bike' },
		{ value: 'motorcycle', label: 'Motorcycle' },
		{ value: 'car', label: 'Car' },
		{ value: 'ev_car', label: 'EV Car' },
		{ value: 'van', label: 'Van' },
		{ value: 'truck', label: 'Truck' }
	];

	const FLEET_OPTIONS = [
		{ value: 'kazi_system', label: 'KAZI Platform Fleet' },
		{ value: 'merchant_own', label: 'Merchant Own Rider' },
		{ value: 'third_party', label: 'Third-Party (3PL)' }
	];

	const STATUS_OPTIONS = [
		{ value: 'online', label: 'Online' },
		{ value: 'offline', label: 'Offline' },
		{ value: 'busy', label: 'Busy' },
		{ value: 'inactive', label: 'Inactive' },
		{ value: 'suspended', label: 'Suspended' }
	];

	const driverId = $derived(page.params.id ?? '');
	const canEdit = $derived(auth.hasPermission('riders.edit'));
	const canDelete = $derived(auth.hasPermission('riders.delete'));
	const canResetPwd = $derived(auth.hasPermission('users.edit') || auth.hasPermission('riders.edit'));

	let loading = $state(true);
	let driver = $state<DriverDetail | null>(null);
	let countries = $state<CountryOption[]>([]);
	let zones = $state<ZoneOption[]>([]);
	let stores = $state<StoreOption[]>([]);
	let actionBusy = $state(false);
	let togglingBool = $state<string | null>(null);
	let uploadingSlot = $state<string | null>(null);
	let lightboxIndex = $state<number | null>(null);

	// Map picker state
	let showMapPicker = $state(false);
	let mapAddress = $state('');
	let mapPostcode = $state('');
	let mapCity = $state('');
	let mapLat = $state<number | null>(null);
	let mapLng = $state<number | null>(null);
	let savingMap = $state(false);

	// Reset password modal state
	let resetModalOpen = $state(false);
	let newPassword = $state('');
	let resettingPassword = $state(false);

	// Delete modal state
	let deleteTarget = $state<DriverDetail | null>(null);
	let deletingRider = $state(false);

	const parsedBank = $derived.by((): BankAccountData => {
		const raw = driver?.bank_account;
		if (!raw) return {};
		if (typeof raw === 'string') {
			try {
				const obj = JSON.parse(raw);
				return obj && typeof obj === 'object' ? (obj as BankAccountData) : {};
			} catch {
				return {};
			}
		}
		return typeof raw === 'object' ? raw : {};
	});

	const parsedDocs = $derived.by((): Record<string, string> => {
		const raw = driver?.documents;
		if (!raw) return {};
		if (typeof raw === 'string') {
			try {
				const obj = JSON.parse(raw);
				return obj && typeof obj === 'object' ? (obj as Record<string, string>) : {};
			} catch {
				return {};
			}
		}
		return typeof raw === 'object' ? (raw as Record<string, string>) : {};
	});

	const DOC_SLOTS = $derived.by(() => [
		{
			key: 'avatar_url',
			label: 'Profile Photo / Avatar',
			url: driver?.user?.avatar_url || parsedDocs.avatar_url || parsedDocs.selfie_url || parsedDocs.selfie || ''
		},
		{
			key: 'nid_front_url',
			label: 'NID / National ID Front',
			url: parsedDocs.nid_front_url || parsedDocs.nid_front || ''
		},
		{
			key: 'nid_back_url',
			label: 'NID / National ID Back',
			url: parsedDocs.nid_back_url || parsedDocs.nid_back || ''
		},
		{
			key: 'license_url',
			label: 'Driving License Front',
			url: parsedDocs.license_url || parsedDocs.license || ''
		},
		{
			key: 'license_back_url',
			label: 'Driving License Back',
			url: parsedDocs.license_back_url || parsedDocs.license_back || ''
		},
		{
			key: 'vehicle_photo_url',
			label: 'Vehicle Photo',
			url: parsedDocs.vehicle_photo_url || parsedDocs.vehicle_photo || ''
		}
	]);

	const lightboxItems = $derived<LightboxItem[]>(
		DOC_SLOTS.filter((s) => Boolean(s.url)).map((s) => ({
			key: s.key,
			label: s.label,
			url: s.url
		}))
	);

	const countryOptions = $derived([
		{ value: '', label: '— Select Country —' },
		...countries.map((c) => ({ value: c.id, label: `${c.name} (${c.code})` }))
	]);

	const resolvedCountryId = $derived.by(() => {
		if (driver?.country_id) return driver.country_id;
		const cc = (driver?.country_code || '').toUpperCase();
		return countries.find((c) => c.code.toUpperCase() === cc)?.id || '';
	});

	const zoneOptions = $derived([
		{ value: '', label: '— Unassigned —' },
		...zones.map((z) => ({ value: z.id, label: z.name }))
	]);

	const storeOptions = $derived([
		{ value: '', label: '— None —' },
		...stores.map((s) => ({
			value: s.id,
			label: s.business_name || s.store_name || s.name || s.id.slice(0, 8)
		}))
	]);

	function syncMapFromDriver(d: DriverDetail | null) {
		if (!d) return;
		mapAddress = d.address || d.base_zone_name || '';
		mapPostcode = d.postcode || '';
		mapCity = d.city_name || d.city?.name || '';
		mapLat = d.base_lat != null ? Number(d.base_lat) : null;
		mapLng = d.base_lng != null ? Number(d.base_lng) : null;
	}

	async function loadAll() {
		if (!driverId) return;
		loading = true;
		try {
			const [drvRes, countriesRes, zonesRes, storesRes] = await Promise.all([
				api.get<DriverDetail>(`/admin/fleet/drivers/${driverId}`),
				api.get<CountryOption[]>('/admin/countries').catch(() => null),
				api.get<ZoneOption[]>('/admin/zones').catch(() => null),
				api.get<any>('/admin/stores').catch(() => null)
			]);
			if (drvRes.success && drvRes.data) {
				driver = drvRes.data;
				syncMapFromDriver(drvRes.data);
			} else {
				driver = null;
				toast.error(drvRes.message || 'Rider not found');
			}
			if (countriesRes?.success && Array.isArray(countriesRes.data)) {
				countries = countriesRes.data;
			}

			if (zonesRes?.success && Array.isArray(zonesRes.data) && zonesRes.data.length > 0) {
				zones = zonesRes.data;
			} else {
				const fallback = await api.get<ZoneOption[]>('/admin/platform/zones').catch(() => null);
				if (fallback?.success && Array.isArray(fallback.data)) {
					zones = fallback.data;
				}
			}

			const rawStores = storesRes?.data ?? (storesRes as any)?.stores ?? (storesRes as any)?.merchants;
			if (Array.isArray(rawStores)) {
				stores = rawStores;
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to load rider profile');
		} finally {
			loading = false;
		}
	}

	async function patchField(patch: Record<string, unknown>, label?: string) {
		if (!driver || !canEdit) return;
		const res = await api.patch<DriverDetail>(`/admin/fleet/drivers/${driver.id}`, patch);
		if (!res.success || !res.data) {
			throw new Error(res.error || res.message || `Failed to update ${label || 'field'}`);
		}
		driver = res.data;
		syncMapFromDriver(res.data);
		toast.success(`${label || 'Rider'} updated`);
	}

	async function patchBankField(key: keyof BankAccountData, nextVal: string, label: string) {
		const nextBank: BankAccountData = { ...parsedBank, [key]: nextVal };
		await patchField({ bank_account: nextBank }, label);
	}

	async function uploadRiderDoc(slotKey: string, e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !driver || !canEdit) return;
		uploadingSlot = slotKey;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const upRes = await api.upload<{ url: string }>('/upload?folder=riders', fd);
			if (!upRes.success || !upRes.data?.url) {
				toast.error(upRes.message || 'Upload failed');
				return;
			}
			const url = upRes.data.url;
			if (slotKey === 'avatar_url') {
				await patchField({ avatar_url: url, documents: { avatar_url: url } }, 'Profile Photo');
			} else {
				await patchField({ documents: { [slotKey]: url } }, 'Document');
			}
		} catch (err) {
			toast.error(err instanceof Error ? err.message : 'Upload failed');
		} finally {
			uploadingSlot = null;
			input.value = '';
		}
	}

	function openLightboxForUrl(url: string) {
		const idx = lightboxItems.findIndex((item) => item.url === url);
		if (idx >= 0) lightboxIndex = idx;
	}

	async function toggleBoolField(key: 'is_verified' | 'nid_verified', nextVal: boolean, label: string) {
		if (!driver || !canEdit || togglingBool) return;
		togglingBool = key;
		try {
			await patchField({ [key]: nextVal }, label);
		} catch (err) {
			toast.error(err instanceof Error ? err.message : `Failed to update ${label}`);
		} finally {
			togglingBool = null;
		}
	}

	async function saveMapLocation() {
		if (!driver || !canEdit || savingMap) return;
		savingMap = true;
		try {
			const patch: Record<string, unknown> = {
				address: mapAddress.trim(),
				postcode: mapPostcode.trim().toUpperCase(),
				city_name: mapCity.trim()
			};
			if (mapLat != null && mapLng != null && Number.isFinite(mapLat) && Number.isFinite(mapLng)) {
				patch.base_lat = mapLat;
				patch.base_lng = mapLng;
			}
			await patchField(patch, 'Map location');
		} catch (err) {
			toast.error(err instanceof Error ? err.message : 'Failed to save map location');
		} finally {
			savingMap = false;
		}
	}

	async function setStatus(nextStatus: 'online' | 'offline' | 'inactive' | 'suspended') {
		if (!driver || !canEdit || actionBusy) return;
		actionBusy = true;
		try {
			const res = await api.put<DriverDetail>(`/admin/fleet/drivers/${driver.id}/status`, {
				status: nextStatus
			});
			if (res.success && res.data) {
				driver = res.data;
				toast.success(`Rider status set to ${nextStatus}`);
			} else {
				toast.error(res.message || 'Failed to update status');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to update status');
		} finally {
			actionBusy = false;
		}
	}

	async function handleRelease() {
		if (!driver || !canEdit || actionBusy) return;
		if (!window.confirm(`Release rider "${driver.user?.full_name || driver.id.slice(0, 6)}" and unassign active tasks?`)) {
			return;
		}
		actionBusy = true;
		try {
			const res = await api.post(`/admin/fleet/drivers/${driver.id}/release`);
			if (res.success) {
				toast.success('Rider released & set online');
				await loadAll();
			} else {
				toast.error(res.message || 'Failed to release rider');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to release rider');
		} finally {
			actionBusy = false;
		}
	}

	async function submitResetPassword(e: Event) {
		e.preventDefault();
		if (!driver?.user_id || resettingPassword) return;
		if (newPassword.trim().length < 6) {
			toast.error('Password must be at least 6 characters');
			return;
		}
		resettingPassword = true;
		try {
			const res = await api.post(`/admin/users/${driver.user_id}/reset-password`, {
				new_password: newPassword.trim()
			});
			if (res.success) {
				toast.success('Rider password reset successfully');
				resetModalOpen = false;
				newPassword = '';
			} else {
				toast.error(res.error || res.message || 'Failed to reset password');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to reset password');
		} finally {
			resettingPassword = false;
		}
	}

	async function confirmDeleteRider() {
		if (!deleteTarget) return;
		deletingRider = true;
		try {
			const res = await api.delete(`/admin/fleet/drivers/${deleteTarget.id}`);
			if (res.success) {
				toast.success('Rider deleted successfully');
				deleteTarget = null;
				await goto('/admin/riders');
			} else {
				toast.error(res.error || res.message || 'Failed to delete rider');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to delete rider');
		} finally {
			deletingRider = false;
		}
	}

	function statusBadgeClass(s: string): string {
		switch ((s || '').toLowerCase()) {
			case 'online':
				return 'bg-emerald-50 text-emerald-700 border-emerald-200';
			case 'busy':
				return 'bg-amber-50 text-amber-700 border-amber-200';
			case 'suspended':
				return 'bg-rose-50 text-rose-700 border-rose-200';
			case 'inactive':
				return 'bg-slate-200 text-slate-700 border-slate-300';
			default:
				return 'bg-slate-100 text-slate-600 border-slate-200';
		}
	}

	let editMode = $state(false);

	onMount(() => {
		if (page.url.searchParams.get('edit') === '1' && canEdit) {
			editMode = true;
		}
		void loadAll();
	});
</script>

<svelte:head>
	<title>{driver?.user?.full_name || 'Rider Profile'} | KAZI Admin</title>
</svelte:head>

<div class="w-full min-w-0 max-w-6xl mx-auto space-y-6 pb-12">
	<!-- Top Navigation & Action Bar -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
		<div class="flex items-start gap-3">
			<a href="/admin/riders">
				<Button variant="outline" size="icon" class="h-10 w-10 rounded-xl shrink-0 cursor-pointer" aria-label="Back to All Riders">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<div class="flex items-center gap-2 flex-wrap">
					<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight">
						{driver?.user?.full_name || 'Rider Profile'}
					</h1>
					{#if driver}
						<Badge class="{statusBadgeClass(driver.status)} border text-[11px] font-bold capitalize">
							{driver.status}
						</Badge>
						{#if driver.is_verified}
							<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 text-[11px] font-bold gap-1">
								<ShieldCheck class="w-3 h-3" /> Verified
							</Badge>
						{/if}
					{/if}
				</div>
				{#if driver}
					<div class="flex items-center gap-3 mt-1 text-xs text-slate-500 flex-wrap">
						<span class="font-mono">ID: {driver.id.slice(0, 8)}</span>
						<span class="inline-flex items-center gap-1 font-semibold text-amber-600">
							<Star class="w-3.5 h-3.5 fill-amber-500 text-amber-500" />
							{(driver.rating_avg ?? 5).toFixed(1)}
						</span>
						<span class="inline-flex items-center gap-1 font-semibold text-slate-700 dark:text-slate-300">
							<PackageCheck class="w-3.5 h-3.5 text-[#5B4DFF]" />
							{driver.total_deliveries ?? 0} deliveries
						</span>
						{#if canEdit}
							<span class="text-[11px] text-[#5B4DFF] font-medium">
								Double-click any field to edit inline
							</span>
						{/if}
					</div>
				{/if}
			</div>
		</div>

		{#if driver}
			<div class="flex items-center gap-2 flex-wrap">
				{#if auth.canManageRiderPanel}
					<Button
						variant="default"
						size="sm"
						onclick={() =>
							managedRider.openInRiderPanel({
								id: driver!.id,
								name: driver!.user?.full_name || 'KAZI Rider',
								phone: driver!.user?.phone,
								vehicleType: driver!.vehicle_type,
								status: driver!.status
							})}
						class="h-9 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold gap-1.5 cursor-pointer shadow-xs"
					>
						<Bike class="w-3.5 h-3.5" />
						Open Rider Panel
					</Button>
				{/if}
				{#if canEdit}
					<Button
						variant={editMode ? 'default' : 'outline'}
						size="sm"
						onclick={() => (editMode = !editMode)}
						class="h-9 rounded-xl text-xs font-bold gap-1.5 cursor-pointer {editMode
							? 'bg-[#5B4DFF] hover:bg-[#493CE8] text-white'
							: 'border-slate-200 dark:border-slate-700'}"
					>
						<Pencil class="w-3.5 h-3.5" />
						<span>{editMode ? 'Exit Edit Mode' : 'Edit Mode'}</span>
					</Button>
				{/if}
				<Button variant="outline" size="sm" onclick={loadAll} disabled={loading} class="h-9 rounded-xl text-xs gap-1.5 cursor-pointer">
					<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
					Refresh
				</Button>
				{#if canEdit}
					{#if driver.status === 'busy'}
						<Button variant="outline" size="sm" onclick={handleRelease} disabled={actionBusy} class="h-9 rounded-xl text-xs font-bold border-indigo-200 text-indigo-700 bg-indigo-50/60 hover:bg-indigo-100 gap-1.5 cursor-pointer">
							<Sparkles class="w-3.5 h-3.5" /> Release
						</Button>
					{/if}
					{#if driver.status !== 'online'}
						<Button variant="outline" size="sm" onclick={() => setStatus('online')} disabled={actionBusy} class="h-9 rounded-xl text-xs font-bold border-emerald-200 text-emerald-700 bg-emerald-50/60 hover:bg-emerald-100 gap-1.5 cursor-pointer">
							<Radio class="w-3.5 h-3.5" /> Activate
						</Button>
					{/if}
					{#if driver.status !== 'offline'}
						<Button variant="outline" size="sm" onclick={() => setStatus('offline')} disabled={actionBusy} class="h-9 rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
							<Power class="w-3.5 h-3.5" /> Offline
						</Button>
					{/if}
					{#if driver.status !== 'inactive'}
						<Button variant="outline" size="sm" onclick={() => setStatus('inactive')} disabled={actionBusy} class="h-9 rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
							<PauseCircle class="w-3.5 h-3.5 text-slate-500" /> Inactive
						</Button>
					{/if}
					{#if driver.status !== 'suspended'}
						<Button variant="outline" size="sm" onclick={() => setStatus('suspended')} disabled={actionBusy} class="h-9 rounded-xl text-xs font-bold border-amber-200 text-amber-700 bg-amber-50/60 hover:bg-amber-100 gap-1.5 cursor-pointer">
							<Ban class="w-3.5 h-3.5" /> Suspend
						</Button>
					{/if}
				{/if}
				{#if canResetPwd && driver.user_id}
					<Button variant="outline" size="sm" onclick={() => (resetModalOpen = true)} class="h-9 rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
						<KeyRound class="w-3.5 h-3.5 text-slate-600" /> Reset Password
					</Button>
				{/if}
				{#if canDelete}
					<Button variant="outline" size="sm" onclick={() => (deleteTarget = driver)} class="h-9 rounded-xl text-xs font-bold border-rose-200 text-rose-700 bg-rose-50/60 hover:bg-rose-100 gap-1.5 cursor-pointer">
						<Trash2 class="w-3.5 h-3.5" /> Delete
					</Button>
				{/if}
			</div>
		{/if}
	</div>

	{#if loading}
		<div class="py-20 text-center text-xs text-slate-400">
			<RefreshCw class="w-6 h-6 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
			Loading rider details...
		</div>
	{:else if !driver}
		<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-12 text-center space-y-3">
			<p class="text-sm font-bold text-slate-700 dark:text-slate-200">Rider not found</p>
			<a href="/admin/riders">
				<Button variant="outline" class="rounded-xl text-xs cursor-pointer">Back to All Riders</Button>
			</a>
		</div>
	{:else}
		<!-- Section 1: Identity & Contact -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
				<div class="flex items-center gap-2">
					<User class="w-4 h-4 text-[#5B4DFF]" />
					<h2 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
						Identity & Contact
					</h2>
				</div>
				<div class="flex items-center gap-5">
					<label class="inline-flex items-center gap-2 text-xs font-bold text-slate-600 dark:text-slate-300">
						<Switch
							checked={driver.is_verified}
							disabled={!canEdit || togglingBool === 'is_verified'}
							onCheckedChange={(v) => void toggleBoolField('is_verified', Boolean(v), 'Account verification')}
						/>
						Verified Rider
					</label>
					<label class="inline-flex items-center gap-2 text-xs font-bold text-slate-600 dark:text-slate-300">
						<Switch
							checked={Boolean(driver.nid_verified)}
							disabled={!canEdit || togglingBool === 'nid_verified'}
							onCheckedChange={(v) => void toggleBoolField('nid_verified', Boolean(v), 'NID verification')}
						/>
						NID Verified
					</label>
				</div>
			</div>
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3 min-w-0">
				<InlineEditableField {editMode}
					label="Full Name"
					value={driver.user?.full_name}
					disabled={!canEdit}
					onSave={(v) => patchField({ full_name: v }, 'Full Name')}
				/>
				<InlineEditableField {editMode}
					label="Phone"
					type="tel"
					mono
					value={driver.user?.phone}
					disabled={!canEdit}
					onSave={(v) => patchField({ phone: v }, 'Phone')}
				/>
				<InlineEditableField {editMode}
					label="Email"
					type="email"
					value={driver.user?.email}
					disabled={!canEdit}
					onSave={(v) => patchField({ email: v }, 'Email')}
				/>
				<InlineEditableField {editMode}
					label="Country"
					type="select"
					options={countryOptions}
					value={resolvedCountryId}
					disabled={!canEdit}
					onSave={(v) => patchField({ country_id: v }, 'Country')}
				/>
				<InlineEditableField {editMode}
					label="Status"
					type="select"
					options={STATUS_OPTIONS}
					value={driver.status}
					disabled={!canEdit}
					onSave={(v) => patchField({ status: v }, 'Status')}
				/>
			</div>
		</section>

		<!-- Section 2: Address, Zone & Map Pin -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
				<div class="flex items-center gap-2">
					<MapPin class="w-4 h-4 text-emerald-600" />
					<h2 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
						Address, Zone & Map Location
					</h2>
				</div>
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={() => (showMapPicker = !showMapPicker)}
					class="h-8 rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
				>
					<MapPin class="w-3.5 h-3.5 text-emerald-600" />
					{showMapPicker ? 'Hide Map Picker' : 'Open Map Pin Picker'}
				</Button>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3 min-w-0">
				<div class="sm:col-span-2">
					<InlineEditableField {editMode}
						label="Full Street Address"
						type="address"
						countryCode={driver.country_code || country.current?.code || ''}
						value={driver.address || driver.base_zone_name}
						disabled={!canEdit}
						onSelectPlace={(p) =>
							patchField(
								{
									address: p.display_name,
									...(p.city ? { city_name: p.city } : {}),
									...(p.postcode ? { postcode: p.postcode.toUpperCase() } : {}),
									base_lat: p.lat,
									base_lng: p.lng
								},
								'Address & Location'
							)}
						onSave={(v) => patchField({ address: v }, 'Address')}
					/>
				</div>
				<InlineEditableField {editMode}
					label="Landmark"
					value={driver.landmark}
					placeholder="Nearby landmark or gate..."
					disabled={!canEdit}
					onSave={(v) => patchField({ landmark: v }, 'Landmark')}
				/>
				<InlineEditableField {editMode}
					label="City"
					value={driver.city_name || driver.city?.name}
					disabled={!canEdit}
					onSave={(v) => patchField({ city_name: v }, 'City')}
				/>
				<InlineEditableField {editMode}
					label="Postcode"
					mono
					value={driver.postcode}
					disabled={!canEdit}
					onSave={(v) => patchField({ postcode: v.toUpperCase() }, 'Postcode')}
				/>
				<InlineEditableField {editMode}
					label="Base Radius (meters)"
					type="number"
					mono
					value={driver.base_radius_m ?? 4828}
					disabled={!canEdit}
					onSave={(v) => patchField({ base_radius_m: Math.max(500, parseInt(v, 10) || 4828) }, 'Base Radius')}
				/>
				<InlineEditableField {editMode}
					label="Active Dispatch Zone"
					type="select"
					options={zoneOptions}
					value={driver.zone_id || driver.zone?.id || ''}
					disabled={!canEdit}
					onSave={(v) => patchField({ zone_id: v }, 'Active Zone')}
				/>
				<InlineEditableField {editMode}
					label="Home Zone"
					type="select"
					options={zoneOptions}
					value={driver.home_zone_id || ''}
					disabled={!canEdit}
					onSave={(v) => patchField({ home_zone_id: v }, 'Home Zone')}
				/>
				<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/60 px-3.5 py-2.5">
					<span class="text-[11px] font-bold uppercase tracking-wider text-slate-400 block mb-1">
						Pinned Coordinates
					</span>
					<span class="text-xs font-mono font-bold text-slate-700 dark:text-slate-200">
						{driver.base_lat != null && driver.base_lng != null
							? `${Number(driver.base_lat).toFixed(5)}, ${Number(driver.base_lng).toFixed(5)}`
							: 'Not pinned yet'}
					</span>
				</div>
			</div>

			{#if showMapPicker}
				<div class="pt-2 space-y-3 border-t border-slate-100 dark:border-slate-800">
					<AddressMapPicker
						bind:address={mapAddress}
						bind:postcode={mapPostcode}
						bind:city={mapCity}
						bind:lat={mapLat}
						bind:lng={mapLng}
						countryCode={driver.country_code || country.current?.code || ''}
					/>
					{#if canEdit}
						<div class="flex justify-end">
							<Button
								type="button"
								onclick={saveMapLocation}
								disabled={savingMap}
								class="rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#493CE6] text-white gap-1.5 cursor-pointer"
							>
								<Save class="w-3.5 h-3.5" />
								{savingMap ? 'Saving Location...' : 'Save Map Location'}
							</Button>
						</div>
					{/if}
				</div>
			{/if}
		</section>

		<!-- Section 3: Fleet & Vehicle -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
				<Truck class="w-4 h-4 text-amber-600" />
				<h2 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
					Fleet & Vehicle
				</h2>
			</div>
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3 min-w-0">
				<InlineEditableField {editMode}
					label="Fleet Type"
					type="select"
					options={FLEET_OPTIONS}
					value={driver.fleet_type || 'kazi_system'}
					disabled={!canEdit}
					onSave={(v) =>
						patchField(
							{ fleet_type: v, merchant_id: v === 'merchant_own' ? driver?.merchant_id || '' : '' },
							'Fleet Type'
						)}
				/>
				{#if driver.fleet_type === 'merchant_own'}
					<InlineEditableField {editMode}
						label="Linked Merchant Store"
						type="select"
						options={storeOptions}
						value={driver.merchant_id || ''}
						disabled={!canEdit}
						onSave={(v) => patchField({ merchant_id: v }, 'Linked Merchant')}
					/>
				{/if}
				<InlineEditableField {editMode}
					label="Vehicle Type"
					type="select"
					options={VEHICLE_OPTIONS}
					value={driver.vehicle_type || 'motorcycle'}
					disabled={!canEdit}
					onSave={(v) => patchField({ vehicle_type: v }, 'Vehicle Type')}
				/>
				<InlineEditableField {editMode}
					label="Max Load Capacity (kg)"
					type="number"
					mono
					value={driver.max_weight_kg ?? 10}
					disabled={!canEdit}
					onSave={(v) => patchField({ max_weight_kg: Math.max(1, parseFloat(v) || 10) }, 'Max Weight')}
				/>
				<InlineEditableField {editMode}
					label="Plate / Registration Number"
					mono
					value={driver.vehicle_number}
					disabled={!canEdit}
					onSave={(v) => patchField({ vehicle_number: v }, 'Plate Number')}
				/>
				<InlineEditableField {editMode}
					label="Vehicle Brand"
					value={driver.vehicle_brand}
					disabled={!canEdit}
					onSave={(v) => patchField({ vehicle_brand: v }, 'Vehicle Brand')}
				/>
				<InlineEditableField {editMode}
					label="Vehicle Model"
					value={driver.vehicle_model}
					disabled={!canEdit}
					onSave={(v) => patchField({ vehicle_model: v }, 'Vehicle Model')}
				/>
				<InlineEditableField {editMode}
					label="Vehicle Color"
					value={driver.vehicle_color}
					disabled={!canEdit}
					onSave={(v) => patchField({ vehicle_color: v }, 'Vehicle Color')}
				/>
			</div>
		</section>

		<!-- Section 4: KYC, License & Emergency Contact -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
				<FileCheck class="w-4 h-4 text-sky-600" />
				<h2 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
					KYC, Driving License & Emergency Contact
				</h2>
			</div>
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3 min-w-0">
				<InlineEditableField {editMode}
					label="Driving License Number"
					mono
					value={driver.license_number}
					disabled={!canEdit}
					onSave={(v) => patchField({ license_number: v }, 'License Number')}
				/>
				<InlineEditableField {editMode}
					label="License Expiry Date"
					type="date"
					mono
					value={driver.license_expiry}
					disabled={!canEdit}
					onSave={(v) => patchField({ license_expiry: v }, 'License Expiry')}
				/>
				<InlineEditableField {editMode}
					label="NID / National ID Number"
					mono
					value={driver.nid_number}
					disabled={!canEdit}
					onSave={(v) => patchField({ nid_number: v }, 'NID Number')}
				/>
				<InlineEditableField {editMode}
					label="Emergency Contact Name"
					value={driver.sos_contact_name}
					disabled={!canEdit}
					onSave={(v) => patchField({ emergency_name: v }, 'Emergency Contact Name')}
				/>
				<InlineEditableField {editMode}
					label="Emergency Contact Phone"
					type="tel"
					mono
					value={driver.sos_contact_phone}
					disabled={!canEdit}
					onSave={(v) => patchField({ emergency_phone: v }, 'Emergency Contact Phone')}
				/>
			</div>
		</section>

		<!-- Section 5: Bank & Payout Details -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
				<Landmark class="w-4 h-4 text-violet-600" />
				<h2 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
					Bank & Payout Account
				</h2>
			</div>
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3 min-w-0">
				<InlineEditableField {editMode}
					label="Bank Name"
					value={parsedBank.bank_name}
					disabled={!canEdit}
					onSave={(v) => patchBankField('bank_name', v, 'Bank Name')}
				/>
				<InlineEditableField {editMode}
					label="Account Holder Name"
					value={parsedBank.account_holder_name}
					disabled={!canEdit}
					onSave={(v) => patchBankField('account_holder_name', v, 'Account Holder')}
				/>
				<InlineEditableField {editMode}
					label="Account Number / IBAN"
					mono
					value={parsedBank.account_number}
					disabled={!canEdit}
					onSave={(v) => patchBankField('account_number', v, 'Account Number')}
				/>
				<InlineEditableField {editMode}
					label="Routing / Sort Code"
					mono
					value={parsedBank.routing_number}
					disabled={!canEdit}
					onSave={(v) => patchBankField('routing_number', v, 'Routing / Sort Code')}
				/>
				<InlineEditableField {editMode}
					label="Mobile Wallet / MFS Number"
					type="tel"
					mono
					value={parsedBank.mfs_number}
					disabled={!canEdit}
					onSave={(v) => patchBankField('mfs_number', v, 'Mobile Wallet / MFS Number')}
				/>
			</div>
		</section>

		<!-- Section 6: Profile Photo & KYC Documents -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
				<Camera class="w-4 h-4 text-sky-600" />
				<h2 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
					Profile Photo & KYC Documents
				</h2>
			</div>
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
				{#each DOC_SLOTS as slot (slot.key)}
					<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 p-3 space-y-2.5 bg-slate-50/50 dark:bg-slate-950/40">
						<div class="text-xs font-bold text-slate-700 dark:text-slate-200">{slot.label}</div>
						{#if slot.url}
							<button
								type="button"
								onclick={() => openLightboxForUrl(slot.url)}
								class="block w-full overflow-hidden rounded-lg border border-slate-200 dark:border-slate-800 cursor-zoom-in"
							>
								<img
									src={mediaUrl(slot.url)}
									alt={slot.label}
									class="w-full h-36 object-cover bg-white dark:bg-slate-900"
								/>
							</button>
						{:else}
							<div class="w-full h-36 rounded-lg border border-dashed border-slate-300 dark:border-slate-700 flex items-center justify-center text-xs text-slate-400">
								Not uploaded yet
							</div>
						{/if}
						{#if canEdit}
							<label class="inline-flex w-full items-center justify-center gap-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 py-1.5 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer">
								{#if uploadingSlot === slot.key}
									<Loader2 class="w-3.5 h-3.5 animate-spin" />
									<span>Uploading...</span>
								{:else}
									<Upload class="w-3.5 h-3.5" />
									<span>{slot.url ? 'Replace Image' : 'Upload Image'}</span>
								{/if}
								<input
									type="file"
									accept="image/*"
									class="hidden"
									disabled={uploadingSlot !== null}
									onchange={(e) => uploadRiderDoc(slot.key, e)}
								/>
							</label>
						{/if}
					</div>
				{/each}
			</div>
		</section>
	{/if}
</div>

<ImageLightbox
	items={lightboxItems}
	index={lightboxIndex}
	onClose={() => (lightboxIndex = null)}
	onIndexChange={(i) => (lightboxIndex = i)}
/>

<!-- Reset Password Modal -->
{#if resetModalOpen}
	<div class="fixed inset-0 z-50 bg-slate-950/60 backdrop-blur-xs flex items-center justify-center p-4">
		<div class="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl p-5 space-y-4">
			<div class="flex items-center justify-between">
				<div class="flex items-center gap-2">
					<KeyRound class="w-4 h-4 text-[#5B4DFF]" />
					<h3 class="text-sm font-black text-slate-900 dark:text-white">Reset Rider Password</h3>
				</div>
				<button type="button" onclick={() => (resetModalOpen = false)} class="p-1 rounded-lg text-slate-400 hover:bg-slate-100 cursor-pointer">
					<X class="w-4 h-4" />
				</button>
			</div>
			<form onsubmit={submitResetPassword} class="space-y-3">
				<div class="space-y-1">
					<label for="rider-new-pwd" class="text-xs font-bold text-slate-600 dark:text-slate-300">
						New Temporary Password (min 6 chars)
					</label>
					<Input
						id="rider-new-pwd"
						type="text"
						bind:value={newPassword}
						placeholder="Enter new password..."
						class="h-9 rounded-xl text-xs font-mono"
					/>
				</div>
				<div class="flex justify-end gap-2 pt-2">
					<Button type="button" variant="outline" onclick={() => (resetModalOpen = false)} class="rounded-xl text-xs cursor-pointer">
						Cancel
					</Button>
					<Button type="submit" disabled={resettingPassword} class="rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#493CE6] text-white cursor-pointer">
						{resettingPassword ? 'Resetting...' : 'Reset Password'}
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}

<DeleteRiderModal
	{deleteTarget}
	{deletingRider}
	closeDeleteModal={() => (deleteTarget = null)}
	{confirmDeleteRider}
/>
