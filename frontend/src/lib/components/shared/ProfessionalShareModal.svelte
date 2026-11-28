<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { Check, Copy, Link2, MessageCircle, QrCode, Send, Share2, X } from 'lucide-svelte';
	import QRCode from 'qrcode';

	interface Props {
		open: boolean;
		title?: string;
		text?: string;
		url: string;
		referralCode?: string;
		isBn?: boolean;
		onclose: () => void;
	}

	let {
		open = $bindable(false),
		title = 'KAZI SuperApp',
		text = '',
		url,
		referralCode = '',
		isBn = false,
		onclose
	}: Props = $props();

	let copied = $state(false);
	let copiedCode = $state(false);
	let showQr = $state(false);
	let qrCanvas: HTMLCanvasElement;

	async function copyLink() {
		try {
			await navigator.clipboard.writeText(url);
			copied = true;
			toast.success(isBn ? 'ইনভাইট লিংক কপি হয়েছে!' : 'Invite link copied to clipboard!');
			setTimeout(() => {
				copied = false;
			}, 2500);
		} catch {
			toast.error(isBn ? 'কপি করা যায়নি' : 'Failed to copy link');
		}
	}

	async function copyReferralCode() {
		if (!referralCode) return;
		try {
			await navigator.clipboard.writeText(referralCode);
			copiedCode = true;
			toast.success(isBn ? `রেফারেল কোড কপি হয়েছে: ${referralCode}` : `Referral code copied: ${referralCode}`);
			setTimeout(() => {
				copiedCode = false;
			}, 2500);
		} catch {
			toast.error(isBn ? 'কোড কপি করা যায়নি' : 'Failed to copy code');
		}
	}

	$effect(() => {
		if (showQr && qrCanvas && url) {
			QRCode.toCanvas(qrCanvas, url, {
				width: 180,
				margin: 1,
				color: { dark: '#04110D', light: '#ffffff' }
			}).catch(() => {});
		}
	});

	function shareTo(platform: 'whatsapp' | 'facebook' | 'messenger' | 'telegram' | 'twitter' | 'email') {
		const fullMsg = text ? `${text}\n${url}` : url;
		const encodedUrl = encodeURIComponent(url);
		const encodedMsg = encodeURIComponent(fullMsg);
		let targetUrl = '';

		switch (platform) {
			case 'whatsapp':
				targetUrl = `https://api.whatsapp.com/send?text=${encodedMsg}`;
				break;
			case 'facebook':
				targetUrl = `https://www.facebook.com/sharer/sharer.php?u=${encodedUrl}`;
				break;
			case 'messenger':
				targetUrl = `https://www.facebook.com/dialog/send?link=${encodedUrl}&app_id=291494419107518&redirect_uri=${encodedUrl}`;
				break;
			case 'telegram':
				targetUrl = `https://t.me/share/url?url=${encodedUrl}&text=${encodeURIComponent(text)}`;
				break;
			case 'twitter':
				targetUrl = `https://twitter.com/intent/tweet?text=${encodedMsg}`;
				break;
			case 'email':
				targetUrl = `mailto:?subject=${encodeURIComponent(title)}&body=${encodedMsg}`;
				break;
		}

		if (targetUrl) {
			window.open(targetUrl, '_blank', 'noopener,noreferrer,width=600,height=500');
		}
	}
</script>

{#if open}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-xs animate-in fade-in duration-200"
		role="dialog"
		aria-modal="true"
	>
		<!-- Backdrop click to close -->
		<button
			type="button"
			class="absolute inset-0 w-full h-full cursor-default bg-transparent"
			onclick={onclose}
			aria-label="Close modal backdrop"
		></button>

		<div
			class="relative z-10 w-full max-w-md bg-white dark:bg-[#071913] border border-slate-200 dark:border-white/10 rounded-3xl shadow-2xl p-6 sm:p-7 space-y-6 animate-in zoom-in-95 duration-200"
		>
			<!-- Header -->
			<div class="flex items-center justify-between">
				<div class="flex items-center gap-2.5">
					<div class="w-9 h-9 rounded-xl bg-[#00EB79]/15 text-[#00EB79] flex items-center justify-center">
						<Share2 class="w-4 h-4" />
					</div>
					<div>
						<h3 class="text-base font-black text-slate-900 dark:text-white">
							{isBn ? 'বন্ধুদের সাথে শেয়ার করুন' : 'Share with Friends'}
						</h3>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							{isBn ? 'ইনভাইট লিংক বা সোশ্যাল মিডিয়ায় সরাসরি পাঠান' : 'Share your invite link or send directly'}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={onclose}
					class="w-8 h-8 rounded-full bg-slate-100 hover:bg-slate-200 dark:bg-white/5 dark:hover:bg-white/10 text-slate-400 hover:text-slate-600 dark:hover:text-white flex items-center justify-center cursor-pointer transition-colors"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Referral Code Banner (if present) -->
			{#if referralCode}
				<div class="flex items-center justify-between p-3.5 rounded-2xl bg-[#00EB79]/10 border border-[#00EB79]/20">
					<div>
						<span class="text-[11px] font-bold text-emerald-800 dark:text-emerald-300 block">
							{isBn ? 'আপনার রেফারেল কোড:' : 'Your Referral Code:'}
						</span>
						<span class="font-mono font-black text-lg tracking-widest text-slate-900 dark:text-[#00EB79]">
							{referralCode}
						</span>
					</div>
					<button
						type="button"
						onclick={copyReferralCode}
						class="px-3 py-1.5 rounded-xl bg-white dark:bg-white/10 border border-slate-200 dark:border-white/15 text-xs font-bold text-slate-800 dark:text-white hover:bg-slate-50 flex items-center gap-1.5 cursor-pointer transition-all shadow-2xs"
					>
						{#if copiedCode}
							<Check class="w-3.5 h-3.5 text-emerald-600 dark:text-[#00EB79]" />
							<span class="text-emerald-600 dark:text-[#00EB79]">{isBn ? 'কপি হয়েছে' : 'Copied'}</span>
						{:else}
							<Copy class="w-3.5 h-3.5" />
							<span>{isBn ? 'কপি' : 'Copy'}</span>
						{/if}
					</button>
				</div>
			{/if}

			<!-- Social Platform Quick Share Grid -->
			<div class="space-y-2">
				<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">
					{isBn ? 'সোশ্যাল মিডিয়ায় শেয়ার করুন' : 'Share via App'}
				</p>
				<div class="grid grid-cols-4 gap-2.5">
					<!-- WhatsApp -->
					<button
						type="button"
						onclick={() => shareTo('whatsapp')}
						class="flex flex-col items-center justify-center p-3 rounded-2xl bg-emerald-50 dark:bg-white/5 border border-emerald-100 dark:border-white/5 hover:border-emerald-500 hover:scale-105 transition-all cursor-pointer group shadow-2xs"
					>
						<div class="w-10 h-10 rounded-full bg-[#25D366] text-white flex items-center justify-center shadow-xs mb-1.5">
							<MessageCircle class="w-5 h-5 fill-white text-[#25D366]" />
						</div>
						<span class="text-[11px] font-bold text-slate-700 dark:text-slate-300 group-hover:text-emerald-600 dark:group-hover:text-[#00EB79]">
							WhatsApp
						</span>
					</button>

					<!-- Facebook -->
					<button
						type="button"
						onclick={() => shareTo('facebook')}
						class="flex flex-col items-center justify-center p-3 rounded-2xl bg-blue-50 dark:bg-white/5 border border-blue-100 dark:border-white/5 hover:border-blue-500 hover:scale-105 transition-all cursor-pointer group shadow-2xs"
					>
						<div class="w-10 h-10 rounded-full bg-[#1877F2] text-white flex items-center justify-center shadow-xs mb-1.5 font-bold text-base">
							f
						</div>
						<span class="text-[11px] font-bold text-slate-700 dark:text-slate-300 group-hover:text-blue-600 dark:group-hover:text-blue-400">
							Facebook
						</span>
					</button>

					<!-- Telegram -->
					<button
						type="button"
						onclick={() => shareTo('telegram')}
						class="flex flex-col items-center justify-center p-3 rounded-2xl bg-sky-50 dark:bg-white/5 border border-sky-100 dark:border-white/5 hover:border-sky-500 hover:scale-105 transition-all cursor-pointer group shadow-2xs"
					>
						<div class="w-10 h-10 rounded-full bg-[#229ED9] text-white flex items-center justify-center shadow-xs mb-1.5">
							<Send class="w-4 h-4 fill-white text-[#229ED9] ml-0.5" />
						</div>
						<span class="text-[11px] font-bold text-slate-700 dark:text-slate-300 group-hover:text-sky-600 dark:group-hover:text-sky-400">
							Telegram
						</span>
					</button>

					<!-- X / Twitter -->
					<button
						type="button"
						onclick={() => shareTo('twitter')}
						class="flex flex-col items-center justify-center p-3 rounded-2xl bg-slate-100 dark:bg-white/5 border border-slate-200 dark:border-white/5 hover:border-slate-800 hover:scale-105 transition-all cursor-pointer group shadow-2xs"
					>
						<div class="w-10 h-10 rounded-full bg-slate-900 dark:bg-white text-white dark:text-slate-900 flex items-center justify-center shadow-xs mb-1.5 font-bold text-sm">
							𝕏
						</div>
						<span class="text-[11px] font-bold text-slate-700 dark:text-slate-300 group-hover:text-slate-900 dark:group-hover:text-white">
							X / Post
						</span>
					</button>
				</div>
			</div>

			<!-- Copy Invite Link Input Bar -->
			<div class="space-y-1.5">
				<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">
					{isBn ? 'অথবা লিংক কপি করুন' : 'Or copy link'}
				</p>
				<div class="flex items-center gap-2 p-1.5 pl-3 rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10">
					<Link2 class="w-4 h-4 text-slate-400 shrink-0" />
					<input
						type="text"
						readonly
						value={url}
						class="w-full bg-transparent text-xs text-slate-700 dark:text-slate-200 font-mono outline-none truncate"
					/>
					<button
						type="button"
						onclick={copyLink}
						class="h-9 px-4 rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-xs flex items-center gap-1.5 shrink-0 cursor-pointer transition-all shadow-xs"
					>
						{#if copied}
							<Check class="w-3.5 h-3.5" />
							<span>{isBn ? 'কপি হয়েছে' : 'Copied'}</span>
						{:else}
							<Copy class="w-3.5 h-3.5" />
							<span>{isBn ? 'কপি করুন' : 'Copy'}</span>
						{/if}
					</button>
				</div>
			</div>

			<!-- QR Code Preview Toggle -->
			<div class="pt-1 border-t border-slate-100 dark:border-white/5 flex flex-col items-center">
				<button
					type="button"
					onclick={() => (showQr = !showQr)}
					class="text-xs font-bold text-emerald-600 dark:text-[#00EB79] hover:underline flex items-center gap-1.5 cursor-pointer"
				>
					<QrCode class="w-3.5 h-3.5" />
					<span>{showQr ? (isBn ? 'কিউআর কোড লুকান' : 'Hide QR Code') : (isBn ? 'কিউআর কোড দেখান' : 'Show QR Code')}</span>
				</button>

				{#if showQr}
					<div class="mt-3 p-3 bg-white rounded-2xl border border-slate-200 shadow-md animate-in fade-in duration-200 flex flex-col items-center">
						<canvas bind:this={qrCanvas}></canvas>
						<span class="text-[10px] text-slate-500 font-medium mt-1">
							{isBn ? 'ক্যামেরা দিয়ে স্ক্যান করে সহজে জয়েন করুন' : 'Scan with camera to open invite link'}
						</span>
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}
