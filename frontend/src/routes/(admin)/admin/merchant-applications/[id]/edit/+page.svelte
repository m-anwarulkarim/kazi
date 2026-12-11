<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { getAllBusinessTypes } from '$lib/config/business-types';
	import { businessTypeRegistry } from '$lib/config/business-types-registry.svelte';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import AddressMapPicker from '$lib/components/map/AddressMapPicker.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import { toast } from 'svelte-sonner';
	import { Building2, User, MapPin, Landmark, RefreshCw } from 'lucide-svelte';
	import {
		type MerchantApp,
		emptyEditForm,
		COUNTRY_OPTIONS,
		MFS_OPTIONS
	} from '../../_lib/constants';

	const appId = $derived(page.params.id ?? '');

	let loading = $state(true);
	let saving = $state(false);
	let form = $state(emptyEditForm());
	let editReason = $state('');
	let mapLat = $state<number | null>(null);
	let mapLng = $state<number | null>(null);

	const typeOptions = $derived.by(() => {
		const list = getAllBusinessTypes().map((c) => ({ value: c.id, label: c.labelEn }));
		const cur = form.business_type;
		if (cur && !list.some((o) => o.value === cur)) list.push({ value: cur, label: cur });
		return list;
	});

	async function loadApp() {
		if (!appId) return;
		loading = true;
		try {
			const res = await api.get<MerchantApp>(`/admin/merchant-applications/${appId}`);
			if (res.success && res.data) {
				const a = res.data;
				form = {
					applicant_name: a.applicant_name || '',
					applicant_phone: a.applicant_phone || '',
					applicant_email: a.applicant_email || '',
					business_name: a.business_name || '',
					business_type: a.business_type || 'restaurant',
					country_code: a.country_code || 'BD',
					store_phone: a.store_phone || '',
					full_address: a.full_address || '',
					landmark: a.landmark || '',
					postal_code: a.postal_code || '',
					state_code: a.state_code || '',
					latitude: a.latitude != null ? String(a.latitude) : '',
					longitude: a.longitude != null ? String(a.longitude) : '',
					logo_url: a.logo_url || '',
					store_photo_url: a.store_photo_url || '',
					trade_license: a.trade_license || '',
					tin_number: a.tin_number || '',
					nid_number: a.nid_number || '',
					bank_name: a.bank_name || '',
					bank_account: a.bank_account || '',
					bank_routing: a.bank_routing || '',
					mfs_provider: a.mfs_provider || '',
					mfs_number: a.mfs_number || '',
					correction_note: a.correction_note || ''
				};
				mapLat = a.latitude ?? null;
				mapLng = a.longitude ?? null;
			} else {
				toast.error(res.message || 'Merchant application not found');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to load application');
		} finally {
			loading = false;
		}
	}

	async function handleSave() {
		if (!appId || saving) return;
		if (!form.business_name.trim()) {
			toast.error('Store Name is required');
			return;
		}
		saving = true;
		try {
			const { latitude: _lat, longitude: _lng, ...rest } = form;
			const payload: Record<string, unknown> = {
				...rest,
				edit_reason: editReason.trim() || 'Full application edit'
			};
			if (mapLat != null && mapLng != null) {
				payload.latitude = mapLat;
				payload.longitude = mapLng;
			}
			const res = await api.patch<MerchantApp>(`/admin/merchant-applications/${appId}`, payload);
			if (res.success) {
				toast.success('Merchant application updated');
				goto(`/admin/merchant-applications/${appId}`);
			} else {
				toast.error(res.message || 'Failed to update application');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to update application');
		} finally {
			saving = false;
		}
	}

	onMount(() => {
		void businessTypeRegistry.load();
		void loadApp();
	});
</script>

<svelte:head>
	<title>Edit {form.business_name || 'Merchant Application'} | KAZI Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400 text-xs gap-2">
		<RefreshCw class="w-5 h-5 animate-spin text-[#5B4DFF]" />
		<span>Loading application...</span>
	</div>
{:else}
	<EntityFormLayout
		title="Edit Merchant Application"
		subtitle={form.business_name || 'Update applicant, business, tax, payout & map pin details'}
		backHref="/admin/merchant-applications/{appId}"
		backLabel="Back to Application"
		submitLabel="Save All Changes"
		{saving}
		onsubmit={handleSave}
	>
		{#snippet main()}
			<!-- Business & Tax -->
			<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
				<CardHeader class="pb-3 border-b border-slate-100">
					<CardTitle class="text-sm font-black flex items-center gap-2">
						<Building2 class="w-4 h-4 text-[#5B4DFF]" />
						Business & Tax Information
					</CardTitle>
				</CardHeader>
				<CardContent class="pt-4 grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-bname">Store Name *</label>
						<Input id="ma-bname" bind:value={form.business_name} required />
					</div>
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-btype">Business Type</label>
						<select
							id="ma-btype"
							bind:value={form.business_type}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs font-semibold"
						>
							{#each typeOptions as opt (opt.value)}
								<option value={opt.value}>{opt.label}</option>
							{/each}
						</select>
					</div>
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-tl">Trade License</label>
						<Input id="ma-tl" bind:value={form.trade_license} class="font-mono" />
					</div>
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-tin">TIN / Tax ID</label>
						<Input id="ma-tin" bind:value={form.tin_number} class="font-mono" />
					</div>
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-nid">NID / National ID</label>
						<Input id="ma-nid" bind:value={form.nid_number} class="font-mono" />
					</div>
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-sphone">Store Phone</label>
						<Input id="ma-sphone" bind:value={form.store_phone} class="font-mono" />
					</div>
				</CardContent>
			</Card>

			<!-- Address & Map Pin -->
			<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
				<CardHeader class="pb-3 border-b border-slate-100">
					<CardTitle class="text-sm font-black flex items-center gap-2">
						<MapPin class="w-4 h-4 text-rose-500" />
						Store Address, Landmark & Map Pin
					</CardTitle>
				</CardHeader>
				<CardContent class="pt-4 space-y-4">
					<AddressMapPicker
						bind:address={form.full_address}
						bind:postcode={form.postal_code}
						bind:city={form.state_code}
						bind:lat={mapLat}
						bind:lng={mapLng}
						countryCode={form.country_code}
					/>
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-landmark">Landmark</label>
						<Input id="ma-landmark" bind:value={form.landmark} placeholder="e.g. Opposite City Bank / Next to Station" />
					</div>
				</CardContent>
			</Card>

			<!-- Bank & MFS Payout -->
			<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
				<CardHeader class="pb-3 border-b border-slate-100">
					<CardTitle class="text-sm font-black flex items-center gap-2">
						<Landmark class="w-4 h-4 text-amber-600" />
						Bank & MFS Payout Details
					</CardTitle>
				</CardHeader>
				<CardContent class="pt-4 grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-bank">Bank Name</label>
						<Input id="ma-bank" bind:value={form.bank_name} />
					</div>
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-acc">Account Number</label>
						<Input id="ma-acc" bind:value={form.bank_account} class="font-mono" />
					</div>
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-routing">Routing / Sort Code</label>
						<Input id="ma-routing" bind:value={form.bank_routing} class="font-mono" />
					</div>
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-mfs-prov">MFS Provider</label>
						<select
							id="ma-mfs-prov"
							bind:value={form.mfs_provider}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs font-semibold"
						>
							{#each MFS_OPTIONS as opt (opt.value)}
								<option value={opt.value}>{opt.label}</option>
							{/each}
						</select>
					</div>
					<div class="sm:col-span-2">
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-mfs-num">MFS Number</label>
						<Input id="ma-mfs-num" bind:value={form.mfs_number} class="font-mono" />
					</div>
				</CardContent>
			</Card>
		{/snippet}

		{#snippet sidebar()}
			<!-- Applicant Account -->
			<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
				<CardHeader class="pb-3 border-b border-slate-100">
					<CardTitle class="text-sm font-black flex items-center gap-2">
						<User class="w-4 h-4 text-emerald-600" />
						Applicant Account
					</CardTitle>
				</CardHeader>
				<CardContent class="pt-4 space-y-3">
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-aname">Applicant Name</label>
						<Input id="ma-aname" bind:value={form.applicant_name} />
					</div>
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-aphone">Applicant Phone</label>
						<Input id="ma-aphone" bind:value={form.applicant_phone} class="font-mono" />
					</div>
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-aemail">Applicant Email</label>
						<Input id="ma-aemail" type="email" bind:value={form.applicant_email} />
					</div>
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-country">Country</label>
						<select
							id="ma-country"
							bind:value={form.country_code}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs font-semibold"
						>
							{#each COUNTRY_OPTIONS as opt (opt.value)}
								<option value={opt.value}>{opt.label}</option>
							{/each}
						</select>
					</div>
				</CardContent>
			</Card>

			<!-- Audit Note -->
			<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
				<CardHeader class="pb-3 border-b border-slate-100">
					<CardTitle class="text-sm font-black">Audit Note</CardTitle>
				</CardHeader>
				<CardContent class="pt-4 space-y-3">
					<div>
						<label class="text-xs font-bold text-slate-700 block mb-1" for="ma-reason">Edit Reason (optional)</label>
						<Textarea
							id="ma-reason"
							bind:value={editReason}
							rows={3}
							placeholder="Why were these fields updated? Recorded in audit history."
						/>
					</div>
				</CardContent>
			</Card>
		{/snippet}
	</EntityFormLayout>
{/if}
