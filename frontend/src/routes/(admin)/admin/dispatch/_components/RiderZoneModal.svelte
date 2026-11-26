<script lang="ts">
	import { tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { X, Loader2, Star, ShieldCheck, Trash2, Plus } from 'lucide-svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { dispatchApi } from '../_lib/http';
	import { extractErrorMessage } from '../_lib/helpers';
	import type { DispatchZone, DriverZoneAssignment, DriverZoneOverride } from '../_lib/zones-types';
	import AddressSearch from '$lib/components/shared/address-search.svelte';
	import type { AddressPlace } from '$lib/components/shared/address-search.svelte';

	let isBn = $derived(i18n.isBangla);

	let {
		open = $bindable(),
		driverId,
		driverName,
		onclose
	}: {
		open: boolean;
		driverId: string;
		driverName: string;
		onclose: () => void;
	} = $props();

	let allZones = $state<DispatchZone[]>([]);
	let assigned = $state<DriverZoneAssignment[]>([]);
	let overrides = $state<DriverZoneOverride[]>([]);
	let selectedZoneIds = $state<string[]>([]);
	let primaryZoneId = $state<string>('');
	let loading = $state(false);
	let saving = $state(false);
	let panel = $state<HTMLDivElement | null>(null);
	let previouslyFocused: HTMLElement | null = null;

	// new override form
	let newOverrideZoneId = $state<string>('');
	let newOverrideReason = $state('');
	let newOverrideValidUntil = $state('');
	let grantingOverride = $state(false);
	let revokingId = $state<string | null>(null);

	// search-an-address-to-create-a-zone form
	let showAddressSearch = $state(false);
	let addressQuery = $state('');
	let pickedPlace = $state<AddressPlace | null>(null);
	let newZoneName = $state('');
	let creatingZone = $state(false);

	function onAddressPicked(place: AddressPlace) {
		pickedPlace = place;
		newZoneName = place.display_name;
	}

	async function createZoneFromAddress() {
		if (!pickedPlace || !newZoneName.trim()) return;
		creatingZone = true;
		try {
			const res = await dispatchApi.post<{ id: string }>('/admin/zones', {
				name: newZoneName.trim(),
				lat: pickedPlace.lat,
				lng: pickedPlace.lng
			});
			// Only refresh the full zone catalog here, not the driver's saved assignment — this
			// new zone isn't persisted to the rider until "Save Zones" is clicked, so re-running
			// loadAll() (which also resets selectedZoneIds from server truth) would wipe it out.
			const zonesRes = await dispatchApi.get<DispatchZone[]>('/admin/dispatch/zones');
			allZones = zonesRes.data ?? [];
			const newId = res.data?.id;
			if (newId) {
				if (!selectedZoneIds.includes(newId)) selectedZoneIds = [...selectedZoneIds, newId];
				if (!primaryZoneId) primaryZoneId = newId;
			}
			toast.success(isBn ? 'নতুন জোন তৈরি ও যুক্ত হয়েছে — সেভ করতে "জোন সেভ করুন" চাপুন' : 'New zone created and added — click "Save Zones" to confirm');
			showAddressSearch = false;
			addressQuery = '';
			pickedPlace = null;
			newZoneName = '';
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'জোন তৈরি করা যায়নি' : 'Failed to create zone'));
		} finally {
			creatingZone = false;
		}
	}

	async function loadAll() {
		loading = true;
		try {
			const [zonesRes, assignedRes, overridesRes] = await Promise.all([
				dispatchApi.get<DispatchZone[]>('/admin/dispatch/zones'),
				dispatchApi.get<DriverZoneAssignment[]>(`/admin/drivers/${driverId}/zones`),
				dispatchApi.get<DriverZoneOverride[]>(`/admin/drivers/${driverId}/zone-overrides`)
			]);
			allZones = zonesRes.data ?? [];
			assigned = assignedRes.data ?? [];
			overrides = overridesRes.data ?? [];
			selectedZoneIds = assigned.map((z) => z.id);
			primaryZoneId = assigned.find((z) => z.is_primary)?.id ?? selectedZoneIds[0] ?? '';
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'জোন তথ্য লোড করা যায়নি' : 'Failed to load zone data'));
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		if (open && driverId) void loadAll();
	});

	function toggleZone(id: string) {
		if (selectedZoneIds.includes(id)) {
			selectedZoneIds = selectedZoneIds.filter((z) => z !== id);
			if (primaryZoneId === id) primaryZoneId = selectedZoneIds[0] ?? '';
		} else {
			selectedZoneIds = [...selectedZoneIds, id];
			if (!primaryZoneId) primaryZoneId = id;
		}
	}

	async function saveZones() {
		saving = true;
		try {
			await dispatchApi.post(`/admin/drivers/${driverId}/zones`, {
				zone_ids: selectedZoneIds,
				primary_zone_id: primaryZoneId || undefined
			});
			toast.success(isBn ? 'রাইডারের জোন আপডেট হয়েছে' : "Rider's zones updated");
			await loadAll();
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'জোন সেভ করা যায়নি' : 'Failed to save zones'));
		} finally {
			saving = false;
		}
	}

	async function grantOverride() {
		if (!newOverrideReason.trim()) {
			toast.error(isBn ? 'কারণ লিখুন' : 'Please enter a reason');
			return;
		}
		grantingOverride = true;
		try {
			await dispatchApi.post(`/admin/drivers/${driverId}/zone-override`, {
				zone_id: newOverrideZoneId || null,
				reason: newOverrideReason.trim(),
				valid_until: newOverrideValidUntil ? new Date(newOverrideValidUntil).toISOString() : null
			});
			toast.success(isBn ? 'ছাড় (override) দেওয়া হয়েছে' : 'Override granted');
			newOverrideZoneId = '';
			newOverrideReason = '';
			newOverrideValidUntil = '';
			await loadAll();
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'ছাড় দেওয়া যায়নি' : 'Failed to grant override'));
		} finally {
			grantingOverride = false;
		}
	}

	async function revokeOverride(id: string) {
		revokingId = id;
		try {
			await dispatchApi.delete(`/admin/drivers/${driverId}/zone-override/${id}`);
			toast.success(isBn ? 'ছাড় বাতিল হয়েছে' : 'Override revoked');
			await loadAll();
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'ছাড় বাতিল করা যায়নি' : 'Failed to revoke override'));
		} finally {
			revokingId = null;
		}
	}

	function close() {
		if (!saving && !grantingOverride && revokingId === null) onclose();
	}

	const FOCUSABLE = 'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

	$effect(() => {
		if (!open) return;
		previouslyFocused = document.activeElement instanceof HTMLElement ? document.activeElement : null;
		void tick().then(() => {
			panel?.querySelector<HTMLElement>(FOCUSABLE)?.focus();
		});
		return () => previouslyFocused?.focus?.();
	});

	function onKeydown(e: KeyboardEvent) {
		if (!open) return;
		if (e.key === 'Escape') {
			e.preventDefault();
			close();
		}
	}

	function formatDate(iso?: string | null): string {
		if (!iso) return '';
		return new Date(iso).toLocaleString(isBn ? 'bn-BD' : 'en-US', { dateStyle: 'medium', timeStyle: 'short' });
	}
</script>

<svelte:window onkeydown={onKeydown} />

{#if open}
	<div class="fixed inset-0 z-[60] flex items-end sm:items-center justify-center p-0 sm:p-4" role="dialog" aria-modal="true" aria-label={isBn ? 'জোন ও অ্যাক্সেস' : 'Zone & Access'}>
		<button
			type="button"
			tabindex="-1"
			aria-label={t('close')}
			onclick={close}
			class="absolute inset-0 w-full h-full bg-black/50 backdrop-blur-xs cursor-default"
		></button>
		<div bind:this={panel} class="relative z-10 bg-white dark:bg-slate-900 rounded-t-3xl sm:rounded-3xl border border-slate-200 dark:border-slate-800 shadow-2xl w-full max-w-lg max-h-[90vh] flex flex-col overflow-hidden">
			<div class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between shrink-0">
				<h2 class="text-sm font-black flex items-center gap-2 text-slate-900 dark:text-white">
					<ShieldCheck class="w-4 h-4 text-[#5B4DFF]" />
					{isBn ? `${driverName} — জোন ও অ্যাক্সেস` : `${driverName} — Zone & Access`}
				</h2>
				<button
					type="button"
					onclick={close}
					class="w-8 h-8 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-center cursor-pointer text-slate-500 dark:text-slate-400"
					aria-label={t('close_dialog')}
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="p-5 space-y-5 text-xs text-slate-700 dark:text-slate-300 overflow-y-auto">
				{#if loading}
					<div class="py-10 text-center"><Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF] mx-auto" /></div>
				{:else}
					<!-- Assigned zones -->
					<section class="space-y-2">
						<h3 class="text-[11px] font-black text-slate-900 dark:text-white uppercase tracking-wide">
							{isBn ? 'কাজের এলাকা (জোন)' : 'Working Zones'}
						</h3>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{isBn
								? 'কোনো জোন নির্বাচন না করলে রাইডার সম্পূর্ণ অবাধ (unrestricted) থাকবে।'
								: 'Select none to leave this rider fully unrestricted.'}
						</p>
						{#if allZones.length === 0}
							<p class="text-slate-400 dark:text-slate-500 italic">{isBn ? 'কোনো জোন পাওয়া যায়নি' : 'No zones found'}</p>
						{:else}
							<div class="space-y-1.5 max-h-40 overflow-y-auto pr-1">
								{#each allZones as z (z.id)}
									{@const checked = selectedZoneIds.includes(z.id)}
									<label class="flex items-center gap-2 p-2 rounded-lg border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 cursor-pointer">
										<input type="checkbox" class="rounded" {checked} onchange={() => toggleZone(z.id)} />
										<span class="flex-1 font-bold text-slate-800 dark:text-slate-200">{z.name}</span>
										{#if checked}
											<button
												type="button"
												onclick={() => (primaryZoneId = z.id)}
												title={isBn ? 'প্রাইমারি জোন হিসেবে সেট করুন' : 'Set as primary zone'}
												class="shrink-0 cursor-pointer"
											>
												<Star class="w-4 h-4 {primaryZoneId === z.id ? 'fill-amber-400 text-amber-500' : 'text-slate-300 dark:text-slate-600'}" />
											</button>
										{/if}
									</label>
								{/each}
							</div>
						{/if}

						{#if !showAddressSearch}
							<button
								type="button"
								onclick={() => (showAddressSearch = true)}
								class="w-full h-8 rounded-lg border border-dashed border-slate-300 dark:border-slate-700 text-slate-600 dark:text-slate-400 text-[11px] font-bold cursor-pointer inline-flex items-center justify-center gap-1 hover:bg-slate-50 dark:hover:bg-slate-800"
							>
								<Plus class="w-3.5 h-3.5" />
								{isBn ? 'নতুন জোন তৈরি করতে একটি ঠিকানা খুঁজুন' : '+ Search an address to create a new zone'}
							</button>
						{:else}
							<div class="space-y-1.5 p-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-950/40">
								<AddressSearch bind:value={addressQuery} onselect={onAddressPicked} />
								{#if pickedPlace}
									<input
										bind:value={newZoneName}
										maxlength="120"
										placeholder={isBn ? 'জোনের নাম' : 'Zone name'}
										class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-900 dark:text-white text-xs"
									/>
									<div class="flex items-center gap-1.5">
										<button
											type="button"
											onclick={createZoneFromAddress}
											disabled={creatingZone || !newZoneName.trim()}
											class="flex-1 h-8 rounded-lg bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-[11px] font-black cursor-pointer disabled:opacity-60 inline-flex items-center justify-center gap-1.5"
										>
											{#if creatingZone}<Loader2 class="w-3.5 h-3.5 animate-spin" />{/if}
											{isBn ? 'তৈরি ও যুক্ত করুন' : 'Create & Assign'}
										</button>
										<button
											type="button"
											onclick={() => {
												showAddressSearch = false;
												addressQuery = '';
												pickedPlace = null;
												newZoneName = '';
											}}
											class="h-8 px-3 rounded-lg border border-slate-200 dark:border-slate-700 text-slate-500 dark:text-slate-400 text-[11px] font-bold cursor-pointer"
										>
											{isBn ? 'বাতিল' : 'Cancel'}
										</button>
									</div>
								{/if}
							</div>
						{/if}

						<button
							type="button"
							onclick={saveZones}
							disabled={saving}
							class="w-full h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-black cursor-pointer disabled:opacity-60 inline-flex items-center justify-center gap-1.5"
						>
							{#if saving}<Loader2 class="w-3.5 h-3.5 animate-spin" />{/if}
							{isBn ? 'জোন সেভ করুন' : 'Save Zones'}
						</button>
					</section>

					<!-- Overrides -->
					<section class="space-y-2 pt-3 border-t border-slate-100 dark:border-slate-800">
						<h3 class="text-[11px] font-black text-slate-900 dark:text-white uppercase tracking-wide">
							{isBn ? 'জোন ছাড় (Override)' : 'Zone Overrides'}
						</h3>
						{#if overrides.length === 0}
							<p class="text-slate-400 dark:text-slate-500 italic">{isBn ? 'কোনো ছাড় নেই' : 'No overrides'}</p>
						{:else}
							<div class="space-y-1.5">
								{#each overrides as o (o.id)}
									{@const active = !o.revoked_at}
									<div class="flex items-start justify-between gap-2 p-2 rounded-lg border border-slate-100 dark:border-slate-800 {active ? 'bg-emerald-50/60 dark:bg-emerald-950/30' : 'bg-slate-50 dark:bg-slate-950/40 opacity-60'}">
										<div class="min-w-0">
											<p class="font-bold text-slate-800 dark:text-slate-200">
												{o.zone_id ? (o.zone_name ?? '—') : isBn ? 'সব জোন (অবাধ)' : 'All zones (unrestricted)'}
											</p>
											{#if o.reason}<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate">{o.reason}</p>{/if}
											<p class="text-[10px] text-slate-400 dark:text-slate-500">
												{o.valid_until
													? `${isBn ? 'মেয়াদ' : 'Until'}: ${formatDate(o.valid_until)}`
													: isBn
														? 'স্থায়ী'
														: 'Permanent'}
												{#if !active}
													· {isBn ? 'বাতিল' : 'Revoked'} {formatDate(o.revoked_at)}
												{/if}
											</p>
										</div>
										{#if active}
											<button
												type="button"
												onclick={() => revokeOverride(o.id)}
												disabled={revokingId === o.id}
												title={isBn ? 'বাতিল করুন' : 'Revoke'}
												class="shrink-0 w-7 h-7 rounded-lg hover:bg-rose-100 dark:hover:bg-rose-950/60 flex items-center justify-center text-rose-600 dark:text-rose-400 cursor-pointer disabled:opacity-50"
											>
												{#if revokingId === o.id}<Loader2 class="w-3.5 h-3.5 animate-spin" />{:else}<Trash2 class="w-3.5 h-3.5" />{/if}
											</button>
										{/if}
									</div>
								{/each}
							</div>
						{/if}

						<div class="space-y-1.5 pt-1">
							<select
								bind:value={newOverrideZoneId}
								class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white text-xs"
							>
								<option value="">{isBn ? 'সব জোন (অবাধ অ্যাক্সেস)' : 'All zones (unrestricted)'}</option>
								{#each allZones as z (z.id)}
									<option value={z.id}>{z.name}</option>
								{/each}
							</select>
							<input
								bind:value={newOverrideReason}
								maxlength="200"
								placeholder={isBn ? 'কারণ (আবশ্যক)' : 'Reason (required)'}
								class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white text-xs"
							/>
							<input
								type="datetime-local"
								bind:value={newOverrideValidUntil}
								class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white text-xs"
							/>
							<p class="text-[10px] text-slate-400 dark:text-slate-500">{isBn ? 'খালি রাখলে স্থায়ী ছাড় হবে' : 'Leave empty for a permanent override'}</p>
							<button
								type="button"
								onclick={grantOverride}
								disabled={grantingOverride}
								class="w-full h-9 rounded-xl border border-[#5B4DFF]/50 text-[#5B4DFF] dark:text-indigo-300 dark:border-[#5B4DFF]/60 text-xs font-black cursor-pointer disabled:opacity-60 inline-flex items-center justify-center gap-1.5"
							>
								{#if grantingOverride}<Loader2 class="w-3.5 h-3.5 animate-spin" />{/if}
								{isBn ? 'ছাড় দিন' : 'Grant Override'}
							</button>
						</div>
					</section>
				{/if}
			</div>
		</div>
	</div>
{/if}
