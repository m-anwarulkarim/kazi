<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		CheckCircle2,
		AlertTriangle,
		Eye,
		EyeOff,
		Globe,
		KeyRound,
		RefreshCw,
		Save,
		ShoppingBag,
		Package,
		Gauge,
		ExternalLink,
		Loader2
	} from 'lucide-svelte';

	interface SerpApiStatus {
		has_api_key: boolean;
		credentials_hint: string;
		enable_shopping: boolean;
		enable_amazon: boolean;
		country_codes: string[];
		rate_limit_rpm: number;
		tier2_enabled: boolean;
		sync_status: string;
		last_synced_at?: string | null;
		last_error?: string | null;
	}

	interface SerpApiTestResult {
		connected: boolean;
		account_email?: string;
		plan_name?: string;
		searches_per_month?: number;
		this_month_usage?: number;
		total_searches_left?: number;
		rate_limit_rpm?: number;
		tier2_enabled?: boolean;
		last_error?: string | null;
	}

	const MARKET_OPTIONS = [
		{ code: 'GB', label: 'United Kingdom (GB)' },
		{ code: 'BD', label: 'Bangladesh (BD)' },
		{ code: 'US', label: 'United States (US)' },
		{ code: 'AE', label: 'UAE (AE)' },
		{ code: 'SA', label: 'Saudi Arabia (SA)' },
		{ code: 'DE', label: 'Germany (DE)' }
	];

	let loading = $state(true);
	let saving = $state(false);
	let testing = $state(false);
	let showKey = $state(false);

	let apiKey = $state('');
	let hasApiKey = $state(false);
	let credentialsHint = $state('');
	let enableShopping = $state(true);
	let enableAmazon = $state(false);
	let countryCodes = $state<string[]>(['GB', 'BD', 'US']);
	let rateLimitRPM = $state<number>(60);
	let tier2Enabled = $state(false);
	let syncStatus = $state('idle');
	let lastError = $state<string | null>(null);
	let testResult = $state<SerpApiTestResult | null>(null);

	function applyStatus(d: SerpApiStatus) {
		hasApiKey = Boolean(d.has_api_key);
		credentialsHint = d.credentials_hint || '';
		enableShopping = Boolean(d.enable_shopping);
		enableAmazon = Boolean(d.enable_amazon);
		countryCodes = Array.isArray(d.country_codes) && d.country_codes.length > 0 ? d.country_codes : ['GB', 'BD', 'US'];
		rateLimitRPM = Number(d.rate_limit_rpm) > 0 ? Number(d.rate_limit_rpm) : 60;
		tier2Enabled = Boolean(d.tier2_enabled);
		syncStatus = d.sync_status || 'idle';
		lastError = d.last_error || null;
	}

	async function loadStatus() {
		loading = true;
		try {
			const res = await api.get<SerpApiStatus>('/admin/sourcing/serpapi/status');
			if (res.success && res.data) {
				applyStatus(res.data);
			}
		} catch {
			toast.error('Failed to load SerpApi configuration');
		} finally {
			loading = false;
		}
	}

	function toggleCountry(code: string) {
		if (countryCodes.includes(code)) {
			if (countryCodes.length === 1) return;
			countryCodes = countryCodes.filter((c) => c !== code);
		} else {
			countryCodes = [...countryCodes, code];
		}
	}

	async function handleSave() {
		if (!hasApiKey && !apiKey.trim() && (enableShopping || enableAmazon)) {
			toast.error('Enter your SerpApi API key before enabling engines');
			return;
		}
		saving = true;
		try {
			const res = await api.put<SerpApiStatus>('/admin/sourcing/serpapi', {
				api_key: apiKey.trim() || undefined,
				enable_shopping: enableShopping,
				enable_amazon: enableAmazon,
				country_codes: countryCodes,
				rate_limit_rpm: Math.max(1, Number(rateLimitRPM) || 60),
				enable_tier2: tier2Enabled
			});
			if (res.success && res.data) {
				applyStatus(res.data);
				apiKey = '';
				toast.success('SerpApi settings saved & synced with Tier-2 Sourcing');
			} else {
				toast.error(res.message || res.error || 'Could not save SerpApi settings');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Could not save SerpApi settings');
		} finally {
			saving = false;
		}
	}

	async function handleTestConnection() {
		testing = true;
		try {
			const res = await api.post<SerpApiTestResult>('/admin/sourcing/serpapi/test', {
				api_key: apiKey.trim() || undefined
			});
			if (res.success && res.data) {
				testResult = res.data;
				if (res.data.connected) {
					syncStatus = 'healthy';
					lastError = null;
					toast.success('SerpApi connected — quota verified');
				} else {
					syncStatus = 'error';
					lastError = res.data.last_error || 'Connection failed';
					toast.error(lastError);
				}
			} else {
				toast.error(res.message || res.error || 'Test connection failed');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Test connection failed');
		} finally {
			testing = false;
		}
	}

	onMount(() => {
		void loadStatus();
	});
</script>

<svelte:head>
	<title>SerpApi Sourcing Integration | KAZI SuperApp Admin</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5 pb-12">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<a
				href="/admin/settings"
				class="inline-flex h-9 w-9 items-center justify-center rounded-xl border border-slate-200 bg-white text-slate-600 hover:bg-slate-50 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-300"
				aria-label="Back to settings"
			>
				<ArrowLeft class="h-4 w-4" />
			</a>
			<div>
				<div class="flex items-center gap-2">
					<h1 class="text-lg sm:text-xl font-black tracking-tight text-slate-900 dark:text-white">
						SerpApi Sourcing (Google Shopping &amp; Amazon)
					</h1>
					{#if hasApiKey && (enableShopping || enableAmazon)}
						<Badge class="bg-emerald-100 text-emerald-700 border-emerald-200 text-[10px]">
							Configured
						</Badge>
					{:else}
						<Badge variant="outline" class="text-[10px]">Not Configured</Badge>
					{/if}
				</div>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					Synced directly with Tier-2 Sourcing (<code class="font-mono">partner_api_sources</code>) — encrypted at rest.
				</p>
			</div>
		</div>

		<Button
			variant="outline"
			size="sm"
			href="/admin/sourcing"
			class="gap-1.5 text-xs font-bold"
		>
			<ExternalLink class="h-3.5 w-3.5" />
			Open Sourcing Control Center
		</Button>
	</div>

	{#if loading}
		<Card>
			<CardContent class="flex items-center justify-center py-14 text-sm text-slate-500">
				<Loader2 class="mr-2 h-4 w-4 animate-spin" />
				Loading SerpApi integration...
			</CardContent>
		</Card>
	{:else}
		<!-- Quota & Connection Health Strip -->
		{#if testResult || syncStatus !== 'idle'}
			<Card class="border-slate-200/80 dark:border-slate-800">
				<CardContent class="flex flex-wrap items-center justify-between gap-4 py-4">
					<div class="flex items-center gap-3">
						{#if testResult?.connected || syncStatus === 'healthy'}
							<div class="flex h-10 w-10 items-center justify-center rounded-xl bg-emerald-100 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300">
								<CheckCircle2 class="h-5 w-5" />
							</div>
							<div>
								<p class="text-sm font-bold text-slate-900 dark:text-white">
									Connected {testResult?.plan_name ? `· ${testResult.plan_name}` : ''}
								</p>
								<p class="text-xs text-slate-500 dark:text-slate-400">
									{#if testResult?.searches_per_month}
										Used <strong>{testResult.this_month_usage ?? 0}</strong> / {testResult.searches_per_month} this month ·
										<strong>{testResult.total_searches_left ?? 0}</strong> left
									{:else}
										SerpApi endpoint verified healthy
									{/if}
								</p>
							</div>
						{:else}
							<div class="flex h-10 w-10 items-center justify-center rounded-xl bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300">
								<AlertTriangle class="h-5 w-5" />
							</div>
							<div>
								<p class="text-sm font-bold text-rose-700 dark:text-rose-300">Connection Issue</p>
								<p class="text-xs text-slate-500 dark:text-slate-400">{lastError || 'Check your SerpApi key and retry.'}</p>
							</div>
						{/if}
					</div>

					<Badge variant="outline" class="font-mono text-[11px]">
						{rateLimitRPM} RPM limit
					</Badge>
				</CardContent>
			</Card>
		{/if}

		<!-- API Key & Engine Configuration Card -->
		<Card class="border-slate-200/80 dark:border-slate-800">
			<CardHeader class="pb-3">
				<CardTitle class="flex items-center gap-2 text-sm font-bold">
					<KeyRound class="h-4 w-4 text-[#5B4DFF]" />
					API Credentials &amp; Engines
				</CardTitle>
			</CardHeader>
			<CardContent class="space-y-5">
				<div>
					<div class="mb-1.5 flex items-center justify-between gap-2">
						<label class="text-xs font-bold text-slate-700 dark:text-slate-200" for="serpapi-key">
							SerpApi Secret API Key
						</label>
						{#if hasApiKey && credentialsHint}
							<span class="rounded-md bg-slate-100 px-2 py-0.5 font-mono text-[11px] text-slate-600 dark:bg-slate-800 dark:text-slate-300">
								Saved: {credentialsHint}
							</span>
						{/if}
					</div>
					<div class="relative flex items-center">
						<Input
							id="serpapi-key"
							type={showKey ? 'text' : 'password'}
							bind:value={apiKey}
							placeholder={hasApiKey ? 'Leave blank to keep existing encrypted key...' : 'Paste your SerpApi private key...'}
							class="pr-10 font-mono text-xs"
						/>
						<button
							type="button"
							onclick={() => (showKey = !showKey)}
							aria-label={showKey ? 'Hide API key' : 'Show API key'}
							class="absolute right-2.5 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"
						>
							{#if showKey}
								<EyeOff class="h-4 w-4" />
							{:else}
								<Eye class="h-4 w-4" />
							{/if}
						</button>
					</div>
					<p class="mt-1 text-[11px] text-slate-400">
						Encrypted with AES-256 via <code class="font-mono">settingscrypt</code> and shared with Tier-2 Partner APIs.
					</p>
				</div>

				<!-- Engine Toggles -->
				<div class="grid gap-3 sm:grid-cols-2">
					<div class="flex items-center justify-between gap-3 rounded-2xl border border-slate-200/80 bg-slate-50/70 p-3.5 dark:border-slate-800 dark:bg-slate-900/50">
						<div class="flex items-start gap-2.5">
							<ShoppingBag class="mt-0.5 h-4 w-4 text-indigo-600 shrink-0" />
							<div>
								<p class="text-xs font-bold text-slate-900 dark:text-white">Google Shopping</p>
								<p class="text-[11px] text-slate-500">UK, BD &amp; US major retailers in 1–2s</p>
							</div>
						</div>
						<Switch bind:checked={enableShopping} />
					</div>

					<div class="flex items-center justify-between gap-3 rounded-2xl border border-slate-200/80 bg-slate-50/70 p-3.5 dark:border-slate-800 dark:bg-slate-900/50">
						<div class="flex items-start gap-2.5">
							<Package class="mt-0.5 h-4 w-4 text-amber-600 shrink-0" />
							<div>
								<p class="text-xs font-bold text-slate-900 dark:text-white">Amazon Search</p>
								<p class="text-[11px] text-slate-500">Amazon UK / US / Global catalog</p>
							</div>
						</div>
						<Switch bind:checked={enableAmazon} />
					</div>
				</div>

				<!-- Country Scope & Rate Limit -->
				<div class="grid gap-4 sm:grid-cols-3">
					<div class="sm:col-span-2">
						<p class="mb-1.5 flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-200">
							<Globe class="h-3.5 w-3.5 text-slate-500" />
							Target Markets
						</p>
						<div class="flex flex-wrap gap-1.5">
							{#each MARKET_OPTIONS as m (m.code)}
								{@const active = countryCodes.includes(m.code)}
								<button
									type="button"
									onclick={() => toggleCountry(m.code)}
									class="rounded-xl border px-2.5 py-1 text-[11px] font-bold transition cursor-pointer {active
										? 'border-[#5B4DFF] bg-[#5B4DFF] text-white'
										: 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300'}"
								>
									{m.label}
								</button>
							{/each}
						</div>
					</div>

					<div>
						<label class="mb-1.5 flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-200" for="serpapi-rpm">
							<Gauge class="h-3.5 w-3.5 text-slate-500" />
							Rate Limit (RPM)
						</label>
						<Input
							id="serpapi-rpm"
							type="number"
							min="1"
							max="1000"
							bind:value={rateLimitRPM}
							class="h-9 text-xs font-mono"
						/>
					</div>
				</div>

				<!-- Global Tier-2 Sourcing Switch -->
				<div class="flex items-center justify-between gap-3 rounded-2xl border border-indigo-200/80 bg-indigo-50/50 p-3.5 dark:border-indigo-900/60 dark:bg-indigo-950/20">
					<div>
						<p class="text-xs font-bold text-slate-900 dark:text-white">Enable Tier-2 Partner APIs Globally</p>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							Turns on <code class="font-mono">tier2_partner_apis_enabled</code> in Global Sourcing Settings so live searches query SerpApi.
						</p>
					</div>
					<Switch bind:checked={tier2Enabled} />
				</div>

				<!-- Actions -->
				<div class="flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 pt-4 dark:border-slate-800">
					<Button
						type="button"
						variant="outline"
						disabled={testing}
						onclick={handleTestConnection}
						class="gap-1.5 text-xs font-bold cursor-pointer"
					>
						{#if testing}
							<Loader2 class="h-3.5 w-3.5 animate-spin" />
							Testing...
						{:else}
							<RefreshCw class="h-3.5 w-3.5" />
							Test Connection &amp; Quota
						{/if}
					</Button>

					<Button
						type="button"
						disabled={saving}
						onclick={handleSave}
						class="gap-1.5 bg-[#5B4DFF] text-white hover:bg-[#493CE8] text-xs font-bold cursor-pointer"
					>
						{#if saving}
							<Loader2 class="h-3.5 w-3.5 animate-spin" />
							Saving...
						{:else}
							<Save class="h-3.5 w-3.5" />
							Save SerpApi Settings
						{/if}
					</Button>
				</div>
			</CardContent>
		</Card>
	{/if}
</div>
