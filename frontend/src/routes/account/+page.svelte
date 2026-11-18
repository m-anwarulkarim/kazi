<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { removeCurrentPushToken } from '$lib/utils/push-notifications';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import { ShieldCheck, Download, Trash2, User } from 'lucide-svelte';

	let marketingConsent = $state(true);
	let aiPersonalization = $state(true);
	let locationHistory = $state(true);
	let deleting = $state(false);

	function exportMyData() {
		const data = {
			exported_at: new Date().toISOString(),
			user: auth.user,
			privacy_preferences: { marketingConsent, aiPersonalization, locationHistory }
		};
		const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = 'kazi-my-gdpr-data.json';
		a.click();
		URL.revokeObjectURL(url);
		toast.success('আপনার ব্যক্তিগত ডাটা JSON ফাইল হিসেবে ডাউনলোড হয়েছে');
	}

	async function deleteAccount() {
		if (!confirm('সতর্কতা: আপনি কি স্থায়ীভাবে আপনার অ্যাকাউন্ট মুছে ফেলতে চান? এটি আর ফিরিয়ে আনা যাবে না।')) return;
		deleting = true;
		try {
			const res = await api.delete('/auth/me');
			if (res.success) {
				await removeCurrentPushToken().catch(() => {});
				auth.logout();
				toast.success('আপনার অ্যাকাউন্ট GDPR অনুযায়ী নিরাপদে মুছে ফেলা হয়েছে');
				goto('/');
			} else toast.error(res.error || 'অ্যাকাউন্ট ডিলিট করা যায়নি');
		} finally {
			deleting = false;
		}
	}
</script>

<svelte:head><title>অ্যাকাউন্ট ও প্রাইভেসি (GDPR) | KAZI</title></svelte:head>

<div class="max-w-3xl mx-auto px-4 py-8 space-y-6">
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2"><ShieldCheck class="w-6 h-6 text-[#00EB79]" /> অ্যাকাউন্ট প্রাইভেসি ও GDPR কন্ট্রোল</h1>
			<p class="text-xs text-slate-500 mt-1">আপনার ডাটা, সম্মতি (Consent) এবং অ্যাকাউন্ট সুরক্ষা পরিচালনা করুন</p>
		</div>
		<a href="/profile"><Button variant="outline" size="sm" class="rounded-xl text-xs cursor-pointer"><User class="w-3.5 h-3.5 mr-1" /> প্রোফাইল দেখুন</Button></a>
	</div>

	<Card class="rounded-3xl border-slate-200/80">
		<CardHeader class="border-b border-slate-100 pb-3"><CardTitle class="text-sm font-bold">ডাটা ও প্রাইভেসি সম্মতি (Consent Manager)</CardTitle></CardHeader>
		<CardContent class="p-6 space-y-4">
			<div class="flex items-center justify-between"><div><p class="text-xs font-bold">AI পার্সোনালাইজড রেকমেন্ডেশন</p><p class="text-[11px] text-slate-500">আপনার পছন্দের খাবার ও রেস্তোরাঁ সাজেস্ট করতে</p></div><Switch checked={aiPersonalization} onCheckedChange={(v) => (aiPersonalization = v)} /></div>
			<div class="flex items-center justify-between"><div><p class="text-xs font-bold">মার্কেটিং ও প্রমোশনাল অফার</p><p class="text-[11px] text-slate-500">ইমেইল ও পুশ নোটিফিকেশনে ডিসকাউন্ট কুপন</p></div><Switch checked={marketingConsent} onCheckedChange={(v) => (marketingConsent = v)} /></div>
			<div class="flex items-center justify-between"><div><p class="text-xs font-bold">লোকেশন হিস্ট্রি</p><p class="text-[11px] text-slate-500">দ্রুত ঠিকানা সিলেকশন ও সঠিক ETA-এর জন্য</p></div><Switch checked={locationHistory} onCheckedChange={(v) => (locationHistory = v)} /></div>
		</CardContent>
	</Card>

	<Card class="rounded-3xl border-slate-200/80">
		<CardContent class="p-6 flex flex-wrap items-center justify-between gap-4">
			<div>
				<h2 class="text-sm font-bold text-slate-900 dark:text-white">আপনার ব্যক্তিগত ডাটা ডাউনলোড করুন (GDPR Export)</h2>
				<p class="text-xs text-slate-500 mt-0.5">আপনার প্রোফাইল ও প্রাইভেসি সেটিংস JSON ফরম্যাটে সংরক্ষণ করুন</p>
			</div>
			<Button variant="outline" onclick={exportMyData} class="rounded-xl text-xs font-bold cursor-pointer"><Download class="w-4 h-4 mr-1.5" /> ডাটা ডাউনলোড</Button>
		</CardContent>
	</Card>

	<Card class="rounded-3xl border-rose-200 bg-rose-50/30">
		<CardContent class="p-6 flex flex-wrap items-center justify-between gap-4">
			<div>
				<h2 class="text-sm font-bold text-rose-800">স্থায়ীভাবে অ্যাকাউন্ট মুছে ফেলুন (Right to Erasure)</h2>
				<p class="text-xs text-rose-600 mt-0.5">আপনার ব্যক্তিগত তথ্য অ্যানোনিমাইজ করা হবে এবং লগইন বন্ধ হয়ে যাবে</p>
			</div>
			<Button variant="destructive" onclick={deleteAccount} disabled={deleting} class="rounded-xl text-xs font-bold cursor-pointer"><Trash2 class="w-4 h-4 mr-1.5" /> {deleting ? 'মুছে ফেলা হচ্ছে...' : 'অ্যাকাউন্ট ডিলিট করুন'}</Button>
		</CardContent>
	</Card>
</div>
