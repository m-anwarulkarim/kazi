<script lang="ts">
  import { Camera, Check, Gift, Mail, Phone, RefreshCw, Tag, Wallet } from "lucide-svelte";
  import { walletStore } from "$lib/stores/wallet.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { FoodpandaTab, UserProfile } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    avatarInputEl: HTMLInputElement | undefined;
    handleAvatarUpload: (...args: any[]) => any;
    profile: UserProfile | null;
    uploadingAvatar: boolean;
  }

  let {
    activeTab = $bindable(),
    avatarInputEl = $bindable(),
    handleAvatarUpload,
    profile,
    uploadingAvatar,
  }: Props = $props();

  // Who this account is, from the signed-in user's real role.
  const roleBadge = $derived.by(() => {
    const bn = i18n.isBangla;
    if (auth.user?.role === "super_admin" || auth.user?.role === "admin")
      return { label: bn ? "অ্যাডমিন" : "Admin", cls: "bg-violet-50 dark:bg-violet-950/40 border-violet-200 dark:border-violet-800 text-violet-700 dark:text-violet-300" };
    if (auth.isMerchant)
      return { label: bn ? "মার্চেন্ট" : "Merchant", cls: "bg-amber-50 dark:bg-amber-950/40 border-amber-200 dark:border-amber-800 text-amber-700 dark:text-amber-300" };
    if (auth.isRider)
      return { label: bn ? "রাইডার" : "Rider", cls: "bg-sky-50 dark:bg-sky-950/40 border-sky-200 dark:border-sky-800 text-sky-700 dark:text-sky-300" };
    return { label: bn ? "কাস্টমার" : "Customer", cls: "bg-emerald-50 dark:bg-emerald-950/40 border-emerald-200 dark:border-emerald-800 text-emerald-700 dark:text-emerald-300" };
  });
</script>

			<!-- ======================================================== -->
			<!-- FOODPANDA PROFILE HERO CARD                              -->
			<!-- ======================================================== -->
			<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm relative overflow-hidden">
				<!-- Ambient Soft Glow -->
				<div class="absolute -right-16 -top-16 w-56 h-56 rounded-full bg-[#00EB79]/10 blur-3xl pointer-events-none"></div>

				<div class="relative z-10 flex flex-col lg:flex-row lg:items-center justify-between gap-6">
					<!-- Left: Avatar + Details -->
					<div class="flex items-center gap-4 sm:gap-5">
						<input type="file" accept="image/jpeg,image/png,image/webp,image/gif" class="hidden" bind:this={avatarInputEl} onchange={handleAvatarUpload} />
						<button
							type="button"
							onclick={() => avatarInputEl?.click()}
							disabled={uploadingAvatar}
							class="relative w-18 h-18 sm:w-20 sm:h-20 rounded-full overflow-hidden border-2 border-[#00EB79] shrink-0 shadow-md group cursor-pointer"
							title="প্রোফাইল ছবি পরিবর্তন করুন"
						>
							{#if profile?.avatar_url}
								<img src={profile.avatar_url} alt={profile.full_name} class="w-full h-full object-cover" />
							{:else}
								<div class="w-full h-full bg-gradient-to-tr from-[#00EB79] to-rose-400 text-white flex items-center justify-center font-black text-2xl sm:text-3xl">
									{profile?.full_name?.charAt(0) || 'ক'}
								</div>
							{/if}
							<div class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity">
								{#if uploadingAvatar}
									<RefreshCw class="w-5 h-5 text-white animate-spin" />
								{:else}
									<Camera class="w-5 h-5 text-white" />
								{/if}
							</div>
							<span class="absolute -bottom-1 -right-1 w-6 h-6 rounded-full bg-emerald-500 border-2 border-white flex items-center justify-center text-white" title="ভেরিফায়েড">
								<Check class="w-3.5 h-3.5 stroke-[3]" />
							</span>
						</button>

						<div>
							<div class="flex items-center gap-2.5 flex-wrap">
								<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
									{profile?.full_name || 'আনোয়ারুল করিম'}
								</h1>
								<span class="px-2.5 py-0.5 rounded-full border text-[10px] font-bold {roleBadge.cls}" data-testid="role-badge">{roleBadge.label}</span>
							</div>

							<div class="flex items-center gap-4 text-xs text-slate-500 dark:text-slate-400 mt-1.5 flex-wrap font-medium">
								<span class="flex items-center gap-1.5">
									<Phone class="w-3.5 h-3.5 text-slate-400" />
									<span>{profile?.phone || '—'}</span>
								</span>
								{#if profile?.email}
									<span class="flex items-center gap-1.5">
										<Mail class="w-3.5 h-3.5 text-slate-400" />
										<span>{profile?.email}</span>
									</span>
								{/if}
								<span class="text-slate-400 dark:text-slate-500 font-mono text-[11px]">ID: #{profile?.id || 'CUST-07'}</span>
							</div>
						</div>
					</div>

					<!-- Right: 3 Quick Balance Pills (Foodpanda signature) -->
					<div class="grid grid-cols-3 gap-2.5 sm:gap-3 bg-slate-50 dark:bg-slate-800/80 p-2.5 sm:p-3 rounded-2xl border border-slate-200/70 dark:border-slate-700/60 shrink-0">
						<!-- 1. Pandapay / KaziPay Wallet -->
						<button
							type="button"
							onclick={() => (activeTab = 'wallet')}
							class="text-left px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-700 hover:border-[#00EB79] transition-colors cursor-pointer group"
						>
							<div class="flex items-center gap-1 text-[10px] font-bold text-slate-400 uppercase tracking-wider">
								<Wallet class="w-3 h-3 text-[#00EB79]" />
								<span>কাজী ওয়ালেট</span>
							</div>
							<div class="text-sm sm:text-base font-black text-slate-900 dark:text-white mt-0.5">
								{walletStore.balanceFormatted}
							</div>
							<span class="text-[10px] font-bold text-[#00EB79] group-hover:underline block mt-0.5">+ টপ-আপ</span>
						</button>

						<!-- 2. Rewards Points -->
						<button
							type="button"
							onclick={() => (activeTab = 'rewards')}
							class="text-left px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-700 hover:border-amber-500 transition-colors cursor-pointer group"
						>
							<div class="flex items-center gap-1 text-[10px] font-bold text-slate-400 uppercase tracking-wider">
								<Gift class="w-3 h-3 text-amber-500" />
								<span>পয়েন্টস</span>
							</div>
							<div class="text-sm sm:text-base font-black text-slate-900 dark:text-white mt-0.5">
								৪৫০ pts
							</div>
							<span class="text-[10px] font-bold text-amber-600 group-hover:underline block mt-0.5">রিডিম করুন</span>
						</button>

						<!-- 3. Active Vouchers -->
						<button
							type="button"
							onclick={() => (activeTab = 'vouchers')}
							class="text-left px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-700 hover:border-emerald-500 transition-colors cursor-pointer group"
						>
							<div class="flex items-center gap-1 text-[10px] font-bold text-slate-400 uppercase tracking-wider">
								<Tag class="w-3 h-3 text-emerald-500" />
								<span>ভাউচার</span>
							</div>
							<div class="text-sm sm:text-base font-black text-slate-900 dark:text-white mt-0.5">
								৩টি সক্রিয়
							</div>
							<span class="text-[10px] font-bold text-emerald-600 group-hover:underline block mt-0.5">অফার দেখুন</span>
						</button>
					</div>
				</div>
			</div>
