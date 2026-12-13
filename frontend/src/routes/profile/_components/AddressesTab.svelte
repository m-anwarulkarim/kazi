<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { Briefcase, Check, Edit3, Home, MapPin, Plus, RefreshCw, Star, Trash2, X } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import AddressMapPicker from '$lib/components/map/AddressMapPicker.svelte';
	import type { FoodpandaTab, AddressItem } from '../_lib/types';

	export interface AddressFormPayload {
		label: 'Home' | 'Work' | 'Other';
		full_address: string;
		city: string;
		zip_code: string;
		state_code: string;
		floor_unit: string;
		building_name: string;
		landmark: string;
		safe_place_note: string;
		latitude: number | null;
		longitude: number | null;
		is_default: boolean;
	}

	interface Props {
		activeTab: FoodpandaTab;
		addresses: AddressItem[];
		handleAddAddress: (payload?: AddressFormPayload) => any;
		handleUpdateAddress?: (id: string, payload: AddressFormPayload) => any;
		handleSetDefaultAddress?: (id: string) => any;
		handleDeleteAddress: (id: string) => any;
		newAddressLine: string;
		newInstructions: string;
		newIsDefault: boolean;
		newLabel: 'Home' | 'Work' | 'Other';
		savingAddress: boolean;
		showAddAddress: boolean;
		newPostcode?: string;
		newState?: string;
	}

	let {
		activeTab,
		addresses,
		handleAddAddress,
		handleUpdateAddress,
		handleSetDefaultAddress,
		handleDeleteAddress,
		newAddressLine = $bindable(),
		newInstructions = $bindable(),
		newIsDefault = $bindable(),
		newLabel = $bindable(),
		savingAddress,
		showAddAddress = $bindable(),
		newPostcode = $bindable(''),
		newState = $bindable('')
	}: Props = $props();

	let editingId = $state<string | null>(null);
	let city = $state('');
	let floorUnit = $state('');
	let buildingName = $state('');
	let landmark = $state('');
	let lat = $state<number | null>(null);
	let lng = $state<number | null>(null);

	function openAddForm() {
		editingId = null;
		newLabel = 'Home';
		newAddressLine = '';
		city = '';
		newPostcode = '';
		newState = '';
		floorUnit = '';
		buildingName = '';
		landmark = '';
		newInstructions = '';
		lat = null;
		lng = null;
		newIsDefault = addresses.length === 0;
		showAddAddress = true;
	}

	function openEditForm(addr: AddressItem) {
		editingId = addr.id;
		const lbl = addr.label === 'Work' || addr.label === 'Other' ? addr.label : 'Home';
		newLabel = lbl;
		newAddressLine = addr.full_address || addr.address_line || '';
		city = addr.city || '';
		newPostcode = addr.postal_code || '';
		newState = addr.state || '';
		floorUnit = addr.floor_unit || '';
		buildingName = addr.building_name || '';
		landmark = addr.landmark || '';
		newInstructions = addr.safe_place_note || addr.delivery_instructions || '';
		const resolvedLat = addr.lat ?? addr.location?.lat ?? addr.latitude ?? null;
		const resolvedLng = addr.lng ?? addr.location?.lng ?? addr.longitude ?? null;
		lat = resolvedLat != null ? Number(resolvedLat) : null;
		lng = resolvedLng != null ? Number(resolvedLng) : null;
		newIsDefault = Boolean(addr.is_default);
		showAddAddress = true;
	}

	function closeForm() {
		editingId = null;
		showAddAddress = false;
	}

	async function submitForm(e: SubmitEvent) {
		e.preventDefault();
		const payload: AddressFormPayload = {
			label: newLabel,
			full_address: newAddressLine.trim(),
			city: city.trim(),
			zip_code: newPostcode.trim().toUpperCase(),
			state_code: newState.trim(),
			floor_unit: floorUnit.trim(),
			building_name: buildingName.trim(),
			landmark: landmark.trim(),
			safe_place_note: newInstructions.trim(),
			latitude: lat,
			longitude: lng,
			is_default: newIsDefault
		};
		if (editingId && handleUpdateAddress) {
			await handleUpdateAddress(editingId, payload);
			editingId = null;
		} else {
			await handleAddAddress(payload);
		}
	}
</script>

<!-- ================================================ -->
<!-- TAB 3: SAVED ADDRESSES                           -->
<!-- ================================================ -->
{#if activeTab === 'addresses'}
	<div class="bg-white dark:bg-slate-900 rounded-3xl p-4 sm:p-6 lg:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
		<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800 flex-wrap gap-3">
			<div>
				<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">
					{t('saved_addresses')}
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{t('save_your_home_and_office_locations_for_instant_on')}
				</p>
			</div>

			<Button
				size="sm"
				class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl h-9 px-4 text-xs font-bold shadow-xs gap-1.5 cursor-pointer"
				onclick={() => (showAddAddress ? closeForm() : openAddForm())}
			>
				{#if showAddAddress}
					<X class="w-3.5 h-3.5" />
					<span>{t('cancel')}</span>
				{:else}
					<Plus class="w-3.5 h-3.5" />
					<span>{t('add_new_address')}</span>
				{/if}
			</Button>
		</div>

		<!-- Inline Add / Edit Form -->
		{#if showAddAddress}
			<div class="p-4 sm:p-5 rounded-2xl bg-emerald-50/40 dark:bg-emerald-950/20 border border-emerald-500/20 space-y-4">
				<h3 class="text-xs font-extrabold text-emerald-700 dark:text-[#00EB79] uppercase tracking-wider">
					{editingId ? 'Edit Delivery Address' : t('add_new_delivery_address')}
				</h3>

				<form onsubmit={submitForm} class="space-y-3.5">
					<!-- Label selector -->
					<div>
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">
							{t('address_type')}
						</span>
						<div class="flex items-center gap-2 flex-wrap">
							{#each ['Home', 'Work', 'Other'] as lbl}
								<button
									type="button"
									onclick={() => (newLabel = lbl as any)}
									class="px-3.5 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer {newLabel === lbl
										? 'bg-[#00EB79] text-[#04110D] shadow-2xs font-extrabold'
										: 'bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-400 border border-slate-200 dark:border-slate-700'}"
								>
									{lbl === 'Home' ? t('home') : lbl === 'Work' ? t('work') : t('other')}
								</button>
							{/each}
						</div>
					</div>

					<!-- Interactive Map Pin + Address + City + Postcode -->
					<AddressMapPicker
						bind:address={newAddressLine}
						bind:postcode={newPostcode}
						bind:city
						bind:lat
						bind:lng
						countryCode={country.code}
						compact
						addressPlaceholder={getCountryPlaceholders(country.code, country.current).streetAddress}
					/>

					<!-- Flat/Floor, Building, Landmark -->
					<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
						<div>
							<label for="addr-floor" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
								Flat / Floor / Unit
							</label>
							<input
								id="addr-floor"
								type="text"
								bind:value={floorUnit}
								placeholder="e.g. Apt 4B, Floor 3"
								class="w-full px-3 py-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
							/>
						</div>
						<div>
							<label for="addr-building" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
								Building Name
							</label>
							<input
								id="addr-building"
								type="text"
								bind:value={buildingName}
								placeholder="e.g. Rose Tower"
								class="w-full px-3 py-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
							/>
						</div>
						<div>
							<label for="addr-landmark" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
								Landmark
							</label>
							<input
								id="addr-landmark"
								type="text"
								bind:value={landmark}
								placeholder={getCountryPlaceholders(country.code, country.current).landmark}
								class="w-full px-3 py-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
							/>
						</div>
					</div>

					<!-- State (US) -->
					{#if country.current.config.state_required}
						<div>
							<label for="addr-state" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
								{country.current.config.state_label ?? 'State'}
							</label>
							<input
								id="addr-state"
								type="text"
								bind:value={newState}
								placeholder={getCountryPlaceholders(country.code, country.current).state}
								maxlength="10"
								class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
							/>
						</div>
					{/if}

					<!-- Delivery Notes -->
					<div>
						<label for="addr-inst" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
							{t('delivery_instructions_for_rider_optional')}
						</label>
						<input
							id="addr-inst"
							type="text"
							bind:value={newInstructions}
							placeholder={t('eg_lift_4_please_ring_the_bell')}
							class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
						/>
					</div>

					<!-- Default Checkbox -->
					<div class="flex items-center gap-2 pt-1">
						<input
							id="addr-default"
							type="checkbox"
							bind:checked={newIsDefault}
							class="w-4 h-4 rounded border-slate-300 text-[#00EB79] focus:ring-[#00EB79]"
						/>
						<label for="addr-default" class="text-xs text-slate-600 dark:text-slate-400 font-medium">
							{t('set_as_my_primary_delivery_address')}
						</label>
					</div>

					<div class="pt-2 flex items-center gap-2">
						<Button
							type="submit"
							disabled={savingAddress}
							class="w-full sm:w-auto bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-bold text-xs h-10 px-5 rounded-xl shadow-xs cursor-pointer"
						>
							{#if savingAddress}
								<RefreshCw class="w-3.5 h-3.5 animate-spin mr-1.5" />
								<span>{t('saving')}</span>
							{:else}
								<span>{editingId ? 'Update Address' : t('save_address')}</span>
							{/if}
						</Button>
						<Button
							type="button"
							variant="outline"
							class="text-xs h-10 px-4 rounded-xl border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 cursor-pointer"
							onclick={closeForm}
						>
							{t('cancel')}
						</Button>
					</div>
				</form>
			</div>
		{/if}

		<!-- Address Cards List -->
		<div class="grid grid-cols-1 md:grid-cols-2 gap-3.5">
			{#if addresses.length === 0 && !showAddAddress}
				<div class="col-span-full py-12 text-center space-y-3">
					<MapPin class="w-10 h-10 text-slate-300 dark:text-slate-700 mx-auto" />
					<div class="text-sm font-bold text-slate-700 dark:text-slate-300">
						{t('no_saved_addresses_yet')}
					</div>
					<p class="text-xs text-slate-400">
						{t('save_your_delivery_addresses_for_quick_and_conveni')}
					</p>
					<Button
						class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl text-xs font-bold h-9 px-4 mt-1 cursor-pointer"
						onclick={openAddForm}
					>
						{t('add_first_address')}
					</Button>
				</div>
			{/if}

			{#each addresses as addr (addr.id)}
				<div class="p-4 rounded-2xl bg-slate-50/80 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700 flex flex-col justify-between gap-3 relative group">
					<div class="space-y-1.5">
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2">
								<div class="w-7 h-7 rounded-lg bg-emerald-500/10 text-[#00EB79] flex items-center justify-center">
									{#if addr.label === 'Home'}
										<Home class="w-4 h-4" />
									{:else if addr.label === 'Work'}
										<Briefcase class="w-4 h-4" />
									{:else}
										<MapPin class="w-4 h-4" />
									{/if}
								</div>
								<span class="font-black text-xs text-slate-900 dark:text-white">
									{addr.label === 'Home' ? t('home') : addr.label === 'Work' ? t('work') : t('other')}
								</span>
							</div>

							{#if addr.is_default}
								<span class="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-800 text-[10px] font-bold flex items-center gap-1">
									<Check class="w-3 h-3 stroke-[3]" />
									<span>{t('default')}</span>
								</span>
							{/if}
						</div>

						<p class="text-xs text-slate-700 dark:text-slate-300 font-medium leading-relaxed pt-1">
							{addr.full_address || addr.address_line}
						</p>

						{#if addr.floor_unit || addr.building_name || addr.city || addr.postal_code}
							<p class="text-[11px] text-slate-500 dark:text-slate-400">
								{[addr.floor_unit, addr.building_name, addr.city, addr.postal_code].filter(Boolean).join(' • ')}
							</p>
						{/if}

						{#if addr.safe_place_note || addr.delivery_instructions}
							<p class="text-[11px] text-slate-400 italic">
								{t('note_33')}: {addr.safe_place_note || addr.delivery_instructions}
							</p>
						{/if}
					</div>

					<div class="pt-2 border-t border-slate-200/60 dark:border-slate-700 flex items-center justify-between gap-2">
						<div class="flex items-center gap-2">
							<button
								type="button"
								onclick={() => openEditForm(addr)}
								class="text-[11px] font-bold text-indigo-600 hover:text-indigo-800 dark:text-indigo-400 flex items-center gap-1 cursor-pointer transition-colors p-1"
							>
								<Edit3 class="w-3.5 h-3.5" />
								<span>Edit</span>
							</button>
							{#if !addr.is_default && handleSetDefaultAddress}
								<button
									type="button"
									onclick={() => handleSetDefaultAddress(addr.id)}
									class="text-[11px] font-bold text-emerald-600 hover:text-emerald-800 dark:text-emerald-400 flex items-center gap-1 cursor-pointer transition-colors p-1"
								>
									<Star class="w-3.5 h-3.5" />
									<span>Set Default</span>
								</button>
							{/if}
						</div>
						<button
							type="button"
							onclick={() => handleDeleteAddress(addr.id)}
							class="text-[11px] font-bold text-rose-500 hover:text-rose-700 flex items-center gap-1 cursor-pointer transition-colors p-1"
							title={t('delete_address')}
						>
							<Trash2 class="w-3.5 h-3.5" />
							<span>{t('delete')}</span>
						</button>
					</div>
				</div>
			{/each}
		</div>
	</div>
{/if}
