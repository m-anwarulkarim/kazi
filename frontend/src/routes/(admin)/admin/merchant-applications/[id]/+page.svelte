<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { formatDateTimeInCountryTz } from '$lib/utils/country-time';
	import { getAllBusinessTypes } from '$lib/config/business-types';
	import { businessTypeRegistry } from '$lib/config/business-types-registry.svelte';
	import InlineEditableField from '$lib/components/shared/InlineEditableField.svelte';
	import ArchiveAction from '$lib/components/admin/ArchiveAction.svelte';
	import LocationPickerDialog, { type LocationValue } from '$lib/components/admin/LocationPickerDialog.svelte';
	import ImageLightbox from '$lib/components/onboarding/ImageLightbox.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Building2,
		CheckCircle2,
		XCircle,
		FileText,
		History,
		Pencil,
		MapPin,
		KeyRound,
		ShieldAlert,
		User,
		Landmark,
		RefreshCw,
		ExternalLink,
		Eye,
		EyeOff,
		X
	} from 'lucide-svelte';
	import {
		type MerchantApp,
		type AuditLogItem,
		COUNTRY_OPTIONS,
		MFS_OPTIONS
	} from '../_lib/constants';

	const appId = $derived(page.params.id ?? '');
	const canEdit = $derived(auth.hasPermission('merchants.edit'));
	const canApprove = $derived(auth.hasPermission('merchants.approve'));

	let app = $state<MerchantApp | null>(null);
	let loading = $state(true);
	let activeTab = $state<'overview' | 'docs' | 'history'>('overview');
	let auditLogs = $state<AuditLogItem[]>([]);
	let loadingHistory = $state(false);
	let failedDocImages = $state<Record<string, boolean>>({});
	let lightboxIndex = $state<number | null>(null);

	// Review action modals
	let reviewing = $state(false);
	let reviewDialog = $state<'reject' | 'request_changes' | null>(null);
	let reviewReason = $state('');

	// Location dialog
	let showLocationDialog = $state(false);

	// Reset password dialog
	let showResetPwd = $state(false);
	let newPassword = $state('');
	let showPwdText = $state(false);
	let resettingPwd = $state(false);

	const typeOptions = $derived.by(() => {
		const list = getAllBusinessTypes().map((c) => ({ value: c.id, label: c.labelEn }));
		const cur = app?.business_type;
		if (cur && !list.some((o) => o.value === cur)) list.push({ value: cur, label: cur });
		return list;
	});

	function parseDocuments(raw: string | Record<string, string> | undefined): { key: string; url: string }[] {
		if (!raw) return [];
		let obj: Record<string, string> = {};
		if (typeof raw === 'string') {
			try {
				obj = JSON.parse(raw);
			} catch {
				return [];
			}
		} else {
			obj = raw;
		}
		return Object.entries(obj)
			.filter(([, url]) => typeof url === 'string' && url.trim() !== '')
			.map(([key, url]) => ({ key, url }));
	}

	const documents = $derived(parseDocuments(app?.documents));
	const lightboxItems = $derived(
		documents.map((d) => ({
			key: d.key,
			label: d.key.replace(/_/g, ' '),
			url: mediaUrl(d.url)
		}))
	);

	function getStatusBadgeClass(status: string): string {
		switch (status) {
			case 'approved':
				return 'bg-emerald-100 text-emerald-700 border-emerald-200';
			case 'rejected':
				return 'bg-rose-100 text-rose-700 border-rose-200';
			case 'changes_requested':
				return 'bg-orange-100 text-orange-700 border-orange-200';
			case 'under_review':
				return 'bg-blue-100 text-blue-700 border-blue-200';
			default:
				return 'bg-amber-100 text-amber-700 border-amber-200';
		}
	}

	async function loadApp() {
		if (!appId) return;
		loading = true;
		try {
			const res = await api.get<MerchantApp>(`/admin/merchant-applications/${appId}`);
			if (res.success && res.data) {
				app = res.data;
			} else {
				toast.error(res.message || 'Merchant application not found');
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
			const res = await api.get<AuditLogItem[]>(`/admin/merchant-applications/${appId}/history`);
			auditLogs = res.success && Array.isArray(res.data) ? res.data : [];
		} catch {
			auditLogs = [];
		} finally {
			loadingHistory = false;
		}
	}

	async function patchField(field: string, value: string, label: string) {
		if (!app) return;
		const res = await api.patch<MerchantApp>(`/admin/merchant-applications/${app.id}`, {
			[field]: value,
			edit_reason: `Inline updated ${label}`
		});
		if (!res.success || !res.data) {
			throw new Error(res.message || `Failed to update ${label}`);
		}
		app = res.data;
		toast.success(`${label} updated`);
		void loadHistory();
	}

	async function handleReview(action: 'approve' | 'reject' | 'request_changes' | 'under_review', force = false) {
		if (!app || reviewing) return;
		if ((action === 'reject' || action === 'request_changes') && !reviewReason.trim()) {
			toast.error('Please enter a reason');
			return;
		}
		reviewing = true;
		try {
			const res = await api.post(`/admin/merchant-applications/${app.id}/review`, {
				action,
				reason: reviewReason.trim() || undefined,
				force
			});
			if (res.success) {
				toast.success(
					action === 'approve'
						? 'Application approved and store activated'
						: action === 'reject'
							? 'Application rejected'
							: 'Change request sent to applicant'
				);
				reviewDialog = null;
				reviewReason = '';
				await loadApp();
				void loadHistory();
			} else {
				toast.error(res.message || 'Review action failed');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Review action failed');
		} finally {
			reviewing = false;
		}
	}

	async function handleSaveLocation(val: LocationValue) {
		if (!app) return;
		const res = await api.patch<MerchantApp>(`/admin/merchant-applications/${app.id}`, {
			latitude: val.latitude,
			longitude: val.longitude,
			full_address: val.address || undefined,
			country_code: val.country || undefined,
			edit_reason: 'Updated coordinates on map'
		});
		if (res.success && res.data) {
			app = res.data;
			toast.success('Store location updated');
			showLocationDialog = false;
			void loadHistory();
		} else {
			toast.error(res.message || 'Failed to update location');
		}
	}

	async function handleResetPassword(e: SubmitEvent) {
		e.preventDefault();
		if (!app || resettingPwd || newPassword.length < 6) {
			toast.error('Password must be at least 6 characters');
			return;
		}
		resettingPwd = true;
		try {
			const res = await api.post(`/admin/users/${app.user_id}/reset-password`, {
				new_password: newPassword
			});
			if (res.success) {
				toast.success('Applicant password reset successfully');
				showResetPwd = false;
				newPassword = '';
			} else {
				toast.error(res.message || 'Failed to reset password');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to reset password');
		} finally {
			resettingPwd = false;
		}
	}

	let editMode = $state(false);

	onMount(() => {
		if (page.url.searchParams.get('edit') === '1' && canEdit) {
			editMode = true;
		}
		void businessTypeRegistry.load();
		void loadApp();
		void loadHistory();
	});
</script>

<svelte:head>
	<title>{app?.business_name || 'Merchant Application'} | KAZI Admin</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-6 pb-16">
	{#if loading}
		<div class="flex items-center justify-center py-24 text-slate-400 text-xs gap-2">
			<RefreshCw class="w-5 h-5 animate-spin text-[#5B4DFF]" />
			<span>Loading merchant application...</span>
		</div>
	{:else if !app}
		<Card class="rounded-2xl p-12 text-center space-y-3">
			<Building2 class="w-10 h-10 mx-auto text-slate-300" />
			<p class="text-sm font-bold text-slate-700">Merchant application not found</p>
			<a href="/admin/merchant-applications" class="inline-block text-xs font-bold text-[#5B4DFF] hover:underline">
				← Back to Merchant Applications
			</a>
		</Card>
	{:else}
		<!-- Sticky Top Action Header -->
		<div class="sticky top-0 z-20 rounded-2xl border border-slate-200/90 bg-white/95 dark:bg-slate-900/95 px-4 py-3.5 shadow-2xs backdrop-blur sm:px-5">
			<div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
				<div class="flex items-center gap-3 min-w-0">
					<a
						href="/admin/merchant-applications"
						class="h-9 w-9 shrink-0 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 flex items-center justify-center text-slate-600 hover:text-slate-900 transition-colors"
						title="Back to Applications"
					>
						<ArrowLeft class="w-4 h-4" />
					</a>
					<div class="min-w-0">
						<div class="flex items-center gap-2 flex-wrap">
							<h1 class="text-base sm:text-lg font-black text-slate-900 dark:text-white truncate">
								{app.business_name}
							</h1>
							<Badge class="text-[11px] font-bold capitalize border {getStatusBadgeClass(app.status)}">
								{app.status.replace(/_/g, ' ')}
							</Badge>
						</div>
						<p class="text-xs text-slate-500 mt-0.5">
							Double-click any field below to edit inline • Submitted {formatDateTimeInCountryTz(app.created_at)}
						</p>
					</div>
				</div>

				<div class="flex flex-wrap items-center gap-2">
					{#if canEdit}
						<Button
							type="button"
							variant={editMode ? 'default' : 'outline'}
							size="sm"
							onclick={() => (editMode = !editMode)}
							class="h-9 px-3.5 rounded-xl text-xs font-bold gap-1.5 cursor-pointer {editMode
								? 'bg-[#5B4DFF] hover:bg-[#493CE8] text-white'
								: 'border-slate-200 dark:border-slate-700'}"
						>
							<Pencil class="w-3.5 h-3.5" />
							<span>{editMode ? 'Exit Edit Mode' : 'Edit Mode'}</span>
						</Button>
						<Button
							type="button"
							variant="outline"
							size="sm"
							onclick={() => (showResetPwd = true)}
							class="h-9 rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
						>
							<KeyRound class="w-3.5 h-3.5" />
							Reset Password
						</Button>
					{/if}

					{#if canApprove && app.status !== 'approved'}
						<Button
							type="button"
							size="sm"
							disabled={reviewing}
							onclick={() => void handleReview('approve')}
							class="h-9 px-3.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold gap-1.5 cursor-pointer"
						>
							<CheckCircle2 class="w-3.5 h-3.5" />
							Approve
						</Button>
						<Button
							type="button"
							variant="outline"
							size="sm"
							disabled={reviewing}
							onclick={() => {
								reviewDialog = 'request_changes';
								reviewReason = app?.correction_note || '';
							}}
							class="h-9 px-3 rounded-xl border-amber-300 text-amber-700 bg-amber-50 hover:bg-amber-100 text-xs font-bold cursor-pointer"
						>
							Request Changes
						</Button>
						<Button
							type="button"
							variant="outline"
							size="sm"
							disabled={reviewing}
							onclick={() => {
								reviewDialog = 'reject';
								reviewReason = '';
							}}
							class="h-9 px-3 rounded-xl border-rose-300 text-rose-700 bg-rose-50 hover:bg-rose-100 text-xs font-bold gap-1 cursor-pointer"
						>
							<XCircle class="w-3.5 h-3.5" />
							Reject
						</Button>
					{/if}

					<ArchiveAction
						entityType="merchant_application"
						id={app.id}
						label={app.business_name}
						onDone={() => goto('/admin/merchant-applications')}
					/>
				</div>
			</div>
		</div>

		<!-- Tabs -->
		<div class="flex items-center gap-2 border-b border-slate-200 dark:border-slate-800 pb-2">
			<button
				type="button"
				onclick={() => (activeTab = 'overview')}
				class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl text-xs font-bold cursor-pointer transition-colors {activeTab === 'overview'
					? 'bg-[#5B4DFF] text-white shadow-xs'
					: 'text-slate-600 hover:bg-slate-100'}"
			>
				<Building2 class="w-3.5 h-3.5" />
				Overview & Inline Edit
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'docs')}
				class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl text-xs font-bold cursor-pointer transition-colors {activeTab === 'docs'
					? 'bg-[#5B4DFF] text-white shadow-xs'
					: 'text-slate-600 hover:bg-slate-100'}"
			>
				<FileText class="w-3.5 h-3.5" />
				KYB Documents ({documents.length})
			</button>
			<button
				type="button"
				onclick={() => {
					activeTab = 'history';
					void loadHistory();
				}}
				class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl text-xs font-bold cursor-pointer transition-colors {activeTab === 'history'
					? 'bg-[#5B4DFF] text-white shadow-xs'
					: 'text-slate-600 hover:bg-slate-100'}"
			>
				<History class="w-3.5 h-3.5" />
				Audit History ({auditLogs.length})
			</button>
		</div>

		{#if activeTab === 'overview'}
			{#if app.rejection_reason}
				<div class="p-3.5 rounded-2xl border border-rose-200 bg-rose-50 text-rose-800 text-xs flex items-start gap-2">
					<ShieldAlert class="w-4 h-4 shrink-0 mt-0.5 text-rose-600" />
					<div>
						<span class="font-bold">Rejection Reason:</span> {app.rejection_reason}
					</div>
				</div>
			{/if}

			<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
				<!-- 1. Business & Tax Info -->
				<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
					<CardHeader class="pb-3 border-b border-slate-100">
						<CardTitle class="text-sm font-black flex items-center gap-2">
							<Building2 class="w-4 h-4 text-[#5B4DFF]" />
							Business & Tax Info
						</CardTitle>
					</CardHeader>
					<CardContent class="pt-4 grid grid-cols-1 sm:grid-cols-2 gap-3">
						<InlineEditableField {editMode}
							label="Store Name"
							value={app.business_name}
							disabled={!canEdit}
							onSave={(v) => patchField('business_name', v, 'Store Name')}
						/>
						<InlineEditableField {editMode}
							label="Business Type"
							value={app.business_type}
							type="select"
							options={typeOptions}
							disabled={!canEdit}
							onSave={(v) => patchField('business_type', v, 'Business Type')}
						/>
						<InlineEditableField {editMode}
							label="Trade License"
							value={app.trade_license}
							mono={true}
							disabled={!canEdit}
							onSave={(v) => patchField('trade_license', v, 'Trade License')}
						/>
						<InlineEditableField {editMode}
							label="TIN / Tax ID"
							value={app.tin_number}
							mono={true}
							disabled={!canEdit}
							onSave={(v) => patchField('tin_number', v, 'TIN Number')}
						/>
						<InlineEditableField {editMode}
							label="NID / National ID"
							value={app.nid_number}
							mono={true}
							disabled={!canEdit}
							onSave={(v) => patchField('nid_number', v, 'NID Number')}
						/>
						<InlineEditableField {editMode}
							label="Country"
							value={app.country_code || 'BD'}
							type="select"
							options={COUNTRY_OPTIONS}
							disabled={!canEdit}
							onSave={(v) => patchField('country_code', v, 'Country')}
						/>
					</CardContent>
				</Card>

				<!-- 2. Applicant & Contact -->
				<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
					<CardHeader class="pb-3 border-b border-slate-100">
						<CardTitle class="text-sm font-black flex items-center gap-2">
							<User class="w-4 h-4 text-emerald-600" />
							Applicant & Contact
						</CardTitle>
					</CardHeader>
					<CardContent class="pt-4 grid grid-cols-1 sm:grid-cols-2 gap-3">
						<InlineEditableField {editMode}
							label="Applicant Name"
							value={app.applicant_name}
							disabled={!canEdit}
							onSave={(v) => patchField('applicant_name', v, 'Applicant Name')}
						/>
						<InlineEditableField {editMode}
							label="Applicant Phone"
							value={app.applicant_phone}
							type="tel"
							mono={true}
							disabled={!canEdit}
							onSave={(v) => patchField('applicant_phone', v, 'Applicant Phone')}
						/>
						<InlineEditableField {editMode}
							label="Applicant Email"
							value={app.applicant_email}
							type="email"
							disabled={!canEdit}
							onSave={(v) => patchField('applicant_email', v, 'Applicant Email')}
						/>
						<InlineEditableField {editMode}
							label="Store Phone"
							value={app.store_phone}
							type="tel"
							mono={true}
							disabled={!canEdit}
							onSave={(v) => patchField('store_phone', v, 'Store Phone')}
						/>
					</CardContent>
				</Card>

				<!-- 3. Address & Location -->
				<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
					<CardHeader class="pb-3 border-b border-slate-100 flex flex-row items-center justify-between">
						<CardTitle class="text-sm font-black flex items-center gap-2">
							<MapPin class="w-4 h-4 text-rose-500" />
							Address & Location
						</CardTitle>
						{#if canEdit}
							<Button
								type="button"
								variant="outline"
								size="sm"
								onclick={() => (showLocationDialog = true)}
								class="h-7 px-2.5 rounded-lg text-[11px] font-bold gap-1 cursor-pointer"
							>
								<MapPin class="w-3 h-3" />
								Set on Map
							</Button>
						{/if}
					</CardHeader>
					<CardContent class="pt-4 grid grid-cols-1 sm:grid-cols-2 gap-3">
						<div class="sm:col-span-2">
							<InlineEditableField {editMode}
								label="Full Address"
								value={app.full_address}
								type="textarea"
								disabled={!canEdit}
								onSave={(v) => patchField('full_address', v, 'Full Address')}
							/>
						</div>
						<InlineEditableField {editMode}
							label="Landmark"
							value={app.landmark}
							placeholder="e.g. Opposite City Bank"
							disabled={!canEdit}
							onSave={(v) => patchField('landmark', v, 'Landmark')}
						/>
						<InlineEditableField {editMode}
							label="Postal Code"
							value={app.postal_code}
							mono={true}
							disabled={!canEdit}
							onSave={(v) => patchField('postal_code', v, 'Postal Code')}
						/>
						<InlineEditableField {editMode}
							label="State / Region"
							value={app.state_code}
							disabled={!canEdit}
							onSave={(v) => patchField('state_code', v, 'State / Region')}
						/>
						<div class="rounded-xl border border-slate-200/80 bg-slate-50/70 px-3.5 py-2.5">
							<span class="text-[11px] font-bold uppercase tracking-wider text-slate-400 block mb-1">
								GPS Coordinates
							</span>
							<span class="text-xs font-mono font-bold text-slate-800">
								{#if app.latitude != null && app.longitude != null}
									{app.latitude.toFixed(5)}, {app.longitude.toFixed(5)}
								{:else}
									Not pinned yet
								{/if}
							</span>
						</div>
					</CardContent>
				</Card>

				<!-- 4. Bank & MFS Payout -->
				<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
					<CardHeader class="pb-3 border-b border-slate-100">
						<CardTitle class="text-sm font-black flex items-center gap-2">
							<Landmark class="w-4 h-4 text-amber-600" />
							Bank & MFS Payout
						</CardTitle>
					</CardHeader>
					<CardContent class="pt-4 grid grid-cols-1 sm:grid-cols-2 gap-3">
						<InlineEditableField {editMode}
							label="Bank Name"
							value={app.bank_name}
							disabled={!canEdit}
							onSave={(v) => patchField('bank_name', v, 'Bank Name')}
						/>
						<InlineEditableField {editMode}
							label="Account Number"
							value={app.bank_account}
							mono={true}
							disabled={!canEdit}
							onSave={(v) => patchField('bank_account', v, 'Account Number')}
						/>
						<InlineEditableField {editMode}
							label="Routing / Sort Code"
							value={app.bank_routing}
							mono={true}
							disabled={!canEdit}
							onSave={(v) => patchField('bank_routing', v, 'Routing Number')}
						/>
						<InlineEditableField {editMode}
							label="MFS Provider"
							value={app.mfs_provider || ''}
							type="select"
							options={MFS_OPTIONS}
							disabled={!canEdit}
							onSave={(v) => patchField('mfs_provider', v, 'MFS Provider')}
						/>
						<div class="sm:col-span-2">
							<InlineEditableField {editMode}
								label="MFS Account Number"
								value={app.mfs_number}
								type="tel"
								mono={true}
								disabled={!canEdit}
								onSave={(v) => patchField('mfs_number', v, 'MFS Number')}
							/>
						</div>
					</CardContent>
				</Card>
			</div>
		{:else if activeTab === 'docs'}
			<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
				<CardContent class="p-5">
					{#if documents.length === 0}
						<div class="py-12 text-center text-xs text-slate-400">
							No KYB documents uploaded yet.
						</div>
					{:else}
						<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
							{#each documents as doc, idx (doc.key)}
								{@const resolvedUrl = mediaUrl(doc.url)}
								<div class="rounded-2xl border border-slate-200 overflow-hidden bg-slate-50">
									<div class="px-3 py-2 border-b border-slate-200 bg-white flex items-center justify-between">
										<span class="text-xs font-bold capitalize text-slate-700">
											{doc.key.replace(/_/g, ' ')}
										</span>
										<a
											href={resolvedUrl}
											target="_blank"
											rel="noopener noreferrer"
											class="text-slate-400 hover:text-[#5B4DFF]"
											title="Open in new tab"
										>
											<ExternalLink class="w-3.5 h-3.5" />
										</a>
									</div>
									<button
										type="button"
										onclick={() => (lightboxIndex = idx)}
										class="block w-full aspect-4/3 bg-slate-100 overflow-hidden cursor-pointer"
									>
										{#if failedDocImages[doc.key]}
											<div class="w-full h-full flex items-center justify-center text-xs text-slate-400">
												Document preview unavailable
											</div>
										{:else}
											<img
												src={resolvedUrl}
												alt={doc.key}
												onerror={() => (failedDocImages = { ...failedDocImages, [doc.key]: true })}
												class="w-full h-full object-cover hover:scale-105 transition-transform"
											/>
										{/if}
									</button>
								</div>
							{/each}
						</div>
					{/if}
				</CardContent>
			</Card>
		{:else}
			<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
				<CardContent class="p-5 space-y-3">
					{#if loadingHistory}
						<div class="py-10 text-center text-xs text-slate-400">Loading audit trail...</div>
					{:else if auditLogs.length === 0}
						<div class="py-10 text-center text-xs text-slate-400">No edit or review history recorded yet.</div>
					{:else}
						{#each auditLogs as log (log.id)}
							<div class="p-3.5 rounded-xl border border-slate-200/80 bg-slate-50/70 space-y-1.5 text-xs">
								<div class="flex items-center justify-between gap-2">
									<span class="font-bold text-slate-900">
										{log.actor_name || 'Admin'} ({log.actor_role}) — <span class="capitalize text-[#5B4DFF]">{log.action}</span>
									</span>
									<span class="text-[11px] font-mono text-slate-400">
										{formatDateTimeInCountryTz(log.created_at)}
									</span>
								</div>
								{#if log.reason}
									<p class="text-slate-600">{log.reason}</p>
								{/if}
								{#if log.changed_fields && Object.keys(log.changed_fields).length > 0}
									<div class="flex flex-wrap gap-1.5 pt-1">
										{#each Object.entries(log.changed_fields) as [field, diff]}
											<span class="px-2 py-0.5 rounded-md bg-white border border-slate-200 text-[11px]">
												<strong class="text-slate-700">{field}:</strong>
												<span class="text-slate-400 line-through">{String(diff?.old ?? '—')}</span>
												→
												<span class="text-emerald-700 font-semibold">{String(diff?.new ?? '—')}</span>
											</span>
										{/each}
									</div>
								{/if}
							</div>
						{/each}
					{/if}
				</CardContent>
			</Card>
		{/if}
	{/if}
</div>

<!-- Reject / Request Changes Modal -->
{#if reviewDialog}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
		<div class="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 space-y-4 shadow-xl">
			<div class="flex items-center justify-between">
				<h3 class="text-sm font-black text-slate-900 dark:text-white">
					{reviewDialog === 'reject' ? 'Reject Merchant Application' : 'Request Changes from Applicant'}
				</h3>
				<button type="button" onclick={() => (reviewDialog = null)} class="text-slate-400 hover:text-slate-700 cursor-pointer">
					<X class="w-4 h-4" />
				</button>
			</div>
			<Textarea
				bind:value={reviewReason}
				rows={3}
				placeholder={reviewDialog === 'reject' ? 'Reason for rejection...' : 'Specify what documents or fields need correction...'}
			/>
			<div class="flex justify-end gap-2">
				<Button variant="outline" size="sm" onclick={() => (reviewDialog = null)}>Cancel</Button>
				<Button
					size="sm"
					disabled={reviewing}
					onclick={() => void handleReview(reviewDialog!)}
					class="{reviewDialog === 'reject' ? 'bg-rose-600 hover:bg-rose-700' : 'bg-amber-600 hover:bg-amber-700'} text-white"
				>
					{reviewing ? 'Submitting...' : 'Confirm'}
				</Button>
			</div>
		</div>
	</div>
{/if}

<!-- Reset Password Modal -->
{#if showResetPwd}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
		<form
			onsubmit={handleResetPassword}
			class="w-full max-w-sm rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 space-y-4 shadow-xl"
		>
			<div class="flex items-center justify-between">
				<h3 class="text-sm font-black">Reset Applicant Password</h3>
				<button type="button" onclick={() => (showResetPwd = false)} class="text-slate-400 hover:text-slate-700 cursor-pointer">
					<X class="w-4 h-4" />
				</button>
			</div>
			<div class="relative">
				<Input
					type={showPwdText ? 'text' : 'password'}
					bind:value={newPassword}
					placeholder="New password (min 6 chars)"
					class="pr-10"
					required
				/>
				<button
					type="button"
					onclick={() => (showPwdText = !showPwdText)}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 cursor-pointer"
				>
					{#if showPwdText}<EyeOff class="w-4 h-4" />{:else}<Eye class="w-4 h-4" />{/if}
				</button>
			</div>
			<div class="flex justify-end gap-2">
				<Button type="button" variant="outline" size="sm" onclick={() => (showResetPwd = false)}>Cancel</Button>
				<Button type="submit" size="sm" disabled={resettingPwd} class="bg-[#5B4DFF] text-white">
					{resettingPwd ? 'Saving...' : 'Reset Password'}
				</Button>
			</div>
		</form>
	</div>
{/if}

{#if app && showLocationDialog}
	<LocationPickerDialog
		bind:open={showLocationDialog}
		title="Set Store Location"
		initial={{
			latitude: app.latitude ?? undefined,
			longitude: app.longitude ?? undefined,
			address: app.full_address ?? '',
			country: app.country_code ?? 'BD'
		}}
		onSave={handleSaveLocation}
	/>
{/if}

{#if lightboxIndex !== null && lightboxItems.length > 0}
	<ImageLightbox
		items={lightboxItems}
		index={lightboxIndex}
		onClose={() => (lightboxIndex = null)}
		onIndexChange={(i) => (lightboxIndex = i)}
	/>
{/if}
