<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Separator } from '$lib/components/ui/separator/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Save,
		RefreshCw,
		CheckCircle2,
		AlertCircle,
		Eye,
		EyeOff,
		ExternalLink,
		Zap,
		ShieldCheck,
		Layers,
		ShoppingBag,
		Send,
		Copy,
		Sparkles,
		Check,
		Radio
	} from 'lucide-svelte';

	interface FacebookPixelSettings {
		enabled: boolean;
		pixel_id: string;
		capi_enabled: boolean;
		capi_access_token: string;
		test_event_code: string;
		track_purchase: boolean;
	}

	const defaultSettings: FacebookPixelSettings = {
		enabled: false,
		pixel_id: '',
		capi_enabled: false,
		capi_access_token: '',
		test_event_code: '',
		track_purchase: true
	};

	let settings = $state<FacebookPixelSettings>({ ...defaultSettings });
	let initialSnapshot = $state('');
	let loading = $state(true);
	let saving = $state(false);
	let testing = $state(false);
	let showToken = $state(false);
	let copiedToken = $state(false);

	// Test Sandbox state
	let testEventName = $state<'PageView' | 'AddToCart' | 'Purchase'>('PageView');
	let testCustomCode = $state('');
	let testResponse = $state<{
		ok: boolean;
		message: string;
		event_name?: string;
		event_id?: string;
		capi_response?: string;
		meta_events_url?: string;
		timestamp?: string;
	} | null>(null);

	let isDirty = $derived(initialSnapshot !== '' && JSON.stringify(settings) !== initialSnapshot);

	let pixelIdClean = $derived(settings.pixel_id.trim());
	let isValidPixelId = $derived(/^\d{15,16}$/.test(pixelIdClean));
	let hasAccessToken = $derived(settings.capi_access_token.trim().length > 20);

	let metaEventsUrl = $derived(
		pixelIdClean
			? `https://business.facebook.com/events_manager2/list/pixel/${pixelIdClean}/test_events`
			: 'https://business.facebook.com/events_manager2'
	);

	async function loadSettings() {
		loading = true;
		testResponse = null;
		try {
			const res = await api.get<Record<string, any>>('/admin/system-settings/facebook-pixel');
			if (res.success && res.data) {
				settings = {
					enabled: Boolean(res.data.enabled),
					pixel_id: String(res.data.pixel_id || '').trim(),
					capi_enabled: Boolean(res.data.capi_enabled),
					capi_access_token: String(res.data.capi_access_token || '').trim(),
					test_event_code: String(res.data.test_event_code || '').trim(),
					track_purchase: res.data.track_purchase !== false
				};
				testCustomCode = settings.test_event_code;
			}
		} catch (e: any) {
			toast.error(t('p4_toast_bcf78234'));
		} finally {
			initialSnapshot = JSON.stringify(settings);
			loading = false;
		}
	}

	async function saveSettings() {
		if (settings.enabled && !isValidPixelId) {
			toast.error(t('p4_toast_7d2ed744'));
			return;
		}
		if (settings.capi_enabled && !hasAccessToken) {
			toast.error(t('p4_toast_46e31c47'));
			return;
		}

		saving = true;
		try {
			const payload = {
				enabled: Boolean(settings.enabled),
				pixel_id: pixelIdClean,
				capi_enabled: Boolean(settings.capi_enabled),
				capi_access_token: settings.capi_access_token.trim(),
				test_event_code: settings.test_event_code.trim(),
				track_purchase: Boolean(settings.track_purchase)
			};
			const res = await api.put('/admin/system-settings/facebook-pixel', payload);
			if (res.success) {
				initialSnapshot = JSON.stringify(settings);
				toast.success(t('p4_toast_2b6c74e1'));
			} else {
				toast.error(res.error || res.message || 'Save failed');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Could not save to server');
		} finally {
			saving = false;
		}
	}

	async function runTestEvent() {
		if (!pixelIdClean) {
			toast.error(t('p4_toast_0e92952e'));
			return;
		}
		if (settings.capi_enabled && !settings.capi_access_token.trim()) {
			toast.error(t('p4_toast_651e365a'));
			return;
		}

		testing = true;
		testResponse = null;
		try {
			const res = await api.post<any>('/admin/system-settings/facebook-pixel/test', {
				test_event_name: testEventName,
				test_event_code: testCustomCode.trim() || settings.test_event_code.trim()
			});

			if (res.success) {
				testResponse = {
					ok: true,
					message: res.message || 'Meta CAPI received the event successfully!',
					event_name: res.data?.event_name || testEventName,
					event_id: res.data?.event_id,
					capi_response: res.data?.capi_response,
					meta_events_url: res.data?.meta_events_url || metaEventsUrl,
					timestamp: new Date().toLocaleTimeString('bn-BD')
				};
				toast.success(`Meta CAPI: ${testEventName} event sent successfully!`);
			} else {
				testResponse = {
					ok: false,
					message: res.error || res.message || 'Meta CAPI Test failed',
					timestamp: new Date().toLocaleTimeString('bn-BD')
				};
				toast.error(testResponse.message);
			}
		} catch (e: any) {
			testResponse = {
				ok: false,
				message: e?.message || 'Test request failed',
				timestamp: new Date().toLocaleTimeString('bn-BD')
			};
			toast.error(testResponse.message);
		} finally {
			testing = false;
		}
	}

	function copyToken() {
		if (!settings.capi_access_token) return;
		navigator.clipboard.writeText(settings.capi_access_token).then(() => {
			copiedToken = true;
			toast.success(t('p4_toast_d834bb56'));
			setTimeout(() => (copiedToken = false), 2000);
		});
	}

	onMount(() => {
		loadSettings();
	});
</script>

<svelte:head>
	<title>Meta Pixel ও CAPI সেটিংস | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 pb-16 max-w-6xl mx-auto">
	<!-- Top Navigation & Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div class="flex items-center gap-3">
			<a
				href="/admin/settings"
				class="inline-flex h-9 w-9 items-center justify-center rounded-lg border border-slate-200 bg-white text-slate-700 hover:bg-slate-50 transition-colors shadow-sm dark:bg-slate-900 dark:border-slate-800 dark:text-slate-200"
				aria-label="Back to Settings"
			>
				<ArrowLeft class="h-4 w-4" />
			</a>
			<div>
				<div class="flex items-center gap-2">
					<h1 class="text-2xl font-bold tracking-tight text-slate-900 dark:text-slate-100">
						Meta Pixel & Conversions API (CAPI)
					</h1>
					<Badge variant="outline" class="border-blue-500/40 text-blue-600 dark:text-blue-400 bg-blue-50/50 dark:bg-blue-950/30 font-medium">
						v21.0 Graph API
					</Badge>
				</div>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					ব্রাউজার পিক্সেল, সার্ভার-সাইড ট্র্যাকিং, ই-কমার্স কনভার্শন অপ্টিমাইজেশন ও টেস্ট স্যান্ডবক্স।
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<a
				href={metaEventsUrl}
				target="_blank"
				rel="noreferrer"
				class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-slate-200 bg-white hover:bg-slate-50 text-xs font-medium text-slate-700 shadow-sm dark:bg-slate-900 dark:border-slate-800 dark:text-slate-300 transition-colors"
			>
				<span>Events Manager</span>
				<ExternalLink class="h-3 w-3 text-slate-400" />
			</a>

			<a
				href="/admin/settings/facebook-domain"
				class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-slate-200 bg-white hover:bg-slate-50 text-xs font-medium text-slate-700 shadow-sm dark:bg-slate-900 dark:border-slate-800 dark:text-slate-300 transition-colors"
			>
				<span>ডোমেইন ভেরিফিকেশন</span>
			</a>

			<a
				href="/api/v1/catalog/facebook-feed.xml"
				target="_blank"
				class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-slate-200 bg-white hover:bg-slate-50 text-xs font-medium text-slate-700 shadow-sm dark:bg-slate-900 dark:border-slate-800 dark:text-slate-300 transition-colors"
			>
				<span>ক্যাটালগ ফিড (XML)</span>
				<ExternalLink class="h-3 w-3 text-slate-400" />
			</a>

			<Button
				onclick={saveSettings}
				disabled={saving || loading || !isDirty}
				class="bg-blue-600 hover:bg-blue-700 text-white font-medium shadow-sm transition-all text-xs h-9"
			>
				{#if saving}
					<RefreshCw class="h-3.5 w-3.5 mr-1.5 animate-spin" />
					সংরক্ষণ হচ্ছে...
				{:else}
					<Save class="h-3.5 w-3.5 mr-1.5" />
					{isDirty ? 'পরিবর্তন সংরক্ষণ করুন' : 'সংরক্ষিত আছে'}
				{/if}
			</Button>
		</div>
	</div>

	{#if loading}
		<div class="p-12 text-center text-slate-500">
			<RefreshCw class="h-6 w-6 animate-spin mx-auto mb-2 text-blue-600" />
			<p class="text-sm">Facebook Pixel সেটিংস লোড করা হচ্ছে...</p>
		</div>
	{:else}
		<!-- KPI & Health Cards -->
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
			<!-- Browser Pixel Status -->
			<div class="p-4 rounded-xl border border-slate-200/80 bg-white dark:bg-slate-900 dark:border-slate-800 shadow-sm">
				<div class="flex items-center justify-between mb-2">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400">ব্রাউজার পিক্সেল</span>
					<span
						class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-semibold {settings.enabled && isValidPixelId
							? 'bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-400 dark:border-emerald-800'
							: 'bg-slate-100 text-slate-600 border border-slate-200 dark:bg-slate-800 dark:text-slate-400'}"
					>
						{settings.enabled && isValidPixelId ? 'সক্রিয় (Active)' : 'নিষ্ক্রিয় (Inactive)'}
					</span>
				</div>
				<div class="text-lg font-bold text-slate-900 dark:text-slate-100 truncate">
					{pixelIdClean || 'Pixel ID ফাঁকা'}
				</div>
				<div class="text-[11px] text-slate-500 mt-1 flex items-center gap-1">
					{#if isValidPixelId}
						<CheckCircle2 class="h-3.5 w-3.5 text-emerald-600" />
						<span>সঠিক ফরম্যাট (১৫-১৬ ডিজিট)</span>
					{:else if pixelIdClean}
						<AlertCircle class="h-3.5 w-3.5 text-rose-500" />
						<span class="text-rose-500">অকার্যকর পিক্সেল আইডি</span>
					{:else}
						<span>Meta Pixel ID কনফিগার করুন</span>
					{/if}
				</div>
			</div>

			<!-- Conversions API (CAPI) Status -->
			<div class="p-4 rounded-xl border border-slate-200/80 bg-white dark:bg-slate-900 dark:border-slate-800 shadow-sm">
				<div class="flex items-center justify-between mb-2">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400">সার্ভার CAPI</span>
					<span
						class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-semibold {settings.capi_enabled && hasAccessToken
							? 'bg-blue-50 text-blue-700 border border-blue-200 dark:bg-blue-950/40 dark:text-blue-400 dark:border-blue-800'
							: 'bg-slate-100 text-slate-600 border border-slate-200 dark:bg-slate-800 dark:text-slate-400'}"
					>
						{settings.capi_enabled && hasAccessToken ? 'লাইভ কানেক্টেড' : 'বন্ধ আছে'}
					</span>
				</div>
				<div class="text-lg font-bold text-slate-900 dark:text-slate-100">
					{settings.capi_enabled ? 'Server-Side CAPI' : 'CAPI বন্ধ'}
				</div>
				<div class="text-[11px] text-slate-500 mt-1 flex items-center gap-1">
					<ShieldCheck class="h-3.5 w-3.5 text-blue-600" />
					<span>iOS 14.5+ ও AdBlock বাইপাস</span>
				</div>
			</div>

			<!-- Advanced Matching -->
			<div class="p-4 rounded-xl border border-slate-200/80 bg-white dark:bg-slate-900 dark:border-slate-800 shadow-sm">
				<div class="flex items-center justify-between mb-2">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400">অ্যাডভান্সড ম্যাচিং</span>
					<span class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-semibold bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-400 dark:border-emerald-800">
						স্বয়ংক্রিয় সক্রিয়
					</span>
				</div>
				<div class="text-lg font-bold text-slate-900 dark:text-slate-100">
					SHA-256 Hashing
				</div>
				<div class="text-[11px] text-slate-500 mt-1">
					ফোন, ইমেইল, নাম ও আইডি হ্যাশ হয়ে মেটাতে যায়
				</div>
			</div>

			<!-- Deduplication -->
			<div class="p-4 rounded-xl border border-slate-200/80 bg-white dark:bg-slate-900 dark:border-slate-800 shadow-sm">
				<div class="flex items-center justify-between mb-2">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400">ডিডুপ্লিকেশন (Deduplication)</span>
					<span class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-semibold bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/40 dark:text-indigo-400 dark:border-indigo-800">
						Synced eventID
					</span>
				</div>
				<div class="text-lg font-bold text-slate-900 dark:text-slate-100">
					100% সুরক্ষিত
				</div>
				<div class="text-[11px] text-slate-500 mt-1">
					ব্রাউজার ও সার্ভার ইভেন্ট একই ID দিয়ে মেলানো হয়
				</div>
			</div>
		</div>

		<!-- Main Settings Grid -->
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- Configuration Columns (2 cols) -->
			<div class="lg:col-span-2 space-y-6">
				<!-- Section 1: Browser Pixel -->
				<Card class="border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
					<CardHeader class="bg-slate-50/60 dark:bg-slate-900/40 border-b border-slate-100 dark:border-slate-800/80 pb-3">
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2">
								<div class="h-8 w-8 rounded-lg bg-blue-100 dark:bg-blue-900/50 text-blue-600 flex items-center justify-center font-bold text-sm">
									f
								</div>
								<div>
									<CardTitle class="text-base font-semibold text-slate-900 dark:text-slate-100">
										Meta Pixel (ব্রাউজার স্ক্রিপ্ট)
									</CardTitle>
									<p class="text-xs text-slate-500 dark:text-slate-400">
										স্টোরফ্রন্ট ভিজিট এবং ইউজার অ্যাকশন ট্র্যাক করতে ক্লায়েন্ট-সাইড পিক্সেল।
									</p>
								</div>
							</div>
							<Switch bind:checked={settings.enabled} />
						</div>
					</CardHeader>
					<CardContent class="p-5 space-y-4">
						<div class="space-y-1.5">
							<label for="pixel-id-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
								Meta Pixel ID <span class="text-rose-500">*</span>
							</label>
							<div class="relative">
								<input
									id="pixel-id-input"
									type="text"
									bind:value={settings.pixel_id}
									placeholder="e.g. 123456789012345"
									class="w-full h-10 px-3.5 rounded-lg border border-slate-200 bg-white text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-100 font-mono"
								/>
								{#if pixelIdClean}
									<div class="absolute right-3 top-2.5">
										{#if isValidPixelId}
											<span class="inline-flex items-center gap-1 text-[11px] font-medium text-emerald-600 bg-emerald-50 px-2 py-0.5 rounded border border-emerald-200">
												<Check class="h-3 w-3" /> সঠিক
											</span>
										{:else}
											<span class="inline-flex items-center gap-1 text-[11px] font-medium text-rose-600 bg-rose-50 px-2 py-0.5 rounded border border-rose-200">
												১৫-১৬ ডিজিট দিন
											</span>
										{/if}
									</div>
								{/if}
							</div>
							<p class="text-[11px] text-slate-500 leading-relaxed">
								Meta Business Suite &rarr; Events Manager &rarr; Data Sources থেকে আপনার পিক্সেল আইডি সংগ্রহ করুন।
							</p>
						</div>

						<Separator class="my-3" />

						<div class="flex items-center justify-between pt-1">
							<div>
								<div class="text-sm font-medium text-slate-800 dark:text-slate-200">
									ই-কমার্স ইভেন্ট ট্র্যাকিং (AddToCart, Checkout, Purchase)
								</div>
								<p class="text-xs text-slate-500 dark:text-slate-400">
									কার্টে খাবার/পণ্য যুক্ত করা, চেকআউট শুরু ও সফল অর্ডারের সম্পূর্ণ ডেটা মেটাতে পাঠাবে।
								</p>
							</div>
							<Switch bind:checked={settings.track_purchase} />
						</div>
					</CardContent>
				</Card>

				<!-- Section 2: Conversions API (CAPI) -->
				<Card class="border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
					<CardHeader class="bg-slate-50/60 dark:bg-slate-900/40 border-b border-slate-100 dark:border-slate-800/80 pb-3">
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2">
								<div class="h-8 w-8 rounded-lg bg-indigo-100 dark:bg-indigo-900/50 text-indigo-600 flex items-center justify-center">
									<Zap class="h-4 w-4" />
								</div>
								<div>
									<CardTitle class="text-base font-semibold text-slate-900 dark:text-slate-100 flex items-center gap-2">
										<span>Conversions API (CAPI) — সার্ভার সাইড</span>
										<Badge variant="outline" class="text-[10px] border-emerald-500/40 text-emerald-600 bg-emerald-50/50">সুপারিশকৃত</Badge>
									</CardTitle>
									<p class="text-xs text-slate-500 dark:text-slate-400">
										বিজ্ঞাপন ব্লকার এবং Safari iOS 14.5+ প্রাইভেসি বাধার কারণে মিস হওয়া কনভার্শন পুনরুদ্ধার করে।
									</p>
								</div>
							</div>
							<Switch bind:checked={settings.capi_enabled} />
						</div>
					</CardHeader>
					<CardContent class="p-5 space-y-4">
						<div class="p-3 rounded-lg bg-blue-50/50 border border-blue-100 text-xs text-blue-900 dark:bg-blue-950/20 dark:border-blue-900/40 dark:text-blue-200 flex items-start gap-2.5">
							<ShieldCheck class="h-4 w-4 text-blue-600 shrink-0 mt-0.5" />
							<div class="space-y-1">
								<span class="font-semibold">কেন CAPI অত্যন্ত গুরুত্বপূর্ণ?</span>
								<p class="text-[11px] text-blue-800 dark:text-blue-300 leading-relaxed">
									কাস্টমারের ডিভাইসে AdBlocker সক্রিয় থাকলে সাধারণ ব্রাউজার পিক্সেল ব্লক হয়ে যায় (গড়ে ২৫-৩৫% ডেটা লস)। CAPI সরাসরি আমাদের Go ব্যাকএন্ড সার্ভার থেকে Meta Graph API-তে ইভেন্ট পাঠায়, যার ফলে প্রতি ১০০টি অর্ডারের শতভাগ মেটা বিজ্ঞাপনে ট্র্যাক হয়।
								</p>
							</div>
						</div>

						<div class="space-y-1.5">
							<div class="flex items-center justify-between">
								<label for="capi-token-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
									CAPI Access Token (System User Token) <span class="text-rose-500">*</span>
								</label>
								<button
									type="button"
									onclick={() => (showToken = !showToken)}
									class="text-[11px] text-blue-600 hover:text-blue-700 font-medium flex items-center gap-1"
								>
									{#if showToken}
										<EyeOff class="h-3 w-3" /> লুকান
									{:else}
										<Eye class="h-3 w-3" /> প্রদর্শন করুন
									{/if}
								</button>
							</div>
							<div class="relative">
								<input
									id="capi-token-input"
									type={showToken ? 'text' : 'password'}
									bind:value={settings.capi_access_token}
									placeholder="EAAB... (Meta Events Manager Generated Access Token)"
									class="w-full h-10 pl-3.5 pr-20 rounded-lg border border-slate-200 bg-white text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-100 font-mono"
								/>
								{#if settings.capi_access_token}
									<button
										type="button"
										onclick={copyToken}
										class="absolute right-2.5 top-2 px-2 py-1 rounded bg-slate-100 hover:bg-slate-200 text-slate-700 text-xs font-medium dark:bg-slate-800 dark:text-slate-300 transition-colors flex items-center gap-1"
									>
										{#if copiedToken}
											<Check class="h-3 w-3 text-emerald-600" />
											<span class="text-emerald-600">কপি!</span>
										{:else}
											<Copy class="h-3 w-3" />
											<span>কপি</span>
										{/if}
									</button>
								{/if}
							</div>
							<p class="text-[11px] text-slate-500 leading-relaxed">
								Events Manager &rarr; Settings &rarr; Conversions API &rarr; "Set up directly" &rarr; <strong>"Generate access token"</strong> লিঙ্কে ক্লিক করে এই টোকেনটি তৈরি করুন।
							</p>
						</div>

						<div class="space-y-1.5 pt-2">
							<label for="test-code-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
								Test Event Code (ঐচ্ছিক — লাইভ ভেরিফিকেশন কোড)
							</label>
							<input
								id="test-code-input"
								type="text"
								bind:value={settings.test_event_code}
								placeholder="e.g. TEST12345"
								class="w-full h-10 px-3.5 rounded-lg border border-slate-200 bg-white text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-100 font-mono"
							/>
							<p class="text-[11px] text-slate-500 leading-relaxed">
								Meta Events Manager-এর <strong>"Test Events"</strong> ট্যাবে একটি টেস্ট কোড দেওয়া থাকে। এখানে সেটি বসালে সব টেস্ট ইভেন্ট মেটার সেই ট্যাবে লাইভ দেখা যাবে। প্রোডাকশনের জন্য এটি ফাঁকা রাখুন।
							</p>
						</div>
					</CardContent>
				</Card>
			</div>

			<!-- Right Column: Interactive Sandbox & Event Checklist (1 col) -->
			<div class="space-y-6">
				<!-- Interactive Test Sandbox -->
				<Card class="border-blue-200/80 bg-gradient-to-b from-blue-50/30 to-white dark:from-slate-900/60 dark:to-slate-950 border dark:border-blue-900/40 shadow-sm overflow-hidden">
					<CardHeader class="pb-3 border-b border-blue-100/60 dark:border-slate-800">
						<CardTitle class="text-sm font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
							<Radio class="h-4 w-4 text-blue-600 animate-pulse" />
							<span>Meta CAPI লাইভ টেস্ট স্যান্ডবক্স</span>
						</CardTitle>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							সরাসরি Meta Graph API-তে একটি রিয়েল-টাইম টেস্ট ইভেন্ট পাঠিয়ে যাচাই করুন।
						</p>
					</CardHeader>
					<CardContent class="p-5 space-y-4">
						<div class="space-y-1.5">
							<span class="text-xs font-semibold text-slate-700 dark:text-slate-300">টেস্ট ইভেন্ট নির্বাচন করুন:</span>
							<div class="grid grid-cols-3 gap-2">
								{#each ['PageView', 'AddToCart', 'Purchase'] as const as ev}
									<button
										type="button"
										onclick={() => (testEventName = ev)}
										class="px-2 py-2 text-xs font-medium rounded-lg border transition-all text-center {testEventName === ev
											? 'bg-blue-600 text-white border-blue-600 shadow-sm'
											: 'bg-white text-slate-700 border-slate-200 hover:bg-slate-50 dark:bg-slate-900 dark:border-slate-800 dark:text-slate-300'}"
									>
										{ev}
									</button>
								{/each}
							</div>
						</div>

						<div class="space-y-1.5">
							<label for="sandbox-test-code" class="text-xs font-medium text-slate-700 dark:text-slate-300">
								Test Event Code (Meta Test Tab Code):
							</label>
							<input
								id="sandbox-test-code"
								type="text"
								bind:value={testCustomCode}
								placeholder="e.g. TEST12345"
								class="w-full h-9 px-3 rounded-lg border border-slate-200 bg-white text-xs text-slate-900 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-100 font-mono"
							/>
						</div>

						<Button
							onclick={runTestEvent}
							disabled={testing || !pixelIdClean}
							class="w-full bg-blue-600 hover:bg-blue-700 text-white font-medium text-xs h-9 shadow-sm"
						>
							{#if testing}
								<RefreshCw class="h-3.5 w-3.5 mr-1.5 animate-spin" />
								Meta সার্ভারে পাঠানো হচ্ছে...
							{:else}
								<Send class="h-3.5 w-3.5 mr-1.5" />
								{testEventName} টেস্ট ইভেন্ট পাঠান
							{/if}
						</Button>

						<!-- Test Response Display -->
						{#if testResponse}
							<div
								class="p-3.5 rounded-lg border text-xs space-y-2 {testResponse.ok
									? 'bg-emerald-50/70 border-emerald-200 text-emerald-900 dark:bg-emerald-950/30 dark:border-emerald-800 dark:text-emerald-200'
									: 'bg-rose-50/70 border-rose-200 text-rose-900 dark:bg-rose-950/30 dark:border-rose-800 dark:text-rose-200'}"
							>
								<div class="flex items-center gap-1.5 font-bold">
									{#if testResponse.ok}
										<CheckCircle2 class="h-4 w-4 text-emerald-600 shrink-0" />
										<span>{testResponse.message}</span>
									{:else}
										<AlertCircle class="h-4 w-4 text-rose-600 shrink-0" />
										<span>{testResponse.message}</span>
									{/if}
								</div>

								{#if testResponse.event_id}
									<div class="text-[11px] font-mono opacity-85">
										Event ID: <span class="font-bold">{testResponse.event_id}</span>
									</div>
								{/if}

								{#if testResponse.capi_response}
									<pre class="p-2 rounded bg-black/5 dark:bg-black/30 text-[10px] font-mono overflow-x-auto max-h-24 whitespace-pre-wrap">{testResponse.capi_response}</pre>
								{/if}

								<div class="pt-1 flex items-center justify-between text-[10px] opacity-75">
									<span>সময়: {testResponse.timestamp}</span>
									{#if testResponse.meta_events_url}
										<a
											href={testResponse.meta_events_url}
											target="_blank"
											rel="noreferrer"
											class="underline font-medium hover:opacity-100 flex items-center gap-0.5"
										>
											Meta লগ দেখুন &rarr;
										</a>
									{/if}
								</div>
							</div>
						{/if}
					</CardContent>
				</Card>

				<!-- Covered Events Checklist -->
				<Card class="border-slate-200 dark:border-slate-800 shadow-sm">
					<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800">
						<CardTitle class="text-sm font-semibold text-slate-900 dark:text-slate-100 flex items-center gap-2">
							<Layers class="h-4 w-4 text-indigo-600" />
							<span>ইভেন্ট কভারেজ চেক-লিস্ট</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-4 space-y-2 text-xs">
						{#each [
							{ name: 'PageView', desc: 'সব পেজ ভিজিট (হোম, রেস্তোরাঁ, মার্ট)', status: 'সক্রিয়' },
							{ name: 'ViewContent', desc: 'রেস্তোরাঁ ও ফুড/গ্রোসারি মেনু আইটেম ভিউ', status: 'সক্রিয়' },
							{ name: 'AddToCart', desc: 'কার্টে খাবার বা গ্রোসারি পণ্য যোগ', status: 'সক্রিয়' },
							{ name: 'InitiateCheckout', desc: 'কার্ট চেকআউট পেজে প্রবেশ', status: 'সক্রিয়' },
							{ name: 'Purchase', desc: 'সফল ডেলিভারি অর্ডার প্লেসমেন্ট (COD/Online)', status: 'সক্রিয়' },
							{ name: 'Search', desc: 'খাবার ও রেস্তোরাঁ সার্চ কিওয়ার্ড ট্র্যাকিং', status: 'সক্রিয়' },
							{ name: 'CompleteRegistration', desc: 'নতুন অ্যাকাউন্ট সাইনআপ ও ওটিপি', status: 'সক্রিয়' },
							{ name: 'AddToWishlist', desc: 'ফেভারিট রেস্তোরাঁ সংরক্ষণ', status: 'সক্রিয়' },
							{ name: 'Contact', desc: 'WhatsApp ও সাপোর্ট হেল্পলাইন যোগাযোগ', status: 'সক্রিয়' }
						] as ev}
							<div class="flex items-center justify-between py-1.5 border-b border-slate-100 last:border-none dark:border-slate-800/60">
								<div>
									<span class="font-mono font-semibold text-slate-800 dark:text-slate-200">{ev.name}</span>
									<p class="text-[10px] text-slate-500">{ev.desc}</p>
								</div>
								<Badge variant="outline" class="text-[10px] border-emerald-500/40 text-emerald-600 bg-emerald-50/60 font-medium">
									{ev.status}
								</Badge>
							</div>
						{/each}
					</CardContent>
				</Card>
			</div>
		</div>
	{/if}
</div>