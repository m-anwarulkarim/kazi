<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import type { SettingGroupSchema } from '$lib/config/settings-schemas';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Save,
		RefreshCw,
		CheckCircle2,
		Settings,
		Eye,
		EyeOff,
		RotateCcw,
		Copy,
		Zap,
		ExternalLink,
		Receipt,
		AlertCircle
	} from 'lucide-svelte';

	let { schema }: { schema: SettingGroupSchema } = $props();

	let values = $state<Record<string, any>>({});
	let initialSnapshot = $state('');
	let loading = $state(true);
	let saving = $state(false);
	let testing = $state(false);
	let lastSaved = $state(false);
	let testResult = $state<{ ok: boolean; msg: string } | null>(null);
	let revealedPasswords = $state<Record<string, boolean>>({});

	let isDirty = $derived(initialSnapshot !== '' && JSON.stringify(values) !== initialSnapshot);

	function buildDefaults(): Record<string, any> {
		const init: Record<string, any> = {};
		for (const f of schema.fields) {
			init[f.key] = f.defaultValue;
		}
		return init;
	}

	async function loadSettings() {
		const defaults = buildDefaults();
		values = { ...defaults };
		loading = true;
		testResult = null;
		try {
			const res = await api.get<Record<string, any>>(`/admin/system-settings/${schema.group}`);
			if (res.success && res.data && Object.keys(res.data).length > 0) {
				values = { ...defaults, ...res.data };
				lastSaved = true;
			}
		} catch {
			// keep defaults
		} finally {
			initialSnapshot = JSON.stringify(values);
			loading = false;
		}
	}

	function normalizePayload(): Record<string, any> {
		const out: Record<string, any> = {};
		for (const f of schema.fields) {
			const v = values[f.key];
			if (f.type === 'number') {
				out[f.key] = Number(v) || 0;
			} else if (f.type === 'boolean') {
				out[f.key] = Boolean(v);
			} else {
				out[f.key] = v ?? '';
			}
		}
		return out;
	}

	async function saveSettings() {
		saving = true;
		lastSaved = false;
		try {
			const payload = normalizePayload();
			const res = await api.put(`/admin/system-settings/${schema.group}`, payload);
			if (res.success) {
				values = { ...payload };
				initialSnapshot = JSON.stringify(values);
				lastSaved = true;
				toast.success(`${schema.title} saved successfully!`);
			} else {
				toast.error(res.error || res.message || 'Failed to save');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Could not connect to server');
		} finally {
			saving = false;
		}
	}

	async function runDiagnosticTest() {
		testing = true;
		testResult = null;
		try {
			const res = await api.post<any>(`/admin/system-settings/${schema.group}/test`, {});
			if (res.success) {
				testResult = { ok: true, msg: res.message || 'Configuration is active and valid!' };
				toast.success(testResult.msg);
			} else {
				testResult = { ok: false, msg: res.error || res.message || 'Test failed' };
				toast.error(testResult.msg);
			}
		} catch (e: any) {
			testResult = { ok: false, msg: e?.message || 'Test failed' };
			toast.error(testResult.msg);
		} finally {
			testing = false;
		}
	}

	function resetToDefaults() {
		if (!confirm('Reset all fields to default values? (Click Save afterwards to apply)')) return;
		values = buildDefaults();
		toast.info('Default values loaded — click Save to keep changes');
	}

	function copySnippet(text: string) {
		const finalVal = text.startsWith('/') && typeof window !== 'undefined'
			? `${window.location.origin}${text}`
			: text;
		navigator.clipboard?.writeText(finalVal);
		toast.success('Copied to clipboard!');
	}

	onMount(loadSettings);
</script>

<svelte:head>
	<title>{schema.title} | KAZI Admin</title>
</svelte:head>

<div class="max-w-4xl mx-auto space-y-6">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 border-b border-slate-200/80">
		<div>
			<a href="/admin/settings" class="inline-flex items-center gap-1.5 text-xs font-bold text-[#5B4DFF] hover:underline mb-2">
				<ArrowLeft class="w-3.5 h-3.5" /> Back to all settings
			</a>
			<h1 class="text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2">
				<Settings class="w-6 h-6 text-[#5B4DFF]" />
				<span>{schema.title}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">{schema.description}</p>
		</div>
		<div class="flex items-center flex-wrap gap-2">
			<Button variant="outline" size="sm" onclick={resetToDefaults} disabled={loading || saving} class="rounded-xl text-xs cursor-pointer">
				<RotateCcw class="w-3.5 h-3.5 mr-1" /> Reset Defaults
			</Button>
			{#if schema.testLabel}
				<Button variant="outline" size="sm" onclick={runDiagnosticTest} disabled={testing || loading} class="rounded-xl text-xs border-violet-200 text-[#5B4DFF] hover:bg-violet-50 cursor-pointer">
					<Zap class="w-3.5 h-3.5 mr-1 {testing ? 'animate-pulse' : ''}" /> {testing ? 'Testing...' : schema.testLabel}
				</Button>
			{/if}
			<Button size="sm" onclick={saveSettings} disabled={saving || loading} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer">
				<Save class="w-3.5 h-3.5 mr-1.5" /> {saving ? 'Saving...' : 'Save Changes'}
			</Button>
		</div>
	</div>

	{#if testResult}
		<div class="p-4 rounded-2xl border flex items-start gap-2.5 text-xs font-medium {testResult.ok ? 'bg-emerald-50 border-emerald-200 text-emerald-800' : 'bg-rose-50 border-rose-200 text-rose-800'}">
			{#if testResult.ok}
				<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0 mt-0.5" />
			{:else}
				<AlertCircle class="w-4 h-4 text-rose-600 shrink-0 mt-0.5" />
			{/if}
			<span>{testResult.msg}</span>
		</div>
	{/if}

	{#if schema.snippets && schema.snippets.length > 0}
		<Card class="rounded-2xl border-violet-200/80 bg-violet-50/40">
			<CardContent class="p-4 space-y-3">
				{#each schema.snippets as snip}
					<div>
						<div class="text-[11px] font-bold text-slate-700 mb-1">{snip.label}</div>
						<div class="flex items-center gap-2">
							<code class="flex-1 px-3 py-2 rounded-xl bg-white border border-slate-200 text-xs font-mono text-slate-800 overflow-x-auto">
								{snip.value.startsWith('/') && typeof window !== 'undefined' ? `${window.location.origin}${snip.value}` : snip.value}
							</code>
							<Button variant="outline" size="sm" onclick={() => copySnippet(snip.value)} class="rounded-xl text-xs shrink-0 cursor-pointer">
								<Copy class="w-3.5 h-3.5 mr-1" /> Copy
							</Button>
						</div>
						{#if snip.hint}<p class="text-[10px] text-slate-500 mt-1">{snip.hint}</p>{/if}
					</div>
				{/each}
			</CardContent>
		</Card>
	{/if}

	<Card class="rounded-3xl border-slate-200/80 shadow-xs">
		<CardHeader class="border-b border-slate-100 pb-4">
			<CardTitle class="text-sm font-bold flex items-center justify-between flex-wrap gap-2">
				<span>{schema.englishTitle}</span>
				<div class="flex items-center gap-2">
					{#if isDirty}
						<Badge class="bg-amber-100 text-amber-700 text-[10px] font-bold">Unsaved changes</Badge>
					{:else if lastSaved}
						<span class="text-xs text-emerald-600 inline-flex items-center gap-1 font-semibold">
							<CheckCircle2 class="w-3.5 h-3.5" /> Saved to database
						</span>
					{/if}
					{#if schema.relatedLink}
						<a href={schema.relatedLink.href} class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] hover:underline">
							{schema.relatedLink.label} <ExternalLink class="w-3 h-3" />
						</a>
					{/if}
				</div>
			</CardTitle>
		</CardHeader>
		<CardContent class="p-6 space-y-5">
			{#if loading}
				<div class="py-12 text-center text-xs text-slate-400">
					<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
					Loading configuration...
				</div>
			{:else}
				{#each schema.fields as field}
					{#if field.type === 'boolean'}
						<div class="flex items-center justify-between gap-4 p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/50 border border-slate-200/70">
							<div>
								<p class="text-xs font-bold text-slate-900 dark:text-white">{field.label}</p>
								{#if field.hint}<p class="text-[11px] text-slate-500 mt-0.5">{field.hint}</p>{/if}
							</div>
							<Switch
								checked={Boolean(values[field.key])}
								onCheckedChange={(v) => (values[field.key] = v)}
							/>
						</div>
					{:else if field.type === 'select'}
						<div class="space-y-1.5">
							<label for="sf-{field.key}" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">{field.label}</label>
							<select
								id="sf-{field.key}"
								bind:value={values[field.key]}
								class="w-full h-11 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm"
							>
								{#each field.options || [] as opt}
									<option value={opt.value}>{opt.label}</option>
								{/each}
							</select>
							{#if field.hint}<p class="text-[11px] text-slate-400">{field.hint}</p>{/if}
						</div>
					{:else if field.type === 'textarea'}
						<div class="space-y-1.5">
							<label for="sf-{field.key}" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">{field.label}</label>
							<textarea
								id="sf-{field.key}"
								bind:value={values[field.key]}
								rows="3"
								placeholder={field.placeholder || ''}
								class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-sm"
							></textarea>
							{#if field.hint}<p class="text-[11px] text-slate-400">{field.hint}</p>{/if}
						</div>
					{:else if field.type === 'password'}
						<div class="space-y-1.5">
							<label for="sf-{field.key}" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">{field.label}</label>
							<div class="relative">
								<input
									id="sf-{field.key}"
									type={revealedPasswords[field.key] ? 'text' : 'password'}
									bind:value={values[field.key]}
									placeholder={field.placeholder || '••••••••••••'}
									class="w-full h-11 pl-3.5 pr-10 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-sm font-mono"
								/>
								<button
									type="button"
									onclick={() => (revealedPasswords[field.key] = !revealedPasswords[field.key])}
									class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 cursor-pointer"
								>
									{#if revealedPasswords[field.key]}
										<EyeOff class="w-4 h-4" />
									{:else}
										<Eye class="w-4 h-4" />
									{/if}
								</button>
							</div>
							{#if field.hint}<p class="text-[11px] text-slate-400">{field.hint}</p>{/if}
						</div>
					{:else}
						<div class="space-y-1.5">
							<label for="sf-{field.key}" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">{field.label}</label>
							<input
								id="sf-{field.key}"
								type={field.type}
								bind:value={values[field.key]}
								placeholder={field.placeholder || ''}
								class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-sm"
							/>
							{#if field.hint}<p class="text-[11px] text-slate-400">{field.hint}</p>{/if}
						</div>
					{/if}
				{/each}
			{/if}
		</CardContent>
	</Card>

	{#if schema.group === 'invoices' && !loading}
		<Card class="rounded-3xl border-slate-200/80 bg-slate-50/70">
			<CardHeader class="pb-2">
				<CardTitle class="text-xs font-bold text-slate-600 flex items-center gap-1.5">
					<Receipt class="w-4 h-4 text-[#5B4DFF]" /> Live Thermal Receipt Preview ({values.printer_width || '80mm'})
				</CardTitle>
			</CardHeader>
			<CardContent class="p-5 flex justify-center">
				<div class="w-72 bg-white border border-dashed border-slate-300 rounded-xl p-4 font-mono text-[11px] text-slate-800 space-y-2 shadow-xs">
					<div class="text-center border-b border-dashed border-slate-300 pb-2">
						<div class="font-black text-sm">{values.company_legal_name || 'KAZI Technologies Ltd.'}</div>
						<div class="text-[10px] text-slate-500">{values.company_address || 'Dhaka, Bangladesh'}</div>
						<div class="text-[10px] text-slate-500">BIN: {values.bin_vat_number || 'N/A'} · Tel: {values.support_phone || '16999'}</div>
					</div>
					<div class="flex justify-between text-[10px]">
						<span>Inv: {values.invoice_prefix || 'INV-KZ'}-00421</span>
						<span>{new Date().toLocaleDateString('en-GB')}</span>
					</div>
					<div class="border-y border-dashed border-slate-300 py-1.5 space-y-1">
						<div class="flex justify-between"><span>1x Special Kacchi</span><span>{country.currencySymbol}380.00</span></div>
						<div class="flex justify-between"><span>Delivery Fee</span><span>{country.currencySymbol}40.00</span></div>
						{#if values.show_vat_breakdown}
							<div class="flex justify-between text-slate-500"><span>VAT (5%)</span><span>{country.currencySymbol}19.00</span></div>
						{/if}
					</div>
					<div class="flex justify-between font-black text-xs">
						<span>TOTAL</span><span>{country.currencySymbol}439.00</span>
					</div>
					{#if values.show_qr_code}
						<div class="text-center pt-1 text-[9px] text-slate-400">[ ■ QR: Track Order ]</div>
					{/if}
					<div class="text-center text-[10px] text-slate-500 pt-1 border-t border-dashed border-slate-300">
						{values.footer_note || 'Thank you!'}
					</div>
				</div>
			</CardContent>
		</Card>
	{/if}
</div>
