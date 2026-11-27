<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { a11y } from '$lib/stores/accessibility.svelte';
	import { i18n, formatPrice, type Locale } from '$lib/i18n/index.svelte.js';
	import AITranslateBox from '$lib/components/ai/AITranslateBox.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Globe,
		Coins,
		Wifi,
		WifiOff,
		Eye,
		Smartphone,
		Languages,
		CheckCircle2,
		RefreshCw,
		Send
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let currencies = $state<any[]>([]);
	let quoteBaseBdt = $state(500);
	let quoteResult = $state<any>(null);

	// AI Translator test box
	let sampleText = $state('I am arriving in 5 minutes. Please leave at the door.');

	// Feature-phone SMS Order simulator
	let smsPhone = $state('+8801712345678');
	let smsBody = $state('ORDER KACCHI 1 DHAKA');
	let smsReply = $state<any>(null);
	let sendingSms = $state(false);

	onMount(async () => {
		const res = await api.get<{ currencies: any[] }>('/localization/currencies').catch(() => null);
		if (res?.success && res.data?.currencies) {
			currencies = res.data.currencies;
			i18n.setFXRates(currencies);
		}
		await loadQuote();
	});

	async function selectCurrency(cur: string) {
		i18n.setCurrency(cur);
		await a11y.syncToServer(auth.isLoggedIn);
		await loadQuote();
		toast.success(`Currency switched to ${cur}`);
	}

	async function loadQuote() {
		const res = await api.get<any>(`/localization/quote?currency=${i18n.currency}&amount_bdt=${quoteBaseBdt}`).catch(() => null);
		if (res?.success && res.data) quoteResult = res.data;
	}

	function selectLocale(loc: Locale) {
		a11y.setLanguageAndSync(loc, auth.isLoggedIn);
		toast.success(loc === 'ar' ? 'تم تفعيل الوضع العربي (RTL)' : loc === 'bn' ? 'বাংলা ভাষা চালু হয়েছে' : 'Switched to English');
	}

	function queueOfflineTest() {
		a11y.enqueueOfflineAction('POST', '/analytics/track', { event_type: 'OFFLINE_PING', path: '/global' });
		toast.success(isBn ? 'অফলাইন কিউতে সেভ হয়েছে — নেট এলেই সিঙ্ক হবে!' : 'Queued offline action! Will auto-sync when online.');
	}

	async function syncQueueNow() {
		const count = await a11y.flushOfflineQueue();
		toast.success(isBn ? `${count}টি অফলাইন কাজ সিঙ্ক হয়েছে` : `Synced ${count} queued offline actions`);
	}

	async function sendTestSms() {
		if (!smsPhone.trim() || !smsBody.trim()) return;
		sendingSms = true;
		try {
			const res = await api.post<any>('/webhooks/sms/inbound', {
				phone: smsPhone.trim(),
				message: smsBody.trim()
			});
			if (res.success && res.data) {
				smsReply = res.data;
				toast.success(isBn ? 'SMS ওয়েবহুক প্রসেস সম্পন্ন!' : 'Inbound SMS processed!');
			} else {
				toast.error(res.message || 'SMS webhook failed');
			}
		} finally {
			sendingSms = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'গ্লোবাল লোকালাইজেশন, PWA ও SMS | KAZI' : 'Global Localization, RTL, Offline PWA & SMS | KAZI'}</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-8 px-4 py-8 sm:px-6" dir={i18n.dir}>
	<!-- Hero -->
	<div class="rounded-3xl bg-gradient-to-br from-slate-900 via-indigo-950 to-teal-950 p-6 text-white shadow-xl sm:p-8">
		<div class="flex flex-wrap items-center justify-between gap-4">
			<div>
				<Badge class="border-emerald-400/30 bg-emerald-500/20 text-emerald-300">
					<Globe class="mr-1.5 h-3.5 w-3.5" /> Global SuperApp OS • Phase 7
				</Badge>
				<h1 class="mt-2 text-2xl font-black tracking-tight sm:text-3xl">
					{isBn ? 'মাল্টি-কারেন্সি, আরবি RTL, অফলাইন PWA ও ফিচার-ফোন SMS' : 'Multi-Currency FX, Arabic RTL, Offline PWA & Accessibility'}
				</h1>
				<p class="mt-1 text-xs text-slate-300 sm:text-sm">
					{isBn ? 'যেকোনো দেশে, যেকোনো ভাষায় ও যেকোনো নেটওয়ার্কে (এমনকি ২জি বা ইন্টারনেট ছাড়াও) নিরবচ্ছিন্ন সুপারঅ্যাপ' : 'Real-time FX & VAT conversion, RTL layout, AI menu/chat translation, low-bandwidth mode & SMS ordering'}
				</p>
			</div>
			<div class="flex items-center gap-2">
				<Badge class={a11y.isOnline ? 'bg-emerald-500 text-slate-950' : 'bg-rose-500 text-white'}>
					{#if a11y.isOnline}<Wifi class="mr-1 h-3.5 w-3.5" /> Online{:else}<WifiOff class="mr-1 h-3.5 w-3.5" /> Offline{/if}
				</Badge>
				<Badge class={a11y.swRegistered ? 'bg-indigo-500 text-white' : 'bg-slate-700 text-slate-300'}>
					{a11y.swRegistered ? 'PWA SW Ready' : 'PWA Initializing'}
				</Badge>
			</div>
		</div>
	</div>

	<div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
		<!-- 1. Multi-Currency & Regional VAT -->
		<section class="space-y-4 rounded-3xl border border-slate-200 bg-white p-6 shadow-xs dark:border-slate-800 dark:bg-slate-900">
			<h2 class="flex items-center gap-2 text-lg font-extrabold">
				<Coins class="h-5 w-5 text-amber-500" />
				{isBn ? 'মাল্টি-কারেন্সি ও আঞ্চলিক ভ্যাট' : 'Multi-Currency FX & Regional Tax'}
			</h2>
			<div class="grid grid-cols-3 gap-2 sm:grid-cols-6">
				{#each currencies as c (c.currency)}
					<button
						type="button"
						onclick={() => selectCurrency(c.currency)}
						class="cursor-pointer rounded-xl border p-2.5 text-center transition {i18n.currency === c.currency ? 'border-indigo-600 bg-indigo-50 text-indigo-700 ring-2 ring-indigo-500/30 dark:bg-indigo-950/50 dark:text-indigo-300' : 'border-slate-200 hover:bg-slate-50 dark:border-slate-700'}"
					>
						<div class="text-base font-black">{c.symbol}</div>
						<div class="text-[11px] font-bold">{c.currency}</div>
						<div class="text-[10px] text-slate-400">VAT {c.vat_pct}%</div>
					</button>
				{/each}
			</div>

			<div class="rounded-2xl border border-slate-100 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950">
				<div class="flex flex-wrap items-center justify-between gap-3">
					<label class="text-xs font-bold text-slate-600 dark:text-slate-300" for="fx-amt">
						{isBn ? 'মূল দাম (BDT)' : 'Base Price (BDT)'}
					</label>
					<Input id="fx-amt" type="number" bind:value={quoteBaseBdt} oninput={loadQuote} class="w-32 bg-white dark:bg-slate-900" />
				</div>
				{#if quoteResult}
					<div class="mt-3 grid grid-cols-3 gap-2 border-t border-slate-200 pt-3 text-xs dark:border-slate-800">
						<div>
							<p class="text-slate-400">{isBn ? 'রূপান্তরিত' : 'Converted'}</p>
							<p class="font-extrabold">{quoteResult.symbol}{quoteResult.converted_amount}</p>
						</div>
						<div>
							<p class="text-slate-400">VAT ({quoteResult.vat_pct}%)</p>
							<p class="font-extrabold">{quoteResult.symbol}{quoteResult.vat_amount}</p>
						</div>
						<div>
							<p class="text-slate-400">{isBn ? 'মোট' : 'Total'}</p>
							<p class="font-black text-emerald-600">{quoteResult.symbol}{quoteResult.total_with_vat}</p>
						</div>
					</div>
				{/if}
				<p class="mt-2 text-[11px] text-slate-500">
					Live reactive `formatPrice({quoteBaseBdt})` preview: <b class="text-indigo-600">{formatPrice(quoteBaseBdt)}</b>
				</p>
			</div>
		</section>

		<!-- 2. RTL Language & AI Real-Time Translation -->
		<section class="space-y-4 rounded-3xl border border-slate-200 bg-white p-6 shadow-xs dark:border-slate-800 dark:bg-slate-900">
			<h2 class="flex items-center gap-2 text-lg font-extrabold">
				<Languages class="h-5 w-5 text-indigo-600" />
				{isBn ? 'RTL লেআউট ও AI অটো-অনুবাদ' : 'RTL Language & AI Auto-Translation'}
			</h2>
			<div class="flex flex-wrap gap-2">
				<Button variant={i18n.locale === 'en' ? 'default' : 'outline'} onclick={() => selectLocale('en')}>English (LTR)</Button>
				<Button variant={i18n.locale === 'bn' ? 'default' : 'outline'} onclick={() => selectLocale('bn')}>বাংলা (LTR)</Button>
				<Button variant={i18n.locale === 'ar' ? 'default' : 'outline'} onclick={() => selectLocale('ar')}>العربية (RTL)</Button>
				<Button variant={i18n.locale === 'zh' ? 'default' : 'outline'} onclick={() => selectLocale('zh')}>中文 (LTR)</Button>
			</div>
			<p class="text-xs text-slate-500">
				Current document direction: <Badge variant="outline">dir="{i18n.dir}"</Badge>
			</p>

			<div class="space-y-2 rounded-2xl border border-slate-100 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950">
				<label class="block text-xs font-bold text-slate-600 dark:text-slate-300" for="ai-tr-in">
					{isBn ? 'চ্যাট বা মেনু টেক্সট অনুবাদ পরীক্ষা করুন' : 'Real-Time AI Chat / Menu Translator (/ai/translate)'}
				</label>
				<Input id="ai-tr-in" bind:value={sampleText} class="bg-white dark:bg-slate-900" />
				<AITranslateBox text={sampleText} />
			</div>
		</section>

		<!-- 3. Accessibility, Low-Bandwidth & Offline PWA -->
		<section class="space-y-4 rounded-3xl border border-slate-200 bg-white p-6 shadow-xs dark:border-slate-800 dark:bg-slate-900">
			<h2 class="flex items-center gap-2 text-lg font-extrabold">
				<Eye class="h-5 w-5 text-emerald-600" />
				{isBn ? 'অফলাইন PWA, লো-ব্যান্ডউইথ ও সিনিয়র মোড' : 'Offline PWA, Low-Bandwidth & Senior Accessibility'}
			</h2>
			<div class="space-y-3">
				<label class="flex cursor-pointer items-center justify-between rounded-2xl border border-slate-200 p-3.5 dark:border-slate-800">
					<div>
						<p class="text-sm font-bold">{isBn ? 'লো-ব্যান্ডউইথ মোড (২জি / ডেটা সেভার)' : 'Low-Bandwidth Mode (Hide Heavy Videos)'}</p>
						<p class="text-xs text-slate-500">{isBn ? 'ভিডিও অটোপ্লে বন্ধ রেখে ডেটা বাঁচায়' : 'Saves mobile data by disabling heavy video streams'}</p>
					</div>
					<input type="checkbox" checked={a11y.lowBandwidth} onchange={(e) => a11y.setLowBandwidth(e.currentTarget.checked, auth.isLoggedIn)} class="h-5 w-5 accent-emerald-600" />
				</label>

				<label class="flex cursor-pointer items-center justify-between rounded-2xl border border-slate-200 p-3.5 dark:border-slate-800">
					<div>
						<p class="text-sm font-bold">{isBn ? 'সিনিয়র-ফ্রেন্ডলি বড় ফন্ট মোড' : 'Senior-Friendly Large Text Mode'}</p>
						<p class="text-xs text-slate-500">{isBn ? 'সব বাটন ও লেখা বড় করে দেখায় (+১৮%)' : 'Scales UI typography +18% for effortless reading'}</p>
					</div>
					<input type="checkbox" checked={a11y.seniorMode} onchange={(e) => a11y.setSeniorMode(e.currentTarget.checked, auth.isLoggedIn)} class="h-5 w-5 accent-indigo-600" />
				</label>

				<label class="flex cursor-pointer items-center justify-between rounded-2xl border border-slate-200 p-3.5 dark:border-slate-800">
					<div>
						<p class="text-sm font-bold">{isBn ? 'হাই-কনট্রাস্ট অ্যাক্সেসিবিলিটি মোড' : 'High-Contrast Mode'}</p>
						<p class="text-xs text-slate-500">{isBn ? 'দৃষ্টি সহায়ক স্পষ্ট কনট্রাস্ট বাড়ায়' : 'Boosts contrast across cards & interactive elements'}</p>
					</div>
					<input type="checkbox" checked={a11y.highContrast} onchange={(e) => a11y.setHighContrast(e.currentTarget.checked, auth.isLoggedIn)} class="h-5 w-5 accent-amber-500" />
				</label>
			</div>

			<div class="flex flex-wrap items-center justify-between gap-2 rounded-2xl bg-slate-50 p-3.5 text-xs dark:bg-slate-950">
				<span>Offline Sync Queue: <b>{a11y.offlineQueue.length}</b></span>
				<div class="flex gap-2">
					<Button size="sm" variant="outline" onclick={queueOfflineTest}>{isBn ? 'টেস্ট কিউ' : 'Queue Test'}</Button>
					<Button size="sm" class="bg-emerald-600 text-white" onclick={syncQueueNow}>
						<RefreshCw class="mr-1 h-3.5 w-3.5" /> {isBn ? 'সিঙ্ক করুন' : 'Sync Now'}
					</Button>
				</div>
			</div>
		</section>

		<!-- 4. Feature-Phone SMS Ordering Webhook -->
		<section class="space-y-4 rounded-3xl border border-slate-200 bg-white p-6 shadow-xs dark:border-slate-800 dark:bg-slate-900">
			<h2 class="flex items-center gap-2 text-lg font-extrabold">
				<Smartphone class="h-5 w-5 text-violet-600" />
				{isBn ? 'ফিচার-ফোন SMS অর্ডারিং ওয়েবহুক' : 'Feature-Phone Inbound SMS Ordering'}
			</h2>
			<p class="text-xs text-slate-500">
				{isBn ? 'ইন্টারনেট ছাড়া সাধারণ বাটন ফোন থেকে SMS পাঠিয়ে অর্ডার বা স্ট্যাটাস চেক করুন (উদাহরণ: ORDER BURGER 1 DHAKA বা STATUS)' : 'Place COD orders or check order status via plain SMS from any feature phone (/api/v1/webhooks/sms/inbound).'}
			</p>
			<div class="space-y-3">
				<div>
					<label class="mb-1 block text-xs font-bold" for="sms-phone">{isBn ? 'মোবাইল নম্বর' : 'Sender Phone'}</label>
					<Input id="sms-phone" bind:value={smsPhone} />
				</div>
				<div>
					<label class="mb-1 block text-xs font-bold" for="sms-body">{isBn ? 'SMS কমান্ড' : 'SMS Text Command'}</label>
					<Input id="sms-body" bind:value={smsBody} placeholder="ORDER BURGER 1 DHAKA" />
				</div>
				<div class="flex flex-wrap gap-2">
					<Button size="sm" variant="outline" onclick={() => (smsBody = 'ORDER KACCHI 1 DHAKA')}>ORDER KACCHI 1 DHAKA</Button>
					<Button size="sm" variant="outline" onclick={() => (smsBody = 'STATUS')}>STATUS</Button>
					<Button size="sm" variant="outline" onclick={() => (smsBody = 'HELP')}>HELP</Button>
				</div>
				<Button class="w-full bg-violet-600 font-bold text-white hover:bg-violet-500" disabled={sendingSms} onclick={sendTestSms}>
					<Send class="mr-1.5 h-4 w-4" />
					{sendingSms ? '...' : (isBn ? 'ইনবাউন্ড SMS টেস্ট করুন' : 'Send Inbound SMS Webhook')}
				</Button>
			</div>

			{#if smsReply}
				<div class="rounded-2xl border border-emerald-200 bg-emerald-50 p-4 text-xs dark:border-emerald-900 dark:bg-emerald-950/30">
					<p class="flex items-center gap-1.5 font-extrabold text-emerald-800 dark:text-emerald-300">
						<CheckCircle2 class="h-4 w-4" /> Gateway Auto-Reply:
					</p>
					<p class="mt-1 font-mono text-slate-800 dark:text-slate-200">{smsReply.reply}</p>
				</div>
			{/if}
		</section>
	</div>
</div>
