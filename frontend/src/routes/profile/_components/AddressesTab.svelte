<script lang="ts">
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
					{isBn ? 'সংরক্ষিত ঠিকানাসমূহ' : 'Saved Addresses'}
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{isBn ? 'অর্ডারের সময় দ্রুততম ডেলিভারির জন্য আপনার বাসা ও অফিসের ঠিকানা সেভ রাখুন।' : 'Save your home and office locations for instant one-click ordering.'}
				</p>
			</div>

			<Button
				size="sm"
				class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl h-9 px-4 text-xs font-bold shadow-xs gap-1.5 cursor-pointer"
				onclick={() => (showAddAddress = !showAddAddress)}
			>
				{#if showAddAddress}
					<X class="w-3.5 h-3.5" />
					<span>{isBn ? 'বাতিল' : 'Cancel'}</span>
				{:else}
					<Plus class="w-3.5 h-3.5" />
					<span>{isBn ? '+ নতুন ঠিকানা যোগ' : '+ Add New Address'}</span>
				{/if}
			</Button>
		</div>

		<!-- Inline Add Form -->
		{#if showAddAddress}
			<div class="p-4 sm:p-5 rounded-2xl bg-emerald-50/40 dark:bg-emerald-950/20 border border-emerald-500/20 space-y-4">
				<h3 class="text-xs font-extrabold text-[#00EB79] uppercase tracking-wider">
					{isBn ? 'নতুন ডেলিভারি ঠিকানা ফরম' : 'Add New Delivery Address'}
				</h3>

				<form onsubmit={(e) => { e.preventDefault(); handleAddAddress(); }} class="space-y-3.5">
					<!-- Label selector -->
					<div>
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">
							{isBn ? 'ঠিকানার ধরন' : 'Address Type'}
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
									{lbl === 'Home' ? (isBn ? 'বাসা (Home)' : 'Home') : lbl === 'Work' ? (isBn ? 'অফিস (Work)' : 'Work') : (isBn ? 'অন্যান্য (Other)' : 'Other')}
								</button>
							{/each}
						</div>
					</div>

					<!-- Detailed Address Line -->
					<div>
						<label for="addr-line" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
							{isBn ? 'বিস্তারিত ঠিকানা (বাড়ি, রোড, এলাকা)' : 'Detailed Address (House, Road, Area)'}
						</label>
						<input
							id="addr-line"
							type="text"
							bind:value={newAddressLine}
							placeholder={isBn ? "যেমন: বাড়ি ৪৫, রোড ৮, ধানমন্ডি, ঢাকা" : "e.g. House 45, Road 8, Dhanmondi, Dhaka"}
							class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
						/>
					</div>

					<!-- Delivery Notes -->
					<div>
						<label for="addr-inst" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
							{isBn ? 'ডেলিভারি রাইডারের জন্য নোট (ঐচ্ছিক)' : 'Delivery Instructions for Rider (Optional)'}
						</label>
						<input
							id="addr-inst"
							type="text"
							bind:value={newInstructions}
							placeholder={isBn ? "যেমন: লিফটের ৪, ডোরবেল বাজান" : "e.g. Lift 4, please ring the bell"}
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
							{isBn ? 'এটি আমার প্রাইমারি ডেলিভারি ঠিকানা হিসেবে নির্ধারণ করুন' : 'Set as my primary delivery address'}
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
								<span>{isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...'}</span>
							{:else}
								<span>{isBn ? 'ঠিকানা সেভ করুন' : 'Save Address'}</span>
							{/if}
						</Button>
						<Button
							type="button"
							variant="outline"
							class="text-xs h-10 px-4 rounded-xl border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 cursor-pointer"
							onclick={() => (showAddAddress = false)}
						>
							{isBn ? 'বাতিল' : 'Cancel'}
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
						{isBn ? 'কোনো ঠিকানা সংরক্ষিত নেই' : 'No saved addresses yet'}
					</div>
					<p class="text-xs text-slate-400">
						{isBn ? 'অর্ডারের সময় দ্রুত ডেলিভারির জন্য আপনার ঠিকানা সেভ রাখুন।' : 'Save your delivery addresses for quick and convenient orders.'}
					</p>
					<Button
						class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl text-xs font-bold h-9 px-4 mt-1 cursor-pointer"
						onclick={() => (showAddAddress = true)}
					>
						{isBn ? '+ প্রথম ঠিকানা যোগ করুন' : '+ Add First Address'}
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
									{addr.label === 'Home' ? (isBn ? 'বাসা' : 'Home') : addr.label === 'Work' ? (isBn ? 'অফিস' : 'Work') : (isBn ? 'অন্যান্য' : 'Other')}
								</span>
							</div>

							{#if addr.is_default}
								<span class="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-800 text-[10px] font-bold flex items-center gap-1">
									<Check class="w-3 h-3 stroke-[3]" />
									<span>{isBn ? 'ডিফল্ট' : 'Default'}</span>
								</span>
							{/if}
						</div>

						<p class="text-xs text-slate-700 dark:text-slate-300 font-medium leading-relaxed pt-1">
							{addr.address_line}
						</p>

						{#if addr.delivery_instructions}
							<p class="text-[11px] text-slate-400 italic">
								{isBn ? 'নোট' : 'Note'}: {addr.delivery_instructions}
							</p>
						{/if}
					</div>

					<div class="pt-2 border-t border-slate-200/60 dark:border-slate-700 flex items-center justify-end">
						<button
							type="button"
							onclick={() => handleDeleteAddress(addr.id)}
							class="text-[11px] font-bold text-rose-500 hover:text-rose-700 flex items-center gap-1 cursor-pointer transition-colors p-1"
							title={isBn ? "ঠিকানা মুছুন" : "Delete address"}
						>
							<Trash2 class="w-3.5 h-3.5" />
							<span>{isBn ? 'ডিলিট' : 'Delete'}</span>
						</button>
					</div>
				</div>
			{/each}
		</div>
	</div>
{/if}
