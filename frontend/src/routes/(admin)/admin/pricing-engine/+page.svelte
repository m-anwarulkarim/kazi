<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { Plus, Pencil, Trash2, X, Save, Sliders, RefreshCw } from 'lucide-svelte';

	interface PricingConfig {
		id: string;
		name: string;
		config_type: string;
		base_fare: number;
		per_km_rate: number;
		per_min_rate: number;
		min_fare: number;
		max_fare?: number;
		rain_multiplier: number;
		night_multiplier: number;
		peak_multiplier: number;
		is_active: boolean;
		created_at: string;
	}

	let configs = $state<PricingConfig[]>([]);
	let loading = $state(true);
	let showForm = $state(false);
	let editingId = $state<string | null>(null);

	let form = $state({
		name: '',
		config_type: 'delivery',
		base_fare: 3000,
		per_km_rate: 500,
		per_min_rate: 200,
		min_fare: 2000,
		rain_multiplier: 1.2,
		night_multiplier: 1.15,
		peak_multiplier: 1.3
	});

	function resetForm() {
		form = { name: '', config_type: 'delivery', base_fare: 3000, per_km_rate: 500, per_min_rate: 200, min_fare: 2000, rain_multiplier: 1.2, night_multiplier: 1.15, peak_multiplier: 1.3 };
		editingId = null;
		showForm = false;
	}

	async function loadConfigs() {
		loading = true;
		try {
			const res = await api.get('/admin/pricing-configs');
			configs = (res.data as PricingConfig[]) || [];
		} catch {
			toast.error('প্রাইসিং কনফিগ লোড ব্যর্থ');
		} finally {
			loading = false;
		}
	}

	async function saveConfig() {
		try {
			if (editingId) {
				await api.put(`/admin/pricing-configs/${editingId}`, form);
				toast.success('কনফিগ আপডেট হয়েছে');
			} else {
				await api.post('/admin/pricing-configs', form);
				toast.success('কনফিগ তৈরি হয়েছে');
			}
			resetForm();
			await loadConfigs();
		} catch {
			toast.error('সেভ করতে ব্যর্থ');
		}
	}

	async function deleteConfig(id: string) {
		if (!confirm('এই কনফিগ মুছে ফেলতে চান?')) return;
		try {
			await api.delete(`/admin/pricing-configs/${id}`);
			toast.success('কনফিগ মুছে ফেলা হয়েছে');
			await loadConfigs();
		} catch {
			toast.error('মুছতে ব্যর্থ');
		}
	}

	function editConfig(c: PricingConfig) {
		form = {
			name: c.name,
			config_type: c.config_type,
			base_fare: c.base_fare,
			per_km_rate: c.per_km_rate,
			per_min_rate: c.per_min_rate,
			min_fare: c.min_fare,
			rain_multiplier: c.rain_multiplier,
			night_multiplier: c.night_multiplier,
			peak_multiplier: c.peak_multiplier
		};
		editingId = c.id;
		showForm = true;
	}

	const typeLabels: Record<string, string> = {
		delivery: 'ডেলিভারি',
		service_fee: 'সার্ভিস ফি',
		platform_fee: 'প্ল্যাটফর্ম ফি'
	};

	onMount(loadConfigs);
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-indigo-100 flex items-center justify-center">
				<Sliders class="w-5 h-5 text-indigo-600" />
			</div>
			<div>
				<h2 class="text-lg font-bold text-slate-900">ডায়নামিক প্রাইসিং ইঞ্জিন</h2>
				<p class="text-sm text-slate-500">ডেলিভারি ও সার্ভিস ফি কনফিগারেশন</p>
			</div>
		</div>
		<div class="flex gap-2">
			<Button variant="outline" size="sm" onclick={loadConfigs}><RefreshCw class="w-4 h-4" /></Button>
			<Button size="sm" onclick={() => { resetForm(); showForm = true; }}>
				<Plus class="w-4 h-4 mr-1" /> নতুন কনফিগ
			</Button>
		</div>
	</div>

	{#if showForm}
		<Card>
			<CardHeader><CardTitle>{editingId ? 'কনফিগ এডিট' : 'নতুন প্রাইসিং কনফিগ'}</CardTitle></CardHeader>
			<CardContent>
				<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">নাম</label>
						<Input bind:value={form.name} placeholder="কনফিগের নাম" />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">ধরন</label>
						<select bind:value={form.config_type} class="w-full h-10 rounded-md border border-input bg-background px-3 text-sm">
							<option value="delivery">ডেলিভারি</option>
							<option value="service_fee">সার্ভিস ফি</option>
							<option value="platform_fee">প্ল্যাটফর্ম ফি</option>
						</select>
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">বেস ফেয়ার (পয়সা)</label>
						<Input type="number" bind:value={form.base_fare} min={0} />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">প্রতি কি.মি. (পয়সা)</label>
						<Input type="number" bind:value={form.per_km_rate} min={0} />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">প্রতি মিনিট (পয়সা)</label>
						<Input type="number" bind:value={form.per_min_rate} min={0} />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">মিনিমাম ফেয়ার (পয়সা)</label>
						<Input type="number" bind:value={form.min_fare} min={0} />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">বৃষ্টি মাল্টিপ্লায়ার</label>
						<Input type="number" bind:value={form.rain_multiplier} min={1} max={5} step={0.05} />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">রাত মাল্টিপ্লায়ার</label>
						<Input type="number" bind:value={form.night_multiplier} min={1} max={5} step={0.05} />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">পিক মাল্টিপ্লায়ার</label>
						<Input type="number" bind:value={form.peak_multiplier} min={1} max={5} step={0.05} />
					</div>
				</div>
				<div class="flex gap-2 mt-4">
					<Button onclick={saveConfig}><Save class="w-4 h-4 mr-1" /> সেভ</Button>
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
			{:else if configs.length === 0}
				<div class="text-center py-12 text-slate-500">কোনো প্রাইসিং কনফিগ নেই</div>
			{:else}
				<Table.Root>
					<Table.Header>
						<Table.Row>
							<Table.Head>নাম</Table.Head>
							<Table.Head>ধরন</Table.Head>
							<Table.Head>বেস</Table.Head>
							<Table.Head>/km</Table.Head>
							<Table.Head>মিনিমাম</Table.Head>
							<Table.Head>মাল্টিপ্লায়ার</Table.Head>
							<Table.Head>স্ট্যাটাস</Table.Head>
							<Table.Head class="text-right">অ্যাকশন</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each configs as c}
							<Table.Row>
								<Table.Cell class="font-medium">{c.name}</Table.Cell>
								<Table.Cell><Badge variant="outline">{typeLabels[c.config_type] || c.config_type}</Badge></Table.Cell>
								<Table.Cell>৳{(c.base_fare / 100).toFixed(0)}</Table.Cell>
								<Table.Cell>৳{(c.per_km_rate / 100).toFixed(0)}</Table.Cell>
								<Table.Cell>৳{(c.min_fare / 100).toFixed(0)}</Table.Cell>
								<Table.Cell class="text-xs space-x-1">
									<Badge variant="outline" class="text-xs">🌧️{c.rain_multiplier}x</Badge>
									<Badge variant="outline" class="text-xs">🌙{c.night_multiplier}x</Badge>
									<Badge variant="outline" class="text-xs">📈{c.peak_multiplier}x</Badge>
								</Table.Cell>
								<Table.Cell>
									{#if c.is_active}
										<Badge class="bg-emerald-100 text-emerald-700">সক্রিয়</Badge>
									{:else}
										<Badge variant="secondary">নিষ্ক্রিয়</Badge>
									{/if}
								</Table.Cell>
								<Table.Cell class="text-right">
									<div class="flex items-center justify-end gap-1">
										<Button variant="ghost" size="icon" onclick={() => editConfig(c)}><Pencil class="w-4 h-4" /></Button>
										<Button variant="ghost" size="icon" class="text-rose-600" onclick={() => deleteConfig(c.id)}><Trash2 class="w-4 h-4" /></Button>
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
