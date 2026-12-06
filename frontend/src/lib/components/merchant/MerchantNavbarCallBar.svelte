<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { callStore } from '$lib/stores/call.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { Phone, PhoneIncoming, PhoneOff, Mic, MicOff, PhoneCall } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let acceptsCalls = $state(true);
	let receiveMode = $state('inherit');
	let toggling = $state(false);

	let topIncoming = $derived(callStore.myIncomingCalls[0] ?? null);
	let activeCall = $derived(callStore.roleMode === 'callee' ? callStore.activeCall : null);

	async function loadAvailability() {
		try {
			const res = await api.get<{ accepts_web_calls: boolean; call_receive_mode?: string }>(
				'/calls/merchant-availability'
			);
			if (res.success && res.data) {
				if (typeof res.data.accepts_web_calls === 'boolean') {
					acceptsCalls = res.data.accepts_web_calls;
				}
				if (res.data.call_receive_mode) {
					receiveMode = res.data.call_receive_mode;
				}
			}
			await callStore.refreshPolicy();
		} catch {
			// ignore
		}
	}

	async function toggleAcceptCalls() {
		if (toggling) return;
		toggling = true;
		const next = !acceptsCalls;
		try {
			const res = await api.put('/calls/merchant-availability', { accepts_web_calls: next });
			if (res.success) {
				acceptsCalls = next;
				toast.success(
					next
						? isBn
							? 'কাস্টমার কল রিসিভ চালু করা হয়েছে'
							: 'Customer calls enabled for your store'
						: isBn
							? 'কাস্টমার কল রিসিভ বন্ধ করা হয়েছে'
							: 'Customer calls paused for your store'
				);
			}
		} finally {
			toggling = false;
		}
	}

	onMount(() => {
		loadAvailability();
		callStore.startUserIncomingPolling();
	});

	onDestroy(() => {
		callStore.stopUserIncomingPolling();
	});
</script>

{#if activeCall && callStore.callState === 'connected'}
	<!-- Active Connected Call Pill in Merchant Navbar -->
	<div
		class="flex items-center gap-2 px-3 py-1.5 rounded-full bg-emerald-500/15 border border-emerald-500/40 text-emerald-700 dark:text-[#00EB79] shadow-sm max-w-[330px]"
	>
		<span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse shrink-0"></span>
		<div class="min-w-0 leading-tight">
			<p class="text-[11px] font-extrabold truncate text-slate-900 dark:text-white">
				{activeCall.caller_name}
				<span class="text-[9px] uppercase font-bold text-slate-500 ml-1">{activeCall.caller_role}</span>
			</p>
			<p class="text-[10px] font-bold text-emerald-600 dark:text-[#00EB79] font-mono">
				LIVE {callStore.formatTimer(callStore.elapsedSec)}
			</p>
		</div>
		<div class="flex items-center gap-1 shrink-0 ml-1">
			<button
				type="button"
				onclick={() => callStore.toggleMute()}
				title={callStore.muted ? 'Unmute' : 'Mute'}
				class="w-7 h-7 rounded-full flex items-center justify-center transition-colors cursor-pointer {callStore.muted
					? 'bg-amber-500 text-white'
					: 'bg-white/80 dark:bg-white/10 text-slate-700 dark:text-white hover:bg-slate-200'}"
			>
				{#if callStore.muted}
					<MicOff class="w-3.5 h-3.5" />
				{:else}
					<Mic class="w-3.5 h-3.5" />
				{/if}
			</button>
			<button
				type="button"
				onclick={() => callStore.endCall()}
				title={isBn ? 'কল কাটুন' : 'End Call'}
				class="w-7 h-7 rounded-full bg-rose-600 hover:bg-rose-700 text-white flex items-center justify-center shadow-xs cursor-pointer"
			>
				<PhoneOff class="w-3.5 h-3.5" />
			</button>
		</div>
	</div>
{:else if topIncoming}
	<!-- Live Ringing Incoming Call Pill in Merchant Navbar (Customer OR Admin calling this Store!) -->
	<div
		class="flex items-center gap-2.5 px-3 py-1.5 rounded-full bg-gradient-to-r from-emerald-600 to-teal-600 text-white shadow-lg shadow-emerald-600/30 ring-2 ring-[#00EB79]/70 animate-pulse max-w-[360px]"
	>
		<div class="w-7 h-7 rounded-full bg-white/20 flex items-center justify-center shrink-0">
			<PhoneIncoming class="w-4 h-4 animate-bounce" />
		</div>
		<div class="min-w-0 leading-tight">
			<div class="flex items-center gap-1.5">
				<span class="text-xs font-black truncate">{topIncoming.caller_name}</span>
				<span class="px-1.5 rounded bg-black/25 text-[9px] font-bold uppercase shrink-0">
					{topIncoming.caller_role}
				</span>
			</div>
			<p class="text-[10px] text-emerald-100 truncate font-mono">
				{topIncoming.caller_phone || topIncoming.topic}
			</p>
		</div>
		<div class="flex items-center gap-1.5 shrink-0 ml-1">
			<button
				type="button"
				onclick={() => callStore.acceptCall(topIncoming.id, 'callee')}
				title={isBn ? 'কল রিসিভ করুন' : 'Accept Call'}
				class="h-7 px-2.5 rounded-full bg-[#00EB79] hover:bg-emerald-300 text-[#04110D] text-[11px] font-black flex items-center gap-1 shadow-sm cursor-pointer"
			>
				<Phone class="w-3 h-3" />
				<span class="hidden sm:inline">{isBn ? 'রিসিভ' : 'Accept'}</span>
			</button>
			<button
				type="button"
				onclick={() => callStore.rejectCall(topIncoming.id)}
				title={isBn ? 'কল ক্যানসেল করুন' : 'Decline Call'}
				class="w-7 h-7 rounded-full bg-rose-600 hover:bg-rose-500 text-white flex items-center justify-center shadow-sm cursor-pointer"
			>
				<PhoneOff class="w-3.5 h-3.5" />
			</button>
		</div>
	</div>
{:else}
	{@const effectiveOn =
		receiveMode === 'force_on' ? true : receiveMode === 'force_off' ? false : acceptsCalls}
	{@const isAdminLocked = receiveMode === 'force_on' || receiveMode === 'force_off'}
	<!-- Merchant Call Switch (ON/OFF for Customer Calls, respects Admin force_on/force_off) -->
	<button
		type="button"
		onclick={toggleAcceptCalls}
		disabled={toggling || isAdminLocked}
		title={isAdminLocked
			? isBn
				? 'অ্যাডমিন থেকে নির্ধারিত'
				: 'Controlled by Admin policy'
			: isBn
				? 'কাস্টমার কল রিসিভ অন/অফ করুন'
				: 'Toggle accepting customer web calls'}
		class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-colors {isAdminLocked
			? 'cursor-not-allowed opacity-85'
			: 'cursor-pointer'} {effectiveOn
			? 'border-emerald-300 bg-emerald-50 text-emerald-700 hover:bg-emerald-100'
			: 'border-slate-200 bg-slate-100 text-slate-500 hover:bg-slate-200'}"
	>
		<PhoneCall class="w-3.5 h-3.5" />
		<span class="hidden sm:inline">
			{effectiveOn ? (isBn ? 'কল: চালু' : 'Calls: ON') : isBn ? 'কল: বন্ধ' : 'Calls: OFF'}
		</span>
	</button>
{/if}
