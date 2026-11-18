<script lang="ts">
	import { Flame, Bike, Store, Phone } from 'lucide-svelte';
	import { t, i18n } from '$lib/i18n/index.svelte.js';
</script>

<footer class="w-full py-12 pb-28 lg:pb-12 mt-auto border-t border-slate-200 dark:border-white/10 bg-white dark:bg-[#04110D] text-slate-900 dark:text-white transition-colors">
	<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
		<div class="grid grid-cols-1 md:grid-cols-4 gap-8 mb-8">
			<!-- Col 1: Brand & About -->
			<div class="space-y-3">
				<div class="flex items-center gap-2.5">
					<div class="w-9 h-9 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 dark:from-[#00EB79] dark:to-[#00EB79] text-white dark:text-[#04110D] flex items-center justify-center shadow-sm shadow-[#5B4DFF]/25 dark:shadow-[#00EB79]/25">
						<Flame class="w-5 h-5" />
					</div>
					<span class="font-extrabold text-lg tracking-tight text-slate-900 dark:text-white">
						KAZI <span class="text-[#5B4DFF] dark:text-[#00EB79]">SUPERAPP</span>
					</span>
				</div>
				<p class="text-xs leading-relaxed text-slate-500 dark:text-white/60">
					{t('footer_tagline')}
				</p>
				<div class="flex items-center gap-2 text-xs pt-1 text-slate-600 dark:text-white/75">
					<Phone class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-[#00EB79]" />
					<span class="font-bold">{t('footer_hotline')}</span>
				</div>
			</div>

			<!-- Col 2: Popular Cuisines -->
			<div>
				<h4 class="text-xs font-bold uppercase tracking-wider mb-3 text-slate-900 dark:text-white">
					{t('popular_cuisines_footer')}
				</h4>
				<ul class="space-y-2 text-xs text-slate-600 dark:text-white/60">
					<li><a href="/food?cuisine=biryani" class="hover:text-[#5B4DFF] dark:hover:text-[#00EB79] transition-colors">{i18n.isBangla ? 'বাসমতি কাচ্চি ও বিরিয়ানি' : 'Basmati Kacchi & Biryani'}</a></li>
					<li><a href="/food?cuisine=burger" class="hover:text-[#5B4DFF] dark:hover:text-[#00EB79] transition-colors">{i18n.isBangla ? 'জুসি গোরমেট বার্গার ও ফ্রাইস' : 'Juicy Gourmet Burgers & Fries'}</a></li>
					<li><a href="/food?cuisine=pizza" class="hover:text-[#5B4DFF] dark:hover:text-[#00EB79] transition-colors">{i18n.isBangla ? 'ইতালিয়ান চিজ পিজ্জা ও পাস্তা' : 'Italian Cheese Pizza & Pasta'}</a></li>
					<li><a href="/food?cuisine=traditional" class="hover:text-[#5B4DFF] dark:hover:text-[#00EB79] transition-colors">{i18n.isBangla ? 'পুরান ঢাকার ঐতিহ্যবাহী তেহারি' : 'Old Dhaka Traditional Tehari'}</a></li>
					<li><a href="/food?cuisine=dessert" class="hover:text-[#5B4DFF] dark:hover:text-[#00EB79] transition-colors">{i18n.isBangla ? 'মিষ্টি, ডেজার্ট ও ফ্রেশ বেকারি' : 'Sweets, Desserts & Fresh Bakery'}</a></li>
				</ul>
			</div>

			<!-- Col 3: Customer Support & Links -->
			<div>
				<h4 class="text-xs font-bold uppercase tracking-wider mb-3 text-slate-900 dark:text-white">
					{t('customer_service')}
				</h4>
				<ul class="space-y-2 text-xs text-slate-600 dark:text-white/60">
					<li><a href="/food" class="hover:text-[#5B4DFF] dark:hover:text-[#00EB79] transition-colors">{i18n.isBangla ? 'ফুড ডেলিভারি' : 'Food Delivery'}</a></li>
					<li><a href="/rides" class="hover:text-[#5B4DFF] dark:hover:text-[#00EB79] transition-colors">{i18n.isBangla ? 'রাইড বুকিং' : 'Book a Ride'}</a></li>
					<li><a href="/orders" class="hover:text-[#5B4DFF] dark:hover:text-[#00EB79] transition-colors">{t('my_orders')}</a></li>
					<li><a href="/support" class="hover:text-[#5B4DFF] dark:hover:text-[#00EB79] transition-colors">{t('help')} & {t('support')}</a></li>
				</ul>
			</div>

			<!-- Col 4: Business & Partner Onboarding -->
			<div>
				<h4 class="text-xs font-bold uppercase tracking-wider mb-3 text-slate-900 dark:text-white">
					{t('partnership_careers')}
				</h4>
				<ul class="space-y-2 text-xs text-slate-600 dark:text-white/60">
					<li>
						<a href="/merchant/login" class="hover:text-[#5B4DFF] dark:hover:text-[#00EB79] transition-colors flex items-center gap-1.5 font-medium">
							<Store class="w-3.5 h-3.5 text-amber-500 dark:text-amber-400" />
							<span>{t('merchant_login_footer')}</span>
						</a>
					</li>
					<li>
						<a href="/rider/login" class="hover:text-[#5B4DFF] dark:hover:text-[#00EB79] transition-colors flex items-center gap-1.5 font-medium">
							<Bike class="w-3.5 h-3.5 text-emerald-500 dark:text-[#00EB79]" />
							<span>{t('rider_login_footer')}</span>
						</a>
					</li>
					<li>
						<a href="/admin/login" class="hover:text-[#5B4DFF] dark:hover:text-[#00EB79] transition-colors flex items-center gap-1.5 font-medium">
							<Store class="w-3.5 h-3.5 text-indigo-500 dark:text-emerald-400" />
							<span>{t('admin_login_footer')}</span>
						</a>
					</li>
				</ul>
			</div>
		</div>

		<div class="pt-6 border-t border-slate-100 dark:border-white/10 flex flex-col sm:flex-row items-center justify-between gap-4 text-xs text-slate-400 dark:text-white/45">
			<p>{t('copyright')}</p>
			<div class="flex items-center gap-4">
				<span>{t('halal_highlight')}</span>
				<span>•</span>
				<span>{i18n.isBangla ? 'সরাসরি জিপিএস ট্র্যাকিং' : 'Live GPS Tracking'}</span>
				<span>•</span>
				<span>{t('cash_on_delivery')}</span>
			</div>
		</div>
	</div>
</footer>
