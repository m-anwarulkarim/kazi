<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { Plus, Pencil, Trash2, X, Save, Radio, RefreshCw, Zap } from 'lucide-svelte';

	interface SurgeZone {
		id: string;
		name: string;
		surge_multiplier: number;
		reason?: string;
		is_active: boolean;
		auto_trigger: boolean;
		trigger_threshold?: number;
		starts_at?: string;
		ends_at?: string;
		created_at: string;
	}

	let zones = $state<SurgeZone[]>([]);
	let loading = $state(true);
	let showForm = $state(false);
	let editingId = $state<string | null>(null);

	let form = $state({
		name: '',
		surge_multiplier: 1.5,
		reason: '',
		auto_trigger: false,
		trigger_threshold: 20
	});

	function resetForm() {
		form = { name: '', surge_multiplier: 1.5, reason: '', auto_trigger: false, trigger_threshold: 20 };
		editingId = null;
		showForm = false;
	}

	async function loadZones() {
		loading = true;
		try {
			const res = await api.get('/admin/surge-zones');
			zones = (res.data as SurgeZone[]) || [];
		} catch {
			toast.error('সার্জ জোন লোড ব্যর্থ');
		} finally {
			loading = false;
		}
	}

	async function saveZone() {
		try {
			if (editingId) {
				await api.put(`/admin/surge-zones/${editingId}`, {
					surge_multiplier: form.surge_multiplier,
					reason: form.reason
				});
				toast.success('সার্জ জোন আপডেট হয়েছে');
			} else {
				await api.post('/admin/surge-zones', form);
				toast.success('সার্জ জোন তৈরি হয়েছে');
			}
			resetForm();
			await loadZones();
		} catch {
			toast.error('সেভ করতে ব্যর্থ');
		}
	}

	async function toggleActive(zone: SurgeZone) {
		try {
			await api.put(`/admin/surge-zones/${zone.id}`, { is_active: !zone.is_active });
			toast.success(zone.is_active ? 'সার্জ বন্ধ করা হয়েছে' : 'সার্জ চালু করা হয়েছে');
			await loadZones();
		} catch {
			toast.error('স্ট্যাটাস পরিবর্তন ব্যর্থ');
		}
	}

	async function deleteZone(id: string) {
		if (!confirm('এই সার্জ জোন মুছে ফেলতে চান?')) return;
		try {
			await api.delete(`/admin/surge-zones/${id}`);
			toast.success('মুছে ফেলা হয়েছে');
			await loadZones();
		} catch {
			toast.error('মুছতে ব্যর্থ');
		}
	}

	function editZone(z: SurgeZone) {
		form = {
			name: z.name,
			surge_multiplier: z.surge_multiplier,
			reason: z.reason || '',
			auto_trigger: z.auto_trigger,
			trigger_threshold: z.trigger_threshold || 20
		};
		editingId = z.id;
		showForm = true;
	}

	let activeCount = $derived(zones.filter(z => z.is_active).length);

	onMount(loadZones);
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-orange-100 flex items-center justify-center">
				<Zap class="w-5 h-5 text-orange-600" />
			</div>
			<div>
				<h2 class="text-lg font-bold text-slate-900">সার্জ প্রাইসিং</h2>
				<p class="text-sm text-slate-500">ডিমান্ড-ভিত্তিক ডেলিভারি ফি মাল্টিপ্লায়ার</p>
			</div>
			{#if activeCount > 0}
				<Badge class="bg-orange-100 text-orange-700 animate-pulse">{activeCount} সক্রিয়</Badge>
			{/if}
		</div>
		<div class="flex gap-2">
			<Button variant="outline" size="sm" onclick={loadZones}><RefreshCw class="w-4 h-4" /></Button>
			<Button size="sm" onclick={() => { resetForm(); showForm = true; }}>
				<Plus class="w-4 h-4 mr-1" /> নতুন সার্জ জোন
			</Button>
		</div>
	</div>

	{#if showForm}
		<Card>
			<CardHeader><CardTitle>{editingId ? 'সার্জ জোন এডিট' : 'নতুন সার্জ জোন'}</CardTitle></CardHeader>
			<CardContent>
				<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">নাম</label>
						<Input bind:value={form.name} placeholder="জোনের নাম" disabled={!!editingId} />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">মাল্টিপ্লায়ার (1.0 - 5.0)</label>
						<Input type="number" bind:value={form.surge_multiplier} min={1} max={5} step={0.1} />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">কারণ</label>
						<Input bind:value={form.reason} placeholder="বৃষ্টি, পিক আওয়ার ইত্যাদি" />
					</div>
				</div>
				<div class="flex gap-2 mt-4">
					<Button onclick={saveZone}><Save class="w-4 h-4 mr-1" /> সেভ</Button>
					<Button variant="outline" onclick={resetForm}><X class="w-4 h-4 mr-1" /> বাতিল</Button>
				</div>
			</CardContent>
		</Card>
	{/if}

	<Card>
		<CardContent class="p-0">
			{#if loading}
				<div class="flex items-center justify-center py-12">
					<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
				</div>
			{:else if zones.length === 0}
				<div class="text-center py-12 text-slate-500">কোনো সার্জ জোন নেই</div>
			{:else}
				<Table.Root>
					<Table.Header>
						<Table.Row>
							<Table.Head>নাম</Table.Head>
							<Table.Head>মাল্টিপ্লায়ার</Table.Head>
							<Table.Head>কারণ</Table.Head>
							<Table.Head>অটো-ট্রিগার</Table.Head>
							<Table.Head>স্ট্যাটাস</Table.Head>
							<Table.Head class="text-right">অ্যাকশন</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each zones as z}
							<Table.Row>
								<Table.Cell class="font-medium">{z.name}</Table.Cell>
								<Table.Cell>
									<span class="text-lg font-bold {z.surge_multiplier >= 2 ? 'text-rose-600' : 'text-amber-600'}">{z.surge_multiplier}x</span>
								</Table.Cell>
								<Table.Cell class="text-sm text-slate-500">{z.reason || '—'}</Table.Cell>
								<Table.Cell>
									{#if z.auto_trigger}
										<Badge class="bg-blue-100 text-blue-700">অটো ({z.trigger_threshold}+)</Badge>
									{:else}
										<Badge variant="secondary">ম্যানুয়াল</Badge>
									{/if}
								</Table.Cell>
								<Table.Cell>
									<button onclick={() => toggleActive(z)} class="cursor-pointer">
										{#if z.is_active}
											<Badge class="bg-orange-100 text-orange-700 animate-pulse">সক্রিয়</Badge>
										{:else}
											<Badge variant="secondary">বন্ধ</Badge>
										{/if}
									</button>
								</Table.Cell>
								<Table.Cell class="text-right">
									<div class="flex items-center justify-end gap-1">
										<Button variant="ghost" size="icon" onclick={() => editZone(z)}><Pencil class="w-4 h-4" /></Button>
										<Button variant="ghost" size="icon" class="text-rose-600" onclick={() => deleteZone(z.id)}><Trash2 class="w-4 h-4" /></Button>
									</div>
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			{/if}
		</CardContent>
	</Card>
</div>
