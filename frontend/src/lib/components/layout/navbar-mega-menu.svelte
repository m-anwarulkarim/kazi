<script lang="ts">
	import {
		Car,
		Package,
		Bike,
		Clock,
		Utensils,
		Users2,
		Zap,
		ShoppingBasket,
		Wallet,
		Trophy,
		Sparkles,
		Crown,
		HeartPulse,
		Search,
		Bot,
		Heart,
		Gift,
		Headphones,
		Briefcase,
		UtensilsCrossed,
		ShieldCheck,
		Store
	} from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	interface Props {
		open: boolean;
		onClose: () => void;
	}

	let { open, onClose }: Props = $props();

	let isBn = $derived(i18n.locale === 'bn');
</script>

{#if open}
	<!-- Click-away backdrop below navbar -->
	<button
		type="button"
		aria-label="Close services menu"
		onclick={onClose}
		class="fixed inset-x-0 top-16 bottom-0 z-20 bg-black/50 backdrop-blur-[2px] cursor-default border-0"
	></button>

	<!-- Full-Width Mega Menu Panel (Dual Mode: Crisp White Light | Obsidian-Emerald Dark) -->
	<div
		class="absolute inset-x-0 top-full z-30 bg-white/98 dark:bg-[#05140E]/98 backdrop-blur-xl border-t border-slate-200 dark:border-white/10 shadow-[0_24px_60px_rgba(15,23,42,0.12)] dark:shadow-[0_24px_60px_rgba(0,0,0,0.65)] animate-in fade-in slide-in-from-top-2 duration-150"
		role="region"
		aria-label="All KAZI Services"
	>
		<div class="max-w-7xl mx-auto px-6 lg:px-8 py-9">
			<div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-x-8 gap-y-8">
				<!-- Column 1: Transportation -->
				<div class="space-y-4">
					<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
						{isBn ? 'যাতায়াত ও পার্সেল' : 'Transportation'}
					</h3>
					<ul class="space-y-3.5">
						<li>
							<a href="/rides" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Car class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? 'রাইডস' : 'Rides'}</span>
							</a>
						</li>
						<li>
							<a href="/parcel" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Package class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? 'পার্সেল ও বক্স' : 'Parcel & Box'}</span>
							</a>
						</li>
						<li>
							<a href="/rides" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Bike class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? 'বাইক এক্সপ্রেস' : 'Bike'}</span>
							</a>
						</li>
						<li>
							<a href="/scheduled-orders" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Clock class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? 'শিডিউল অর্ডার' : 'Scheduled'}</span>
							</a>
						</li>
					</ul>
				</div>

				<!-- Column 2: Food & dining + Groceries -->
				<div class="space-y-7">
					<div class="space-y-4">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{isBn ? 'খাবার ও ডাইনিং' : 'Food & dining'}
						</h3>
						<ul class="space-y-3.5">
							<li>
								<a href="/food" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Utensils class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'ফুড ডেলিভারি' : 'Food'}</span>
								</a>
							</li>
							<li>
								<a href="/groups" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Users2 class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'গ্রুপ অর্ডার' : 'Group Order'}</span>
								</a>
							</li>
						</ul>
					</div>

					<div class="space-y-4">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{isBn ? 'গ্রোসারি' : 'Groceries'}
						</h3>
						<ul class="space-y-3.5">
							<li>
								<a href="/turbo-mart" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Zap class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'টার্বো মার্ট' : 'Turbo Mart'}</span>
								</a>
							</li>
							<li>
								<a href="/grocery" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<ShoppingBasket class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'সুপারমার্কেট' : 'Supermarkets'}</span>
								</a>
							</li>
						</ul>
					</div>
				</div>

				<!-- Column 3: Finance + Home services -->
				<div class="space-y-7">
					<div class="space-y-4">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{isBn ? 'ফিন্যান্স ও পে' : 'Finance'}
						</h3>
						<ul class="space-y-3.5">
							<li>
								<a href="/wallet" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Wallet class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'কাজী ওয়ালেট ও পে' : 'KAZI Pay'}</span>
								</a>
							</li>
							<li>
								<a href="/rewards" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Trophy class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'রিওয়ার্ডস ও লয়্যালটি' : 'Rewards'}</span>
								</a>
							</li>
						</ul>
					</div>

					<div class="space-y-4">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{isBn ? 'হোম সার্ভিস' : 'Home services'}
						</h3>
						<ul class="space-y-3.5">
							<li>
								<a href="/services" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Sparkles class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'হোম সার্ভিসেস' : 'Home Services'}</span>
								</a>
							</li>
							<li>
								<a href="/prime" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Crown class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'কাজী প্রাইম' : 'KAZI Prime'}</span>
								</a>
							</li>
						</ul>
					</div>
				</div>

				<!-- Column 4: Health & wellness + Shopping -->
				<div class="space-y-7">
					<div class="space-y-4">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{isBn ? 'হেলথ ও ওয়েলনেস' : 'Health & wellness'}
						</h3>
						<ul class="space-y-3.5">
							<li>
								<a href="/pharmacy" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<HeartPulse class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'ফার্মেসি ২৪/৭' : 'Pharmacy'}</span>
								</a>
							</li>
						</ul>
					</div>

					<div class="space-y-4">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{isBn ? 'শপিং ও AI' : 'Shopping & AI'}
						</h3>
						<ul class="space-y-3.5">
							<li>
								<a href="/search" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Search class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'AI স্মার্ট সার্চ' : 'AI Smart Search'}</span>
								</a>
							</li>
							<li>
								<a href="/ai" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Bot class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'কাজী AI অ্যাসিস্ট্যান্ট' : 'KAZI AI'}</span>
								</a>
							</li>
						</ul>
					</div>
				</div>

				<!-- Column 5: Gifts & giving -->
				<div class="space-y-4">
					<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
						{isBn ? 'গিফটস ও কমিউনিটি' : 'Gifts & giving'}
					</h3>
					<ul class="space-y-3.5">
						<li>
							<a href="/sustainability" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Heart class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? 'সাসটেইনেবিলিটি' : 'For Good'}</span>
							</a>
						</li>
						<li>
							<a href="/referrals" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Gift class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? 'রেফারেল ও গিফট' : 'Refer & Earn'}</span>
							</a>
						</li>
						<li>
							<a href="/support" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Headphones class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? '২৪/৭ সাপোর্ট' : '24/7 Support'}</span>
							</a>
						</li>
					</ul>
				</div>

				<!-- Column 6: For partners (with vertical left divider) -->
				<div class="space-y-4 lg:border-l lg:border-slate-200 dark:lg:border-white/10 lg:pl-7">
					<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
						{isBn ? 'পার্টনারদের জন্য' : 'For partners'}
					</h3>
					<ul class="space-y-3.5">
						<li>
							<a href="/corporate" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Briefcase class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? 'কাজী ফর বিজনেস' : 'KAZI for Business'}</span>
							</a>
						</li>
						<li>
							<a href="/merchant/onboarding" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Store class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? 'মার্চেন্ট হোন' : 'Become a merchant'}</span>
							</a>
						</li>
						<li>
							<a href="/rider/onboarding" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Bike class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? 'রাইডার হোন' : 'Become a rider'}</span>
							</a>
						</li>
						<li>
							<a href="/merchant/login" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<UtensilsCrossed class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? 'মার্চেন্ট পোর্টাল' : 'Merchant Portal'}</span>
							</a>
						</li>
						<li>
							<a href="/rider/login" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Bike class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? 'রাইডার পোর্টাল' : 'Rider Portal'}</span>
							</a>
						</li>
						<li>
							<a href="/admin" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<ShieldCheck class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{isBn ? 'অ্যাডমিন পোর্টাল' : 'Admin Portal'}</span>
							</a>
						</li>
					</ul>
				</div>
			</div>
		</div>
	</div>
{/if}
