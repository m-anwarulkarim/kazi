<script lang="ts">
	import { onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { auth } from '$lib/stores/auth.svelte';
	import { callStore } from '$lib/stores/call.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Phone, PhoneIncoming, PhoneOff, Mic, MicOff, Headphones, Users, Star, X, Bell, AlertTriangle, Pause } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let isPortal = $derived(
		page.url.pathname.startsWith('/admin') ||
			page.url.pathname.startsWith('/merchant') ||
			page.url.pathname.startsWith('/rider')
	);
	let isRiderPath = $derived(page.url.pathname.startsWith('/rider'));
	let lastHandledAcceptId = '';

	// Auto-accept incoming call when opened via Device Push Notification / Android Lock-Screen "Accept" (?accept_call=<id>)
	$effect(() => {
		if (typeof window === 'undefined' || !auth.isLoggedIn) return;
		const acceptId = page.url.searchParams.get('accept_call');
		if (acceptId && acceptId !== lastHandledAcceptId && callStore.callState === 'idle') {
			lastHandledAcceptId = acceptId;
			const mode = page.url.pathname.startsWith('/admin') ? 'agent' : 'callee';
			void callStore.acceptCall(acceptId, mode);
			const cleanUrl = new URL(window.location.href);
			cleanUrl.searchParams.delete('accept_call');
			window.history.replaceState({}, '', cleanUrl.pathname + cleanUrl.search);
		}
	});

	// Poll personal incoming calls whenever a Customer is logged in (Admin, Merchant & Rider have their own Navbar Call Bar)
	$effect(() => {
		if (auth.isLoggedIn && !isPortal) {
			callStore.startUserIncomingPolling();
		} else if (!isPortal) {
			callStore.stopUserIncomingPolling();
		}
	});

	onDestroy(() => {
		if (!isPortal) callStore.stopUserIncomingPolling();
	});

	let topIncoming = $derived(!isPortal ? (callStore.myIncomingCalls[0] ?? null) : null);
	let showOutgoingOrActive = $derived(
		(callStore.roleMode === 'caller' || (callStore.roleMode === 'callee' && !isPortal)) &&
			callStore.callState !== 'idle'
	);
</script>

{#if showOutgoingOrActive}
	<!-- Active / Outgoing Call Floating Widget -->
	<div
		class="fixed {isRiderPath ? 'bottom-20 lg:bottom-4' : 'bottom-4'} right-4 left-4 sm:left-auto sm:w-88 z-[90] rounded-3xl border border-[#00EB79]/40 bg-[#04110D]/95 backdrop-blur-xl text-white shadow-2xl shadow-black/50 p-4 space-y-3.5 animate-in fade-in slide-in-from-bottom-4 duration-200"
	>
		<div class="flex items-center justify-between gap-2">
			<div class="flex items-center gap-2.5 min-w-0">
				<div
					class="w-10 h-10 rounded-2xl bg-[#00EB79]/20 border border-[#00EB79]/40 text-[#00EB79] flex items-center justify-center shrink-0"
				>
					<Headphones
						class="w-5 h-5 {callStore.callState === 'calling' || callStore.callState === 'ringing'
							? 'animate-pulse'
							: ''}"
					/>
				</div>
				<div class="min-w-0">
					<div class="flex items-center gap-1.5">
						<p class="text-xs font-black truncate">
							{#if callStore.roleMode === 'callee'}
								{callStore.activeCall?.caller_name || 'KAZI Support'}
							{:else}
								{callStore.activeCall?.target_name || (isBn ? 'KAZI লাইভ সাপোর্ট' : 'KAZI Live Support')}
							{/if}
						</p>
						{#if callStore.activeCall?.order_ref}
							<span class="px-1.5 py-0.5 rounded bg-white/15 text-[9px] font-mono font-bold text-emerald-200 shrink-0">
								#{callStore.activeCall.order_ref}
							</span>
						{/if}
					</div>
					<p
						class="text-[11px] font-semibold {callStore.callState === 'unavailable'
							? 'text-rose-400'
							: 'text-[#00EB79]'}"
					>
						{#if callStore.callState === 'calling'}
							{isBn ? 'কলিং... (সংযোগ খোঁজা হচ্ছে)' : 'Calling... (Connecting)'}
						{:else if callStore.callState === 'ringing'}
							<span class="inline-flex items-center gap-1"><Bell class="w-3 h-3 animate-bounce" /> {isBn ? 'রিংইং... (অপর প্রান্তে রিং বাজছে)' : 'Ringing...'}</span>
						{:else if callStore.callState === 'connecting'}
							{isBn ? 'কানেক্ট হচ্ছে...' : 'Connecting HD audio...'}
						{:else if callStore.callState === 'unavailable'}
							<span class="inline-flex items-center gap-1"><AlertTriangle class="w-3 h-3 shrink-0" /> {callStore.statusNotice || (isBn ? 'এখন অফলাইনে আছেন' : 'Currently unavailable')}</span>
						{:else if callStore.onHold}
							<span class="inline-flex items-center gap-1 text-amber-300"><Pause class="w-3 h-3 shrink-0" /> {isBn ? 'হোল্ডে রাখা হয়েছে — অনুগ্রহ করে অপেক্ষা করুন...' : 'On Hold — Please wait...'}</span>
						{:else}
							● {callStore.roleMode === 'callee'
								? isBn
									? 'সংযুক্ত'
									: 'Connected'
								: callStore.activeCall?.answered_by_name || (isBn ? 'সংযুক্ত' : 'Connected')} ·
							<span class="font-mono">{callStore.formatTimer(callStore.elapsedSec)}</span>
						{/if}
					</p>
				</div>
			</div>
			<div class="flex flex-col items-end gap-1 shrink-0">
				<span class="text-[9px] font-black uppercase px-2 py-0.5 rounded-full bg-white/10 text-emerald-300">
					{callStore.activeCall?.target_type === 'rider' || callStore.activeCall?.caller_role === 'rider'
						? isBn
							? 'নম্বর মাস্কড'
							: 'Masked ID'
						: 'HD Audio'}
				</span>
				{#if callStore.remoteParticipants.length > 1}
					<span class="inline-flex items-center gap-1 text-[9px] font-bold text-amber-300">
						<Users class="w-3 h-3" />
						{callStore.remoteParticipants.length + 1}-Way
					</span>
				{/if}
			</div>
		</div>

		<div class="flex items-center justify-center gap-3 pt-1">
			{#if callStore.callState !== 'unavailable'}
				<button
					type="button"
					onclick={() => callStore.toggleMute()}
					class="flex-1 h-10 rounded-2xl text-xs font-bold flex items-center justify-center gap-1.5 transition-colors cursor-pointer {callStore.muted
						? 'bg-amber-500 text-white'
						: 'bg-white/10 hover:bg-white/20 text-white'}"
				>
					{#if callStore.muted}
						<MicOff class="w-4 h-4" />
						<span>{isBn ? 'মিউট আছে' : 'Muted'}</span>
					{:else}
						<Mic class="w-4 h-4" />
						<span>{isBn ? 'মিউট' : 'Mute'}</span>
					{/if}
				</button>
			{/if}

			<button
				type="button"
				onclick={() => callStore.endCall()}
				class="flex-1 h-10 rounded-2xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-black flex items-center justify-center gap-1.5 shadow-md shadow-rose-600/30 cursor-pointer transition-colors"
			>
				<PhoneOff class="w-4 h-4" />
				<span>{isBn ? 'কল কাটুন' : 'End Call'}</span>
			</button>
		</div>
	</div>
{:else if topIncoming}
	<!-- Customer Incoming Call Popup (Admin, Store, or Rider calling this Customer with Masked Phone!) -->
	<div
		class="fixed bottom-4 right-4 left-4 sm:left-auto sm:w-88 z-[95] rounded-3xl border-2 border-[#00EB79] bg-gradient-to-br from-emerald-950 to-[#04110D] text-white shadow-2xl shadow-emerald-900/50 p-4 space-y-3.5 animate-in fade-in slide-in-from-bottom-4 duration-200"
	>
		<div class="flex items-center gap-3">
			<div class="w-11 h-11 rounded-2xl bg-[#00EB79]/20 border border-[#00EB79]/50 text-[#00EB79] flex items-center justify-center shrink-0">
				<PhoneIncoming class="w-5 h-5 animate-bounce" />
			</div>
			<div class="min-w-0 flex-1">
				<div class="flex items-center gap-1.5">
					<p class="text-[10px] font-black uppercase tracking-wider text-[#00EB79]">
						{isBn ? 'ইনকামিং ফ্রি কল...' : 'Incoming Free Call...'}
					</p>
					{#if topIncoming.order_ref}
						<span class="px-1.5 py-0.5 rounded bg-white/15 text-[9px] font-mono font-bold text-amber-200">
							#{topIncoming.order_ref}
						</span>
					{/if}
				</div>
				<p class="text-sm font-black truncate">{topIncoming.caller_name}</p>
				<p class="text-[11px] text-emerald-200/80 truncate font-mono">
					{topIncoming.caller_phone ? `${topIncoming.caller_phone} · ` : ''}{topIncoming.topic}
				</p>
			</div>
		</div>
		<div class="grid grid-cols-2 gap-2.5">
			<button
				type="button"
				onclick={() => callStore.acceptCall(topIncoming.id, 'callee')}
				class="h-10 rounded-2xl bg-[#00EB79] hover:bg-emerald-400 text-[#04110D] text-xs font-black flex items-center justify-center gap-1.5 cursor-pointer"
			>
				<Phone class="w-4 h-4" />
				<span>{isBn ? 'রিসিভ' : 'Accept'}</span>
			</button>
			<button
				type="button"
				onclick={() => callStore.rejectCall(topIncoming.id)}
				class="h-10 rounded-2xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold flex items-center justify-center gap-1.5 cursor-pointer"
			>
				<PhoneOff class="w-4 h-4" />
				<span>{isBn ? 'ক্যানসেল' : 'Decline'}</span>
			</button>
		</div>
	</div>
{:else if callStore.ratingPromptCall}
	<!-- Post-Call 1-Tap Star Rating Prompt -->
	<div
		class="fixed bottom-4 right-4 left-4 sm:left-auto sm:w-84 z-[90] rounded-3xl border border-amber-400/40 bg-[#04110D]/95 backdrop-blur-xl text-white shadow-2xl p-4 space-y-3 animate-in fade-in slide-in-from-bottom-4 duration-200"
	>
		<div class="flex items-center justify-between gap-2">
			<div>
				<p class="text-xs font-black text-white">
					{isBn ? 'সাপোর্ট কলটি কেমন ছিল?' : 'How was your support call?'}
				</p>
				<p class="text-[11px] text-emerald-200/80 truncate">
					{callStore.ratingPromptCall.targetName}
				</p>
			</div>
			<button
				type="button"
				onclick={() => callStore.dismissRatingPrompt()}
				class="w-7 h-7 rounded-full bg-white/10 hover:bg-white/20 text-slate-300 flex items-center justify-center cursor-pointer"
				aria-label="Dismiss rating"
			>
				<X class="w-3.5 h-3.5" />
			</button>
		</div>
		<div class="flex items-center justify-between gap-1.5 pt-1">
			{#each [1, 2, 3, 4, 5] as star}
				<button
					type="button"
					onclick={() => callStore.submitRating(callStore.ratingPromptCall!.id, star)}
					class="flex-1 h-10 rounded-xl bg-white/10 hover:bg-amber-400 hover:text-slate-950 text-amber-300 font-black text-xs flex items-center justify-center gap-1 transition-colors cursor-pointer"
				>
					<Star class="w-3.5 h-3.5 fill-current" />
					<span>{star}</span>
				</button>
			{/each}
		</div>
	</div>
{/if}
