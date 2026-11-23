<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		AlertTriangle,
		Bell,
		CheckCircle2,
		RefreshCw,
		Activity,
		TrendingDown,
		Zap,
		Clock
	} from 'lucide-svelte';

	interface AnomalyAlert {
		id: string;
		alert_type: string;
		severity: string;
		title: string;
		description?: string;
		metric_name?: string;
		expected_value?: number;
		actual_value?: number;
		is_acknowledged: boolean;
		acknowledged_at?: string;
		created_at: string;
	}

	let alerts = $state<AnomalyAlert[]>([]);
	let loading = $state(true);
	let filter = $state<string>('');

	async function loadAlerts() {
		loading = true;
		try {
			const params = filter ? `?acknowledged=${filter}` : '';
			const res = await api.get(`/admin/anomaly-alerts${params}`);
			alerts = (res.data as AnomalyAlert[]) || [];
		} catch {
			toast.error(i18n.isBangla ? 'এলার্ট লোড ব্যর্থ' : 'Failed to load alerts');
		} finally {
			loading = false;
		}
	}

	async function acknowledge(id: string) {
		try {
			await api.put(`/admin/anomaly-alerts/${id}/acknowledge`);
			toast.success(i18n.isBangla ? 'এলার্ট অ্যাকনলেজ করা হয়েছে' : 'Alert acknowledged successfully');
			await loadAlerts();
		} catch {
			toast.error(i18n.isBangla ? 'অ্যাকনলেজ করতে ব্যর্থ' : 'Failed to acknowledge alert');
		}
	}

	const severityColors: Record<string, string> = {
		critical: 'bg-rose-100 text-rose-700 border-rose-200',
		warning: 'bg-amber-100 text-amber-700 border-amber-200',
		info: 'bg-blue-100 text-blue-700 border-blue-200'
	};

	function getSeverityLabel(sev: string): string {
		switch (sev) {
			case 'critical':
				return i18n.isBangla ? 'ক্রিটিক্যাল' : 'Critical';
			case 'warning':
				return i18n.isBangla ? 'সতর্কতা' : 'Warning';
			case 'info':
				return i18n.isBangla ? 'তথ্য' : 'Info';
			default:
				return sev;
		}
	}

	function getTypeLabel(type: string): string {
		switch (type) {
			case 'order_drop':
				return i18n.isBangla ? 'অর্ডার ড্রপ' : 'Order Drop';
			case 'revenue_drop':
				return i18n.isBangla ? 'রেভিনিউ ড্রপ' : 'Revenue Drop';
			case 'driver_shortage':
				return i18n.isBangla ? 'ড্রাইভার শর্টেজ' : 'Rider Shortage';
			case 'high_cancel_rate':
				return i18n.isBangla ? 'ক্যান্সেলেশন বেশি' : 'High Cancellation Rate';
			case 'delivery_delay':
				return i18n.isBangla ? 'ডেলিভারি দেরি' : 'Delivery Delay';
			default:
				return type;
		}
	}

	let unacknowledgedCount = $derived(alerts.filter(a => !a.is_acknowledged).length);

	onMount(loadAlerts);
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'অ্যানোমালি এলার্ট | KAZI Admin' : 'Anomaly Alerts | KAZI Admin'}</title>
</svelte:head>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-rose-100 flex items-center justify-center">
				<Activity class="w-5 h-5 text-rose-600" />
			</div>
			<div>
				<h2 class="text-lg font-bold text-slate-900">{i18n.isBangla ? 'অ্যানোমালি এলার্ট' : 'Anomaly Alerts'}</h2>
				<p class="text-sm text-slate-500">{i18n.isBangla ? 'সিস্টেম অ্যানোমালি ও মেট্রিক্স মনিটরিং' : 'System anomaly & metrics health monitor'}</p>
			</div>
			{#if unacknowledgedCount > 0}
				<Badge class="bg-rose-600 text-white animate-pulse">{unacknowledgedCount} {i18n.isBangla ? 'নতুন' : 'New'}</Badge>
			{/if}
		</div>
		<div class="flex gap-2">
			<select bind:value={filter} onchange={loadAlerts} class="h-9 rounded-md border border-input bg-background px-3 text-sm">
				<option value="">{i18n.isBangla ? 'সব' : 'All'}</option>
				<option value="false">{i18n.isBangla ? 'আনরিড' : 'Unacknowledged'}</option>
				<option value="true">{i18n.isBangla ? 'অ্যাকনলেজড' : 'Acknowledged'}</option>
			</select>
			<Button variant="outline" size="sm" onclick={loadAlerts}>
				<RefreshCw class="w-4 h-4" />
			</Button>
		</div>
	</div>

	<!-- Summary Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
		{#each ['critical', 'warning', 'info'] as sev}
			{@const count = alerts.filter(a => a.severity === sev && !a.is_acknowledged).length}
			<Card class="border-l-4 {sev === 'critical' ? 'border-l-rose-500' : sev === 'warning' ? 'border-l-amber-500' : 'border-l-blue-500'}">
				<CardContent class="p-4 flex items-center justify-between">
					<div>
						<p class="text-sm text-slate-500">{getSeverityLabel(sev)}</p>
						<p class="text-2xl font-bold text-slate-900">{count}</p>
					</div>
					<div class="w-10 h-10 rounded-full {sev === 'critical' ? 'bg-rose-100' : sev === 'warning' ? 'bg-amber-100' : 'bg-blue-100'} flex items-center justify-center">
						{#if sev === 'critical'}
							<Zap class="w-5 h-5 text-rose-600" />
						{:else if sev === 'warning'}
							<AlertTriangle class="w-5 h-5 text-amber-600" />
						{:else}
							<Bell class="w-5 h-5 text-blue-600" />
						{/if}
					</div>
				</CardContent>
			</Card>
		{/each}
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if alerts.length === 0}
		<Card>
			<CardContent class="text-center py-12 text-slate-500">
				<CheckCircle2 class="w-12 h-12 mx-auto mb-3 text-emerald-300" />
				{i18n.isBangla ? 'কোনো এলার্ট নেই — সব স্বাভাবিক!' : 'No anomalies detected — all systems healthy!'}
			</CardContent>
		</Card>
	{:else}
		<div class="space-y-3">
			{#each alerts as alert}
				<Card class="border {alert.is_acknowledged ? 'opacity-60' : ''} {!alert.is_acknowledged && alert.severity === 'critical' ? 'border-rose-200 bg-rose-50/50' : ''}">
					<CardContent class="p-4">
						<div class="flex items-start justify-between">
							<div class="flex gap-3">
								<div class="w-9 h-9 rounded-lg {severityColors[alert.severity] || 'bg-slate-100'} flex items-center justify-center shrink-0 mt-0.5">
									{#if alert.severity === 'critical'}
										<Zap class="w-4 h-4" />
									{:else if alert.severity === 'warning'}
										<AlertTriangle class="w-4 h-4" />
									{:else}
										<Bell class="w-4 h-4" />
									{/if}
								</div>
								<div>
									<div class="flex items-center gap-2 mb-1">
										<Badge class={severityColors[alert.severity] || 'bg-slate-100 text-slate-600'}>
											{getSeverityLabel(alert.severity)}
										</Badge>
										<Badge variant="outline">{getTypeLabel(alert.alert_type)}</Badge>
										{#if alert.is_acknowledged}
											<Badge variant="secondary"><CheckCircle2 class="w-3 h-3 mr-1 inline" /> {i18n.isBangla ? 'দেখা হয়েছে' : 'Acknowledged'}</Badge>
										{/if}
									</div>
									<h3 class="font-semibold text-slate-900">{alert.title}</h3>
									{#if alert.description}
										<p class="text-sm text-slate-500 mt-1">{alert.description}</p>
									{/if}
									{#if alert.metric_name}
										<p class="text-xs text-slate-400 mt-1">
											{alert.metric_name}: {i18n.isBangla ? 'প্রত্যাশিত' : 'expected'} {alert.expected_value?.toFixed(1)} → {i18n.isBangla ? 'প্রকৃত' : 'actual'} {alert.actual_value?.toFixed(1)}
										</p>
									{/if}
									<p class="text-xs text-slate-400 mt-1 flex items-center gap-1">
										<Clock class="w-3 h-3" /> {new Date(alert.created_at).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}
									</p>
								</div>
							</div>
							{#if !alert.is_acknowledged}
								<Button size="sm" variant="outline" onclick={() => acknowledge(alert.id)}>
									<CheckCircle2 class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'অ্যাকনলেজ' : 'Acknowledge'}
								</Button>
							{/if}
						</div>
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>
