<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import InlineEditableField from '$lib/components/shared/InlineEditableField.svelte';
	import AddressMapPicker from '$lib/components/map/AddressMapPicker.svelte';
	import ImageLightbox, { type LightboxItem } from '$lib/components/onboarding/ImageLightbox.svelte';
	import ArchiveAction from '$lib/components/admin/ArchiveAction.svelte';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		RefreshCw,
		CheckCircle2,
		XCircle,
		AlertTriangle,
		ShieldCheck,
		User,
		MapPin,
		Truck,
		FileCheck,
		Camera,
		History,
		Save,
		Pencil,
		X
	} from 'lucide-svelte';

	interface RiderApp {
		id: string;
		user_id: string;
		full_name: string;
		phone: string;
		country_code?: string;
		city_id?: string;
		city?: { id: string; name: string };
		address?: string;
		landmark?: string;
		postcode?: string;
		base_lat?: number | null;
		base_lng?: number | null;
		base_radius_m?: number | null;
		vehicle_type?: string;
		vehicle_number?: string;
		license_number?: string;
		license_expiry?: string;
		nid_number?: string;
		nid_front_url?: string;
		nid_back_url?: string;
		license_url?: string;
		vehicle_photo_url?: string;
		selfie_url?: string;
		status: string;
		rejection_reason?: string;
		correction_note?: string;
		reviewed_at?: string;
		created_at: string;
		missing?: string[];
	}

	interface AuditLogItem {
		id: string;
		actor_name?: string;
		actor_role: string;
		action: string;
		changed_fields?: Record<string, { old?: unknown; new?: unknown }>;
		reason?: string;
		created_at: string;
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

	const appId = $derived(page.params.id ?? '');
	const canEdit = $derived(auth.hasPermission('riders.edit'));
	const canApprove = $derived(auth.hasPermission('riders.approve') || auth.hasPermission('riders.edit'));
	const isSuperAdmin = $derived((auth.user?.role || '').toLowerCase() === 'super_admin');

	let loading = $state(true);
	let app = $state<RiderApp | null>(null);
	let auditLogs = $state<AuditLogItem[]>([]);
	let loadingHistory = $state(false);

	// Map picker state
	let showMapPicker = $state(false);
	let mapAddress = $state('');
	let mapPostcode = $state('');
	let mapCity = $state('');
	let mapLat = $state<number | null>(null);
	let mapLng = $state<number | null>(null);
	let savingMap = $state(false);

	// Review state
	let reviewing = $state(false);
	let nidVerified = $state(true);
	let actionDialog = $state<'reject' | 'request_changes' | null>(null);
	let actionReason = $state('');
	let forceModal = $state<{ open: boolean; missing: string[]; message: string; reason: string }>({
		open: false,
		missing: [],
		message: '',
		reason: ''
	});

	// Lightbox state
	let lightboxIndex = $state<number | null>(null);

	const docItems = $derived.by((): LightboxItem[] => {
		if (!app) return [];
		const list: Array<{ key: string; label: string; url?: string }> = [
			{ key: 'nid_front', label: 'NID Front', url: app.nid_front_url },
			{ key: 'nid_back', label: 'NID Back', url: app.nid_back_url },
			{ key: 'license', label: 'Driving License', url: app.license_url },
			{ key: 'vehicle_photo', label: 'Vehicle Photo', url: app.vehicle_photo_url },
			{ key: 'selfie', label: 'Selfie Photo', url: app.selfie_url }
		];
		return list.filter((d) => Boolean(d.url)).map((d) => ({ key: d.key, label: d.label, url: d.url! }));
	});

	function syncMap(a: RiderApp | null) {
		if (!a) return;
		mapAddress = a.address || '';
		mapPostcode = a.postcode || '';
		mapCity = a.city?.name || '';
		mapLat = a.base_lat != null ? Number(a.base_lat) : null;
		mapLng = a.base_lng != null ? Number(a.base_lng) : null;
	}

	async function loadAll() {
		if (!appId) return;
		loading = true;
		try {
			const res = await api.get<RiderApp>(`/logistics/onboarding/applications/${appId}`);
			if (res.success && res.data) {
				app = res.data;
				syncMap(res.data);
				void loadHistory();
			} else {
				app = null;
				toast.error(res.message || 'Rider application not found');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to load application');
		} finally {
			loading = false;
		}
	}

	async function loadHistory() {
		if (!appId) return;
		loadingHistory = true;
		try {
			const res = await api.get<AuditLogItem[]>(`/logistics/onboarding/applications/${appId}/history`);
			auditLogs = res.success && Array.isArray(res.data) ? res.data : [];
		} catch {
			auditLogs = [];
		} finally {
			loadingHistory = false;
		}
	}

	async function patchField(patch: Record<string, unknown>, label?: string) {
		if (!app || !canEdit) return;
		const res = await api.patch<RiderApp>(`/logistics/onboarding/applications/${app.id}`, patch);
		if (!res.success || !res.data) {
			throw new Error(res.error || res.message || `Failed to update ${label || 'field'}`);
		}
		app = { ...app, ...res.data };
		syncMap(app);
		toast.success(`${label || 'Application'} updated`);
		void loadHistory();
	}

	async function saveMapLocation() {
		if (!app || !canEdit || savingMap) return;
		savingMap = true;
		try {
			const patch: Record<string, unknown> = {
				address: mapAddress.trim(),
				postcode: mapPostcode.trim().toUpperCase()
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

	async function submitReview(action: 'approve' | 'reject' | 'request_changes' | 'under_review', opts?: { force?: boolean; reason?: string }) {
		if (!app || !canApprove || reviewing) return;
		reviewing = true;
		try {
			const res = await api.post('/logistics/onboarding/review', {
				application_id: app.id,
				action,
				reason: opts?.reason?.trim() || undefined,
				force: opts?.force || false,
				nid_verified: nidVerified
			});
			if (res.success) {
				toast.success(
					action === 'approve'
						? 'Rider application approved!'
						: action === 'reject'
							? 'Rider application rejected'
							: 'Application status updated'
				);
				actionDialog = null;
				actionReason = '';
				forceModal = { open: false, missing: [], message: '', reason: '' };
				await loadAll();
			} else {
				const errData = (res as any).data || (res as any).errors;
				if (action === 'approve' && Array.isArray(errData?.missing) && errData.missing.length > 0) {
					forceModal = {
						open: true,
						missing: errData.missing,
						message: res.message || 'Mandatory KYC documents are missing.',
						reason: ''
					};
				} else {
					toast.error(res.error || res.message || 'Review action failed');
				}
			}
		} catch (err) {
			if (err instanceof ApiError && action === 'approve') {
				const missing = (err as any)?.data?.missing ?? (err as any)?.errors?.missing;
				if (Array.isArray(missing) && missing.length > 0) {
					forceModal = {
						open: true,
						missing,
						message: err.message || 'Mandatory KYC documents are missing.',
						reason: ''
					};
					return;
				}
			}
			toast.error(err instanceof ApiError ? err.message : 'Review action failed');
		} finally {
			reviewing = false;
		}
	}

	function statusBadgeClass(s: string): string {
		switch ((s || '').toLowerCase()) {
			case 'approved':
				return 'bg-emerald-50 text-emerald-700 border-emerald-200';
			case 'rejected':
				return 'bg-rose-50 text-rose-700 border-rose-200';
			case 'under_review':
				return 'bg-sky-50 text-sky-700 border-sky-200';
			case 'documents_uploaded':
				return 'bg-indigo-50 text-indigo-700 border-indigo-200';
			default:
				return 'bg-amber-50 text-amber-700 border-amber-200';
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
	<title>{app?.full_name || 'Rider Application'} | KAZI Admin</title>
</svelte:head>

<div class="max-w-6xl mx-auto space-y-6 pb-12">
	<!-- Header & Review Bar -->
	<div class="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
		<div class="flex items-start gap-3">
			<a href="/admin/rider-applications">
				<Button variant="outline" size="icon" class="h-10 w-10 rounded-xl shrink-0 cursor-pointer" aria-label="Back to Rider Applications">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<div class="flex items-center gap-2 flex-wrap">
					<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight">
						{app?.full_name || 'Rider Application'}
					</h1>
					{#if app}
						<Badge class="{statusBadgeClass(app.status)} border text-[11px] font-bold capitalize">
							{app.status.replace(/_/g, ' ')}
						</Badge>
					{/if}
				</div>
				{#if app}
					<div class="flex items-center gap-3 mt-1 text-xs text-slate-500 flex-wrap">
						<span class="font-mono">App ID: {app.id.slice(0, 8)}</span>
						<span>Submitted: {new Date(app.created_at).toLocaleDateString()}</span>
						{#if canEdit}
							<span class="text-[11px] text-[#5B4DFF] font-medium">
								Double-click any field to edit inline
							</span>
						{/if}
					</div>
				{/if}
			</div>
		</div>

		{#if app}
			<div class="flex items-center gap-2 flex-wrap">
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

				{#if canApprove && app.status !== 'approved'}
					<label class="inline-flex items-center gap-1.5 px-2.5 h-9 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 text-xs font-semibold text-slate-700 dark:text-slate-200">
						<Switch checked={nidVerified} onCheckedChange={(v) => (nidVerified = Boolean(v))} />
						NID Verified
					</label>
					<Button
						size="sm"
						onclick={() => void submitReview('approve')}
						disabled={reviewing}
						class="h-9 rounded-xl text-xs font-bold bg-emerald-600 hover:bg-emerald-700 text-white gap-1.5 cursor-pointer"
					>
						<CheckCircle2 class="w-3.5 h-3.5" /> Approve
					</Button>
					<Button
						variant="outline"
						size="sm"
						onclick={() => {
							actionReason = '';
							actionDialog = 'request_changes';
						}}
						disabled={reviewing}
						class="h-9 rounded-xl text-xs font-bold border-amber-200 text-amber-700 bg-amber-50/60 hover:bg-amber-100 gap-1.5 cursor-pointer"
					>
						<AlertTriangle class="w-3.5 h-3.5" /> Request Changes
					</Button>
					<Button
						variant="outline"
						size="sm"
						onclick={() => {
							actionReason = '';
							actionDialog = 'reject';
						}}
						disabled={reviewing}
						class="h-9 rounded-xl text-xs font-bold border-rose-200 text-rose-700 bg-rose-50/60 hover:bg-rose-100 gap-1.5 cursor-pointer"
					>
						<XCircle class="w-3.5 h-3.5" /> Reject
					</Button>
				{/if}

				<ArchiveAction
					entityType="rider_application"
					id={app.id}
					label={app.full_name || app.id.slice(0, 8)}
					size="sm"
					onDone={() => void goto('/admin/rider-applications')}
				/>
			</div>
		{/if}
	</div>

	{#if loading}
		<div class="py-20 text-center text-xs text-slate-400">
			<RefreshCw class="w-6 h-6 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
			Loading rider application...
		</div>
	{:else if !app}
		<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-12 text-center space-y-3">
			<p class="text-sm font-bold text-slate-700 dark:text-slate-200">Application not found</p>
			<a href="/admin/rider-applications">
				<Button variant="outline" class="rounded-xl text-xs cursor-pointer">Back to Applications</Button>
			</a>
		</div>
	{:else}
		{#if app.rejection_reason}
			<div class="rounded-2xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs text-rose-800">
				<strong>Rejection Reason:</strong> {app.rejection_reason}
			</div>
		{/if}
		{#if app.correction_note}
			<div class="rounded-2xl border border-amber-200 bg-amber-50 px-4 py-3 text-xs text-amber-800">
				<strong>Requested Changes:</strong> {app.correction_note}
			</div>
		{/if}

		<!-- Section 1: Applicant Identity & Contact -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
				<User class="w-4 h-4 text-[#5B4DFF]" />
				<h2 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
					Applicant Profile
				</h2>
			</div>
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
				<InlineEditableField {editMode}
					label="Full Name"
					value={app.full_name}
					disabled={!canEdit}
					onSave={(v) => patchField({ full_name: v }, 'Full Name')}
				/>
				<InlineEditableField {editMode}
					label="Phone"
					type="tel"
					mono
					value={app.phone}
					disabled={!canEdit}
					onSave={(v) => patchField({ phone: v }, 'Phone')}
				/>
				<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/60 px-3.5 py-2.5">
					<span class="text-[11px] font-bold uppercase tracking-wider text-slate-400 block mb-1">
						City / Country
					</span>
					<span class="text-sm font-bold text-slate-900 dark:text-white">
						{app.city?.name || '—'} ({app.country_code || 'BD'})
					</span>
				</div>
			</div>
		</section>

		<!-- Section 2: Address & Map Pin -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
				<div class="flex items-center gap-2">
					<MapPin class="w-4 h-4 text-emerald-600" />
					<h2 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
						Address & Working Location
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

			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
				<div class="sm:col-span-2">
					<InlineEditableField {editMode}
						label="Street Address"
						value={app.address}
						disabled={!canEdit}
						onSave={(v) => patchField({ address: v }, 'Address')}
					/>
				</div>
				<InlineEditableField {editMode}
					label="Landmark"
					value={app.landmark}
					placeholder="Nearby landmark..."
					disabled={!canEdit}
					onSave={(v) => patchField({ landmark: v }, 'Landmark')}
				/>
				<InlineEditableField {editMode}
					label="Postcode"
					mono
					value={app.postcode}
					disabled={!canEdit}
					onSave={(v) => patchField({ postcode: v.toUpperCase() }, 'Postcode')}
				/>
				<InlineEditableField {editMode}
					label="Working Radius (meters)"
					type="number"
					mono
					value={app.base_radius_m ?? 4828}
					disabled={!canEdit}
					onSave={(v) => patchField({ base_radius_m: Math.max(500, parseInt(v, 10) || 4828) }, 'Working Radius')}
				/>
				<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/60 px-3.5 py-2.5">
					<span class="text-[11px] font-bold uppercase tracking-wider text-slate-400 block mb-1">
						Pinned Coordinates
					</span>
					<span class="text-xs font-mono font-bold text-slate-700 dark:text-slate-200">
						{app.base_lat != null && app.base_lng != null
							? `${Number(app.base_lat).toFixed(5)}, ${Number(app.base_lng).toFixed(5)}`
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
						countryCode={app.country_code || country.current?.code || 'BD'}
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

		<!-- Section 3: Vehicle & KYC Details -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
				<Truck class="w-4 h-4 text-amber-600" />
				<h2 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
					Vehicle, License & NID
				</h2>
			</div>
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
				<InlineEditableField {editMode}
					label="Vehicle Type"
					type="select"
					options={VEHICLE_OPTIONS}
					value={app.vehicle_type || 'motorcycle'}
					disabled={!canEdit}
					onSave={(v) => patchField({ vehicle_type: v }, 'Vehicle Type')}
				/>
				<InlineEditableField {editMode}
					label="Vehicle Plate Number"
					mono
					value={app.vehicle_number}
					disabled={!canEdit}
					onSave={(v) => patchField({ vehicle_number: v }, 'Plate Number')}
				/>
				<InlineEditableField {editMode}
					label="Driving License Number"
					mono
					value={app.license_number}
					disabled={!canEdit}
					onSave={(v) => patchField({ license_number: v }, 'License Number')}
				/>
				<InlineEditableField {editMode}
					label="License Expiry Date"
					type="date"
					mono
					value={app.license_expiry}
					disabled={!canEdit}
					onSave={(v) => patchField({ license_expiry: v }, 'License Expiry')}
				/>
				<InlineEditableField {editMode}
					label="NID / National ID"
					mono
					value={app.nid_number}
					disabled={!canEdit}
					onSave={(v) => patchField({ nid_number: v }, 'NID Number')}
				/>
			</div>
		</section>

		<!-- Section 4: KYC Documents Gallery -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
				<div class="flex items-center gap-2">
					<Camera class="w-4 h-4 text-sky-600" />
					<h2 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
						Submitted Documents ({docItems.length})
					</h2>
				</div>
				{#if app.missing && app.missing.length > 0}
					<Badge class="bg-amber-50 text-amber-700 border border-amber-200 text-[10px] font-bold">
						Missing: {app.missing.join(', ')}
					</Badge>
				{:else}
					<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 text-[10px] font-bold gap-1">
						<ShieldCheck class="w-3 h-3" /> All required docs uploaded
					</Badge>
				{/if}
			</div>

			{#if docItems.length === 0}
				<p class="text-xs text-slate-400 py-6 text-center">No KYC documents uploaded yet.</p>
			{:else}
				<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
					{#each docItems as doc, idx (doc.key)}
						<button
							type="button"
							onclick={() => (lightboxIndex = idx)}
							class="group rounded-xl border border-slate-200 dark:border-slate-800 overflow-hidden bg-slate-50 dark:bg-slate-950 text-left hover:border-[#5B4DFF] transition-all cursor-pointer"
						>
							<div class="aspect-[4/3] overflow-hidden bg-slate-100 dark:bg-slate-900">
								<img
									src={mediaUrl(doc.url)}
									alt={doc.label}
									class="w-full h-full object-cover group-hover:scale-105 transition-transform"
								/>
							</div>
							<div class="px-2.5 py-2 text-[11px] font-bold text-slate-700 dark:text-slate-200 truncate">
								{doc.label}
							</div>
						</button>
					{/each}
				</div>
			{/if}
		</section>

		<!-- Section 5: Audit History -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
				<History class="w-4 h-4 text-violet-600" />
				<h2 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
					Audit History ({auditLogs.length})
				</h2>
			</div>
			{#if loadingHistory}
				<p class="text-xs text-slate-400">Loading history...</p>
			{:else if auditLogs.length === 0}
				<p class="text-xs text-slate-400">No edit or review history recorded yet.</p>
			{:else}
				<div class="space-y-2.5">
					{#each auditLogs as log (log.id)}
						<div class="p-3 rounded-xl border border-slate-100 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-950/40 text-xs space-y-1">
							<div class="flex items-center justify-between gap-2">
								<span class="font-bold text-slate-800 dark:text-slate-200 capitalize">
									{log.action} <span class="text-slate-400 font-normal">by {log.actor_name || log.actor_role}</span>
								</span>
								<span class="text-[11px] font-mono text-slate-400">
									{new Date(log.created_at).toLocaleString()}
								</span>
							</div>
							{#if log.reason}
								<p class="text-slate-600 dark:text-slate-300">Note: {log.reason}</p>
							{/if}
							{#if log.changed_fields && Object.keys(log.changed_fields).length > 0}
								<div class="flex flex-wrap gap-1.5 pt-1">
									{#each Object.entries(log.changed_fields) as [field, diff]}
										<span class="px-2 py-0.5 rounded-md bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-[10px] font-mono">
											{field}: {String(diff?.old ?? '—')} → {String(diff?.new ?? '—')}
										</span>
									{/each}
								</div>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</section>
	{/if}
</div>

<!-- Reject / Request Changes Dialog -->
{#if actionDialog}
	<div class="fixed inset-0 z-50 bg-slate-950/60 backdrop-blur-xs flex items-center justify-center p-4">
		<div class="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl p-5 space-y-4">
			<div class="flex items-center justify-between">
				<h3 class="text-sm font-black text-slate-900 dark:text-white">
					{actionDialog === 'reject' ? 'Reject Rider Application' : 'Request Changes'}
				</h3>
				<button type="button" onclick={() => (actionDialog = null)} class="p-1 rounded-lg text-slate-400 hover:bg-slate-100 cursor-pointer">
					<X class="w-4 h-4" />
				</button>
			</div>
			<textarea
				rows="3"
				bind:value={actionReason}
				placeholder={actionDialog === 'reject' ? 'Provide rejection reason...' : 'Describe what the applicant needs to fix...'}
				class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 p-3 text-xs"
			></textarea>
			<div class="flex justify-end gap-2">
				<Button variant="outline" size="sm" onclick={() => (actionDialog = null)} class="rounded-xl text-xs cursor-pointer">
					Cancel
				</Button>
				<Button
					size="sm"
					disabled={reviewing || !actionReason.trim()}
					onclick={() => void submitReview(actionDialog!, { reason: actionReason })}
					class="rounded-xl text-xs font-bold {actionDialog === 'reject' ? 'bg-rose-600 hover:bg-rose-700' : 'bg-amber-600 hover:bg-amber-700'} text-white cursor-pointer"
				>
					{reviewing ? 'Submitting...' : actionDialog === 'reject' ? 'Confirm Reject' : 'Send Request'}
				</Button>
			</div>
		</div>
	</div>
{/if}

<!-- Super Admin Force Approve Missing Docs Modal -->
{#if forceModal.open}
	<div class="fixed inset-0 z-50 bg-slate-950/60 backdrop-blur-xs flex items-center justify-center p-4">
		<div class="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-amber-200 shadow-2xl p-5 space-y-4">
			<div class="flex items-center justify-between">
				<h3 class="text-sm font-black text-amber-800">Missing Mandatory KYC Documents</h3>
				<button type="button" onclick={() => (forceModal.open = false)} class="p-1 rounded-lg text-slate-400 hover:bg-slate-100 cursor-pointer">
					<X class="w-4 h-4" />
				</button>
			</div>
			<p class="text-xs text-slate-600">{forceModal.message}</p>
			<div class="flex flex-wrap gap-1.5">
				{#each forceModal.missing as m}
					<Badge class="bg-amber-50 text-amber-800 border border-amber-200 text-[10px] font-bold">{m}</Badge>
				{/each}
			</div>
			{#if isSuperAdmin}
				<textarea
					rows="2"
					bind:value={forceModal.reason}
					placeholder="Super Admin override reason (required for audit log)..."
					class="w-full rounded-xl border border-slate-200 p-2.5 text-xs"
				></textarea>
			{/if}
			<div class="flex justify-end gap-2">
				<Button variant="outline" size="sm" onclick={() => (forceModal.open = false)} class="rounded-xl text-xs cursor-pointer">
					Close
				</Button>
				{#if isSuperAdmin}
					<Button
						size="sm"
						disabled={reviewing || !forceModal.reason.trim()}
						onclick={() => void submitReview('approve', { force: true, reason: forceModal.reason })}
						class="rounded-xl text-xs font-bold bg-amber-600 hover:bg-amber-700 text-white cursor-pointer"
					>
						Force Approve (Super Admin)
					</Button>
				{/if}
			</div>
		</div>
	</div>
{/if}

<ImageLightbox
	items={docItems}
	index={lightboxIndex}
	onClose={() => (lightboxIndex = null)}
	onIndexChange={(i) => (lightboxIndex = i)}
/>
