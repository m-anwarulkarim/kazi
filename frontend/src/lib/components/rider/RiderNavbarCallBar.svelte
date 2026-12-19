<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { managedRider } from '$lib/stores/managed-rider.svelte';
	import { callStore } from '$lib/stores/call.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Phone, PhoneIncoming, PhoneOff, Mic, MicOff, Headphones } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let topIncoming = $derived(callStore.myIncomingCalls[0] ?? null);
	let activeCall = $derived(callStore.roleMode === 'callee' ? callStore.activeCall : null);
	let riderName = $derived(managedRider.active?.name || auth.user?.full_name || 'KAZI Rider');
	let riderPhone = $derived(managedRider.active?.phone || auth.user?.phone || '');

	function callSupport() {
		callStore.startCall({
			caller_name: riderName,
			caller_phone: riderPhone,
			caller_role: 'rider',
			target_type: 'admin',
			target_name: 'KAZI Rider Support',
			topic: 'Rider Helpline Live Call'
		});
	}

	onMount(() => {
		callStore.startUserIncomingPolling();
	});

	onDestroy(() => {
		callStore.stopUserIncomingPolling();
	});
</script>

{#if activeCall && callStore.callState === 'connected'}
	<div
		class="flex items-center gap-2 px-3 py-1.5 rounded-full bg-emerald-500/15 border border-emerald-500/40 text-emerald-700 dark:text-[#00EB79] shadow-sm max-w-[320px]"
	>
		<span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse shrink-0"></span>
		<div class="min-w-0 leading-tight">
			<p class="text-[11px] font-extrabold truncate text-slate-900 dark:text-white">
				{activeCall.caller_name}
				{#if activeCall.order_ref}
					<span class="font-mono text-[9px] text-emerald-600 ml-1">#{activeCall.order_ref}</span>
				{/if}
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
					: 'bg-white/80 text-slate-700 hover:bg-slate-200'}"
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
				title={t('ui_end_call')}
				class="w-7 h-7 rounded-full bg-rose-600 hover:bg-rose-700 text-white flex items-center justify-center shadow-xs cursor-pointer"
			>
				<PhoneOff class="w-3.5 h-3.5" />
			</button>
		</div>
	</div>
{:else if topIncoming}
	<div
		class="flex items-center gap-2 px-2.5 sm:px-3 py-1.5 rounded-full bg-gradient-to-r from-emerald-600 to-teal-600 text-white shadow-lg shadow-emerald-600/30 ring-2 ring-[#00EB79]/70 animate-pulse max-w-[340px]"
	>
		<div class="w-7 h-7 rounded-full bg-white/20 flex items-center justify-center shrink-0">
			<PhoneIncoming class="w-4 h-4 animate-bounce" />
		</div>
		<div class="min-w-0 leading-tight">
			<div class="flex items-center gap-1">
				<span class="text-xs font-black truncate">{topIncoming.caller_name}</span>
				{#if topIncoming.order_ref}
					<span class="px-1.5 rounded bg-black/25 text-[9px] font-mono font-bold shrink-0">
						#{topIncoming.order_ref}
					</span>
				{/if}
			</div>
			<p class="text-[10px] text-emerald-100 truncate font-mono">
				{topIncoming.caller_phone || topIncoming.topic}
			</p>
		</div>
		<div class="flex items-center gap-1 shrink-0 ml-1">
			<button
				type="button"
				onclick={() => callStore.acceptCall(topIncoming.id, 'callee')}
				title={t('ui_accept_call')}
				class="h-7 px-2.5 rounded-full bg-[#00EB79] hover:bg-emerald-300 text-[#04110D] text-[11px] font-black flex items-center gap-1 shadow-sm cursor-pointer"
			>
				<Phone class="w-3 h-3" />
				<span class="hidden sm:inline">{t('ui_accept')}</span>
			</button>
			<button
				type="button"
				onclick={() => callStore.rejectCall(topIncoming.id)}
				title={t('ui_decline_call')}
				class="w-7 h-7 rounded-full bg-rose-600 hover:bg-rose-500 text-white flex items-center justify-center shadow-sm cursor-pointer"
			>
				<PhoneOff class="w-3.5 h-3.5" />
			</button>
		</div>
	</div>
{:else}
	<button
		type="button"
		onclick={callSupport}
		disabled={callStore.callState !== 'idle'}
		title={t('ui_free_live_call_to_support')}
		class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl border border-emerald-200 bg-emerald-50 text-emerald-700 hover:bg-emerald-100 text-[11px] font-bold transition-colors cursor-pointer disabled:opacity-50"
	>
		<Headphones class="w-3.5 h-3.5 text-emerald-600" />
		<span class="hidden xl:inline">{t('ui_support_call')}</span>
	</button>
{/if}
