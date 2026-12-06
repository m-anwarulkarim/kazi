<script lang="ts">
	import { Flame, Bike, Store, Phone, Download, Smartphone, Headphones, X } from 'lucide-svelte';
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	import { hardRefresh } from '$lib/utils/session-cleanup';
	import { auth } from '$lib/stores/auth.svelte';
	import { callStore } from '$lib/stores/call.svelte';

	let showGuestCallForm = $state(false);
	let guestName = $state('');
	let guestPhone = $state('');

	function handleFooterLiveCall() {
		if (callStore.callState !== 'idle') return;
		if (auth.isLoggedIn) {
			callStore.startCall({
				caller_name: auth.user?.full_name || 'KAZI Customer',
				caller_phone: auth.user?.phone || '',
				caller_role: 'customer',
				topic: 'Website Footer Live Call'
			});
			return;
		}
		showGuestCallForm = !showGuestCallForm;
	}

	function submitGuestCall() {
		showGuestCallForm = false;
		callStore.startCall({
			caller_name: guestName.trim() || 'Website Guest',
			caller_phone: guestPhone.trim(),
			caller_role: 'customer',
			topic: 'Guest Live Support Call'
		});
	}
</script>

<footer class="w-full py-12 pb-28 lg:pb-12 mt-auto border-t border-slate-200 dark:border-white/10 bg-white dark:bg-[#04110D] text-slate-900 dark:text-white transition-colors print:hidden">
	<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
		<div class="grid grid-cols-1 md:grid-cols-4 gap-8 mb-8">
			<!-- Col 1: Brand & About -->
			<div class="space-y-3">
				<div class="flex items-center gap-2.5">
					<div class="w-9 h-9 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 dark:from-primary dark:to-primary text-white dark:text-primary-foreground flex items-center justify-center shadow-sm shadow-[#5B4DFF]/25 dark:shadow-primary/25">
						<Flame class="w-5 h-5" />
					</div>
					<span class="font-extrabold text-lg tracking-tight text-slate-900 dark:text-white">
						KAZI <span class="text-[#5B4DFF] dark:text-primary">SUPERAPP</span>
					</span>
				</div>
				<p class="text-xs leading-relaxed text-slate-500 dark:text-white/60">
					{t('footer_tagline')}
				</p>
				<div class="pt-1 flex flex-wrap items-center gap-2">
					<button
						type="button"
						onclick={handleFooterLiveCall}
						disabled={callStore.callState !== 'idle'}
						class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-xs font-black shadow-sm transition-all cursor-pointer disabled:opacity-60"
					>
						<Headphones class="w-3.5 h-3.5" />
						<span>{i18n.isBangla ? 'লাইভ সাপোর্ট কল (ফ্রি)' : 'Live Support Call (Free)'}</span>
					</button>
					<a href="tel:+442079934043" class="inline-flex items-center gap-1.5 text-xs text-slate-600 dark:text-white/75 hover:text-[#5B4DFF] dark:hover:text-primary transition-colors">
						<Phone class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-primary" />
						<span class="font-bold">{t('footer_hotline')}</span>
					</a>
				</div>
				{#if showGuestCallForm}
					<div class="mt-2 p-3 rounded-2xl border border-[#00EB79]/40 bg-slate-50 dark:bg-white/[0.05] space-y-2">
						<div class="flex items-center justify-between">
							<span class="text-[11px] font-bold text-slate-800 dark:text-white">
								{i18n.isBangla ? 'আপনার নাম ও নাম্বার দিয়ে কল দিন' : 'Enter name & phone to call'}
							</span>
							<button
								type="button"
								onclick={() => (showGuestCallForm = false)}
								class="text-slate-400 hover:text-slate-600 dark:hover:text-white cursor-pointer"
								aria-label="Close"
							>
								<X class="w-3.5 h-3.5" />
							</button>
						</div>
						<input
							type="text"
							bind:value={guestName}
							placeholder={i18n.isBangla ? 'আপনার নাম (ঐচ্ছিক)' : 'Your name (optional)'}
							class="w-full h-8 px-2.5 rounded-lg border border-slate-200 dark:border-white/15 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white"
						/>
						<input
							type="tel"
							bind:value={guestPhone}
							placeholder={i18n.isBangla ? 'মোবাইল নাম্বার (ঐচ্ছিক)' : 'Phone number (optional)'}
							class="w-full h-8 px-2.5 rounded-lg border border-slate-200 dark:border-white/15 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white"
						/>
						<button
							type="button"
							onclick={submitGuestCall}
							class="w-full h-8 rounded-lg bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-xs font-black cursor-pointer transition-colors inline-flex items-center justify-center gap-1.5"
						>
							<Phone class="w-3.5 h-3.5" />
							<span>{i18n.isBangla ? 'এখনই কল করুন' : 'Start Live Call Now'}</span>
						</button>
					</div>
				{/if}
				<div class="pt-2 space-y-2">
					<p class="text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-white/50">
						{i18n.isBangla ? 'অ্যান্ড্রয়েড অ্যাপ ডাউনলোড' : 'Download Android App'}
					</p>
					<div class="flex flex-wrap gap-2">
						<a
							href="https://kaziai.tech/downloads/kazi-app.apk"
							download="kazi-app.apk"
							target="_blank"
							rel="noopener noreferrer"
							class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-emerald-500/10 hover:bg-emerald-500/20 text-emerald-700 dark:text-emerald-400 border border-emerald-500/25 text-xs font-bold transition-colors"
						>
							<Smartphone class="w-3.5 h-3.5" />
							<span>{i18n.isBangla ? 'কাস্টমার অ্যাপ' : 'Customer App'}</span>
							<Download class="w-3 h-3 opacity-80" />
						</a>
						<a
							href="https://kaziai.tech/downloads/kazi-rider.apk"
							download="kazi-rider.apk"
							target="_blank"
							rel="noopener noreferrer"
							class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-slate-100 hover:bg-slate-200 dark:bg-white/[0.06] dark:hover:bg-white/[0.12] text-slate-700 dark:text-white/85 border border-slate-200 dark:border-white/10 text-xs font-bold transition-colors"
						>
							<Bike class="w-3.5 h-3.5 text-emerald-500 dark:text-primary" />
							<span>{i18n.isBangla ? 'রাইডার অ্যাপ' : 'Rider App'}</span>
							<Download class="w-3 h-3 opacity-80" />
						</a>
					</div>
				</div>
			</div>

			<!-- Col 2: Popular Cuisines -->
			<div>
				<h4 class="text-xs font-bold uppercase tracking-wider mb-3 text-slate-900 dark:text-white">
					{t('popular_cuisines_footer')}
				</h4>
				<ul class="space-y-2 text-xs text-slate-600 dark:text-white/60">
					<li><a href="/food?cuisine=biryani" class="hover:text-[#5B4DFF] dark:hover:text-primary transition-colors">{t('basmati_kacchi_biryani')}</a></li>
					<li><a href="/food?cuisine=burger" class="hover:text-[#5B4DFF] dark:hover:text-primary transition-colors">{t('juicy_gourmet_burgers_fries')}</a></li>
					<li><a href="/food?cuisine=pizza" class="hover:text-[#5B4DFF] dark:hover:text-primary transition-colors">{t('italian_cheese_pizza_pasta')}</a></li>
					<li><a href="/food?cuisine=traditional" class="hover:text-[#5B4DFF] dark:hover:text-primary transition-colors">{t('old_dhaka_traditional_tehari')}</a></li>
					<li><a href="/food?cuisine=dessert" class="hover:text-[#5B4DFF] dark:hover:text-primary transition-colors">{t('sweets_desserts_fresh_bakery')}</a></li>
				</ul>
			</div>

			<!-- Col 3: Customer Support & Links -->
			<div>
				<h4 class="text-xs font-bold uppercase tracking-wider mb-3 text-slate-900 dark:text-white">
					{t('customer_service')}
				</h4>
				<ul class="space-y-2 text-xs text-slate-600 dark:text-white/60">
					<li><a href="/food" class="hover:text-[#5B4DFF] dark:hover:text-primary transition-colors">{t('food_delivery')}</a></li>
					<li><a href="/rides" class="hover:text-[#5B4DFF] dark:hover:text-primary transition-colors">{t('book_a_ride')}</a></li>
					<li><a href="/orders" class="hover:text-[#5B4DFF] dark:hover:text-primary transition-colors">{t('my_orders')}</a></li>
					<li><a href="/support" class="hover:text-[#5B4DFF] dark:hover:text-primary transition-colors">{t('help')} & {t('support')}</a></li>
				</ul>
			</div>

			<!-- Col 4: Business & Partner Onboarding -->
			<div>
				<h4 class="text-xs font-bold uppercase tracking-wider mb-3 text-slate-900 dark:text-white">
					{t('partnership_careers')}
				</h4>
				<ul class="space-y-2 text-xs text-slate-600 dark:text-white/60">
					<li>
						<a href="/merchant/login" class="hover:text-[#5B4DFF] dark:hover:text-primary transition-colors flex items-center gap-1.5 font-medium">
							<Store class="w-3.5 h-3.5 text-amber-500 dark:text-amber-400" />
							<span>{t('merchant_login_footer')}</span>
						</a>
					</li>
					<li>
						<a href="/rider/login" class="hover:text-[#5B4DFF] dark:hover:text-primary transition-colors flex items-center gap-1.5 font-medium">
							<Bike class="w-3.5 h-3.5 text-emerald-500 dark:text-primary" />
							<span>{t('rider_login_footer')}</span>
						</a>
					</li>
					<li>
						<a href="/admin/login" class="hover:text-[#5B4DFF] dark:hover:text-primary transition-colors flex items-center gap-1.5 font-medium">
							<Store class="w-3.5 h-3.5 text-indigo-500 dark:text-emerald-400" />
							<span>{t('admin_login_footer')}</span>
						</a>
					</li>
				</ul>
			</div>
		</div>

		<div class="pt-6 border-t border-slate-100 dark:border-white/10 flex flex-col sm:flex-row items-center justify-between gap-4 text-xs text-slate-400 dark:text-white/45">
			<p>{t('copyright')}</p>
			<button type="button" onclick={() => void hardRefresh()} class="underline-offset-2 hover:underline cursor-pointer" title="Fixes outdated pages and data">
				{i18n.isBangla ? 'ক্যাশ পরিষ্কার করে রিফ্রেশ' : 'Clear cache & refresh'}
			</button>
			<div class="flex items-center gap-4">
				<span>{t('halal_highlight')}</span>
				<span>•</span>
				<span>{t('live_gps_tracking')}</span>
				<span>•</span>
				<span>{t('cash_on_delivery')}</span>
			</div>
		</div>
	</div>
</footer>
