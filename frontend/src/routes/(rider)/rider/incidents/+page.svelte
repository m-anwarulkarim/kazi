<script lang="ts">
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { AlertTriangle, Loader2, Plus, Clock, CheckCircle2, ShieldAlert } from 'lucide-svelte';
	import type { DeliveryIncident } from '../_lib/types';

	let incidents = $state<DeliveryIncident[]>([]);
	let loading = $state(true);
	let submitting = $state(false);
	let showForm = $state(false);

	let formOrderId = $state('');
	let formType = $state('safety_issue');
	let formSeverity = $state('medium');
	let formDescription = $state('');

	const bn = $derived(i18n.isBangla);

	const incidentTypes = [
		{ value: 'safety_issue', label: { en: 'Safety Issue', bn: 'নিরাপত্তা সমস্যা' } },
		{ value: 'vehicle_breakdown', label: { en: 'Vehicle Breakdown', bn: 'গাড়ি বিকল' } },
		{ value: 'accident', label: { en: 'Accident', bn: 'দুর্ঘটনা' } },
		{ value: 'package_damage', label: { en: 'Package Damage', bn: 'প্যাকেজ ক্ষতি' } },
		{ value: 'customer_dispute', label: { en: 'Customer Dispute', bn: 'কাস্টমার বিরোধ' } },
		{ value: 'route_blocked', label: { en: 'Route Blocked', bn: 'রাস্তা বন্ধ' } },
		{ value: 'other', label: { en: 'Other', bn: 'অন্যান্য' } }
	];

	const severityLevels = [
		{ value: 'low', label: { en: 'Low', bn: 'কম' }, color: 'text-blue-600 bg-blue-50' },
		{ value: 'medium', label: { en: 'Medium', bn: 'মাঝারি' }, color: 'text-amber-600 bg-amber-50' },
		{ value: 'high', label: { en: 'High', bn: 'বেশি' }, color: 'text-orange-600 bg-orange-50' },
		{ value: 'critical', label: { en: 'Critical', bn: 'জরুরি' }, color: 'text-rose-600 bg-rose-50' }
	];

	function getStatusColor(status: string): string {
		switch (status) {
			case 'resolved': return 'text-emerald-600 bg-emerald-50';
			case 'investigating': return 'text-blue-600 bg-blue-50';
			case 'escalated': return 'text-rose-600 bg-rose-50';
			default: return 'text-amber-600 bg-amber-50';
		}
	}

	function getStatusIcon(status: string) {
		switch (status) {
			case 'resolved': return CheckCircle2;
			case 'investigating': return Clock;
			case 'escalated': return ShieldAlert;
			default: return AlertTriangle;
		}
	}

	function getSeverityColor(severity: string): string {
		return severityLevels.find(s => s.value === severity)?.color ?? 'text-slate-600 bg-slate-50';
	}

	async function loadIncidents() {
		try {
			loading = true;
			const res = await api.get<DeliveryIncident[]>('/logistics/drivers/incidents');
			if (res.success && Array.isArray(res.data)) {
				incidents = res.data;
			}
		} catch (err) {
			console.error('Failed to load incidents:', err);
		} finally {
			loading = false;
		}
	}

	async function submitIncident() {
		if (!formDescription.trim()) {
			toast.error(bn ? 'বিবরণ লিখুন' : 'Please provide a description');
			return;
		}

		submitting = true;
		try {
			const body: Record<string, unknown> = {
				type: formType,
				severity: formSeverity,
				description: formDescription.trim()
			};
			if (formOrderId.trim()) {
				body.order_id = formOrderId.trim();
			}
			if (navigator.geolocation) {
				try {
					const pos = await new Promise<GeolocationPosition>((resolve, reject) =>
						navigator.geolocation.getCurrentPosition(resolve, reject, { enableHighAccuracy: true, timeout: 5000 })
					);
					body.lat = pos.coords.latitude;
					body.lng = pos.coords.longitude;
				} catch {
					// GPS is optional for incident reports
				}
			}

			const res = await api.post('/logistics/drivers/incidents', body);
			if (res.success) {
				toast.success(bn ? 'ইনসিডেন্ট রিপোর্ট করা হয়েছে' : 'Incident reported');
				formOrderId = '';
				formType = 'safety_issue';
				formSeverity = 'medium';
				formDescription = '';
				showForm = false;
				await loadIncidents();
			} else {
				toast.error(res.message || res.error || 'Failed');
			}
		} catch (err: unknown) {
			toast.error(formatApiError(err, bn ? 'রিপোর্ট করতে ব্যর্থ' : 'Failed to report'));
		} finally {
			submitting = false;
		}
	}

	function formatDate(iso: string): string {
		try {
			return new Date(iso).toLocaleDateString(bn ? 'bn-BD' : 'en-US', {
				day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit'
			});
		} catch {
			return iso;
		}
	}

	onMount(loadIncidents);
</script>

<div class="space-y-5 max-w-3xl">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-lg font-black text-slate-900 tracking-tight">
				{bn ? 'ডেলিভারি ইনসিডেন্ট' : 'Delivery Incidents'}
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{bn ? 'সমস্যা রিপোর্ট করুন এবং আপনার রিপোর্টের স্ট্যাটাস দেখুন' : 'Report issues and track your reports'}
			</p>
		</div>
		<button
			type="button"
			onclick={() => (showForm = !showForm)}
			class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-rose-500 hover:bg-rose-600 text-white text-xs font-bold transition-colors"
		>
			<Plus class="w-3.5 h-3.5" />
			{bn ? 'রিপোর্ট করুন' : 'Report'}
		</button>
	</div>

	{#if showForm}
		<div class="p-5 rounded-2xl bg-white border border-rose-200 shadow-sm space-y-4">
			<h2 class="text-sm font-bold text-slate-800">{bn ? 'নতুন ইনসিডেন্ট রিপোর্ট' : 'New Incident Report'}</h2>

			<div class="grid grid-cols-2 gap-3">
				<div>
					<label for="inc-type" class="block text-xs font-semibold text-slate-600 mb-1">
						{bn ? 'ধরন' : 'Type'}
					</label>
					<select
						id="inc-type"
						bind:value={formType}
						class="w-full px-3 py-2 rounded-xl border border-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-rose-300 focus:border-rose-400"
					>
						{#each incidentTypes as iType}
							<option value={iType.value}>{bn ? iType.label.bn : iType.label.en}</option>
						{/each}
					</select>
				</div>
				<div>
					<label for="inc-severity" class="block text-xs font-semibold text-slate-600 mb-1">
						{bn ? 'গুরুত্ব' : 'Severity'}
					</label>
					<select
						id="inc-severity"
						bind:value={formSeverity}
						class="w-full px-3 py-2 rounded-xl border border-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-rose-300 focus:border-rose-400"
					>
						{#each severityLevels as sev}
							<option value={sev.value}>{bn ? sev.label.bn : sev.label.en}</option>
						{/each}
					</select>
				</div>
			</div>

			<div>
				<label for="inc-order" class="block text-xs font-semibold text-slate-600 mb-1">
					{bn ? 'অর্ডার আইডি (ঐচ্ছিক)' : 'Order ID (optional)'}
				</label>
				<input
					id="inc-order"
					type="text"
					bind:value={formOrderId}
					placeholder={bn ? 'অর্ডার আইডি দিন' : 'Enter order ID'}
					class="w-full px-3 py-2 rounded-xl border border-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-rose-300 focus:border-rose-400"
				/>
			</div>

			<div>
				<label for="inc-desc" class="block text-xs font-semibold text-slate-600 mb-1">
					{bn ? 'বিবরণ' : 'Description'} *
				</label>
				<textarea
					id="inc-desc"
					bind:value={formDescription}
					rows="3"
					placeholder={bn ? 'কী ঘটেছে তা বিস্তারিত লিখুন...' : 'Describe what happened...'}
					class="w-full px-3 py-2 rounded-xl border border-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-rose-300 focus:border-rose-400 resize-none"
				></textarea>
			</div>

			<div class="flex items-center gap-2 pt-1">
				<button
					type="button"
					onclick={submitIncident}
					disabled={submitting}
					class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-rose-500 hover:bg-rose-600 disabled:opacity-50 text-white text-xs font-bold transition-colors"
				>
					{#if submitting}<Loader2 class="w-3.5 h-3.5 animate-spin" />{/if}
					{bn ? 'জমা দিন' : 'Submit'}
				</button>
				<button
					type="button"
					onclick={() => (showForm = false)}
					class="px-4 py-2.5 rounded-xl bg-slate-100 hover:bg-slate-200 text-slate-700 text-xs font-bold transition-colors"
				>
					{bn ? 'বাতিল' : 'Cancel'}
				</button>
			</div>
		</div>
	{/if}

	{#if loading}
		<div class="flex items-center justify-center py-16">
			<Loader2 class="w-6 h-6 text-rose-500 animate-spin" />
		</div>
	{:else if incidents.length === 0}
		<div class="flex flex-col items-center justify-center py-16 text-center">
			<div class="w-14 h-14 rounded-2xl bg-emerald-50 flex items-center justify-center mb-3">
				<CheckCircle2 class="w-6 h-6 text-emerald-500" />
			</div>
			<p class="text-sm font-bold text-slate-700">{bn ? 'কোনো ইনসিডেন্ট নেই' : 'No incidents'}</p>
			<p class="text-xs text-slate-500 mt-1 max-w-xs">
				{bn ? 'আপনার কোনো ইনসিডেন্ট রিপোর্ট নেই — শুভ কামনা!' : 'You have no incident reports — keep up the good work!'}
			</p>
		</div>
	{:else}
		<div class="space-y-2.5">
			{#each incidents as incident (incident.id)}
				{@const StatusIcon = getStatusIcon(incident.status)}
				<div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
					<div class="flex items-start gap-3">
						<div class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0 {getStatusColor(incident.status)}">
							<StatusIcon class="w-[18px] h-[18px]" />
						</div>

						<div class="flex-1 min-w-0">
							<div class="flex items-center gap-2 flex-wrap">
								<p class="text-sm font-bold text-slate-800">
									{#each incidentTypes.filter(t => t.value === incident.type) as matchedType}
										{bn ? matchedType.label.bn : matchedType.label.en}
									{:else}
										{incident.type}
									{/each}
								</p>
								<span class="text-[10px] font-bold px-2 py-0.5 rounded-full {getSeverityColor(incident.severity)}">
									{#each severityLevels.filter(s => s.value === incident.severity) as matchedSev}
										{bn ? matchedSev.label.bn : matchedSev.label.en}
									{:else}
										{incident.severity}
									{/each}
								</span>
								<span class="text-[10px] font-bold px-2 py-0.5 rounded-full {getStatusColor(incident.status)}">
									{incident.status}
								</span>
							</div>

							{#if incident.description}
								<p class="text-xs text-slate-600 mt-1 line-clamp-2">{incident.description}</p>
							{/if}

							<div class="flex items-center gap-3 mt-2 text-[11px] text-slate-400">
								<span>{formatDate(incident.created_at)}</span>
								{#if incident.order_id}
									<span>#{incident.order_id.slice(0, 8)}</span>
								{/if}
							</div>

							{#if incident.resolution}
								<div class="mt-2 p-2.5 rounded-lg bg-emerald-50 border border-emerald-100">
									<p class="text-xs text-emerald-700 font-medium">
										{bn ? 'সমাধান:' : 'Resolution:'} {incident.resolution}
									</p>
								</div>
							{/if}
						</div>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
