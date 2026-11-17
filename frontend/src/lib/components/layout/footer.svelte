<script lang="ts">
	import { Flame, UtensilsCrossed, Bike, Store, Phone, Heart, Shield } from 'lucide-svelte';
</script>

<footer class="w-full bg-white dark:bg-slate-900 border-t border-slate-200 dark:border-slate-700/80 dark:border-slate-700/80 py-12 mt-auto">
	<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
		<div class="grid grid-cols-1 md:grid-cols-4 gap-8 mb-8">
			<!-- Col 1: Brand & About -->
			<div class="space-y-3">
				<div class="flex items-center gap-2.5">
					<div class="w-9 h-9 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/25">
						<Flame class="w-5 h-5" />
					</div>
					<span class="font-extrabold text-slate-900 dark:text-white text-lg tracking-tight">
						KAZI <span class="text-[#5B4DFF]">FOOD</span>
					</span>
				</div>
				<p class="text-xs text-slate-500 dark:text-slate-400 dark:text-slate-500 leading-relaxed">
					আপনার শহরের সেরা রেস্তোরাঁর গরম গরম খাবার ও তাজা গ্রোসারি ২৫-৩৫ মিনিটে আপনার দরজায় পৌঁছে দেওয়ার বিশ্বস্ত অনলাইন ফুড প্ল্যাটফর্ম।
				</p>
				<div class="flex items-center gap-2 text-xs text-slate-600 pt-1">
					<Phone class="w-3.5 h-3.5 text-[#5B4DFF]" />
					<span class="font-bold">হটলাইন: ০৯৬১২-৮৮৯৯০০</span>
				</div>
			</div>

			<!-- Col 2: Popular Cuisines -->
			<div>
				<h4 class="text-xs font-bold text-slate-900 dark:text-white uppercase tracking-wider mb-3">জনপ্রিয় খাবার ও কুইজিন</h4>
				<ul class="space-y-2 text-xs text-slate-600">
					<li><a href="/?cuisine=biryani" class="hover:text-[#5B4DFF] transition-colors">বাসমতি কাচ্চি ও বিরিয়ানি</a></li>
					<li><a href="/?cuisine=burger" class="hover:text-[#5B4DFF] transition-colors">জুসি গোরমেট বার্গার ও ফ্রাইস</a></li>
					<li><a href="/?cuisine=pizza" class="hover:text-[#5B4DFF] transition-colors">ইতালিয়ান চিজ পিজ্জা ও পাস্তা</a></li>
					<li><a href="/?cuisine=traditional" class="hover:text-[#5B4DFF] transition-colors">পুরান ঢাকার ঐতিহ্যবাহী তেহারি</a></li>
					<li><a href="/?cuisine=dessert" class="hover:text-[#5B4DFF] transition-colors">মিষ্টি, ডেজার্ট ও ফ্রেশ বেকারি</a></li>
				</ul>
			</div>

			<!-- Col 3: Customer Support & Links -->
			<div>
				<h4 class="text-xs font-bold text-slate-900 dark:text-white uppercase tracking-wider mb-3">গ্রাহক সেবা ও ট্র্যাকিং</h4>
				<ul class="space-y-2 text-xs text-slate-600">
					<li><a href="/orders" class="hover:text-[#5B4DFF] transition-colors">আমার অর্ডার হিস্ট্রি</a></li>
					<li><a href="/profile" class="hover:text-[#5B4DFF] transition-colors">কাস্টমার প্রোফাইল ও ঠিকানা</a></li>
					<li><a href="/cart" class="hover:text-[#5B4DFF] transition-colors">শপিং কার্ট ও চেকআউট</a></li>
					<li><a href="/profile" class="hover:text-[#5B4DFF] transition-colors">সাহায্য ও সাপোর্ট সেন্টার</a></li>
				</ul>
			</div>

			<!-- Col 4: Business & Partner Onboarding -->
			<div>
				<h4 class="text-xs font-bold text-slate-900 dark:text-white uppercase tracking-wider mb-3">পার্টনারশিপ ও ক্যারিয়ার</h4>
				<ul class="space-y-2 text-xs text-slate-600 dark:text-slate-400">
					<li>
						<a href="/merchant/login" class="hover:text-[#5B4DFF] dark:hover:text-violet-400 transition-colors flex items-center gap-1.5 font-medium">
							<Store class="w-3.5 h-3.5 text-amber-500" />
							<span>রেস্তোরাঁ মার্চেন্ট লগইন</span>
						</a>
					</li>
					<li>
						<a href="/rider/login" class="hover:text-[#5B4DFF] dark:hover:text-violet-400 transition-colors flex items-center gap-1.5 font-medium">
							<Bike class="w-3.5 h-3.5 text-emerald-500" />
							<span>রাইডার ফ্লিট লগইন</span>
						</a>
					</li>
					<li>
						<a href="/admin/login" class="hover:text-[#5B4DFF] dark:hover:text-violet-400 transition-colors flex items-center gap-1.5 font-medium">
							<Shield class="w-3.5 h-3.5 text-violet-500" />
							<span>অ্যাডমিন কনসোল লগইন</span>
						</a>
					</li>
				</ul>
			</div>
		</div>

		<div class="pt-6 border-t border-slate-100 flex flex-col sm:flex-row items-center justify-between gap-4 text-xs text-slate-400 dark:text-slate-500">
			<p>© 2026 KAZI Food Platform. সর্বস্বত্ব সংরক্ষিত।</p>
			<div class="flex items-center gap-4">
				<span>১০০% হালাল ও হাইজিনিক খাবার</span>
				<span>•</span>
				<span>সরাসরি জিপিএস ট্র্যাকিং</span>
				<span>•</span>
				<span>ক্যাশ অন ডেলিভারি</span>
			</div>
		</div>
	</div>
</footer>
