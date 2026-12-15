<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import CountryFlag from '$lib/components/CountryFlag.svelte';
	import PresenceAvatars from '$lib/components/shared/PresenceAvatars.svelte';
	import { presence } from '$lib/stores/presence.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		FileCheck2,
		CheckCircle2,
		XCircle,
		Clock,
		Search,
		Eye,
		RefreshCw,
		ShieldCheck,
		UserCheck,
		Store,
		Bike,
		Users
	} from 'lucide-svelte';

	interface AdminKycRow {
		id: string;
		user_id: string;
		source?: 'user' | 'merchant' | 'rider';
		document_type: string;
		document_number: string;
		document_url: string;
		selfie_url?: string | null;
		status: 'pending' | 'verified' | 'rejected';
		rejection_reason?: string | null;
		verified_at?: string | null;
		created_at: string;
		user_name: string;
		user_phone: string;
		user_role: string;
		business_name?: string;
		country_code?: string;
	}

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let allRows = $state<AdminKycRow[]>([]);
	let sourceFilter = $state<'all' | 'user' | 'merchant' | 'rider'>('all');
	let statusFilter = $state<'all' | 'pending' | 'verified' | 'rejected'>('all');
	let searchQuery = $state('');

	let inspectTarget = $state<AdminKycRow | null>(null);
	let rejectTarget = $state<AdminKycRow | null>(null);
	let rejectionReason = $state('');
	let reviewing = $state(false);

	let sourceScopedRows = $derived.by(() =>
		sourceFilter === 'all' ? allRows : allRows.filter((r) => (r.source || 'user') === sourceFilter)
	);

	let pendingCount = $derived(sourceScopedRows.filter((r) => r.status === 'pending').length);
	let verifiedCount = $derived(sourceScopedRows.filter((r) => r.status === 'verified').length);
	let rejectedCount = $derived(sourceScopedRows.filter((r) => r.status === 'rejected').length);

	let userSourceCount = $derived(allRows.filter((r) => (r.source || 'user') === 'user').length);
	let merchantSourceCount = $derived(allRows.filter((r) => r.source === 'merchant').length);
	let riderSourceCount = $derived(allRows.filter((r) => r.source === 'rider').length);

	let rows = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return sourceScopedRows.filter((r) => {
			if (statusFilter !== 'all' && r.status !== statusFilter) return false;
			if (!q) return true;
			return (
				(r.user_name || '').toLowerCase().includes(q) ||
				(r.user_phone || '').toLowerCase().includes(q) ||
				(r.document_number || '').toLowerCase().includes(q) ||
				(r.business_name || '').toLowerCase().includes(q) ||
				(r.document_type || '').toLowerCase().includes(q)
			);
		});
	});

	async function loadQueue() {
		loading = true;
		try {
			const res = await api.get<AdminKycRow[]>('/admin/kyc?status=all');
			if (res.success) {
				allRows = Array.isArray(res.data) ? res.data : [];
			} else {
				toast.error(res.error || (t('p4_failed_to_load_kyc_queue')));
			}
		} catch {
			toast.error(t('p4_failed_to_load_kyc_queue_2'));
		} finally {
			loading = false;
		}
	}

	async function approveKyc(row: AdminKycRow) {
		reviewing = true;
		try {
			const res = await api.put(`/admin/kyc/${row.id}/review`, {
				status: 'verified',
				rejection_reason: '',
				source: row.source || 'user'
			});
			if (res.success) {
				toast.success(t('p4_approved_kyc_for_p0', { p0: row.user_name }));
				inspectTarget = null;
				await loadQueue();
			} else {
				toast.error(res.error || (t('p4_failed_to_approve_kyc')));
			}
		} finally {
			reviewing = false;
		}
	}

	async function submitRejection(e: SubmitEvent) {
		e.preventDefault();
		if (!rejectTarget || !rejectionReason.trim()) {
			toast.error(t('p4_rejection_reason_is_required'));
			return;
		}
		reviewing = true;
		try {
			const res = await api.put(`/admin/kyc/${rejectTarget.id}/review`, {
				status: 'rejected',
				rejection_reason: rejectionReason.trim(),
				source: rejectTarget.source || 'user'
			});
			if (res.success) {
				toast.success(t('p4_kyc_rejected_with_reason'));
				rejectTarget = null;
				inspectTarget = null;
				rejectionReason = '';
				await loadQueue();
			} else {
				toast.error(res.error || (t('p4_failed_to_reject_kyc')));
			}
		} finally {
			reviewing = false;
		}
	}

	$effect(() => {
		presence.setPresenceContext({
			routeKey: '/admin/kyc',
			subTab: `${sourceFilter}:${statusFilter}`
		});
	});

	let lastCountryKey = '';
	$effect(() => {
		const key = `${country.current?.id ?? ''}:${country.code ?? ''}`;
		if (!lastCountryKey) {
			lastCountryKey = key;
			return;
		}
		if (key !== lastCountryKey) {
			lastCountryKey = key;
			void loadQueue();
		}
	});

	function docLabel(dt: string) {
		switch (dt) {
			case 'nid':
				return t('p4_national_id_nid');
			case 'passport':
				return t('p4_passport');
			case 'driving_license':
				return t('p4_driving_license');
			case 'trade_license':
				return t('p4_trade_license');
			case 'tin':
				return 'TIN Certificate';
			default:
				return dt;
		}
	}

	function formatDate(iso?: string | null) {
		if (!iso) return '—';
		const d = new Date(iso);
		return Number.isNaN(d.getTime()) ? '—' : d.toLocaleDateString(isBn ? 'bn-BD' : 'en-US', { dateStyle: 'medium' });
	}

	onMount(loadQueue);
</script>

<svelte:head>
	<title>{t('p4_kyc_verification_queue_kazi_admin')}</title>
</svelte:head>

<div class="space-y-6">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="text-xl sm:text-2xl font-extrabold text-slate-900 flex items-center gap-2.5">
				<UserCheck class="w-6 h-6 text-[#5B4DFF]" />
				{t('p4_kyc_verification_queue')}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 mt-1">
				{t('p4_review_and_verify_customer_rider_and')}
			</p>
		</div>
		<div class="flex items-center gap-2">
			<Button href="/admin/kyc/templates" size="sm" class="rounded-xl text-xs font-bold gap-1.5 bg-[#5B4DFF] hover:bg-[#4b3de8] text-white">
				<FileCheck2 class="w-3.5 h-3.5" />
				Manage KYC Templates
			</Button>
			<Button variant="outline" size="sm" onclick={loadQueue} class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				{t('p4_refresh')}
			</Button>
		</div>
	</div>

	<!-- Summary Strip -->
	<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
		<Card class="rounded-2xl border-slate-200 bg-white">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs font-semibold text-slate-500">{t('p4_pending_review')}</p>
					<p class="text-2xl font-black text-amber-600 mt-0.5">{pendingCount}</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<Clock class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200 bg-white">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs font-semibold text-slate-500">{t('p4_verified')}</p>
					<p class="text-2xl font-black text-emerald-600 mt-0.5">{verifiedCount}</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<ShieldCheck class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200 bg-white">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs font-semibold text-slate-500">{t('p4_rejected_3')}</p>
					<p class="text-2xl font-black text-rose-600 mt-0.5">{rejectedCount}</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center">
					<XCircle class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- Source Tabs + Status Filter & Search -->
	<Card class="rounded-2xl border-slate-200 bg-white">
		<CardContent class="p-4 space-y-3">
			<!-- Unified Source Tabs -->
			<div class="flex flex-wrap items-center gap-2 pb-3 border-b border-slate-100">
				{#each [
					{ key: 'all', label: 'All Sources', count: allRows.length, icon: Users },
					{ key: 'merchant', label: 'Merchant KYC', count: merchantSourceCount, icon: Store },
					{ key: 'rider', label: 'Rider KYC', count: riderSourceCount, icon: Bike },
					{ key: 'user', label: 'Customer KYC', count: userSourceCount, icon: UserCheck }
				] as st}
					{@const Icon = st.icon}
					<Button
						size="sm"
						variant={sourceFilter === st.key ? 'default' : 'outline'}
						onclick={() => (sourceFilter = st.key as any)}
						class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer {sourceFilter === st.key ? 'bg-slate-900 hover:bg-slate-800 text-white' : ''}"
					>
						<Icon class="w-3.5 h-3.5" />
						<span>{st.label}</span>
						<span class="px-1.5 py-0.5 rounded-md text-[10px] {sourceFilter === st.key ? 'bg-white/20 text-white' : 'bg-slate-100 text-slate-600'}">{st.count}</span>
						<PresenceAvatars users={presence.othersOnTab('/admin/kyc', `${st.key}:${statusFilter}`)} size="xs" max={2} />
					</Button>
				{/each}
			</div>

			<div class="flex flex-wrap items-center justify-between gap-3">
				<div class="flex flex-wrap items-center gap-2">
					{#each [
						{ key: 'all', label: `${t('p4_all_3')} (${sourceScopedRows.length})` },
						{ key: 'pending', label: `${t('p4_pending_4')} (${pendingCount})` },
						{ key: 'verified', label: `${t('p4_verified_2')} (${verifiedCount})` },
						{ key: 'rejected', label: `${t('p4_rejected_4')} (${rejectedCount})` }
					] as tab}
						<Button
							size="sm"
							variant={statusFilter === tab.key ? 'default' : 'outline'}
							onclick={() => (statusFilter = tab.key as any)}
							class="rounded-xl text-xs font-bold cursor-pointer {statusFilter === tab.key ? 'bg-[#5B4DFF] hover:bg-[#4b3de0] text-white' : ''}"
						>
							{tab.label}
						</Button>
					{/each}
				</div>
				<div class="relative w-full sm:w-64">
					<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
					<Input
						bind:value={searchQuery}
						placeholder={t('p4_name_phone_or_doc')}
						class="pl-9 h-9 rounded-xl text-xs"
					/>
				</div>
			</div>
		</CardContent>
	</Card>

	<!-- Queue Table -->
	<Card class="rounded-2xl border-slate-200 bg-white overflow-hidden">
		<CardHeader class="border-b border-slate-100 pb-3">
			<CardTitle class="text-sm font-bold text-slate-800 flex items-center gap-2">
				<FileCheck2 class="w-4 h-4 text-[#5B4DFF]" />
				{t('p4_submitted_verification_documents')}
			</CardTitle>
		</CardHeader>
		<CardContent class="p-0">
			{#if loading}
				<div class="p-6 space-y-3">
					{#each [1, 2, 3, 4] as _}
						<div class="h-12 rounded-xl bg-slate-100 animate-pulse"></div>
					{/each}
				</div>
			{:else if rows.length === 0}
				<div class="p-10 text-center space-y-2">
					<FileCheck2 class="w-9 h-9 text-slate-300 mx-auto" />
					<p class="text-sm font-semibold text-slate-700">
						{t('p4_no_kyc_submissions_match_this_filter')}
					</p>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<Table.Root>
						<Table.Header>
							<Table.Row class="bg-slate-50/70">
								<Table.Head>{t('p4_user_2')}</Table.Head>
								<Table.Head>{t('p4_document')}</Table.Head>
								<Table.Head>{t('p4_media')}</Table.Head>
								<Table.Head>{t('p4_status')}</Table.Head>
								<Table.Head>{t('p4_submitted')}</Table.Head>
								<Table.Head class="text-right">{t('p4_actions')}</Table.Head>
							</Table.Row>
						</Table.Header>
						<Table.Body>
							{#each rows as r (`${r.source || 'user'}-${r.id}`)}
								<Table.Row class="hover:bg-slate-50/70">
									<Table.Cell>
										<div class="flex items-center gap-1.5 flex-wrap">
											<span class="font-bold text-xs sm:text-sm text-slate-900">{r.user_name}</span>
											{#if r.source === 'merchant'}
												<Badge class="bg-violet-100 text-violet-700 text-[10px] font-bold">Merchant</Badge>
											{:else if r.source === 'rider'}
												<Badge class="bg-sky-100 text-sky-700 text-[10px] font-bold">Rider</Badge>
											{:else}
												<Badge class="bg-slate-100 text-slate-700 text-[10px] font-bold">Customer</Badge>
											{/if}
											{#if r.country_code}
												<span class="inline-flex items-center gap-1 text-[10px] font-bold text-slate-500">
													<CountryFlag code={r.country_code} size="xs" />
													{r.country_code}
												</span>
											{/if}
										</div>
										<div class="text-[11px] text-slate-500 mt-0.5">
											{r.user_phone || '—'} · <span class="uppercase font-semibold">{r.user_role}</span>
										</div>
									</Table.Cell>
									<Table.Cell>
										<div class="text-xs font-semibold text-slate-800">{docLabel(r.document_type)}</div>
										<div class="text-[11px] font-mono text-slate-500">#{r.document_number}</div>
									</Table.Cell>
									<Table.Cell>
										<Button
											variant="outline"
											size="sm"
											onclick={() => (inspectTarget = r)}
											class="h-8 px-2.5 rounded-lg text-[11px] font-bold gap-1 cursor-pointer"
										>
											<Eye class="w-3.5 h-3.5 text-[#5B4DFF]" />
											{t('p4_inspect')}
										</Button>
									</Table.Cell>
									<Table.Cell>
										{#if r.status === 'verified'}
											<Badge class="bg-emerald-100 text-emerald-700 text-[10px] font-bold gap-1">
												<CheckCircle2 class="w-3 h-3" /> {t('p4_verified_2')}
											</Badge>
										{:else if r.status === 'rejected'}
											<Badge class="bg-rose-100 text-rose-700 text-[10px] font-bold gap-1">
												<XCircle class="w-3 h-3" /> {t('p4_rejected_4')}
											</Badge>
										{:else}
											<Badge class="bg-amber-100 text-amber-800 text-[10px] font-bold gap-1">
												<Clock class="w-3 h-3" /> {t('p4_pending_4')}
											</Badge>
										{/if}
									</Table.Cell>
									<Table.Cell class="text-xs text-slate-500">{formatDate(r.created_at)}</Table.Cell>
									<Table.Cell class="text-right">
										<div class="inline-flex items-center gap-1.5">
											{#if r.status !== 'verified'}
												<Button
													size="sm"
													disabled={reviewing}
													onclick={() => approveKyc(r)}
													class="h-8 px-2.5 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold cursor-pointer"
												>
													{t('p4_approve_2')}
												</Button>
											{/if}
											{#if r.status !== 'rejected'}
												<Button
													variant="outline"
													size="sm"
													disabled={reviewing}
													onclick={() => {
														rejectTarget = r;
														rejectionReason = r.rejection_reason || '';
													}}
													class="h-8 px-2.5 rounded-lg text-[11px] font-bold text-rose-600 border-rose-200 hover:bg-rose-50 cursor-pointer"
												>
													{t('p4_reject')}
												</Button>
											{/if}
										</div>
									</Table.Cell>
								</Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</div>
			{/if}
		</CardContent>
	</Card>
</div>

<!-- Document & Selfie Inspect Dialog -->
<Dialog.Root open={!!inspectTarget} onOpenChange={(o) => !o && (inspectTarget = null)}>
	<Dialog.Content class="max-w-2xl rounded-3xl">
		{#if inspectTarget}
			<Dialog.Header>
				<Dialog.Title class="flex items-center gap-2">
					<ShieldCheck class="w-5 h-5 text-[#5B4DFF]" />
					{inspectTarget.user_name} — {docLabel(inspectTarget.document_type)}
				</Dialog.Title>
				<Dialog.Description class="text-xs">
					{inspectTarget.user_phone} · #{inspectTarget.document_number}
				</Dialog.Description>
			</Dialog.Header>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 py-2">
				<div class="space-y-1.5">
					<p class="text-xs font-bold text-slate-600">{t('p4_document_image')}</p>
					<div class="rounded-2xl border border-slate-200 bg-slate-50 overflow-hidden aspect-[4/3]">
						<img src={mediaUrl(inspectTarget.document_url)} alt="Document" class="w-full h-full object-contain" />
					</div>
				</div>
				<div class="space-y-1.5">
					<p class="text-xs font-bold text-slate-600">{t('p4_selfie_verification')}</p>
					{#if inspectTarget.selfie_url}
						<div class="rounded-2xl border border-slate-200 bg-slate-50 overflow-hidden aspect-[4/3]">
							<img src={mediaUrl(inspectTarget.selfie_url)} alt="Selfie" class="w-full h-full object-contain" />
						</div>
					{:else}
						<div class="rounded-2xl border border-dashed border-slate-200 aspect-[4/3] flex items-center justify-center text-xs text-slate-400">
							{t('p4_no_selfie_provided')}
						</div>
					{/if}
				</div>
			</div>

			{#if inspectTarget.rejection_reason}
				<div class="rounded-xl bg-rose-50 border border-rose-200 p-3 text-xs text-rose-700">
					<strong>{t('p4_rejection_reason')}</strong> {inspectTarget.rejection_reason}
				</div>
			{/if}

			<Dialog.Footer class="gap-2 pt-2">
				<Button variant="outline" onclick={() => (inspectTarget = null)} class="rounded-xl text-xs cursor-pointer">
					{t('p4_close')}
				</Button>
				{#if inspectTarget.status !== 'rejected'}
					<Button
						variant="destructive"
						disabled={reviewing}
						onclick={() => {
							rejectTarget = inspectTarget;
							rejectionReason = '';
						}}
						class="rounded-xl text-xs font-bold cursor-pointer"
					>
						{t('p4_reject_2')}
					</Button>
				{/if}
				{#if inspectTarget.status !== 'verified'}
					<Button
						disabled={reviewing}
						onclick={() => inspectTarget && approveKyc(inspectTarget)}
						class="rounded-xl text-xs font-bold bg-emerald-600 hover:bg-emerald-700 text-white cursor-pointer"
					>
						{t('p4_approve_kyc')}
					</Button>
				{/if}
			</Dialog.Footer>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<!-- Reject Reason Modal -->
<Dialog.Root open={!!rejectTarget} onOpenChange={(o) => !o && (rejectTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{t('p4_reject_kyc_submission')}</Dialog.Title>
			<Dialog.Description class="text-xs">
				{rejectTarget?.user_name} ({docLabel(rejectTarget?.document_type || '')})
			</Dialog.Description>
		</Dialog.Header>
		<form onsubmit={submitRejection} class="space-y-4 pt-2">
			<div class="space-y-1.5">
				<Label for="reject-reason" class="text-xs font-bold">{t('p4_rejection_reason_visible_to_user')}</Label>
				<Input
					id="reject-reason"
					bind:value={rejectionReason}
					required
					placeholder={t('p4_e_g_blurry_nid_image_or')}
					class="h-10 rounded-xl"
				/>
			</div>
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="outline" onclick={() => (rejectTarget = null)} class="rounded-xl text-xs cursor-pointer">
					{t('p4_cancel_3')}
				</Button>
				<Button type="submit" disabled={reviewing} variant="destructive" class="rounded-xl text-xs font-bold cursor-pointer">
					{reviewing ? (t('p4_rejecting')) : (t('p4_confirm_reject'))}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
