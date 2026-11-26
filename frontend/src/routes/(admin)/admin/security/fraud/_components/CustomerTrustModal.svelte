<script lang="ts">
	import type { UserFraudProfile } from '../types';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { bdt } from '$lib/utils/finance-ui';
	import {
		User,
		Phone,
		Calendar,
		ShoppingBag,
		CheckCircle2,
		XCircle,
		AlertTriangle,
		ShieldCheck,
		UserX,
		Loader2,
		X
	} from 'lucide-svelte';

	let {
		isBn,
		show,
		loading,
		profile,
		userName,
		userPhone,
		closeModal,
		onSuspendUser
	}: {
		isBn: boolean;
		show: boolean;
		loading: boolean;
		profile: UserFraudProfile | null;
		userName?: string | null;
		userPhone?: string | null;
		closeModal: () => void;
		onSuspendUser: () => void;
	} = $props();

	function fmtDate(d?: string) {
		return d ? new Date(d).toLocaleDateString(isBn ? 'bn-BD' : 'en-GB', { year: 'numeric', month: 'short', day: 'numeric' }) : '—';
	}
</script>

{#if show}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-sm animate-in fade-in duration-200"
		onclick={(e) => {
			if (e.target === e.currentTarget) closeModal();
		}}
		role="dialog"
		aria-modal="true"
	>
		<div class="bg-white dark:bg-slate-900 rounded-3xl max-w-md w-full border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden animate-in zoom-in-95 duration-150">
			<!-- Header -->
			<div class="p-5 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-2xl bg-indigo-50 dark:bg-indigo-950/60 border border-indigo-200 dark:border-indigo-800 text-indigo-600 flex items-center justify-center">
						<User class="w-5 h-5" />
					</div>
					<div>
						<h3 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
							<span>{userName || (isBn ? 'গ্রাহকের প্রোফাইল' : 'Customer Profile')}</span>
							{#if profile}
								{#if profile.user_status === 'active'}
									<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">
										Active
									</Badge>
								{:else}
									<Badge class="bg-rose-50 text-rose-700 border-rose-200 text-[10px] font-bold">
										{profile.user_status.toUpperCase()}
									</Badge>
								{/if}
							{/if}
						</h3>
						<p class="text-xs text-slate-500 font-mono mt-0.5 flex items-center gap-1">
							<Phone class="w-3 h-3" />
							<span>{userPhone || '—'}</span>
						</p>
					</div>
				</div>

				<button
					type="button"
					onclick={closeModal}
					class="w-8 h-8 rounded-full hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-center text-slate-400 hover:text-slate-600 transition-colors"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Body -->
			<div class="p-5 space-y-4">
				{#if loading}
					<div class="py-12 flex flex-col items-center justify-center text-slate-400 gap-2">
						<Loader2 class="w-7 h-7 animate-spin text-indigo-600" />
						<span class="text-xs font-semibold">{isBn ? 'গ্রাহকের রেকর্ড লোড হচ্ছে...' : 'Fetching customer trust profile...'}</span>
					</div>
				{:else if profile}
					<!-- 4 Metrics Grid -->
					<div class="grid grid-cols-2 gap-2.5">
						<!-- Total Orders -->
						<div class="p-3 rounded-xl bg-slate-50 dark:bg-slate-800/50 border border-slate-200 dark:border-slate-700">
							<span class="text-[11px] font-semibold text-slate-500">{isBn ? 'মোট অর্ডার' : 'Total Orders'}</span>
							<div class="text-lg font-black text-slate-900 dark:text-white mt-1">
								{profile.total_orders}
							</div>
						</div>

						<!-- Completed -->
						<div class="p-3 rounded-xl bg-emerald-50/60 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800">
							<span class="text-[11px] font-semibold text-emerald-700 dark:text-emerald-400">{isBn ? 'সফল ডেলিভারি' : 'Completed'}</span>
							<div class="text-lg font-black text-emerald-700 dark:text-emerald-400 mt-1">
								{profile.completed_orders}
							</div>
						</div>

						<!-- Cancelled & Rate -->
						<div class="p-3 rounded-xl {profile.cancellation_pct > 25 ? 'bg-rose-50/60 dark:bg-rose-950/30 border-rose-200 dark:border-rose-800' : 'bg-slate-50 dark:bg-slate-800/50 border-slate-200 dark:border-slate-700'}">
							<span class="text-[11px] font-semibold {profile.cancellation_pct > 25 ? 'text-rose-700 dark:text-rose-400' : 'text-slate-500'}">
								{isBn ? 'বাতিল হার (Cancel %)' : 'Cancel Rate'}
							</span>
							<div class="text-lg font-black {profile.cancellation_pct > 25 ? 'text-rose-600 dark:text-rose-400' : 'text-slate-900 dark:text-white'} mt-1">
								{profile.cancellation_pct.toFixed(1)}%
								<span class="text-xs font-normal text-slate-400">({profile.cancelled_orders})</span>
							</div>
						</div>

						<!-- Total Spent -->
						<div class="p-3 rounded-xl bg-slate-50 dark:bg-slate-800/50 border border-slate-200 dark:border-slate-700">
							<span class="text-[11px] font-semibold text-slate-500">{isBn ? 'মোট খরচ (BDT)' : 'Lifetime Spent'}</span>
							<div class="text-sm font-black text-slate-900 dark:text-white mt-1 truncate">
								{bdt(Math.round(profile.total_spent_bdt * 100))}
							</div>
						</div>
					</div>

					<!-- Trust Summary Assessment -->
					<div class="p-3 rounded-xl border text-xs {profile.cancellation_pct > 40 || profile.fraud_alerts >= 2 ? 'bg-rose-50 dark:bg-rose-950/30 border-rose-200 text-rose-800 dark:text-rose-300' : 'bg-slate-50 dark:bg-slate-800/40 border-slate-200 text-slate-700 dark:text-slate-300'}">
						<div class="flex items-center gap-1.5 font-bold mb-1">
							{#if profile.cancellation_pct > 40 || profile.fraud_alerts >= 2}
								<AlertTriangle class="w-4 h-4 text-rose-600" />
								<span>{isBn ? 'উচ্চ ঝুঁকিপূর্ণ গ্রাহক আচরণ' : 'High Risk Trust Warning'}</span>
							{:else}
								<ShieldCheck class="w-4 h-4 text-emerald-600" />
								<span>{isBn ? 'স্বাভাবিক বিশ্বস্ত গ্রাহক' : 'Standard Trust History'}</span>
							{/if}
						</div>
						<p class="text-[11px] leading-relaxed text-slate-500 dark:text-slate-400">
							{isBn
								? `এই গ্রাহকের বিরুদ্ধে পূর্বে ${profile.fraud_alerts}টি ফ্রড অ্যালার্ট রেকর্ড হয়েছে। মেম্বারশিপ তারিখ: ${fmtDate(profile.member_since)}`
								: `Recorded ${profile.fraud_alerts} previous fraud alert(s). Member since ${fmtDate(profile.member_since)}.`}
						</p>
					</div>
				{:else}
					<p class="text-xs text-slate-500 text-center py-6">
						{isBn ? 'প্রোফাইল তথ্য পাওয়া যায়নি।' : 'Profile details not found.'}
					</p>
				{/if}
			</div>

			<!-- Footer -->
			<div class="p-4 bg-slate-50 dark:bg-slate-800/40 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2">
				{#if profile && profile.user_status === 'active'}
					<Button
						variant="outline"
						size="sm"
						onclick={() => {
							closeModal();
							onSuspendUser();
						}}
						class="text-xs font-bold text-rose-600 border-rose-300 hover:bg-rose-50 dark:hover:bg-rose-950/50"
					>
						<UserX class="w-3.5 h-3.5 mr-1" />
						{isBn ? 'গ্রাহক সাসপেন্ড করুন' : 'Suspend Customer'}
					</Button>
				{:else}
					<div></div>
				{/if}

				<Button size="sm" variant="outline" onclick={closeModal} class="text-xs font-semibold">
					{isBn ? 'বন্ধ করুন' : 'Close'}
				</Button>
			</div>
		</div>
	</div>
{/if}
