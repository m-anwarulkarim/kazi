<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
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
		RefreshCw
	} from 'lucide-svelte';

	interface CustomerItem {
		id: number;
		full_name: string;
		phone: string;
		email: string;
		is_vip: boolean;
		is_active: boolean;
		created_at: string;
	}

	let loading = $state(true);
	let customers = $state<CustomerItem[]>([]);

	async function loadCustomers() {
		try {
			loading = true;
			const res = await api.get<CustomerItem[]>('/admin/customers');
			if (res.success && res.data) {
				customers = res.data;
			}
		} catch (err) {
			toast.error('কাস্টমার ডাটা লোড ব্যর্থ হয়েছে');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadCustomers();
	});
</script>

<svelte:head>
	<title>কাস্টমার ও ভিআইপি মেম্বারশিপ | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 tracking-tight flex items-center gap-2.5">
				<Users class="w-7 h-7 text-[#5B4DFF]" />
				<span>গ্রাহক তালিকা ও ভিআইপি স্ট্যাটাস (Customers)</span>
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				রেজিস্টার্ড কাস্টমার প্রোফাইল, অর্ডার হিস্টোরি ও ভিআইপি মেম্বারশিপ
			</p>
		</div>

		<Button
			variant="outline"
			class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 h-10 px-4 text-xs font-medium flex items-center gap-2"
			onclick={loadCustomers}
			disabled={loading}
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			<span>রিফ্রেশ কাস্টমারস</span>
		</Button>
	</div>

	<!-- Customers Table Card -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<div class="overflow-x-auto">
			<Table.Root>
				<Table.Header class="bg-slate-50/70 border-b border-slate-100">
					<Table.Row>
						<Table.Head class="font-bold text-slate-700 text-xs">কাস্টমার নাম</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">মোবাইল নম্বর</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">ইমেইল</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">ভিআইপি স্ট্যাটাস</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">যুক্ত হওয়ার তারিখ</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs text-right">অ্যাকাউন্ট অবস্থা</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if loading}
						<Table.Row>
							<Table.Cell colspan={6} class="text-center py-12 text-slate-400 text-xs">
								<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
								<span>কাস্টমার লোড হচ্ছে...</span>
							</Table.Cell>
						</Table.Row>
					{:else if customers.length > 0}
						{#each customers as c}
							<Table.Row class="hover:bg-slate-50/50">
								<Table.Cell class="font-bold text-slate-900 text-xs">
									{c.full_name}
								</Table.Cell>

								<Table.Cell class="text-xs text-slate-600 font-mono">
									{c.phone}
								</Table.Cell>

								<Table.Cell class="text-xs text-slate-500">
									{c.email || 'কোনো ইমেইল নেই'}
								</Table.Cell>

								<Table.Cell>
									{#if c.is_vip}
										<Badge class="bg-amber-500 text-white border-0 text-[10px] font-bold inline-flex items-center gap-1">
											<Star class="w-3 h-3 fill-white" />
											<span>VIP গ্রাহক</span>
										</Badge>
									{:else}
										<Badge variant="outline" class="border-slate-200 text-slate-500 text-[10px]">
											সাধারণ গ্রাহক
										</Badge>
									{/if}
								</Table.Cell>

								<Table.Cell class="text-xs text-slate-400">
									{new Date(c.created_at).toLocaleDateString('bn-BD')}
								</Table.Cell>

								<Table.Cell class="text-right">
									<span class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold border {c.is_active ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-500 border-slate-200'}">
										<span class="w-1.5 h-1.5 rounded-full {c.is_active ? 'bg-emerald-500' : 'bg-slate-400'}"></span>
										<span>{c.is_active ? 'সক্রিয়' : 'নিষ্ক্রিয়'}</span>
									</span>
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						<Table.Row>
							<Table.Cell colspan={6} class="text-center py-12 text-slate-400 text-xs">
								কোনো কাস্টমার পাওয়া যায়নি
							</Table.Cell>
						</Table.Row>
					{/if}
				</Table.Body>
			</Table.Root>
		</div>
	</Card>
</div>
