<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { country } from '$lib/stores/country.svelte';
  import { Briefcase, Check, Home, MapPin, Plus, RefreshCw, Trash2, X } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { FoodpandaTab, AddressItem } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    addresses: AddressItem[];
    handleAddAddress: (...args: any[]) => any;
    handleDeleteAddress: (...args: any[]) => any;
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
    handleDeleteAddress,
    newAddressLine = $bindable(),
    newInstructions = $bindable(),
    newIsDefault = $bindable(),
    newLabel = $bindable(),
    savingAddress,
    showAddAddress = $bindable(),
    newPostcode = $bindable(''),
    newState = $bindable(''),
  }: Props = $props();

  const isBn = $derived(i18n.isBangla);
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
				onclick={() => (showAddAddress = !showAddAddress)}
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

		<!-- Inline Add Form -->
		{#if showAddAddress}
			<div class="p-4 sm:p-5 rounded-2xl bg-emerald-50/40 dark:bg-emerald-950/20 border border-emerald-500/20 space-y-4">
				<h3 class="text-xs font-extrabold text-[#00EB79] uppercase tracking-wider">
					{t('add_new_delivery_address')}
				</h3>

				<form onsubmit={(e) => { e.preventDefault(); handleAddAddress(); }} class="space-y-3.5">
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
									{lbl === 'Home' ? (t('home')) : lbl === 'Work' ? (t('work')) : (t('other'))}
								</button>
							{/each}
						</div>
					</div>

					<!-- Detailed Address Line -->
					<div>
						<label for="addr-line" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
							{t('detailed_address_house_road_area')}
						</label>
						<input
							id="addr-line"
							type="text"
							bind:value={newAddressLine}
							placeholder={t('eg_house_45_road_8_dhanmondi_dhaka')}
							class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
						/>
					</div>

					<!-- Postcode / ZIP + State (UK + US) -->
					{#if country.current.config.postcode_required}
						<div class="grid grid-cols-2 gap-3">
							<div>
								<label for="addr-postcode" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
									{country.current.config.postcode_label ?? (country.isUs ? 'ZIP code' : 'Postcode')}
								</label>
								<input id="addr-postcode" type="text" bind:value={newPostcode} placeholder={country.isUs ? '94103' : 'SW1A 1AA'}
									class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]" />
							</div>
							{#if country.current.config.state_required}
								<div>
									<label for="addr-state" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
										{country.current.config.state_label ?? 'State'}
									</label>
									<input id="addr-state" type="text" bind:value={newState} placeholder="CA" maxlength="10"
										class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]" />
								</div>
							{/if}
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
								<span>{t('save_address')}</span>
							{/if}
						</Button>
						<Button
							type="button"
							variant="outline"
							class="text-xs h-10 px-4 rounded-xl border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 cursor-pointer"
							onclick={() => (showAddAddress = false)}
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
						onclick={() => (showAddAddress = true)}
					>
						{t('add_first_address')}
					</Button>
				</div>
			{/if}

			{#each addresses as addr}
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
									{addr.label === 'Home' ? (t('home')) : addr.label === 'Work' ? (t('work')) : (t('other'))}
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
							{addr.address_line}
						</p>

						{#if addr.delivery_instructions}
							<p class="text-[11px] text-slate-400 italic">
								{t('note_33')}: {addr.delivery_instructions}
							</p>
						{/if}
					</div>

					<div class="pt-2 border-t border-slate-200/60 dark:border-slate-700 flex items-center justify-end">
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
