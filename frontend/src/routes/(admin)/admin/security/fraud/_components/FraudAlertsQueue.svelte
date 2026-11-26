<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import type { AlertStatus, FraudAlert } from '../types';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import {
		ShieldCheck,
		ShieldBan,
		CheckCircle2,
		XCircle,
		Eye,
		RotateCcw,
		Clock,
		User,
		Phone,
		ShoppingBag,
		Globe,
		Loader2,
		UserX,
		Sparkles,
		CheckSquare,
		Square,
		Ban
	} from 'lucide-svelte';
	import { STATUS_META } from '../constants';
	import {
		formatDetailBadges,
		formatFullDateTime,
		formatRelativeTime,
		getAlertIP,
		getAlertTypeMeta,
		getRiskPillClass
	} from '../helpers';

	let {
		isBn,
		alerts,
		loading,
		updatingAlertId,
		blockingIPForAlert,
		cancellingOrderId,
		suspendingUserId,
		blockedIPs,
		filteredAlerts,
		hasActiveFilters,
		selectedAlertIds = $bindable<Set<string>>(new Set()),
		updateAlertStatus,
		blockAlertIP,
		openTrustModal,
		openSuspendModal,
		openCancelOrderModal,
		bulkUpdateStatus,
		resetFilters
	}: {
		isBn: boolean;
		alerts: FraudAlert[];
		loading: boolean;
		updatingAlertId: string | null;
		blockingIPForAlert: string | null;
		cancellingOrderId: string | null;
		suspendingUserId: string | null;
		blockedIPs: Record<string, boolean>;
		filteredAlerts: FraudAlert[];
		hasActiveFilters: boolean;
		selectedAlertIds: Set<string>;
		updateAlertStatus: (id: string, status: AlertStatus) => Promise<void>;
		blockAlertIP: (al: FraudAlert, ip: string) => Promise<void>;
		openTrustModal: (userId: string, userName?: string | null, userPhone?: string | null) => void;
		openSuspendModal: (userId: string, userName?: string | null, userPhone?: string | null) => void;
		openCancelOrderModal: (orderId: string, orderNumber?: string | null) => void;
		bulkUpdateStatus: (status: AlertStatus) => Promise<void>;
		resetFilters: () => void;
	} = $props();

	function toggleSelect(id: string) {
		const next = new Set(selectedAlertIds);
		if (next.has(id)) {
			next.delete(id);
		} else {
			next.add(id);
		}
		selectedAlertIds = next;
	}

	function toggleSelectAll() {
		if (selectedAlertIds.size === filteredAlerts.length && filteredAlerts.length > 0) {
			selectedAlertIds = new Set();
		} else {
			selectedAlertIds = new Set(filteredAlerts.map((a) => a.id));
		}
	}
</script>

<div class="space-y-3">
	<!-- Queue Top Controls -->
	<div class="flex items-center justify-between px-1 flex-wrap gap-2">
		<div class="flex items-center gap-3">
			<h2 class="text-sm font-black text-slate-800 dark:text-slate-200">
				{t('fraud_alert_queue')}
				<span class="text-xs font-semibold text-slate-400 dark:text-slate-500 ml-1">
					({filteredAlerts.length} {t('shown')})
				</span>
			</h2>

			{#if filteredAlerts.length > 0}
				<button
					type="button"
					onclick={toggleSelectAll}
					class="text-xs font-semibold text-slate-500 hover:text-slate-800 dark:hover:text-slate-200 inline-flex items-center gap-1 cursor-pointer"
				>
					{#if selectedAlertIds.size > 0 && selectedAlertIds.size === filteredAlerts.length}
						<CheckSquare class="w-3.5 h-3.5 text-rose-600" />
						<span>{isBn ? 'সবগুলো বাতিল করুন' : 'Deselect All'}</span>
					{:else}
						<Square class="w-3.5 h-3.5" />
						<span>{isBn ? 'সব নির্বাচন করুন' : 'Select All'}</span>
					{/if}
				</button>
			{/if}
		</div>

		{#if hasActiveFilters}
			<button
				type="button"
				onclick={resetFilters}
				class="text-xs font-semibold text-rose-600 dark:text-rose-400 hover:underline cursor-pointer"
			>
				{t('clear_all_filters')}
			</button>
		{/if}
	</div>

	<!-- Floating/Sticky Bulk Actions Bar -->
	{#if selectedAlertIds.size > 0}
		<div class="sticky top-20 z-20 p-3 bg-slate-900 text-white rounded-2xl border border-slate-700 shadow-xl flex items-center justify-between gap-3 animate-in fade-in slide-in-from-top-2 duration-150">
			<div class="flex items-center gap-2">
				<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse"></span>
				<span class="text-xs font-bold">
					{selectedAlertIds.size} {isBn ? 'টি অ্যালার্ট নির্বাচিত' : 'alerts selected'}
				</span>
			</div>

			<div class="flex items-center gap-1.5 flex-wrap">
				<Button
					size="xs"
					variant="outline"
					onclick={() => bulkUpdateStatus('resolved')}
					class="h-7 text-xs font-bold text-emerald-400 border-emerald-600 bg-emerald-950/60 hover:bg-emerald-900"
				>
					<CheckCircle2 class="w-3 h-3 mr-1" />
					{isBn ? 'একসাথে সমাধান' : 'Bulk Resolve'}
				</Button>

				<Button
					size="xs"
					variant="outline"
					onclick={() => bulkUpdateStatus('investigating')}
					class="h-7 text-xs font-bold text-amber-400 border-amber-600 bg-amber-950/60 hover:bg-amber-900"
				>
					<Eye class="w-3 h-3 mr-1" />
					{isBn ? 'তদন্তাধীন' : 'Bulk Investigate'}
				</Button>

				<Button
					size="xs"
					variant="outline"
					onclick={() => bulkUpdateStatus('dismissed')}
					class="h-7 text-xs font-bold text-slate-300 border-slate-600 hover:bg-slate-800"
				>
					<XCircle class="w-3 h-3 mr-1" />
					{isBn ? 'খারিজ' : 'Bulk Dismiss'}
				</Button>

				<Button
					size="xs"
					variant="ghost"
					onclick={() => (selectedAlertIds = new Set())}
					class="h-7 text-xs text-slate-400 hover:text-white"
				>
					{isBn ? 'বাতিল' : 'Clear'}
				</Button>
			</div>
		</div>
	{/if}

	{#if loading}
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900">
			<CardContent class="py-16 flex flex-col items-center justify-center text-slate-500 dark:text-slate-400 gap-3">
				<Loader2 class="w-7 h-7 animate-spin text-rose-500" />
				<p class="text-xs font-semibold">{t('loading_fraud_alerts')}</p>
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
							? t('no_alerts_matched_your_search_or_filters')
							: t('no_fraud_alerts_found')}
					</p>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
						{hasActiveFilters
							? t('try_selecting_another_status_or_reset_filters')
							: t('no_suspicious_alerts_currently_detected')}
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
						{isBn ? 'ফিল্টার রিসেট করুন' : 'Reset Filters'}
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
			{@const isCancelling = cancellingOrderId === al.order_id}
			{@const isSuspending = suspendingUserId === al.user_id}
			{@const isIPBlocked = alertIP ? Boolean(blockedIPs[alertIP]) : false}
			{@const isSelected = selectedAlertIds.has(al.id)}

			<Card
				class="rounded-2xl border transition-all shadow-2xs {isSelected ? 'border-rose-400 dark:border-rose-700 bg-rose-50/20 dark:bg-rose-950/10 ring-1 ring-rose-400/30' : 'border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 hover:border-slate-300 dark:hover:border-slate-700'}"
			>
				<CardContent class="p-4 sm:p-5 space-y-3.5">
					<!-- Top Row: Checkbox + Badges + Time + Actions -->
					<div class="flex flex-col lg:flex-row lg:items-start justify-between gap-3">
						<div class="space-y-2.5 flex-1 min-w-0">
							<!-- Badges Line -->
							<div class="flex items-center gap-2 flex-wrap">
								<!-- Bulk Checkbox -->
								<button
									type="button"
									onclick={() => toggleSelect(al.id)}
									class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-0.5 rounded cursor-pointer"
									title={isBn ? 'নির্বাচন করুন' : 'Select alert'}
								>
									{#if isSelected}
										<CheckSquare class="w-4 h-4 text-rose-600" />
									{:else}
										<Square class="w-4 h-4" />
									{/if}
								</button>

								<!-- Risk Score Badge -->
								<span
									class="inline-flex items-center px-2.5 py-0.5 rounded-lg border text-xs font-black font-mono {getRiskPillClass(
										al.risk_score
									)}"
								>
									{t('risk')} {al.risk_score}/100
								</span>

								<!-- Alert Type Badge -->
								<span
									class="inline-flex items-center px-2.5 py-0.5 rounded-lg border text-xs font-bold {typeMeta.color}"
								>
									{typeMeta.label}
								</span>

								<!-- Status Badge -->
								<span
									class="inline-flex items-center px-2.5 py-0.5 rounded-lg border text-[11px] font-bold {statusMeta.badge}"
								>
									{isBn ? statusMeta.labelBn : statusMeta.labelEn}
								</span>

								<!-- Time -->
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
									{t('no_additional_details_attached')}
								</p>
							{/if}

							<!-- Linked Customer, Order & Enforcement Badges Row -->
							<div class="flex items-center gap-x-3 gap-y-2 flex-wrap text-xs pt-1 border-t border-slate-100 dark:border-slate-800/60">
								<!-- Customer Info & Trust Profile Button -->
								{#if al.user_id || al.user_name || al.user_phone}
									<div class="flex items-center gap-1.5 flex-wrap">
										<span class="inline-flex items-center gap-1 font-semibold text-slate-800 dark:text-slate-200">
											<User class="w-3.5 h-3.5 text-slate-400" />
											<span>{al.user_name || (isBn ? 'গ্রাহক' : 'Customer')}</span>
										</span>

										{#if al.user_phone}
											<span class="font-mono text-[11px] text-slate-500">
												({al.user_phone})
											</span>
										{/if}

										{#if al.user_id}
											<!-- Trust Profile Quick Preview Pill -->
											<button
												type="button"
												onclick={() => openTrustModal(al.user_id!, al.user_name, al.user_phone)}
												class="inline-flex items-center gap-1 text-[11px] font-bold text-indigo-600 dark:text-indigo-400 hover:text-indigo-700 bg-indigo-50 dark:bg-indigo-950/50 border border-indigo-200 dark:border-indigo-800/60 px-2 py-0.5 rounded-md hover:shadow-2xs transition-all cursor-pointer"
												title={isBn ? 'গ্রাহকের অতীত অর্ডার ও বাতিল হিস্ট্রি দেখুন' : 'View customer trust history'}
											>
												<Sparkles class="w-3 h-3" />
												<span>{isBn ? 'ট্রাস্ট হিস্ট্রি' : 'Trust Score'}</span>
											</button>

											<!-- Direct Suspend User Pill -->
											<button
												type="button"
												disabled={isSuspending}
												onclick={() => openSuspendModal(al.user_id!, al.user_name, al.user_phone)}
												class="inline-flex items-center gap-1 text-[11px] font-bold text-rose-600 dark:text-rose-400 hover:text-rose-700 bg-rose-50 dark:bg-rose-950/50 border border-rose-200 dark:border-rose-800/60 px-2 py-0.5 rounded-md hover:shadow-2xs transition-all cursor-pointer"
												title={isBn ? 'এই গ্রাহকের একাউন্ট সরাসরি স্থগিত করুন' : 'Suspend this customer account'}
											>
												{#if isSuspending}
													<Loader2 class="w-3 h-3 animate-spin" />
												{:else}
													<UserX class="w-3 h-3" />
												{/if}
												<span>{isBn ? 'সাসপেন্ড' : 'Ban User'}</span>
											</button>
										{/if}
									</div>
								{/if}

								<!-- Order Info & Direct Cancel Button -->
								{#if al.order_id || al.order_number}
									<div class="flex items-center gap-1.5 flex-wrap">
										<span class="text-slate-300 dark:text-slate-700">|</span>
										<a
											href="/admin/orders/{al.order_id}"
											target="_blank"
											class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400 hover:underline font-mono font-bold text-xs"
											title={isBn ? 'অর্ডার ডিটেইলস নতুন ট্যাবে দেখুন' : 'Inspect order details'}
										>
											<ShoppingBag class="w-3.5 h-3.5" />
											<span>#{al.order_number || (al.order_id ? al.order_id.slice(0, 8) : '')}</span>
										</a>

										{#if al.order_id && (al.status === 'open' || al.status === 'investigating')}
											<button
												type="button"
												disabled={isCancelling}
												onclick={() => openCancelOrderModal(al.order_id!, al.order_number)}
												class="inline-flex items-center gap-1 text-[11px] font-bold text-rose-600 dark:text-rose-400 hover:text-rose-700 bg-rose-50 dark:bg-rose-950/50 border border-rose-200 dark:border-rose-800/60 px-2 py-0.5 rounded-md hover:shadow-2xs transition-all cursor-pointer"
												title={isBn ? 'খাবার তৈরির আগেই এই ভুয়া অর্ডার বাতিল করুন' : 'Cancel this fraudulent order immediately'}
											>
												{#if isCancelling}
													<Loader2 class="w-3 h-3 animate-spin" />
												{:else}
													<XCircle class="w-3 h-3" />
												{/if}
												<span>{isBn ? 'অর্ডার বাতিল' : 'Cancel Order'}</span>
											</button>
										{/if}
									</div>
								{/if}

								{#if al.resolved_by_name}
									<span class="inline-flex items-center gap-1 text-[11px] text-emerald-700 dark:text-emerald-400 font-semibold ml-auto">
										<ShieldCheck class="w-3.5 h-3.5" />
										<span>{t('ref_reviewed_by')}: {al.resolved_by_name}</span>
									</span>
								{/if}
							</div>
						</div>

						<!-- Action Buttons -->
						<div class="flex items-center gap-2 flex-wrap lg:justify-end shrink-0 pt-2 lg:pt-0 border-t lg:border-t-0 border-slate-100 dark:border-slate-800">
							<!-- Block IP -->
							{#if alertIP}
								<Button
									type="button"
									size="sm"
									variant="outline"
									disabled={isBlocking || isIPBlocked}
									onclick={() => blockAlertIP(al, alertIP)}
									title={t('add_this_ip_permanently_to_waf_blocklist')}
									class="h-8 rounded-xl text-xs font-bold cursor-pointer {isIPBlocked
										? 'border-emerald-300 dark:border-emerald-800 bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300'
										: 'border-rose-300 dark:border-rose-800/80 bg-rose-50/70 dark:bg-rose-950/40 text-rose-700 dark:text-rose-300 hover:bg-rose-100 dark:hover:bg-rose-950'}"
								>
									{#if isBlocking}
										<Loader2 class="w-3.5 h-3.5 mr-1 animate-spin" />
										<span>{t('blocking')}</span>
									{:else if isIPBlocked}
										<ShieldCheck class="w-3.5 h-3.5 mr-1" />
										<span>{t('blocked_71')} ({alertIP})</span>
									{:else}
										<ShieldBan class="w-3.5 h-3.5 mr-1" />
										<span>{t('block_ip')} ({alertIP})</span>
									{/if}
								</Button>
							{/if}

							<!-- Status Transitions -->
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
									<span>{t('investigate')}</span>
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
									<span>{t('resolve')}</span>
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
									<span>{t('dismiss')}</span>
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
									<span>{t('reopen')}</span>
								</Button>
							{/if}
						</div>
					</div>
				</CardContent>
			</Card>
		{/each}
	{/if}
</div>
