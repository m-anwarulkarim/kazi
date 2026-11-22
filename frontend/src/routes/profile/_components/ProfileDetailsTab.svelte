<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import { Check, Edit3, RefreshCw, X } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { FoodpandaTab, UserProfile } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    editEmail: string;
    editFullName: string;
    handleSaveProfile: (...args: any[]) => any;
    isEditingProfile: boolean;
    profile: UserProfile | null;
    savingProfile: boolean;
  }

  let {
    activeTab,
    editEmail = $bindable(),
    editFullName = $bindable(),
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
					{isBn ? 'ব্যক্তিগত তথ্য ও নিরাপত্তা' : 'Personal Information & Security'}
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{isBn ? 'আপনার নাম ও যোগাযোগ বিবরণী সবসময় হালনাগাদ রাখুন।' : 'Keep your name and contact details up-to-date.'}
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
					<span>{isBn ? 'বাতিল' : 'Cancel'}</span>
				{:else}
					<Edit3 class="w-3.5 h-3.5" />
					<span>{isBn ? 'এডিট করুন' : 'Edit Profile'}</span>
				{/if}
			</Button>
		</div>

		<form onsubmit={(e) => { e.preventDefault(); handleSaveProfile(); }} class="space-y-4">
			<div>
				<label for="prof-fullname" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
					{isBn ? 'পুরো নাম' : 'Full Name'}
				</label>
				{#if isEditingProfile}
					<input
						id="prof-fullname"
						type="text"
						bind:value={editFullName}
						placeholder={isBn ? "আপনার পুরো নাম" : "Your full name"}
						class="w-full px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
					/>
				{:else}
					<div class="px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white font-semibold">
						{profile?.full_name || (isBn ? 'ইউজার' : 'User')}
					</div>
				{/if}
			</div>

			<div>
				<label for="prof-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
					{isBn ? 'ফোন নম্বর (প্রাইমারি লগইন আইডি)' : 'Phone Number (Primary Login ID)'}
				</label>
				<div class="px-3.5 py-2.5 bg-slate-100 dark:bg-slate-800/80 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-600 dark:text-slate-400 font-mono flex items-center justify-between">
					<span>{profile?.phone || '—'}</span>
					<span class="text-[10px] font-bold text-emerald-700 bg-emerald-50 dark:bg-emerald-950/40 px-2 py-0.5 rounded-full border border-emerald-200 dark:border-emerald-800">
						{isBn ? 'ভেরিফায়েড' : 'Verified'}
					</span>
				</div>
			</div>

			<div>
				<label for="prof-email" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
					{isBn ? 'ইমেইল ঠিকানা' : 'Email Address'}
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

			{#if isEditingProfile}
				<div class="pt-2">
					<Button
						type="submit"
						disabled={savingProfile}
						class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl h-10 px-5 text-xs font-bold shadow-xs gap-1.5 cursor-pointer"
					>
						{#if savingProfile}
							<RefreshCw class="w-3.5 h-3.5 animate-spin" />
							<span>{isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...'}</span>
						{:else}
							<Check class="w-3.5 h-3.5" />
							<span>{isBn ? 'পরিবর্তন সংরক্ষণ করুন' : 'Save Changes'}</span>
						{/if}
					</Button>
				</div>
			{/if}
		</form>
	</div>
{/if}
