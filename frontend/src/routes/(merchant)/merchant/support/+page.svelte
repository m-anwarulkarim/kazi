<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Headphones, Send, CheckCircle2, BookOpen } from 'lucide-svelte';

	let subject = $state('');
	let category = $state('merchant');
	let description = $state('');
	let submitting = $state(false);
	let tickets = $state<any[]>([]);

	async function loadTickets() {
		try {
			const res = await api.get<any[]>('/orders/support-tickets');
			if (res.success && Array.isArray(res.data)) tickets = res.data;
		} catch {
			// ignore
		}
	}

	async function submitTicket() {
		if (subject.trim().length < 5 || description.trim().length < 10) {
			toast.error('বিষয় (কমপক্ষে ৫ অক্ষর) এবং বিস্তারিত (কমপক্ষে ১০ অক্ষর) লিখুন');
			return;
		}
		submitting = true;
		try {
			const res = await api.post('/orders/support-tickets', {
				subject: subject.trim(),
				category,
				description: description.trim()
			});
			if (res.success) {
				toast.success('মার্চেন্ট সাপোর্ট টিকেট সফলভাবে জমা হয়েছে!');
				subject = '';
				description = '';
				await loadTickets();
			} else {
				toast.error(res.error || 'টিকেট পাঠানো যায়নি');
			}
		} finally {
			submitting = false;
		}
	}

	onMount(loadTickets);
</script>

<svelte:head>
	<title>মার্চেন্ট হেল্পডেস্ক ও সাপোর্ট | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto">
	<div>
		<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
			<Headphones class="w-6 h-6 text-[#5B4DFF]" />
			<span>মার্চেন্ট হেল্পডেস্ক ও নলেজ বেস</span>
		</h1>
		<p class="text-xs text-slate-500 mt-1">পে-আউট, ডেলিভারি ডিসপিউট বা মেনু সংক্রান্ত যেকোনো সহায়তার জন্য ২৪/৭ পার্টনার সাপোর্ট</p>
	</div>

	<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
		{#each [
			{ q: 'পে-আউট কত দিনে ব্যাংকে আসে?', a: 'প্রতি সপ্তাহের মঙ্গলবার ও শুক্রবার স্বয়ংক্রিয়ভাবে অথবা রিকোয়েস্টের ২৪ ঘণ্টার মধ্যে।' },
			{ q: 'রাশ আওয়ার মোড কীভাবে কাজ করে?', a: 'উপরের বার থেকে রাশ আওয়ার চালু করলে কাস্টমারের ডেলিভারি সময়ে অতিরিক্ত +১৫ মিনিট যুক্ত হয়।' },
			{ q: 'কমিশন রেট কীভাবে হিসাব হয়?', a: 'অর্ডার সাবটোটালের ওপর চুক্তিভিত্তিক কমিশন (ডিফল্ট ১৫%) প্রযোজ্য।' }
		] as faq}
			<Card class="rounded-2xl border-slate-200/80">
				<CardContent class="p-4 space-y-1.5">
					<div class="text-xs font-bold text-slate-900 flex items-center gap-1.5"><BookOpen class="w-3.5 h-3.5 text-[#5B4DFF]" /> {faq.q}</div>
					<p class="text-[11px] text-slate-500 leading-relaxed">{faq.a}</p>
				</CardContent>
			</Card>
		{/each}
	</div>

	<Card class="rounded-3xl border-slate-200/80">
		<CardHeader class="border-b border-slate-100 pb-3">
			<CardTitle class="text-sm font-bold">নতুন সাপোর্ট টিকেট খুলুন</CardTitle>
		</CardHeader>
		<CardContent class="p-5 space-y-3">
			<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
				<input bind:value={subject} placeholder="সমস্যার বিষয় *" class="sm:col-span-2 h-10 px-3 rounded-xl border border-slate-200 text-sm" />
				<select bind:value={category} class="h-10 px-3 rounded-xl border border-slate-200 text-sm bg-white">
					<option value="merchant">মার্চেন্ট অপারেশন</option>
					<option value="payment">পে-আউট ও বিলিং</option>
					<option value="order">অর্ডার ডিসপিউট</option>
					<option value="account">অ্যাকাউন্ট ও KYB</option>
				</select>
			</div>
			<textarea bind:value={description} rows="3" placeholder="বিস্তারিত বিবরণ লিখুন..." class="w-full p-3 rounded-xl border border-slate-200 text-sm"></textarea>
			<Button onclick={submitTicket} disabled={submitting} class="rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer">
				<Send class="w-3.5 h-3.5 mr-1.5" /> {submitting ? 'পাঠানো হচ্ছে...' : 'টিকেট জমা দিন'}
			</Button>
		</CardContent>
	</Card>

	{#if tickets.length > 0}
		<div class="space-y-2">
			<h2 class="text-sm font-bold text-slate-800">আপনার টিকেটসমূহ ({tickets.length})</h2>
			{#each tickets as tk}
				<Card class="rounded-2xl border-slate-200/80">
					<CardContent class="p-4 flex items-center justify-between gap-3">
						<div>
							<p class="text-xs font-bold text-slate-900">{tk.subject}</p>
							<p class="text-[11px] text-slate-500 mt-0.5">{tk.description}</p>
						</div>
						<Badge class="bg-violet-100 text-[#5B4DFF] text-[10px]">{tk.status}</Badge>
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>
