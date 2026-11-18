<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Plus,
		Pencil,
		Trash2,
		X,
		Save,
		BadgeDollarSign,
		RefreshCw,
		ToggleLeft,
		ToggleRight
	} from 'lucide-svelte';

	interface CommissionRule {
		id: string;
		name: string;
		rule_type: string;
		commission_pct: number;
		service_fee: number;
		min_order: number;
		is_active: boolean;
		priority: number;
		starts_at?: string;
		ends_at?: string;
		created_at: string;
	}

	let rules = $state<CommissionRule[]>([]);
	let loading = $state(true);
	let showForm = $state(false);
	let editingId = $state<string | null>(null);

	let form = $state({
		name: '',
		rule_type: 'global',
		commission_pct: 15,
		service_fee: 0,
		min_order: 0,
		priority: 0
	});

	function resetForm() {
		form = { name: '', rule_type: 'global', commission_pct: 15, service_fee: 0, min_order: 0, priority: 0 };
		editingId = null;
		showForm = false;
	}

	async function loadRules() {
		loading = true;
		try {
			const res = await api.get('/admin/commission-rules');
			rules = (res.data as CommissionRule[]) || [];
		} catch {
			toast.error('কমিশন রুলস লোড করতে ব্যর্থ');
		} finally {
			loading = false;
		}
	}

	async function saveRule() {
		try {
			if (editingId) {
				await api.put(`/admin/commission-rules/${editingId}`, form);
				toast.success('কমিশন রুল আপডেট হয়েছে');
			} else {
				await api.post('/admin/commission-rules', form);
				toast.success('কমিশন রুল তৈরি হয়েছে');
			}
			resetForm();
			await loadRules();
		} catch {
			toast.error('সেভ করতে ব্যর্থ');
		}
	}

	async function toggleActive(rule: CommissionRule) {
		try {
			await api.put(`/admin/commission-rules/${rule.id}`, { is_active: !rule.is_active });
			toast.success(rule.is_active ? 'নিষ্ক্রিয় করা হয়েছে' : 'সক্রিয় করা হয়েছে');
			await loadRules();
		} catch {
			toast.error('স্ট্যাটাস পরিবর্তন ব্যর্থ');
		}
	}

	async function deleteRule(id: string) {
		if (!confirm('এই রুল মুছে ফেলতে চান?')) return;
		try {
			await api.delete(`/admin/commission-rules/${id}`);
			toast.success('কমিশন রুল মুছে ফেলা হয়েছে');
			await loadRules();
		} catch {
			toast.error('মুছতে ব্যর্থ');
		}
	}

	function editRule(rule: CommissionRule) {
		form = {
			name: rule.name,
			rule_type: rule.rule_type,
			commission_pct: rule.commission_pct,
			service_fee: rule.service_fee,
			min_order: rule.min_order,
			priority: rule.priority
		};
		editingId = rule.id;
		showForm = true;
	}

	const ruleTypeMap: Record<string, string> = {
		global: 'গ্লোবাল',
		zone: 'জোন',
		merchant: 'মার্চেন্ট',
		category: 'ক্যাটাগরি'
	};

	onMount(loadRules);
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-violet-100 flex items-center justify-center">
				<BadgeDollarSign class="w-5 h-5 text-[#5B4DFF]" />
			</div>
			<div>
				<h2 class="text-lg font-bold text-slate-900">কমিশন রুলস</h2>
				<p class="text-sm text-slate-500">জোন, মার্চেন্ট, ক্যাটাগরি ভিত্তিক কমিশন সেটআপ</p>
			</div>
		</div>
		<div class="flex gap-2">
			<Button variant="outline" size="sm" onclick={loadRules}>
				<RefreshCw class="w-4 h-4 mr-1" /> রিফ্রেশ
			</Button>
			<Button size="sm" onclick={() => { resetForm(); showForm = true; }}>
				<Plus class="w-4 h-4 mr-1" /> নতুন রুল
			</Button>
		</div>
	</div>

	{#if showForm}
		<Card>
			<CardHeader>
				<CardTitle>{editingId ? 'রুল এডিট' : 'নতুন কমিশন রুল'}</CardTitle>
			</CardHeader>
			<CardContent>
				<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">নাম</label>
						<Input bind:value={form.name} placeholder="রুলের নাম" />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">ধরন</label>
						<select bind:value={form.rule_type} class="w-full h-10 rounded-md border border-input bg-background px-3 text-sm">
							<option value="global">গ্লোবাল</option>
							<option value="zone">জোন</option>
							<option value="merchant">মার্চেন্ট</option>
							<option value="category">ক্যাটাগরি</option>
						</select>
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">কমিশন %</label>
						<Input type="number" bind:value={form.commission_pct} min={0} max={100} step={0.5} />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">সার্ভিস ফি (পয়সা)</label>
						<Input type="number" bind:value={form.service_fee} min={0} />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">মিনিমাম অর্ডার (পয়সা)</label>
						<Input type="number" bind:value={form.min_order} min={0} />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">প্রায়রিটি</label>
						<Input type="number" bind:value={form.priority} />
					</div>
				</div>
				<div class="flex gap-2 mt-4">
					<Button onclick={saveRule}>
						<Save class="w-4 h-4 mr-1" /> {editingId ? 'আপডেট' : 'সেভ'}
					</Button>
					<Button variant="outline" onclick={resetForm}>
						<X class="w-4 h-4 mr-1" /> বাতিল
					</Button>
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
			{:else if rules.length === 0}
				<div class="text-center py-12 text-slate-500">কোনো কমিশন রুল নেই</div>
			{:else}
				<Table.Root>
					<Table.Header>
						<Table.Row>
							<Table.Head>নাম</Table.Head>
							<Table.Head>ধরন</Table.Head>
							<Table.Head>কমিশন %</Table.Head>
							<Table.Head>সার্ভিস ফি</Table.Head>
							<Table.Head>প্রায়রিটি</Table.Head>
							<Table.Head>স্ট্যাটাস</Table.Head>
							<Table.Head class="text-right">অ্যাকশন</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each rules as rule}
							<Table.Row>
								<Table.Cell class="font-medium">{rule.name}</Table.Cell>
								<Table.Cell>
									<Badge variant="outline">{ruleTypeMap[rule.rule_type] || rule.rule_type}</Badge>
								</Table.Cell>
								<Table.Cell>{rule.commission_pct}%</Table.Cell>
								<Table.Cell>৳{(rule.service_fee / 100).toFixed(2)}</Table.Cell>
								<Table.Cell>{rule.priority}</Table.Cell>
								<Table.Cell>
									<button onclick={() => toggleActive(rule)} class="cursor-pointer">
										{#if rule.is_active}
											<Badge class="bg-emerald-100 text-emerald-700">সক্রিয়</Badge>
										{:else}
											<Badge variant="secondary">নিষ্ক্রিয়</Badge>
										{/if}
									</button>
								</Table.Cell>
								<Table.Cell class="text-right">
									<div class="flex items-center justify-end gap-1">
										<Button variant="ghost" size="icon" onclick={() => editRule(rule)}>
											<Pencil class="w-4 h-4" />
										</Button>
										<Button variant="ghost" size="icon" onclick={() => deleteRule(rule.id)} class="text-rose-600">
											<Trash2 class="w-4 h-4" />
										</Button>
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
