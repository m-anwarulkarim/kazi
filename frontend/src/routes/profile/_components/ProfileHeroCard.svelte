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
    onSelectTab?: (tab: FoodpandaTab) => void;
  }

  let {
    activeTab = $bindable(),
    avatarInputEl = $bindable(),
    handleAvatarUpload,
    profile,
    uploadingAvatar,
    onSelectTab,
  }: Props = $props();

  const isBn = $derived(i18n.isBangla);

  function triggerTab(tab: FoodpandaTab) {
    activeTab = tab;
    onSelectTab?.(tab);
  }

  // Who this account is, from the signed-in user's real role.
  const roleBadge = $derived.by(() => {
    const bn = isBn;
    if (auth.user?.role === "super_admin" || auth.user?.role === "admin")
      return { label: bn ? "অ্যাডমিন" : "Admin", cls: "bg-violet-50 dark:bg-violet-950/40 border-violet-200 dark:border-violet-800 text-violet-700 dark:text-violet-300" };
    if (auth.isMerchant)
      return { label: bn ? "মার্চেন্ট" : "Merchant", cls: "bg-amber-50 dark:bg-amber-950/40 border-amber-200 dark:border-amber-800 text-amber-700 dark:text-amber-300" };
    if (auth.isRider)
      return { label: bn ? "রাইডার" : "Rider", cls: "bg-sky-50 dark:bg-sky-950/40 border-sky-200 dark:border-sky-800 text-sky-700 dark:text-sky-300" };
    return { label: bn ? "কাস্টমার" : "Customer", cls: "bg-emerald-50 dark:bg-emerald-950/40 border-emerald-200 dark:border-emerald-800 text-emerald-700 dark:text-emerald-300" };
  });

  const formattedId = $derived.by(() => {
    if (!profile?.id) return 'CUST-07';
    if (profile.id.length > 12) {
      return `${profile.id.slice(0, 8)}...${profile.id.slice(-4)}`;
    }
    return profile.id;
  });
</script>

<!-- ======================================================== -->
<!-- KAZI CUSTOMER PROFILE HERO CARD                          -->
<!-- ======================================================== -->
<div class="bg-white dark:bg-slate-900 rounded-3xl p-4 sm:p-6 lg:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm relative overflow-hidden">
	<!-- Ambient Soft Glow -->
	<div class="absolute -right-16 -top-16 w-56 h-56 rounded-full bg-[#00EB79]/10 blur-3xl pointer-events-none"></div>

	<div class="relative z-10 flex flex-col lg:flex-row lg:items-center justify-between gap-5 sm:gap-6">
		<!-- Left: Avatar + Details -->
		<div class="flex items-center gap-3.5 sm:gap-5">
			<input type="file" accept="image/jpeg,image/png,image/webp,image/gif" class="hidden" bind:this={avatarInputEl} onchange={handleAvatarUpload} />
			<button
				type="button"
				onclick={() => avatarInputEl?.click()}
				disabled={uploadingAvatar}
				class="relative w-16 h-16 sm:w-20 sm:h-20 rounded-full border-2 border-[#00EB79] shrink-0 shadow-md group cursor-pointer"
				title={isBn ? "প্রোফাইল ছবি পরিবর্তন করুন" : "Change profile picture"}
			>
				{#if profile?.avatar_url}
					<img src={profile.avatar_url} alt={profile.full_name} class="w-full h-full object-cover rounded-full" />
				{:else}
					<div class="w-full h-full rounded-full bg-gradient-to-tr from-[#00EB79] to-emerald-600 text-white flex items-center justify-center font-black text-2xl sm:text-3xl">
						{profile?.full_name?.charAt(0) || (isBn ? 'ক' : 'K')}
					</div>
				{/if}
				<!-- Hover Overlay on Desktop -->
				<div class="absolute inset-0 rounded-full bg-black/40 hidden sm:flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity">
					{#if uploadingAvatar}
						<RefreshCw class="w-5 h-5 text-white animate-spin" />
					{:else}
						<Camera class="w-5 h-5 text-white" />
					{/if}
				</div>
				<!-- Always-visible Camera badge on Mobile Touch -->
				<div class="absolute -bottom-1 -right-1 w-6 h-6 rounded-full bg-slate-900 dark:bg-slate-800 border-2 border-white dark:border-slate-700 flex items-center justify-center text-[#00EB79] shadow-sm" title={isBn ? "ছবি পরিবর্তন" : "Change picture"}>
					{#if uploadingAvatar}
						<RefreshCw class="w-3 h-3 animate-spin" />
					{:else}
						<Camera class="w-3 h-3" />
					{/if}
				</div>
			</button>

			<div class="min-w-0 flex-1">
				<div class="flex items-center gap-2 flex-wrap">
					<h1 class="text-lg sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight truncate max-w-[200px] sm:max-w-none">
						{profile?.full_name || (isBn ? 'ইউজার' : 'User')}
					</h1>
					<span class="px-2 py-0.5 rounded-full border text-[10px] font-bold {roleBadge.cls}" data-testid="role-badge">{roleBadge.label}</span>
				</div>

				<div class="flex items-center gap-3 text-xs text-slate-500 dark:text-slate-400 mt-1 flex-wrap font-medium">
					<span class="flex items-center gap-1.5">
						<Phone class="w-3.5 h-3.5 text-slate-400 shrink-0" />
						<span class="font-mono">{profile?.phone || '—'}</span>
					</span>
					{#if profile?.email}
						<span class="hidden sm:flex items-center gap-1.5">
							<Mail class="w-3.5 h-3.5 text-slate-400 shrink-0" />
							<span class="truncate max-w-[150px]">{profile?.email}</span>
						</span>
					{/if}
					<span class="text-slate-400 dark:text-slate-500 font-mono text-[10px] sm:text-[11px] bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 rounded">ID: #{formattedId}</span>
				</div>
			</div>
		</div>

		<!-- Right: 3 Quick Balance Pills -->
		<div class="grid grid-cols-3 gap-2 sm:gap-3 bg-slate-50 dark:bg-slate-800/80 p-2 sm:p-3 rounded-2xl border border-slate-200/70 dark:border-slate-700/60 shrink-0">
			<!-- 1. KaziPay Wallet -->
			<button
				type="button"
				onclick={() => triggerTab('wallet')}
				class="text-left px-2 sm:px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-700 hover:border-[#00EB79] transition-all cursor-pointer group active:scale-95"
			>
				<div class="flex items-center gap-1 text-[9px] sm:text-[10px] font-bold text-slate-400 uppercase tracking-wider truncate">
					<Wallet class="w-3 h-3 text-[#00EB79] shrink-0" />
					<span class="truncate">{isBn ? 'ওয়ালেট' : 'Wallet'}</span>
				</div>
				<div class="text-xs sm:text-base font-black text-slate-900 dark:text-white mt-0.5 truncate">
					{walletStore.balanceFormatted}
				</div>
				<span class="text-[9px] sm:text-[10px] font-bold text-[#00EB79] group-hover:underline block mt-0.5">{isBn ? '+ টপ-আপ' : '+ Top-up'}</span>
			</button>

			<!-- 2. Rewards Points -->
			<button
				type="button"
				onclick={() => triggerTab('rewards')}
				class="text-left px-2 sm:px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-700 hover:border-amber-500 transition-all cursor-pointer group active:scale-95"
			>
				<div class="flex items-center gap-1 text-[9px] sm:text-[10px] font-bold text-slate-400 uppercase tracking-wider truncate">
					<Gift class="w-3 h-3 text-amber-500 shrink-0" />
					<span class="truncate">{isBn ? 'পয়েন্টস' : 'Points'}</span>
				</div>
				<div class="text-xs sm:text-base font-black text-slate-900 dark:text-white mt-0.5 truncate">
					{isBn ? '৪৫০ pts' : '450 pts'}
				</div>
				<span class="text-[9px] sm:text-[10px] font-bold text-amber-600 group-hover:underline block mt-0.5">{isBn ? 'রিডিম' : 'Redeem'}</span>
			</button>

			<!-- 3. Active Vouchers -->
			<button
				type="button"
				onclick={() => triggerTab('vouchers')}
				class="text-left px-2 sm:px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-700 hover:border-emerald-500 transition-all cursor-pointer group active:scale-95"
			>
				<div class="flex items-center gap-1 text-[9px] sm:text-[10px] font-bold text-slate-400 uppercase tracking-wider truncate">
					<Tag class="w-3 h-3 text-emerald-500 shrink-0" />
					<span class="truncate">{isBn ? 'ভাউচার' : 'Vouchers'}</span>
				</div>
				<div class="text-xs sm:text-base font-black text-slate-900 dark:text-white mt-0.5 truncate">
					{isBn ? '৩টি সক্রিয়' : '3 Active'}
				</div>
				<span class="text-[9px] sm:text-[10px] font-bold text-emerald-600 group-hover:underline block mt-0.5">{isBn ? 'অফার' : 'Offers'}</span>
			</button>
		</div>
	</div>
</div>
