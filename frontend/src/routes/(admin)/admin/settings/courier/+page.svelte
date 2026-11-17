<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Truck,
		KeyRound,
		Globe,
		FileText,
		Save,
		ArrowLeft,
		RefreshCw,
		CheckCircle2,
		Eye,
		EyeOff,
		ExternalLink,
		Sliders
	} from 'lucide-svelte';

	interface CourierSettings {
		steadfast_api_key: string;
		steadfast_secret_key: string;
		steadfast_base_url: string;
		default_note: string;
	}

	let loading = $state(true);
	let saving = $state(false);
	let testing = $state(false);
	let showSecret = $state(false);

	let apiKey = $state('');
	let secretKey = $state('');
	let baseUrl = $state('https://api.steadfast.com.bd/v1');
	let defaultNote = $state('Handle with care - KAZI SuperApp Priority Delivery');

	async function loadSettings() {
		try {
			loading = true;
			const res = await api.get<CourierSettings>('/admin/courier/settings');
			if (res.success && res.data) {
				apiKey = res.data.steadfast_api_key || '';
				secretKey = res.data.steadfast_secret_key || '';
				baseUrl = res.data.steadfast_base_url || 'https://api.steadfast.com.bd/v1';
				defaultNote = res.data.default_note || 'Handle with care - KAZI SuperApp Priority Delivery';
			}
		} catch (err) {
			toast.error('কুরিয়ার সেটিংস লোড করা যায়নি');
		} finally {
			loading = false;
		}
	}

	async function saveSettings(e?: Event) {
		if (e) e.preventDefault();
		try {
			saving = true;
			const res = await api.put('/admin/courier/settings', {
				steadfast_api_key: apiKey.trim(),
				steadfast_secret_key: secretKey.trim(),
				steadfast_base_url: baseUrl.trim(),
				default_note: defaultNote.trim()
			});
			if (res.success) {
				toast.success('কুরিয়ার কনফিগারেশন সফলভাবে সংরক্ষিত হয়েছে!');
			} else {
				toast.error(res.error || 'সংরক্ষণ ব্যর্থ হয়েছে');
			}
		} catch (err) {
			toast.error('সেটিংস সংরক্ষণের সময় সমস্যা হয়েছে');
		} finally {
			saving = false;
		}
	}

	async function testConnection() {
		try {
			testing = true;
			const res = await api.post('/admin/courier/sync', {});
			if (res.success) {
				toast.success('Steadfast 3PL কুরিয়ার সার্ভার সফলভাবে রেসপন্ড করেছে!');
			} else {
				toast.error('সার্ভারে রেসপন্স পাওয়া যায়নি');
			}
		} catch (err) {
			toast.error('কানেকশন টেস্টে সমস্যা হয়েছে');
		} finally {
			testing = false;
		}
	}

	onMount(() => {
		loadSettings();
	});
</script>

<svelte:head>
	<title>কুরিয়ার API কনফিগারেশন | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto">
	<!-- Top Navigation Breadcrumb / Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<a
				href="/admin/courier-hub"
				class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-500 hover:text-[#5B4DFF] dark:text-slate-400 dark:hover:text-[#5B4DFF] mb-2 transition-colors"
			>
				<ArrowLeft class="w-3.5 h-3.5" />
				<span>কনসাইনমেন্ট হাবে ফিরে যান</span>
			</a>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
				<Sliders class="w-7 h-7 text-[#5B4DFF]" />
				<span>৩পিএল কুরিয়ার ইন্টিগ্রেশন সেটিংস</span>
			</h1>
			<p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
				Steadfast, Pathao ও অন্যান্য ৩পিএল কুরিয়ার পার্সেল বুকিং API ক্রেডেনশিয়াল পরিচালনা
			</p>
		</div>

		<div class="flex items-center gap-3">
			<Button
				variant="outline"
				class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 text-xs h-10 px-4"
				onclick={testConnection}
				disabled={testing}
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {testing ? 'animate-spin' : ''}" />
				<span>API টেস্ট করুন</span>
			</Button>

			<Button
				class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-10 px-5 shadow-md shadow-[#5B4DFF]/25 font-medium flex items-center gap-1.5"
				onclick={saveSettings}
				disabled={saving}
			>
				<Save class="w-3.5 h-3.5" />
				<span>{saving ? 'সংরক্ষণ হচ্ছে...' : 'সেটিংস সংরক্ষণ করুন'}</span>
			</Button>
		</div>
	</div>

	<!-- Status Card -->
	<div class="p-5 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 shadow-xs flex items-center justify-between">
		<div class="flex items-center gap-3.5">
			<div class="w-11 h-11 rounded-xl bg-emerald-50 dark:bg-emerald-950/40 text-emerald-600 dark:text-emerald-400 flex items-center justify-center font-bold">
				<Truck class="w-6 h-6" />
			</div>
			<div>
				<div class="flex items-center gap-2">
					<h3 class="font-bold text-slate-900 dark:text-white text-sm">Steadfast 3PL কুরিয়ার সার্ভিস</h3>
					<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-semibold dark:bg-emerald-950/40 dark:text-emerald-400">
						সক্রিয় (Primary)
					</Badge>
				</div>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					অর্ডার ভেরিফিকেশনের পর ১-ক্লিকে স্টিডফাস্টে পার্সেল বুকিং ও ট্র্যাকিং কোড জেনারেশন সক্রিয়
				</p>
			</div>
		</div>

		<div class="hidden sm:flex items-center gap-1.5 text-xs text-emerald-600 dark:text-emerald-400 font-medium">
			<span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
			<span>ইন্টিগ্রেশন লাইভ</span>
		</div>
	</div>

	{#if loading}
		<div class="py-20 text-center text-slate-400">
			<RefreshCw class="w-7 h-7 animate-spin mx-auto text-[#5B4DFF] mb-2" />
			<p class="text-xs">কুরিয়ার সেটিংস লোড হচ্ছে...</p>
		</div>
	{:else}
		<!-- Main Form Grid -->
		<form onsubmit={saveSettings} class="space-y-6">
			<!-- Steadfast API Credentials Card -->
			<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900 overflow-hidden">
				<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center gap-2">
						<KeyRound class="w-4 h-4 text-[#5B4DFF]" />
						<span>স্টিডফাস্ট API ক্রেডেনশিয়াল</span>
					</CardTitle>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						Steadfast Merchant Dashboard হতে প্রাপ্ত API Key এবং Secret Key এখানে যুক্ত করুন
					</p>
				</CardHeader>
				<CardContent class="p-6 space-y-5">
					<!-- Base URL -->
					<div>
						<label for="base-url-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5">
							API বেস এন্ডপয়েন্ট (Base URL)
						</label>
						<div class="relative">
							<Globe class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<Input
								id="base-url-input"
								bind:value={baseUrl}
								placeholder="https://api.steadfast.com.bd/v1"
								class="pl-10 h-11 bg-slate-50 dark:bg-slate-800/60 border-slate-200 dark:border-slate-700 rounded-xl text-xs font-mono"
							/>
						</div>
						<p class="text-[11px] text-slate-400 mt-1">
							ডিফল্ট: <code>https://api.steadfast.com.bd/v1</code>
						</p>
					</div>

					<div class="grid grid-cols-1 md:grid-cols-2 gap-5">
						<!-- API Key -->
						<div>
							<label for="api-key-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5">
								Steadfast API Key
							</label>
							<div class="relative">
								<KeyRound class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
								<Input
									id="api-key-input"
									bind:value={apiKey}
									placeholder="e.g. sf_live_xxxxxxxxxxxxxxxx"
									class="pl-10 h-11 bg-slate-50 dark:bg-slate-800/60 border-slate-200 dark:border-slate-700 rounded-xl text-xs font-mono"
								/>
							</div>
						</div>

						<!-- Secret Key -->
						<div>
							<label for="secret-key-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5">
								Steadfast Secret Key
							</label>
							<div class="relative">
								<Input
									id="secret-key-input"
									type={showSecret ? 'text' : 'password'}
									bind:value={secretKey}
									placeholder="e.g. sf_sec_xxxxxxxxxxxxxxxx"
									class="pr-10 h-11 bg-slate-50 dark:bg-slate-800/60 border-slate-200 dark:border-slate-700 rounded-xl text-xs font-mono"
								/>
								<button
									type="button"
									onclick={() => (showSecret = !showSecret)}
									class="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600"
								>
									{#if showSecret}
										<EyeOff class="w-4 h-4" />
									{:else}
										<Eye class="w-4 h-4" />
									{/if}
								</button>
							</div>
						</div>
					</div>

					<!-- Default Parcel Note -->
					<div>
						<label for="default-note-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5">
							ডিফল্ট পার্সেল ডেলিভারি নোট
						</label>
						<div class="relative">
							<FileText class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<Input
								id="default-note-input"
								bind:value={defaultNote}
								placeholder="Handle with care - KAZI SuperApp Priority Delivery"
								class="pl-10 h-11 bg-slate-50 dark:bg-slate-800/60 border-slate-200 dark:border-slate-700 rounded-xl text-xs"
							/>
						</div>
						<p class="text-[11px] text-slate-400 mt-1">
							প্রতিটি বুকিং কনসাইনমেন্টের সাথে কুরিয়ার রাইডারের জন্য এই নির্দেশনা সংযুক্ত থাকবে।
						</p>
					</div>
				</CardContent>
			</Card>

			<!-- Other Providers Roadmap Card -->
			<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900 overflow-hidden">
				<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center gap-2">
						<Truck class="w-4 h-4 text-slate-400" />
						<span>অন্যান্য ৩পিএল কুরিয়ার পার্টনার্স</span>
					</CardTitle>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						মাল্টি-কুরিয়ার রাউটিং ও ব্যাকআপ প্রোভাইডার
					</p>
				</CardHeader>
				<CardContent class="p-6 grid grid-cols-1 sm:grid-cols-2 gap-4">
					<!-- Pathao Courier -->
					<div class="p-4 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/60 dark:border-slate-700 flex items-center justify-between">
						<div>
							<div class="font-bold text-xs text-slate-800 dark:text-white">পাঠাও কুরিয়ার (Pathao)</div>
							<div class="text-[11px] text-slate-400 mt-0.5">অন-ডিমান্ড ও এক্সপ্রেস ৩পিএল</div>
						</div>
						<Badge variant="outline" class="text-[10px] text-slate-500 border-slate-300 dark:border-slate-600">
							কামিং সুন
						</Badge>
					</div>

					<!-- RedX Logistics -->
					<div class="p-4 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/60 dark:border-slate-700 flex items-center justify-between">
						<div>
							<div class="font-bold text-xs text-slate-800 dark:text-white">রেডএক্স লজিস্টিকস (RedX)</div>
							<div class="text-[11px] text-slate-400 mt-0.5">সারাদেশে ডোর-টু-ডোর পার্সেল</div>
						</div>
						<Badge variant="outline" class="text-[10px] text-slate-500 border-slate-300 dark:border-slate-600">
							কামিং সুন
						</Badge>
					</div>
				</CardContent>
			</Card>

			<!-- Submit Button in Footer -->
			<div class="flex justify-end gap-3 pt-2">
				<Button
					type="submit"
					class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-11 px-6 shadow-md shadow-[#5B4DFF]/25 font-semibold flex items-center gap-2"
					disabled={saving}
				>
					<Save class="w-4 h-4" />
					<span>{saving ? 'সংরক্ষণ করা হচ্ছে...' : 'সেটিংস সেভ করুন'}</span>
				</Button>
			</div>
		</form>
	{/if}
</div>
