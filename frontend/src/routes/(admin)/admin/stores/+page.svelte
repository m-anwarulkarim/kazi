<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Store,
		MapPin,
		Star,
		Clock,
		Percent,
		RefreshCw
	} from 'lucide-svelte';

	interface StoreItem {
		id: number;
		name: string;
		store_type: string;
		description: string;
		address_line: string;
		commission_rate: number;
		avg_prep_time: number;
		rating: number;
		total_reviews: number;
		is_active: boolean;
		status: string;
		zone?: {
			name: string;
		};
	}

	let loading = $state(true);
	let stores = $state<StoreItem[]>([]);

	async function loadStores() {
		try {
			loading = true;
			const res = await api.get<StoreItem[]>('/admin/stores');
			if (res.success && res.data) {
				stores = res.data;
			}
		} catch (err) {
			toast.error('স্টোর তালিকা লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadStores();
	});
</script>

<svelte:head>
	<title>মার্চেন্ট ও স্টোরস | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 tracking-tight flex items-center gap-2.5">
				<Store class="w-7 h-7 text-[#5B4DFF]" />
				<span>মার্চেন্ট ও স্টোরস (Merchant Stores)</span>
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				অনবোর্ডেড রেস্তোরাঁ ও গ্রোসারি মার্ট, জোন ভিত্তিক কমিশন রেট ও রেটিং
			</p>
		</div>

		<Button
			variant="outline"
			class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 h-10 px-4 text-xs font-medium flex items-center gap-2"
			onclick={loadStores}
			disabled={loading}
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			<span>রিফ্রেশ স্টোরস</span>
		</Button>
	</div>

	<!-- Stores Table Card -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<div class="overflow-x-auto">
			<Table.Root>
				<Table.Header class="bg-slate-50/70 border-b border-slate-100">
					<Table.Row>
						<Table.Head class="font-bold text-slate-700 text-xs">স্টোর নাম</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">টাইপ</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">ডেলিভারি জোন</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">কমিশন রেট</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">গড় রান্নার সময়</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">রেটিং</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs text-right">স্ট্যাটাস</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if loading}
						<Table.Row>
							<Table.Cell colspan={7} class="text-center py-12 text-slate-400 text-xs">
								<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
								<span>মার্চেন্ট ডাটা লোড হচ্ছে...</span>
							</Table.Cell>
						</Table.Row>
					{:else if stores.length > 0}
						{#each stores as st}
							<Table.Row class="hover:bg-slate-50/50">
								<Table.Cell class="text-xs">
									<div class="font-bold text-slate-900">{st.name}</div>
									<div class="text-[10px] text-slate-400">{st.address_line}</div>
								</Table.Cell>

								<Table.Cell class="text-xs">
									<Badge variant="outline" class="text-[10px] font-semibold border-slate-200 text-slate-600">
										{st.store_type}
									</Badge>
								</Table.Cell>

								<Table.Cell class="text-xs text-slate-700 font-medium">
									{st.zone?.name || 'ঢাকা জোন'}
								</Table.Cell>

								<Table.Cell class="text-xs font-extrabold text-[#5B4DFF]">
									{st.commission_rate}%
								</Table.Cell>

								<Table.Cell class="text-xs text-slate-600">
									{st.avg_prep_time} মিনিট
								</Table.Cell>

								<Table.Cell class="text-xs font-bold text-amber-600">
									<span class="inline-flex items-center gap-1">
										<Star class="w-3 h-3 fill-amber-500 text-amber-500" />
										<span>{st.rating} ({st.total_reviews})</span>
									</span>
								</Table.Cell>

								<Table.Cell class="text-right">
									<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-semibold">
										{st.status}
									</Badge>
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						<Table.Row>
							<Table.Cell colspan={7} class="text-center py-12 text-slate-400 text-xs">
								কোনো স্টোর পাওয়া যায়নি
							</Table.Cell>
						</Table.Row>
					{/if}
				</Table.Body>
			</Table.Root>
		</div>
	</Card>
</div>
