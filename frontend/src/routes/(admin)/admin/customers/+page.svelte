<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Users,
		Star,
		Phone,
		Mail,
		CheckCircle2,
		RefreshCw,
		Edit3
	} from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import EditCustomerModal from './_components/EditCustomerModal.svelte';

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
	let editingCustomerId = $state<string | null>(null);
	let searchQuery = $state('');
	let filteredCustomers = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return customers;
		return customers.filter((c) =>
			(c.full_name ?? '').toLowerCase().includes(q) ||
			(c.phone ?? '').toLowerCase().includes(q) ||
			(c.email ?? '').toLowerCase().includes(q) ||
			String(c.id ?? '').toLowerCase().includes(q)
		);
	});

	async function loadCustomers() {
		try {
			loading = true;
			const res = await api.get<CustomerItem[]>('/admin/customers');
			if (res.success && res.data) {
				customers = res.data;
			}
		} catch (err) {
			toast.error(t('p4_toast_d1e85df8'));
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadCustomers();
	});
</script>

<svelte:head>
	<title>{t('admin_cust_title')} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 tracking-tight flex items-center gap-2.5">
				<Users class="w-7 h-7 text-[#5B4DFF]" />
				<span>{t('admin_cust_title')}</span>
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				{t('admin_cust_subtitle')}
			</p>
		</div>

		<Button
			variant="outline"
			class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 h-10 px-4 text-xs font-medium flex items-center gap-2"
			onclick={loadCustomers}
			disabled={loading}
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			<span>{t('admin_cust_refresh')}</span>
		</Button>
	</div>

	<SearchToolbar
		bind:value={searchQuery}
		placeholder="Search customers by name, phone, email..."
		resultCount={filteredCustomers.length}
		totalCount={customers.length}
	/>

	<!-- Customers Table Card -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<div class="overflow-x-auto">
			<Table.Root>
				<Table.Header class="bg-slate-50/70 border-b border-slate-100">
					<Table.Row>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_cust_name')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_phone')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_email')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_vip_status')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_joined_date')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs text-right">{t('admin_col_account_status')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs text-right">Actions</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if loading}
						<Table.Row>
							<Table.Cell colspan={7} class="text-center py-12 text-slate-400 text-xs">
								<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
								<span>{t('loading')}</span>
							</Table.Cell>
						</Table.Row>
					{:else if filteredCustomers.length > 0}
						{#each filteredCustomers as c}
							<Table.Row class="hover:bg-slate-50/50">
								<Table.Cell class="font-bold text-slate-900 text-xs">
									{c.full_name}
								</Table.Cell>

								<Table.Cell class="text-xs text-slate-600 font-mono">
									{c.phone}
								</Table.Cell>

								<Table.Cell class="text-xs text-slate-500">
									{c.email || t('admin_no_email')}
								</Table.Cell>

								<Table.Cell>
									{#if c.is_vip}
										<Badge class="bg-amber-500 text-white border-0 text-[10px] font-bold inline-flex items-center gap-1">
											<Star class="w-3 h-3 fill-white" />
											<span>{t('admin_vip_customer')}</span>
										</Badge>
									{:else}
										<Badge variant="outline" class="border-slate-200 text-slate-500 text-[10px]">
											{t('admin_regular_customer')}
										</Badge>
									{/if}
								</Table.Cell>

								<Table.Cell class="text-xs text-slate-400">
									{new Date(c.created_at).toLocaleDateString(i18n.locale === 'bn' ? 'bn-BD' : 'en-US')}
								</Table.Cell>

								<Table.Cell class="text-right">
									<span class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold border {c.is_active ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-500 border-slate-200'}">
										<span class="w-1.5 h-1.5 rounded-full {c.is_active ? 'bg-emerald-500' : 'bg-slate-400'}"></span>
										<span>{c.is_active ? t('admin_status_active') : t('admin_status_disabled')}</span>
									</span>
								</Table.Cell>

								<Table.Cell class="text-right">
									<Button
										variant="outline"
										size="sm"
										onclick={() => (editingCustomerId = String(c.id))}
										class="h-8 px-2.5 rounded-lg text-xs font-bold gap-1 cursor-pointer"
									>
										<Edit3 class="w-3.5 h-3.5" />
										<span>Edit</span>
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						<Table.Row>
							<Table.Cell colspan={7} class="text-center py-12 text-slate-400 text-xs">
								<div class="flex flex-col items-center gap-2">
									<span>{searchQuery.trim() ? 'No customers match your search' : t('admin_no_recent_orders')}</span>
									{#if searchQuery.trim()}
										<Button variant="outline" size="sm" class="rounded-xl text-xs" onclick={() => (searchQuery = '')}>
											Clear search
										</Button>
									{/if}
								</div>
							</Table.Cell>
						</Table.Row>
					{/if}
				</Table.Body>
			</Table.Root>
		</div>
	</Card>
</div>

<EditCustomerModal
	customerId={editingCustomerId}
	onClose={() => (editingCustomerId = null)}
	onSaved={loadCustomers}
/>
