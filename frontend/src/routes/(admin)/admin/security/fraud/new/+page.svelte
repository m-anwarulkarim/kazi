<script lang="ts">
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { t } from '$lib/i18n/index.svelte.js';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { getRiskPillClass } from '../helpers';
	import {
		fieldErrorClass,
		mapApiErrorToField,
		sanitizeErrorMessage,
		scrollToFirstError,
		type FieldErrors
	} from '$lib/utils/form-errors';
	import { toast } from 'svelte-sonner';
	import { ShieldAlert, AlertTriangle } from 'lucide-svelte';

	let alertType = $state('manual_flag');
	let riskScore = $state(75);
	let ip = $state('');
	let rule = $state('');
	let note = $state('');
	let saving = $state(false);
	let fieldErrors = $state<FieldErrors>({});

	const IPV4_OR_V6 = /^([0-9a-fA-F:.]{3,45})$/;

	async function handleSubmit() {
		if (saving) return;
		const errs: FieldErrors = {};
		const numScore = Number(riskScore);
		if (!alertType.trim()) {
			errs.alert_type = 'Please select an alert type.';
		}
		if (!Number.isFinite(numScore) || numScore < 0 || numScore > 100) {
			errs.risk_score = 'Risk score must be between 0 and 100.';
		}
		if (ip.trim() && !IPV4_OR_V6.test(ip.trim())) {
			errs.ip = 'Please enter a valid IPv4 or IPv6 address.';
		}
		fieldErrors = errs;
		if (Object.keys(errs).length > 0) {
			toast.error(Object.values(errs)[0]);
			void scrollToFirstError(errs, ['alert_type', 'risk_score', 'ip', 'rule', 'note']);
			return;
		}

		const clampedScore = Math.max(0, Math.min(100, Math.round(numScore)));
		const details: Record<string, string> = {};
		if (ip.trim()) details.ip = ip.trim();
		if (rule.trim()) details.rule = rule.trim();
		if (note.trim()) details.note = note.trim();

		saving = true;
		try {
			const res = await api.post('/admin/fraud/alerts', {
				alert_type: alertType,
				risk_score: clampedScore,
				details
			});
			if (res.success) {
				toast.success(t('new_manual_fraud_alert_added'));
				await goto('/admin/security/fraud');
			} else {
				const msg = sanitizeErrorMessage(res.error || res.message, t('failed_to_create_manual_alert'));
				const mapped = mapApiErrorToField(msg, {
					alert_type: /alert.?type/i,
					risk_score: /risk|score/i,
					ip: /\bip\b/i
				});
				if (mapped) {
					fieldErrors = { [mapped.field]: mapped.message };
					void scrollToFirstError(fieldErrors);
				}
				toast.error(msg);
			}
		} catch (err) {
			const msg = sanitizeErrorMessage(
				err instanceof ApiError ? err.message : (err as Error)?.message,
				t('failed_to_communicate_with_server')
			);
			toast.error(msg);
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Create Manual Fraud Alert | KAZI Admin</title>
</svelte:head>

<EntityFormLayout
	title={t('create_new_manual_fraud_alert')}
	subtitle={t('manually_flag_suspicious_orders_ips_or_behaviors')}
	backHref="/admin/security/fraud"
	backLabel="Back to Fraud Shield"
	submitLabel={t('create_alert')}
	{saving}
	formId="manual-fraud-alert-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-5">
			<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
				<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-rose-100 text-rose-600">
					<ShieldAlert class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900">Alert Classification &amp; Risk</h2>
					<p class="text-[11px] text-slate-500">Define the fraud vector, severity score, and supporting evidence</p>
				</div>
			</div>

			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
				<div data-field="alert_type">
					<label for="manual-alert-type" class="mb-1.5 block text-xs font-bold text-slate-700">
						{t('alert_type')} <span class="text-rose-500">*</span>
					</label>
					<select
						id="manual-alert-type"
						bind:value={alertType}
						onchange={() => (fieldErrors = { ...fieldErrors, alert_type: '' })}
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50 px-3 text-sm font-semibold text-slate-900 focus:outline-none focus:ring-2 focus:ring-rose-500/40 {fieldErrorClass(Boolean(fieldErrors.alert_type))}"
					>
						<option value="manual_flag">{t('manual_flag_manualflag')}</option>
						<option value="velocity">{t('velocity_alert_velocity')}</option>
						<option value="promo_abuse">{t('promo_abuse_promoabuse')}</option>
						<option value="high_value_cod">{t('highvalue_cod_highvaluecod')}</option>
						<option value="geo_mismatch">{t('geomismatch_geomismatch')}</option>
					</select>
					{#if fieldErrors.alert_type}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.alert_type}</p>
					{/if}
				</div>

				<div data-field="risk_score">
					<div class="mb-1.5 flex items-center justify-between">
						<label for="manual-risk-score" class="text-xs font-bold text-slate-700">
							{t('risk_score_0100')} <span class="text-rose-500">*</span>
						</label>
						<span class="rounded-md border px-2 py-0.5 font-mono text-[11px] font-black {getRiskPillClass(riskScore)}">
							{riskScore}/100
						</span>
					</div>
					<div class="flex items-center gap-3">
						<input
							id="manual-risk-score"
							type="number"
							min="0"
							max="100"
							required
							bind:value={riskScore}
							oninput={() => (fieldErrors = { ...fieldErrors, risk_score: '' })}
							class="h-10 w-24 rounded-xl border border-slate-200 bg-slate-50 px-3 font-mono text-sm font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-rose-500/40 {fieldErrorClass(Boolean(fieldErrors.risk_score))}"
						/>
						<input
							type="range"
							min="0"
							max="100"
							aria-label={t('risk_score_slider')}
							bind:value={riskScore}
							class="flex-1 cursor-pointer accent-rose-600"
						/>
					</div>
					{#if fieldErrors.risk_score}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.risk_score}</p>
					{/if}
				</div>
			</div>

			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
				<div data-field="ip">
					<label for="manual-ip" class="mb-1.5 block text-xs font-bold text-slate-700">
						{t('ip_address_optional')}
					</label>
					<input
						id="manual-ip"
						type="text"
						bind:value={ip}
						oninput={() => (fieldErrors = { ...fieldErrors, ip: '' })}
						placeholder={t('eg_103421988')}
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50 px-3 font-mono text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-rose-500/40 {fieldErrorClass(Boolean(fieldErrors.ip))}"
					/>
					{#if fieldErrors.ip}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.ip}</p>
					{/if}
				</div>

				<div data-field="rule">
					<label for="manual-rule" class="mb-1.5 block text-xs font-bold text-slate-700">
						{t('rule_code_optional')}
					</label>
					<input
						id="manual-rule"
						type="text"
						bind:value={rule}
						placeholder={t('eg_multiplecouponssameip')}
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50 px-3 font-mono text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-rose-500/40"
					/>
				</div>
			</div>

			<div data-field="note">
				<label for="manual-note" class="mb-1.5 block text-xs font-bold text-slate-700">
					{t('notes_observations_optional')}
				</label>
				<textarea
					id="manual-note"
					rows="4"
					bind:value={note}
					placeholder={t('enter_details_of_suspicious_activity')}
					class="w-full resize-none rounded-xl border border-slate-200 bg-slate-50 p-3 text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-rose-500/40"
				></textarea>
			</div>
		</section>
	{/snippet}

	{#snippet sidebar()}
		<section class="rounded-2xl border border-rose-200/80 bg-rose-50/40 p-5 space-y-3">
			<div class="flex items-center gap-2 text-rose-700">
				<AlertTriangle class="h-4 w-4" />
				<h3 class="text-xs font-black uppercase tracking-wider">Severity Guidance</h3>
			</div>
			<ul class="space-y-2 text-xs text-slate-600">
				<li><strong class="text-slate-900">0–39 (Low):</strong> Monitoring only; logged for pattern correlation.</li>
				<li><strong class="text-amber-700">40–69 (Medium):</strong> Queued for analyst review and verification.</li>
				<li><strong class="text-rose-700">70–100 (High / Critical):</strong> Triggers immediate Fraud Shield alert priority.</li>
			</ul>
		</section>
	{/snippet}
</EntityFormLayout>
