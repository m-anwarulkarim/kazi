<script lang="ts">
	import type { AlertStatus } from '../types';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ShieldCheck, ShieldBan, CheckCircle2, XCircle, Eye, RotateCcw, Clock, User, Phone, ShoppingBag, Globe, Loader2 } from 'lucide-svelte';
	import { STATUS_META } from '../constants';
	import { formatDetailBadges, formatFullDateTime, formatRelativeTime, getAlertIP, getAlertTypeMeta, getRiskPillClass } from '../helpers';

	let { isBn, alerts, loading, updatingAlertId, blockingIPForAlert, blockedIPs, filteredAlerts, hasActiveFilters, updateAlertStatus, blockAlertIP, resetFilters } = $props();
</script>

<div class="space-y-3">
	<div class="flex items-center justify-between px-1">
		<h2 class="text-sm font-black text-slate-800 dark:text-slate-200">
			{isBn ? 'ফ্রড অ্যালার্ট কিউ' : 'Fraud Alert Queue'}
			<span class="text-xs font-semibold text-slate-400 dark:text-slate-500 ml-1">
				({filteredAlerts.length} {isBn ? 'টি দেখানো হচ্ছে' : 'shown'})
			</span>
		</h2>
		{#if hasActiveFilters}
			<button
				type="button"
				onclick={resetFilters}
				class="text-xs font-semibold text-rose-600 dark:text-rose-400 hover:underline cursor-pointer"
			>
				{isBn ? 'সব ফিল্টার মুছুন' : 'Clear all filters'}
			</button>
		{/if}
	</div>

	{#if loading}
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900">
			<CardContent class="py-16 flex flex-col items-center justify-center text-slate-500 dark:text-slate-400 gap-3">
				<Loader2 class="w-7 h-7 animate-spin text-rose-500" />
				<p class="text-xs font-semibold">{isBn ? "ফ্রড অ্যালার্ট তালিকা লোড হচ্ছে..." : "Loading fraud alerts..."}</p>
			</CardContent>
		</Card>
	{:else if filteredAlerts.length === 0}
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900">
			<CardContent class="py-16 flex flex-col items-center justify-center text-center gap-3">
				<div
					class="w-12 h-12 rounded-2xl bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200/70 dark:border-emerald-800/70 flex items-center justify-center text-emerald-600 dark:text-emerald-400"
				>
					<ShieldCheck class="w-6 h-6" />
				</div>
				<div>
					<p class="text-sm font-bold text-slate-800 dark:text-slate-100">
						{hasActiveFilters
							? (isBn ? 'আপনার সার্চ বা ফিল্টারের সাথে কোনো অ্যালার্ট মেলেনি' : 'No alerts matched your search or filters')
							: (isBn ? 'কোনো ফ্রড অ্যালার্ট পাওয়া যায়নি' : 'No fraud alerts found')}
					</p>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
						{hasActiveFilters
							? (isBn ? 'অন্য স্ট্যাটাস নির্বাচন করুন অথবা ফিল্টার রিসেট করুন।' : 'Try selecting another status or reset filters.')
							: (isBn ? 'বর্তমানে আপনার সিস্টেমে কোনো সন্দেহজনক অ্যালার্ট নেই।' : 'No suspicious alerts currently detected.')}
					</p>
				</div>
				{#if hasActiveFilters}
					<Button
						type="button"
						variant="outline"
						size="sm"
						onclick={resetFilters}
						class="rounded-xl text-xs border-slate-200 dark:border-slate-700 cursor-pointer"
					>
						ফিল্টার রিসেট করুন
					</Button>
				{/if}
			</CardContent>
		</Card>
	{:else}
		{#each filteredAlerts as al (al.id)}
			{@const typeMeta = getAlertTypeMeta(al.alert_type)}
			{@const statusMeta = STATUS_META[al.status as AlertStatus] ?? STATUS_META.open}
			{@const alertIP = getAlertIP(al)}
			{@const detailBadges = formatDetailBadges(al)}
			{@const isBusy = updatingAlertId === al.id}
			{@const isBlocking = blockingIPForAlert === al.id}
			{@const isIPBlocked = alertIP ? Boolean(blockedIPs[alertIP]) : false}

			<Card
				class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 hover:border-slate-300 dark:hover:border-slate-700 transition-colors shadow-2xs"
			>
				<CardContent class="p-4 sm:p-5 space-y-3.5">
					<!-- Top Row: Badges + Time + Actions -->
					<div class="flex flex-col lg:flex-row lg:items-start justify-between gap-3">
						<div class="space-y-2.5 flex-1 min-w-0">
							<!-- Badges Line -->
							<div class="flex items-center gap-2 flex-wrap">
								<span
									class="inline-flex items-center px-2.5 py-0.5 rounded-lg border text-xs font-black font-mono {getRiskPillClass(
										al.risk_score
									)}"
								>
									{isBn ? 'রিস্ক' : 'Risk'} {al.risk_score}/100
								</span>

								<span
									class="inline-flex items-center px-2.5 py-0.5 rounded-lg border text-xs font-bold {typeMeta.color}"
								>
									{typeMeta.label}
								</span>

								<span
									class="inline-flex items-center px-2.5 py-0.5 rounded-lg border text-[11px] font-bold {statusMeta.badge}"
								>
									{isBn ? statusMeta.labelBn : statusMeta.labelEn}
								</span>

								<span
									class="inline-flex items-center gap-1 text-[11px] font-medium text-slate-400 dark:text-slate-500 ml-0.5"
									title={formatFullDateTime(al.created_at)}
								>
									<Clock class="w-3 h-3" />
									{formatRelativeTime(al.created_at)}
								</span>
							</div>

							<!-- Structured Human-Readable Details Badges -->
							{#if detailBadges.length > 0}
								<div class="flex flex-wrap gap-1.5">
									{#each detailBadges as item (item.key)}
										<span
											class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-[11px] border {item.highlight
												? 'bg-rose-50/70 dark:bg-rose-950/40 border-rose-200/80 dark:border-rose-800/70 text-rose-800 dark:text-rose-200'
												: 'bg-slate-50 dark:bg-slate-800/70 border-slate-200/80 dark:border-slate-700/80 text-slate-700 dark:text-slate-200'}"
										>
											{#if item.highlight}
												<Globe class="w-3 h-3 text-rose-500 shrink-0" />
											{/if}
											<span class="font-semibold text-slate-500 dark:text-slate-400">
												{item.label}:
											</span>
											<span class="{item.mono ? 'font-mono font-bold' : 'font-bold'} break-all">
												{item.value}
											</span>
										</span>
									{/each}
								</div>
							{:else}
								<p class="text-xs text-slate-400 dark:text-slate-500 italic">
									{isBn ? 'অতিরিক্ত বিবরণ সংযুক্ত নেই' : 'No additional details attached'}
								</p>
							{/if}

							<!-- Linked Customer, Order & Resolver Row -->
							{#if al.user_name || al.user_phone || al.order_id || al.order_number || al.resolved_by_name}
								<div
									class="flex items-center gap-x-4 gap-y-1.5 flex-wrap text-xs text-slate-600 dark:text-slate-400 pt-0.5"
								>
									{#if al.user_name}
										<span class="inline-flex items-center gap-1.5 font-medium">
											<User class="w-3.5 h-3.5 text-slate-400" />
											<span class="text-slate-800 dark:text-slate-200 font-semibold">
												{al.user_name}
											</span>
										</span>
									{/if}

									{#if al.user_phone}
										<span class="inline-flex items-center gap-1 font-mono text-[11px]">
											<Phone class="w-3 h-3 text-slate-400" />
											{al.user_phone}
										</span>
									{/if}

									{#if al.order_id}
										<a
											href="/admin/orders/{al.order_id}"
											class="inline-flex items-center gap-1 text-indigo-600 dark:text-indigo-400 hover:underline font-mono font-bold text-xs"
										>
											<ShoppingBag class="w-3.5 h-3.5" />
											<span>#{al.order_number || al.order_id.slice(0, 8)}</span>
										</a>
									{:else if al.order_number}
										<span class="inline-flex items-center gap-1 font-mono font-bold text-slate-700 dark:text-slate-300">
											<ShoppingBag class="w-3.5 h-3.5 text-slate-400" />
											<span>#{al.order_number}</span>
										</span>
									{/if}

									{#if al.resolved_by_name}
										<span class="inline-flex items-center gap-1 text-[11px] text-emerald-700 dark:text-emerald-400">
											<ShieldCheck class="w-3.5 h-3.5" />
											<span>{isBn ? 'পর্যালোচনা' : 'Reviewed by'}: {al.resolved_by_name}</span>
										</span>
									{/if}
								</div>
							{/if}
						</div>

						<!-- Action Buttons -->
						<div class="flex items-center gap-2 flex-wrap lg:justify-end shrink-0">
							{#if alertIP}
								<Button
									type="button"
									size="sm"
									variant="outline"
									disabled={isBlocking || isIPBlocked}
									onclick={() => blockAlertIP(al, alertIP)}
									title={isBn ? "এই IP স্থায়ীভাবে WAF ব্লকলিস্টে যুক্ত করুন" : "Add this IP permanently to WAF blocklist"}
									class="h-8 rounded-xl text-xs font-bold cursor-pointer {isIPBlocked
										? 'border-emerald-300 dark:border-emerald-800 bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300'
										: 'border-rose-300 dark:border-rose-800/80 bg-rose-50/70 dark:bg-rose-950/40 text-rose-700 dark:text-rose-300 hover:bg-rose-100 dark:hover:bg-rose-950'}"
								>
									{#if isBlocking}
										<Loader2 class="w-3.5 h-3.5 mr-1 animate-spin" />
										<span>{isBn ? 'ব্লক হচ্ছে...' : 'Blocking...'}</span>
									{:else if isIPBlocked}
										<ShieldCheck class="w-3.5 h-3.5 mr-1" />
										<span>{isBn ? 'ব্লকড' : 'Blocked'} ({alertIP})</span>
									{:else}
										<ShieldBan class="w-3.5 h-3.5 mr-1" />
										<span>{isBn ? 'IP ব্লক করুন' : 'Block IP'} ({alertIP})</span>
									{/if}
								</Button>
							{/if}

							{#if al.status === 'open'}
								<Button
									type="button"
									size="sm"
									variant="outline"
									disabled={isBusy}
									onclick={() => updateAlertStatus(al.id, 'investigating')}
									class="h-8 rounded-xl text-xs font-bold border-amber-300 dark:border-amber-800 text-amber-700 dark:text-amber-300 hover:bg-amber-50 dark:hover:bg-amber-950/50 cursor-pointer"
								>
									<Eye class="w-3.5 h-3.5 mr-1" />
									<span>{isBn ? 'তদন্ত শুরু' : 'Investigate'}</span>
								</Button>
							{/if}

							{#if al.status === 'open' || al.status === 'investigating'}
								<Button
									type="button"
									size="sm"
									variant="outline"
									disabled={isBusy}
									onclick={() => updateAlertStatus(al.id, 'resolved')}
									class="h-8 rounded-xl text-xs font-bold border-emerald-300 dark:border-emerald-800 text-emerald-700 dark:text-emerald-300 hover:bg-emerald-50 dark:hover:bg-emerald-950/50 cursor-pointer"
								>
									<CheckCircle2 class="w-3.5 h-3.5 mr-1" />
									<span>{isBn ? 'সমাধান' : 'Resolve'}</span>
								</Button>

								<Button
									type="button"
									size="sm"
									variant="outline"
									disabled={isBusy}
									onclick={() => updateAlertStatus(al.id, 'dismissed')}
									class="h-8 rounded-xl text-xs font-bold border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
								>
									<XCircle class="w-3.5 h-3.5 mr-1" />
									<span>{isBn ? 'বাতিল' : 'Dismiss'}</span>
								</Button>
							{/if}

							{#if al.status === 'resolved' || al.status === 'dismissed'}
								<Button
									type="button"
									size="sm"
									variant="outline"
									disabled={isBusy}
									onclick={() => updateAlertStatus(al.id, 'open')}
									class="h-8 rounded-xl text-xs font-bold border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
								>
									<RotateCcw class="w-3.5 h-3.5 mr-1" />
									<span>{isBn ? 'পুনরায় খুলুন' : 'Reopen'}</span>
								</Button>
							{/if}
						</div>
					</div>
				</CardContent>
			</Card>
		{/each}
	{/if}
</div>
