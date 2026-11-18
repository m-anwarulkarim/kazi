<script lang="ts">
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Sparkles } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	const HUB_ITEMS = [
		{ href: '/turbo-mart', title: 'Turbo Mart (20 min)', titleBn: 'টার্বো মার্ট (২০ মি.)', desc: 'Dark store express grocery delivery', descBn: 'ডার্ক স্টোর এক্সপ্রেস গ্রোসারি', emoji: '⚡', tag: '20 min', tagBn: '২০ মি.' },
		{ href: '/grocery', title: 'Fresh Grocery', titleBn: 'কাঁচাবাজার ও গ্রোসারি', desc: 'Fresh vegetables, fish & meat', descBn: 'তাজা সবজি, মাছ ও মাংস', emoji: '🥬', tag: 'Fresh', tagBn: 'ফ্রেশ' },
		{ href: '/pharmacy', title: 'KAZI Pharmacy', titleBn: 'কাজী ফার্মেসি', desc: 'Prescriptions & genuine medicine', descBn: 'প্রেসক্রিপশন ও আসল ওষুধ', emoji: '💊', tag: '24/7', tagBn: '২৪/৭' },
		{ href: '/parcel', title: 'KAZI Parcel', titleBn: 'কাজী পার্সেল', desc: 'Same-day pickup & delivery', descBn: 'সেম-ডে পিকআপ ও ডেলিভারি', emoji: '📦', tag: '60 min', tagBn: '৬০ মি.' },
		{ href: '/rides', title: 'KAZI Rides', titleBn: 'কাজী রাইডস', desc: 'Bike, car & premium rides', descBn: 'বাইক, কার ও প্রিমিয়াম', emoji: '🚗', tag: 'Live', tagBn: 'লাইভ' },
		{ href: '/services/home', title: 'Home Services', titleBn: 'হোম সার্ভিস', desc: 'AC repair, electrician & cleaning', descBn: 'এসি, ইলেকট্রিশিয়ান ও ক্লিনিং', emoji: '🔧', tag: 'Warranty', tagBn: 'ওয়ারেন্টি' },
		{ href: '/services/beauty', title: 'Beauty & Wellness', titleBn: 'বিউটি ও ওয়েলনেস', desc: 'Salon & spa at your home', descBn: 'সেলুন ও স্পা এখন বাসায়', emoji: '💅', tag: 'Home', tagBn: 'হোম' },
		{ href: '/services/laundry', title: 'Laundry & Dry Clean', titleBn: 'লন্ড্রি ও ড্রাই ক্লিন', desc: 'Free pickup, 24-hour delivery', descBn: 'ফ্রি পিকআপ, ২৪ ঘণ্টায় ডেলিভারি', emoji: '👔', tag: 'Express', tagBn: 'এক্সপ্রেস' },
		{ href: '/services/telehealth', title: 'Telehealth & Lab', titleBn: 'টেলিহেলথ ও ল্যাব', desc: 'Video doctor & home lab tests', descBn: 'ভিডিও ডাক্তার ও হোম টেস্ট', emoji: '🩺', tag: 'BMDC', tagBn: 'BMDC' },
		{ href: '/services/travel', title: 'Travel & Hotels', titleBn: 'ট্রাভেল ও হোটেল', desc: 'Resorts, flights & tour deals', descBn: 'রিসোর্ট, ফ্লাইট ও ট্যুর', emoji: '✈️', tag: 'Deals', tagBn: 'ডিল' },
		{ href: '/services/transport', title: 'Bus & Metro Tickets', titleBn: 'বাস ও মেট্রো টিকেট', desc: 'Intercity bus & MRT passes', descBn: 'ইন্টারসিটি বাস ও MRT পাস', emoji: '🚌', tag: 'E-Ticket', tagBn: 'ই-টিকিট' },
		{ href: '/services/events', title: 'Movies & Events', titleBn: 'মুভি ও ইভেন্ট', desc: 'Cineplex & concert passes', descBn: 'সিনেপ্লেক্স ও কনসার্ট পাস', emoji: '🎬', tag: 'QR Pass', tagBn: 'QR পাস' },
		{ href: '/services/charity', title: 'Charity & Food Bank', titleBn: 'চ্যারিটি ও ফুড ব্যাংক', desc: 'Transparent micro-donations', descBn: 'স্বচ্ছ মাইক্রো-ডোনেশন', emoji: '💚', tag: 'Impact', tagBn: 'ইমপ্যাক্ট' },
		{ href: '/ai/assistant', title: 'AI Shopping Assistant', titleBn: 'AI শপিং অ্যাসিস্ট্যান্ট', desc: 'Live streaming KAZI AI chat', descBn: 'লাইভ স্ট্রিমিং বাংলা AI', emoji: '🤖', tag: 'AI', tagBn: 'AI' },
		{ href: '/ai/meal-planner', title: 'AI Meal Planner', titleBn: 'AI মিল প্ল্যানার', desc: 'Budget-friendly recipe-to-cart', descBn: 'বাজেট অনুযায়ী রেসিপি-টু-কার্ট', emoji: '🍱', tag: 'AI', tagBn: 'AI' },
		{ href: '/wallet/transfer', title: 'P2P Send Money', titleBn: 'P2P সেন্ড মানি', desc: 'Zero-fee instant transfers', descBn: 'জিরো ফি ইনস্ট্যান্ট ট্রান্সফার', emoji: '💸', tag: 'Fintech', tagBn: 'ফিনটেক' },
		{ href: '/wallet/bills', title: 'Utility Bill Pay', titleBn: 'ইউটিলিটি বিল পে', desc: 'Electricity, gas, water & recharge', descBn: 'বিদ্যুৎ, গ্যাস, পানি ও রিচার্জ', emoji: '🧾', tag: 'Fintech', tagBn: 'ফিনটেক' },
		{ href: '/corporate', title: 'KAZI Corporate (B2B)', titleBn: 'কাজী কর্পোরেট (B2B)', desc: 'Office lunches & bulk catering', descBn: 'অফিস লাঞ্চ ও বাল্ক ক্যাটারিং', emoji: '🏢', tag: 'B2B', tagBn: 'B2B' },
		{ href: '/sustainability', title: 'Food Rescue & Green', titleBn: 'ফুড রেসকিউ ও গ্রিন', desc: 'Up to 60% off surplus food rescue', descBn: '৬০% ছাড়ে সারপ্লাস ফুড রেসকিউ', emoji: '🌱', tag: 'Eco', tagBn: 'ইকো' },
		{ href: '/rewards/games', title: 'Reward Games', titleBn: 'রিওয়ার্ড গেমস', desc: 'Spin wheel & daily streaks', descBn: 'স্পিন হুইল ও ডেইলি স্ট্রিক', emoji: '🎡', tag: 'Win', tagBn: 'জিতুন' }
	];
</script>

<svelte:head>
	<title>{isBn ? 'কাজী সুপার-অ্যাপ সার্ভিস হাব | KAZI' : 'KAZI SuperApp Service Hub | KAZI'}</title>
</svelte:head>

<div class="max-w-7xl mx-auto px-4 py-8 space-y-6">
	<div class="rounded-3xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] border border-[#00EB79]/20 text-white p-8 shadow-lg">
		<Badge class="bg-white/20 text-white border-white/30 mb-2"><Sparkles class="w-3.5 h-3.5 mr-1" /> ALL-IN-ONE SUPERAPP</Badge>
		<h1 class="text-3xl font-black">{isBn ? 'কাজী সুপার-অ্যাপ সার্ভিস হাব' : 'KAZI SuperApp Service Hub'}</h1>
		<p class="text-sm text-white/90 mt-1">
			{isBn
				? 'ফুড, মার্ট, ফার্মেসি, পার্সেল, রাইড, হোম সার্ভিস, ফিনটেক ও AI — সবকিছু এক প্ল্যাটফর্মে'
				: 'Food, Mart, Pharmacy, Parcel, Rides, Home Services, Fintech & AI — everything in one platform'}
		</p>
	</div>

	<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-4">
		{#each HUB_ITEMS as item}
			<a href={item.href} class="block group">
				<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 hover:border-[#00EB79] hover:shadow-md transition-all h-full">
					<CardContent class="p-4 space-y-2">
						<div class="flex items-center justify-between">
							<span class="text-3xl group-hover:scale-110 transition-transform">{item.emoji}</span>
							<Badge class="bg-[#00EB79]/15 text-[#00EB79] border border-[#00EB79]/25 text-[10px] font-bold">{isBn ? item.tagBn : item.tag}</Badge>
						</div>
						<h2 class="font-bold text-sm text-slate-900 dark:text-white group-hover:text-[#00EB79]">{isBn ? item.titleBn : item.title}</h2>
						<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-snug">{isBn ? item.descBn : item.desc}</p>
					</CardContent>
				</Card>
			</a>
		{/each}
	</div>
</div>
