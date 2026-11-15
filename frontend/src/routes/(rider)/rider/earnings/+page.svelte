<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import {
		DollarSign,
		TrendingUp,
		Calendar,
		ArrowUpRight,
		Bike,
		MapPin,
		CheckCircle2,
		Wallet,
		Download,
		CreditCard
	} from 'lucide-svelte';

	const earningsSummary = {
		today: 320,
		todayDeliveries: 4,
		todayTips: 50,
		weekTotal: 2450,
		weekDeliveries: 38,
		monthTotal: 10850,
		pendingPayout: 1850
	};

	const completedTrips = [
		{
			id: 'ORD-9021',
			restaurant: 'কাচ্চি ভাই - ধানমন্ডি',
			dropoff: 'হাউজ ২৪, রোড ৭, ধানমন্ডি',
			time: 'দুপুর ১:৪৫',
			fare: 60,
			tip: 20,
			status: 'সম্পন্ন'
		},
		{
			id: 'ORD-8944',
			restaurant: 'সুলতান্স ডাইন - ঝিগাতলা',
			dropoff: 'ব্লক সি, লালমাটিয়া',
			time: 'দুপুর ১২:২০',
			fare: 80,
			tip: 30,
			status: 'সম্পন্ন'
		},
		{
			id: 'ORD-8812',
			restaurant: 'টেকআউট - ধানমন্ডি ২',
			dropoff: 'গ্রিন রোড, ঢাকা',
			time: 'সকাল ১১:০৫',
			fare: 90,
			tip: 0,
			status: 'সম্পন্ন'
		},
		{
			id: 'ORD-8730',
			restaurant: 'মিনিসো মার্ট - গ্রোসারি',
			dropoff: 'সাত মসজিদ রোড, ধানমন্ডি',
			time: 'সকাল ৯:৫০',
			fare: 90,
			tip: 0,
			status: 'সম্পন্ন'
		}
	];
</script>

<svelte:head>
	<title>উপার্জন ও হিসাব | রাইডার এক্সপ্রেস</title>
</svelte:head>

<div class="space-y-6 max-w-5xl">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<DollarSign class="w-5 h-5" />
				</div>
				<span>উপার্জন ও পেমেন্ট হিস্ট্রি</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				ডেলিভারি ট্রিপ ফি, গ্রাহক বকশিশ (টিপ) এবং উইকলি ইনসেন্টিভ বোনাস হিসেব
			</p>
		</div>

		<div class="flex items-center gap-2">
			<Button
				variant="outline"
				class="h-10 rounded-xl border-slate-200 text-xs font-bold gap-2 text-slate-700 bg-white hover:bg-slate-50"
			>
				<Download class="w-4 h-4 text-slate-500" />
				<span>স্টেটমেন্ট ডাউনলোড</span>
			</Button>
		</div>
	</div>

	<!-- Top Metrics Grid -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-1">
			<span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">আজকের মোট আয়</span>
			<div class="text-3xl font-black text-slate-900 font-mono">৳{earningsSummary.today}.০০</div>
			<div class="text-xs text-emerald-600 font-semibold flex items-center gap-1 pt-1">
				<CheckCircle2 class="w-3.5 h-3.5" />
				<span>{earningsSummary.todayDeliveries}টি ট্রিপ সম্পন্ন</span>
			</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-1">
			<span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">এই সপ্তাহের আয়</span>
			<div class="text-3xl font-black text-[#5B4DFF] font-mono">৳{earningsSummary.weekTotal}.০০</div>
			<div class="text-xs text-slate-500 font-medium pt-1">
				{earningsSummary.weekDeliveries}টি ডেলিভারি
			</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-1">
			<span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">মাসিক মোট উপার্জন</span>
			<div class="text-3xl font-black text-slate-900 font-mono">৳{earningsSummary.monthTotal}.০০</div>
			<div class="text-xs text-emerald-600 font-semibold flex items-center gap-1 pt-1">
				<TrendingUp class="w-3.5 h-3.5" />
				<span>+১২% গত মাসের চেয়ে বেশি</span>
			</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-1">
			<span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">উত্তোলনযোগ্য ব্যালেন্স</span>
			<div class="text-3xl font-black text-amber-600 font-mono">৳{earningsSummary.pendingPayout}.০০</div>
			<div class="text-xs text-slate-500 font-medium pt-1">
				পরবর্তী পে-আউট: আগামী রবিবার
			</div>
		</div>
	</div>

	<!-- Payout Account Info Card -->
	<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div class="flex items-center gap-3.5">
			<div class="w-12 h-12 rounded-xl bg-pink-50 border border-pink-100 text-pink-600 flex items-center justify-center shrink-0">
				<Wallet class="w-6 h-6" />
			</div>
			<div>
				<h3 class="text-sm font-bold text-slate-900">পে-আউট ওয়ালেট: বিকাশ পার্সোনাল</h3>
				<p class="text-xs text-slate-500 mt-0.5">অ্যাকাউন্ট নম্বর: ০১৭******২২ (ভেরিফাইড ও সক্রিয়)</p>
			</div>
		</div>
		<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 font-bold text-xs px-3 py-1 self-start sm:self-auto">
			স্বয়ংক্রিয় উইকলি ট্রান্সফার সক্রিয়
		</Badge>
	</div>

	<!-- Completed Trips Table -->
	<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs overflow-hidden">
		<div class="p-5 border-b border-slate-100 flex items-center justify-between">
			<div>
				<h2 class="text-base font-bold text-slate-900">আজকের ট্রিপ বিবরণ</h2>
				<p class="text-xs text-slate-500 mt-0.5">প্রতিটি ট্রিপের বেস ফেয়ার এবং টিপসের বিস্তারিত বিবরণ</p>
			</div>
			<Badge class="bg-slate-100 text-slate-700 font-mono text-xs font-bold">
				মোট ৪টি ট্রিপ
			</Badge>
		</div>

		<div class="overflow-x-auto">
			<table class="w-full text-left text-xs">
				<thead class="bg-slate-50 text-slate-500 uppercase tracking-wider text-[11px] font-bold border-b border-slate-100">
					<tr>
						<th class="py-3 px-5">অর্ডার নম্বর</th>
						<th class="py-3 px-5">পিকআপ রেস্তোরাঁ</th>
						<th class="py-3 px-5">ডেলিভারি এলাকা</th>
						<th class="py-3 px-5">সময়</th>
						<th class="py-3 px-5">ট্রিপ ফি</th>
						<th class="py-3 px-5">বকশিশ (Tip)</th>
						<th class="py-3 px-5">মোট আয়</th>
						<th class="py-3 px-5 text-right">স্ট্যাটাস</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100">
					{#each completedTrips as trip}
						<tr class="hover:bg-slate-50/80 transition-colors">
							<td class="py-3.5 px-5 font-mono font-bold text-slate-900">{trip.id}</td>
							<td class="py-3.5 px-5 font-semibold text-slate-800">{trip.restaurant}</td>
							<td class="py-3.5 px-5 text-slate-600">{trip.dropoff}</td>
							<td class="py-3.5 px-5 text-slate-500 font-medium">{trip.time}</td>
							<td class="py-3.5 px-5 font-mono font-bold text-slate-800">৳{trip.fare}</td>
							<td class="py-3.5 px-5 font-mono font-bold text-emerald-600">
								{trip.tip > 0 ? `+৳${trip.tip}` : '—'}
							</td>
							<td class="py-3.5 px-5 font-mono font-black text-[#5B4DFF]">
								৳{trip.fare + trip.tip}
							</td>
							<td class="py-3.5 px-5 text-right">
								<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">
									{trip.status}
								</Badge>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</div>
</div>
