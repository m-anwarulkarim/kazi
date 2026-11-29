<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { UtensilsCrossed, QrCode, Car, Copy, RefreshCw, ExternalLink, LayoutGrid, MonitorPlay } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let reservations = $state<any[]>([]);
	let tables = $state<Array<{ table_code: string; qr_path: string }>>([]);
	let curbsidePath = $state('');
	let tableInputMap = $state<Record<string, string>>({});

	async function loadAll() {
		loading = true;
		try {
			const [resR, tblR] = await Promise.all([
				api.get<any[]>('/restaurants/my/reservations'),
				api.get<{ tables: Array<{ table_code: string; qr_path: string }>; curbside_path: string }>('/restaurants/my/dine-in/tables')
			]);
			if (resR.success) reservations = resR.data || [];
			if (tblR.success && tblR.data) {
				tables = tblR.data.tables || [];
				curbsidePath = tblR.data.curbside_path || '';
			}
		} finally {
			loading = false;
		}
	}

	async function updateStatus(id: string, status: string) {
		const res = await api.put(`/restaurants/my/reservations/${id}/status`, {
			status,
			table_code: (tableInputMap[id] || '').trim()
		});
		if (res.success) {
			toast.success(isBn ? `রিজার্ভেশন ${status} হয়েছে` : `Reservation marked ${status}`);
			await loadAll();
		} else {
			toast.error(res.error || 'Update failed');
		}
	}

	function copyLink(path: string) {
		const full = `${window.location.origin}${path}`;
		navigator.clipboard?.writeText(full);
		toast.success(isBn ? 'QR মেনু লিংক কপি হয়েছে!' : 'QR menu link copied!');
	}

	onMount(loadAll);
</script>

<svelte:head>
	<title>{isBn ? 'ডাইন-ইন রিজার্ভেশন ও টেবিল QR — KAZI Merchant' : 'Dine-In & Table QR — KAZI Merchant'}</title>
</svelte:head>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl sm:text-2xl font-extrabold text-slate-900 dark:text-white flex items-center gap-2">
				<UtensilsCrossed class="w-6 h-6 text-[#00EB79]" />
				{isBn ? 'ডাইন-ইন রিজার্ভেশন ও টেবিল QR কোড' : 'Dine-In Reservations & QR Table Ordering'}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 mt-1">
				{isBn ? 'অতিথিদের টেবিল বুকিং, কার্বসাইড আগমন এবং টেবিল QR মেনু লিংক পরিচালনা করুন' : 'Confirm guest bookings, assign tables, and share QR table ordering links'}
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<a href="/merchant/floor-live">
				<Button size="sm" class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer bg-[#00EB79] text-[#04110D] hover:bg-[#00c766]">
					<MonitorPlay class="w-3.5 h-3.5" />
					{isBn ? 'লাইভ ফ্লোর' : 'Live floor'}
				</Button>
			</a>
			<a href="/merchant/floor-plan">
				<Button variant="outline" size="sm" class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
					<LayoutGrid class="w-3.5 h-3.5" />
					{isBn ? 'ফ্লোর প্ল্যান' : 'Floor plan'}
				</Button>
			</a>
			<Button variant="outline" size="sm" onclick={loadAll} class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				{isBn ? 'রিফ্রেশ' : 'Refresh'}
			</Button>
		</div>
	</div>

	<!-- QR Table Ordering Generator -->
	<Card class="rounded-3xl border-slate-200 dark:border-slate-800">
		<CardHeader class="border-b border-slate-100 dark:border-slate-800 pb-4 flex flex-row flex-wrap items-center justify-between gap-3">
			<CardTitle class="text-base font-extrabold flex items-center gap-2">
				<QrCode class="w-4 h-4 text-[#00EB79]" />
				{isBn ? 'টেবিল QR ও কার্বসাইড লিংকস' : 'Table QR & Curbside Ordering Links'}
			</CardTitle>
			{#if curbsidePath}
				<Button variant="outline" size="sm" onclick={() => copyLink(curbsidePath)} class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
					<Car class="w-3.5 h-3.5 text-indigo-500" />
					{isBn ? 'কার্বসাইড এক্সপ্রেস লিংক কপি' : 'Copy Curbside Link'}
				</Button>
			{/if}
		</CardHeader>
		<CardContent class="p-5 grid grid-cols-2 sm:grid-cols-4 gap-3">
			{#each tables as t (t.table_code)}
				<div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-3.5 flex flex-col justify-between gap-2 bg-slate-50/70 dark:bg-slate-900/50">
					<div class="flex items-center justify-between">
						<span class="font-mono font-black text-sm text-slate-900 dark:text-white">{t.table_code}</span>
						<QrCode class="w-4 h-4 text-[#00EB79]" />
					</div>
					<div class="flex items-center gap-1.5">
						<Button variant="outline" size="sm" onclick={() => copyLink(t.qr_path)} class="h-7 px-2 rounded-lg text-[11px] flex-1 gap-1 cursor-pointer">
							<Copy class="w-3 h-3" /> Copy
						</Button>
						<a href={t.qr_path} target="_blank" rel="noopener noreferrer">
							<Button variant="ghost" size="icon-sm" class="h-7 w-7 cursor-pointer"><ExternalLink class="w-3.5 h-3.5" /></Button>
						</a>
					</div>
				</div>
			{/each}
		</CardContent>
	</Card>

	<!-- Reservations Table -->
	<Card class="rounded-3xl border-slate-200 dark:border-slate-800 overflow-hidden">
		<CardHeader class="border-b border-slate-100 dark:border-slate-800 pb-4">
			<CardTitle class="text-base font-extrabold">{isBn ? 'আগত রিজার্ভেশনসমূহ' : 'Incoming Guest Reservations'}</CardTitle>
		</CardHeader>
		<CardContent class="p-0">
			{#if reservations.length === 0}
				<p class="text-xs text-slate-500 text-center py-10">{isBn ? 'কোনো রিজার্ভেশন পাওয়া যায়নি' : 'No reservations yet'}</p>
			{:else}
				<div class="overflow-x-auto">
					<Table.Root>
						<Table.Header>
							<Table.Row>
								<Table.Head>Guest</Table.Head>
								<Table.Head>Type & Details</Table.Head>
								<Table.Head>Time</Table.Head>
								<Table.Head>Status</Table.Head>
								<Table.Head class="text-right">Actions</Table.Head>
							</Table.Row>
						</Table.Header>
						<Table.Body>
							{#each reservations as r (r.id)}
								<Table.Row>
									<Table.Cell>
										<div class="font-bold text-xs">{r.guest_name}</div>
										<div class="text-[11px] text-slate-500">{r.guest_phone} · <span class="font-mono">{r.qr_token}</span></div>
									</Table.Cell>
									<Table.Cell class="text-xs">
										{#if r.booking_type === 'curbside'}
											<Badge class="bg-indigo-100 text-indigo-700 text-[10px]">Curbside</Badge>
											<span class="ml-1">{r.vehicle_info || 'Vehicle'}</span>
										{:else}
											<Badge class="bg-emerald-100 text-emerald-700 text-[10px]">Dine-In ({r.party_size}p)</Badge>
											<Input
												value={tableInputMap[r.id] ?? r.table_code ?? ''}
												oninput={(e) => (tableInputMap[r.id] = (e.currentTarget as HTMLInputElement).value)}
												placeholder="Table (e.g. T-03)"
												class="mt-1 h-7 w-28 text-[11px] rounded-lg"
											/>
										{/if}
									</Table.Cell>
									<Table.Cell class="text-xs text-slate-500">
										{new Date(r.reservation_time).toLocaleString(isBn ? 'bn-BD' : 'en-US', { dateStyle: 'short', timeStyle: 'short' })}
									</Table.Cell>
									<Table.Cell><Badge variant="outline" class="text-[10px] uppercase">{r.status}</Badge></Table.Cell>
									<Table.Cell class="text-right">
										<div class="inline-flex flex-wrap gap-1.5 justify-end">
											{#if r.status === 'pending'}
												<Button size="sm" onclick={() => updateStatus(r.id, 'confirmed')} class="h-7 px-2.5 rounded-lg bg-[#00EB79] text-[#04110D] text-[11px] font-bold cursor-pointer">Confirm</Button>
											{/if}
											{#if r.status === 'confirmed'}
												<Button size="sm" onclick={() => updateStatus(r.id, 'seated')} class="h-7 px-2.5 rounded-lg bg-indigo-600 text-white text-[11px] font-bold cursor-pointer">Seated</Button>
											{/if}
											{#if r.status === 'seated'}
												<Button size="sm" onclick={() => updateStatus(r.id, 'completed')} class="h-7 px-2.5 rounded-lg bg-emerald-600 text-white text-[11px] font-bold cursor-pointer">Complete</Button>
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
