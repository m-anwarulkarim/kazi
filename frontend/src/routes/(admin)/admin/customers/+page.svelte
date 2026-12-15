<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Card } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Users,
		Star,
		RefreshCw,
		Edit3,
		ChevronLeft,
		ChevronRight
	} from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	interface CustomerItem {
		id: string;
		full_name: string;
		phone: string;
		email: string;
		is_vip: boolean;
		is_active: boolean;
		created_at: string;
	}

	let loading = $state(true);
	let customers = $state<CustomerItem[]>([]);
	let totalCount = $state(0);
	let searchQuery = $state('');
	let currentPage = $state(1);
	let pageSize = $state(20);

	const totalPages = $derived(Math.max(1, Math.ceil(totalCount / pageSize)));
	const safePage = $derived(Math.min(currentPage, totalPages));
	const rangeStart = $derived((safePage - 1) * pageSize + 1);
	const rangeEnd = $derived(Math.min(safePage * pageSize, totalCount));

	const visiblePageNumbers = $derived.by(() => {
		const pages: number[] = [];
		const start = Math.max(1, safePage - 2);
		const end = Math.min(totalPages, safePage + 2);
		for (let i = start; i <= end; i++) pages.push(i);
		return pages;
	});

	function syncUrl(pg: number) {
		const params = new URLSearchParams();
		if (pg > 1) params.set('page', String(pg));
		if (searchQuery.trim()) params.set('search', searchQuery.trim());
		if (pageSize !== 20) params.set('limit', String(pageSize));
		const qs = params.toString();
		void goto(qs ? `/admin/customers?${qs}` : '/admin/customers', { replace: true, reset: false });
	}

	async function loadCustomers(pg = 1) {
		try {
			loading = true;
			currentPage = pg;
			const params: Record<string, string> = {
				page: String(pg),
				limit: String(pageSize)
			};
			if (searchQuery.trim()) params.search = searchQuery.trim();
			const qs = new URLSearchParams(params).toString();
			const res = await api.get<{ items?: CustomerItem[]; customers?: CustomerItem[]; total?: number }>(`/admin/customers?${qs}`);
			if (res.success && res.data) {
				customers = res.data.items ?? res.data.customers ?? (Array.isArray(res.data) ? res.data as unknown as CustomerItem[] : []);
				totalCount = res.data.total ?? customers.length;
			}
			syncUrl(pg);
		} catch (err) {
			toast.error(t('p4_toast_d1e85df8'));
		} finally {
			loading = false;
		}
	}

	let searchTimer: ReturnType<typeof setTimeout> | null = null;
	function onSearchInput() {
		if (searchTimer) clearTimeout(searchTimer);
		searchTimer = setTimeout(() => void loadCustomers(1), 400);
	}

	onMount(() => {
		const sp = page.url.searchParams;
		currentPage = Number(sp.get('page') || '1') || 1;
		searchQuery = sp.get('search') || '';
		if (sp.get('limit')) pageSize = Number(sp.get('limit')) || 20;
		loadCustomers(currentPage);
	});
</script>

<svelte:head>
	<title>{t('admin_cust_title')} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-border">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-foreground tracking-tight flex items-center gap-2.5">
				<Users class="w-7 h-7 text-primary" />
				<span>{t('admin_cust_title')}</span>
			</h1>
			<p class="text-sm text-muted-foreground mt-1">
				{t('admin_cust_subtitle')}
			</p>
		</div>

		<Button
			variant="outline"
			class="rounded-xl h-10 px-4 text-xs font-medium flex items-center gap-2"
			onclick={() => loadCustomers(safePage)}
			disabled={loading}
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			<span>{t('admin_cust_refresh')}</span>
		</Button>
	</div>

	<SearchToolbar
		bind:value={searchQuery}
		placeholder={t('admin_search_customers_placeholder') || 'Search customers by name, phone, email...'}
		resultCount={customers.length}
		totalCount={totalCount}
		oninput={onSearchInput}
	/>

	<!-- Customers Table Card -->
	<Card class="rounded-2xl shadow-xs overflow-hidden">
		<div class="overflow-x-auto">
			<Table.Root>
				<Table.Header class="bg-muted/50 border-b border-border">
					<Table.Row>
						<Table.Head class="font-bold text-xs">{t('admin_col_cust_name')}</Table.Head>
						<Table.Head class="font-bold text-xs">{t('admin_col_phone')}</Table.Head>
						<Table.Head class="font-bold text-xs">{t('admin_col_email')}</Table.Head>
						<Table.Head class="font-bold text-xs">{t('admin_col_vip_status')}</Table.Head>
						<Table.Head class="font-bold text-xs">{t('admin_col_joined_date')}</Table.Head>
						<Table.Head class="font-bold text-xs text-right">{t('admin_col_account_status')}</Table.Head>
						<Table.Head class="font-bold text-xs text-right">{t('admin_col_actions') || t('label_actions')}</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if loading}
						<Table.Row>
							<Table.Cell colspan={7} class="text-center py-12 text-muted-foreground text-xs">
								<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-primary" />
								<span>{t('loading')}</span>
							</Table.Cell>
						</Table.Row>
					{:else if customers.length > 0}
						{#each customers as c}
							<Table.Row class="hover:bg-muted/30">
								<Table.Cell class="font-bold text-foreground text-xs">
									{c.full_name}
								</Table.Cell>

								<Table.Cell class="text-xs text-muted-foreground font-mono">
									{c.phone}
								</Table.Cell>

								<Table.Cell class="text-xs text-muted-foreground">
									{c.email || t('admin_no_email')}
								</Table.Cell>

								<Table.Cell>
									{#if c.is_vip}
										<Badge class="bg-amber-500 text-white border-0 text-[10px] font-bold inline-flex items-center gap-1">
											<Star class="w-3 h-3 fill-white" />
											<span>{t('admin_vip_customer')}</span>
										</Badge>
									{:else}
										<Badge variant="outline" class="text-[10px]">
											{t('admin_regular_customer')}
										</Badge>
									{/if}
								</Table.Cell>

								<Table.Cell class="text-xs text-muted-foreground">
									{new Date(c.created_at).toLocaleDateString(i18n.locale === 'bn' ? 'bn-BD' : 'en-US')}
								</Table.Cell>

								<Table.Cell class="text-right">
									<span class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold border {c.is_active ? 'bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-400 border-emerald-200 dark:border-emerald-800' : 'bg-muted text-muted-foreground border-border'}">
										<span class="w-1.5 h-1.5 rounded-full {c.is_active ? 'bg-emerald-500' : 'bg-slate-400 dark:bg-slate-600'}"></span>
										<span>{c.is_active ? t('admin_status_active') : t('admin_status_disabled')}</span>
									</span>
								</Table.Cell>

								<Table.Cell class="text-right">
									<Button
										href={`/admin/customers/${c.id}/edit`}
										variant="outline"
										size="sm"
										class="h-8 px-2.5 rounded-lg text-xs font-bold gap-1 cursor-pointer"
									>
										<Edit3 class="w-3.5 h-3.5" />
										<span>{t('btn_edit') || t('edit')}</span>
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						<Table.Row>
							<Table.Cell colspan={7} class="text-center py-12 text-muted-foreground text-xs">
								<div class="flex flex-col items-center gap-2">
									<span>{searchQuery.trim() ? (t('admin_no_customers_match') || 'No customers match your search') : (t('admin_no_customers_yet') || 'No customers yet')}</span>
									{#if searchQuery.trim()}
										<Button variant="outline" size="sm" class="rounded-xl text-xs" onclick={() => { searchQuery = ''; void loadCustomers(1); }}>
											{t('btn_clear_search') || t('clear_search')}
										</Button>
									{/if}
								</div>
							</Table.Cell>
						</Table.Row>
					{/if}
				</Table.Body>
			</Table.Root>
		</div>

		<!-- Pagination Footer -->
		{#if !loading && customers.length > 0}
			<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 px-4 py-3 border-t border-border bg-muted/30">
				<div class="flex items-center gap-3 text-xs text-muted-foreground">
					<span>
						{t('showing') || 'Showing'} <strong class="text-foreground">{formatNumber(rangeStart)}–{formatNumber(rangeEnd)}</strong>
						{t('of') || 'of'} <strong class="text-foreground">{formatNumber(totalCount)}</strong>
					</span>
					<Select.Root
						type="single"
						value={String(pageSize)}
						onValueChange={(v) => {
							pageSize = Number(v) || 20;
							void loadCustomers(1);
						}}
					>
						<Select.Trigger
							aria-label={t('rows_per_page') || 'Rows per page'}
							class="h-8 px-2.5 rounded-lg border border-border bg-background text-foreground text-xs font-semibold"
						>
							{formatNumber(pageSize)} / {t('page') || 'page'}
						</Select.Trigger>
						<Select.Content>
							<Select.Item value="20" label={`${formatNumber(20)} / ${t('page') || 'page'}`}>{formatNumber(20)} / {t('page') || 'page'}</Select.Item>
							<Select.Item value="50" label={`${formatNumber(50)} / ${t('page') || 'page'}`}>{formatNumber(50)} / {t('page') || 'page'}</Select.Item>
							<Select.Item value="100" label={`${formatNumber(100)} / ${t('page') || 'page'}`}>{formatNumber(100)} / {t('page') || 'page'}</Select.Item>
						</Select.Content>
					</Select.Root>
				</div>

				{#if totalPages > 1}
					<div class="flex items-center gap-1.5">
						<Button
							variant="outline"
							size="sm"
							disabled={safePage <= 1}
							onclick={() => void loadCustomers(Math.max(1, safePage - 1))}
							class="h-8 px-2.5 rounded-lg text-xs font-bold cursor-pointer"
						>
							<ChevronLeft class="w-4 h-4" />
							<span class="hidden sm:inline ml-0.5">{t('previous') || 'Previous'}</span>
						</Button>

						{#each visiblePageNumbers as p}
							<button
								type="button"
								onclick={() => void loadCustomers(p)}
								class="w-8 h-8 rounded-lg text-xs font-bold transition-colors cursor-pointer {p === safePage
									? 'bg-primary text-primary-foreground shadow-xs'
									: 'border border-border bg-background text-foreground hover:bg-muted'}"
							>
								{formatNumber(p)}
							</button>
						{/each}

						<Button
							variant="outline"
							size="sm"
							disabled={safePage >= totalPages}
							onclick={() => void loadCustomers(Math.min(totalPages, safePage + 1))}
							class="h-8 px-2.5 rounded-lg text-xs font-bold cursor-pointer"
						>
							<span class="hidden sm:inline mr-0.5">{t('next') || 'Next'}</span>
							<ChevronRight class="w-4 h-4" />
						</Button>
					</div>
				{/if}
			</div>
		{/if}
	</Card>
</div>
