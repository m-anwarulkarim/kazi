<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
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
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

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
	let searchQuery = $state('');

	const filteredAlerts = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return alerts;
		return alerts.filter(
			(a) =>
				(a.id ?? '').toLowerCase().includes(q) ||
				(a.title ?? '').toLowerCase().includes(q) ||
				(a.alert_type ?? '').toLowerCase().includes(q) ||
				(a.severity ?? '').toLowerCase().includes(q) ||
				(a.description ?? '').toLowerCase().includes(q) ||
				(a.metric_name ?? '').toLowerCase().includes(q) ||
				(a.is_acknowledged ? 'acknowledged' : 'unacknowledged').includes(q)
		);
	});

	async function loadAlerts() {
		loading = true;
		try {
			const params = filter ? `?acknowledged=${filter}` : '';
			const res = await api.get(`/admin/anomaly-alerts${params}`);
			alerts = (res.data as AnomalyAlert[]) || [];
		} catch {
			toast.error(t('ui_failed_to_load_alerts'));
		} finally {
			loading = false;
		}
	}

	async function acknowledge(id: string) {
		try {
			await api.put(`/admin/anomaly-alerts/${id}/acknowledge`);
			toast.success(t('ui_alert_acknowledged_successfully'));
			await loadAlerts();
		} catch {
			toast.error(t('ui_failed_to_acknowledge_alert'));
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
				return t('ui_critical');
			case 'warning':
				return t('ui_warning');
			case 'info':
				return t('ui_info');
			default:
				return sev;
		}
	}

	function getTypeLabel(type: string): string {
		switch (type) {
			case 'order_drop':
				return t('ui_order_drop');
			case 'revenue_drop':
				return t('ui_revenue_drop');
			case 'driver_shortage':
				return t('ui_rider_shortage');
			case 'high_cancel_rate':
				return t('ui_high_cancellation_rate');
			case 'delivery_delay':
				return t('ui_delivery_delay');
			default:
				return type;
		}
	}

	let unacknowledgedCount = $derived(alerts.filter(a => !a.is_acknowledged).length);

	onMount(loadAlerts);
</script>

<svelte:head>
	<title>{t('ui_anomaly_alerts_kazi_admin')}</title>
</svelte:head>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-rose-100 flex items-center justify-center">
				<Activity class="w-5 h-5 text-rose-600" />
			</div>
			<div>
				<h2 class="text-lg font-bold text-slate-900">{t('admin_nav_anomaly_alerts')}</h2>
				<p class="text-sm text-slate-500">{t('ui_system_anomaly_metrics_health_monitor')}</p>
			</div>
			{#if unacknowledgedCount > 0}
				<Badge class="bg-rose-600 text-white animate-pulse">{unacknowledgedCount} {t('new_3')}</Badge>
			{/if}
		</div>
		<div class="flex gap-2">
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

	<SearchToolbar bind:value={searchQuery} placeholder="Search alerts by title, type, severity..." resultCount={filteredAlerts.length} totalCount={alerts.length}>
		{#snippet filters()}
			<select bind:value={filter} onchange={loadAlerts} class="h-10 rounded-xl border border-slate-200 bg-slate-50 px-3 text-xs font-medium focus-visible:ring-[#5B4DFF] dark:bg-slate-800 dark:border-slate-700">
				<option value="">{t('filter_all')}</option>
				<option value="false">{t('ui_unacknowledged')}</option>
				<option value="true">{t('ui_acknowledged')}</option>
			</select>
		{/snippet}
	</SearchToolbar>

	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if filteredAlerts.length === 0}
		<Card>
			<CardContent class="text-center py-12 text-slate-500 space-y-3">
				<CheckCircle2 class="w-12 h-12 mx-auto text-emerald-300" />
				{#if searchQuery.trim().length > 0}
					<p class="text-sm font-semibold text-slate-700">No matching alerts found</p>
					<p class="text-xs text-slate-400">Try a different search term or clear the search filter.</p>
					<Button variant="outline" size="sm" onclick={() => (searchQuery = '')}>
						Clear search
					</Button>
				{:else}
					<p>{t('ui_no_anomalies_detected_all_systems_healthy')}</p>
				{/if}
			</CardContent>
		</Card>
	{:else}
		<div class="space-y-3">
			{#each filteredAlerts as alert}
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
											<Badge variant="secondary"><CheckCircle2 class="w-3 h-3 mr-1 inline" /> {t('ui_acknowledged_2')}</Badge>
										{/if}
									</div>
									<h3 class="font-semibold text-slate-900">{alert.title}</h3>
									{#if alert.description}
										<p class="text-sm text-slate-500 mt-1">{alert.description}</p>
									{/if}
									{#if alert.metric_name}
										<p class="text-xs text-slate-400 mt-1">
											{alert.metric_name}: {t('ui_expected')} {alert.expected_value?.toFixed(1)} → {t('ui_actual_2')} {alert.actual_value?.toFixed(1)}
										</p>
									{/if}
									<p class="text-xs text-slate-400 mt-1 flex items-center gap-1">
										<Clock class="w-3 h-3" /> {new Date(alert.created_at).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}
									</p>
								</div>
							</div>
							{#if !alert.is_acknowledged}
								<Button size="sm" variant="outline" onclick={() => acknowledge(alert.id)}>
									<CheckCircle2 class="w-4 h-4 mr-1" /> {t('ui_acknowledge')}
								</Button>
							{/if}
						</div>
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>
