<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { Button } from "$lib/components/ui/button/index.js";
  import { Check, Edit3, RefreshCw, X } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { country } from "$lib/stores/country.svelte";
  import { getCountryPlaceholders } from "$lib/utils/country-placeholders";
  import AllergenGuardCard from "$lib/components/profile/AllergenGuardCard.svelte";
  import type { FoodpandaTab, UserProfile } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    editEmail: string;
    editFullName: string;
    editPhone: string;
    editNextOfKinName: string;
    editNextOfKinPhone: string;
    handleSaveProfile: (...args: any[]) => any;
    isEditingProfile: boolean;
    profile: UserProfile | null;
    savingProfile: boolean;
  }

  let {
    activeTab,
    editEmail = $bindable(),
    editFullName = $bindable(),
    editPhone = $bindable(),
    editNextOfKinName = $bindable(),
    editNextOfKinPhone = $bindable(),
    handleSaveProfile,
    isEditingProfile = $bindable(),
    profile,
    savingProfile,
  }: Props = $props();

  const isBn = $derived(i18n.isBangla);
</script>

<!-- ================================================ -->
<!-- TAB 2: PROFILE & PERSONAL DETAILS                -->
<!-- ================================================ -->
{#if activeTab === 'profile'}
	<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
		<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800">
			<div>
				<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">
					{t('personal_information_security')}
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{t('keep_your_name_and_contact_details_uptodate')}
				</p>
			</div>
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-slate-200 dark:border-slate-700 text-xs h-8.5 px-3.5 font-bold gap-1.5 text-slate-700 dark:text-slate-300 cursor-pointer"
				onclick={() => (isEditingProfile = !isEditingProfile)}
			>
				{#if isEditingProfile}
					<X class="w-3.5 h-3.5" />
					<span>{t('cancel')}</span>
				{:else}
					<Edit3 class="w-3.5 h-3.5" />
					<span>{t('edit_profile')}</span>
				{/if}
			</Button>
		</div>

		<form onsubmit={(e) => { e.preventDefault(); handleSaveProfile(); }} class="space-y-4">
			<div>
				<label for="prof-fullname" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
					{t('full_name')}
				</label>
				{#if isEditingProfile}
					<input
						id="prof-fullname"
						type="text"
						bind:value={editFullName}
						placeholder={t('your_full_name')}
						class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
					/>
				{:else}
					<div class="px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white font-semibold">
						{profile?.full_name || (t('user'))}
					</div>
				{/if}
			</div>

			<div>
				<label for="prof-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
					{t('phone_number_primary_login_id')}
				</label>
				{#if isEditingProfile}
					<input
						id="prof-phone"
						type="tel"
						bind:value={editPhone}
						placeholder={getCountryPlaceholders(country.code).phone}
						class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm font-mono text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
					/>
				{:else}
					<div class="px-3.5 py-2.5 bg-slate-100 dark:bg-slate-800/80 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-600 dark:text-slate-400 font-mono flex items-center justify-between">
						<span>{profile?.phone || '—'}</span>
						<span class="text-[10px] font-bold text-emerald-700 bg-emerald-50 dark:bg-emerald-950/40 px-2 py-0.5 rounded-full border border-emerald-200 dark:border-emerald-800">
							{t('verified')}
						</span>
					</div>
				{/if}
			</div>

			<div>
				<label for="prof-email" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
					{t('email_address')}
				</label>
				{#if isEditingProfile}
					<input
						id="prof-email"
						type="email"
						bind:value={editEmail}
						placeholder="example@mail.com"
						class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
					/>
				{:else}
					<div class="px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white font-medium">
						{profile?.email || '—'}
					</div>
				{/if}
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100 dark:border-slate-800">
				<div>
					<label for="prof-nok-name" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
						Next of Kin Name (Emergency)
					</label>
					{#if isEditingProfile}
						<input
							id="prof-nok-name"
							type="text"
							bind:value={editNextOfKinName}
							placeholder="Emergency contact name"
							class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
						/>
					{:else}
						<div class="px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white font-medium">
							{profile?.next_of_kin_name || '—'}
						</div>
					{/if}
				</div>
				<div>
					<label for="prof-nok-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
						Next of Kin Phone (Emergency)
					</label>
					{#if isEditingProfile}
						<input
							id="prof-nok-phone"
							type="tel"
							bind:value={editNextOfKinPhone}
							placeholder={getCountryPlaceholders(country.code).phone}
							class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
						/>
					{:else}
						<div class="px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white font-mono">
							{profile?.next_of_kin_phone || '—'}
						</div>
					{/if}
				</div>
			</div>

			{#if isEditingProfile}
				<div class="pt-2">
					<Button
						type="submit"
						disabled={savingProfile}
						class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl h-10 px-5 text-xs font-bold shadow-xs gap-1.5 cursor-pointer"
					>
						{#if savingProfile}
							<RefreshCw class="w-3.5 h-3.5 animate-spin" />
							<span>{t('saving')}</span>
						{:else}
							<Check class="w-3.5 h-3.5" />
							<span>{t('save_changes')}</span>
						{/if}
					</Button>
				</div>
			{/if}
		</form>

		<div class="mt-6 pt-5 border-t border-slate-100 dark:border-slate-800 space-y-3">
			<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">
				{t('ui_security_family_verification_hub')}
			</p>
			<div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
				<a
					href="/account?tab=passkeys"
					class="flex items-center justify-between gap-2 px-3.5 py-2.5 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/50 hover:border-[#00EB79] transition-colors"
				>
					<span class="text-xs font-bold text-slate-800 dark:text-slate-100">
						{t('ui_passkeys_devices')}
					</span>
					<span class="text-[11px] font-extrabold text-[#00c766]">→</span>
				</a>
				<a
					href="/account?tab=family"
					class="flex items-center justify-between gap-2 px-3.5 py-2.5 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/50 hover:border-indigo-400 transition-colors"
				>
					<span class="text-xs font-bold text-slate-800 dark:text-slate-100">
						{t('ui_family_controls_2')}
					</span>
					<span class="text-[11px] font-extrabold text-indigo-500">→</span>
				</a>
				<a
					href="/account?tab=kyc"
					class="flex items-center justify-between gap-2 px-3.5 py-2.5 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/50 hover:border-emerald-400 transition-colors"
				>
					<span class="text-xs font-bold text-slate-800 dark:text-slate-100">
						{t('ui_kyc_identity_vault')}
					</span>
					<span class="text-[11px] font-extrabold text-emerald-500">→</span>
				</a>
			</div>
		</div>
	</div>

	<div class="mt-5">
		<AllergenGuardCard />
	</div>
{/if}
