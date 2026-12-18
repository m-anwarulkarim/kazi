<script lang="ts">
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Bot, Store, Bike, UserCheck, ShieldCheck, Loader2 } from 'lucide-svelte';

	export interface LiveChatPolicy {
		ai_auto_reply_customer: boolean;
		ai_auto_reply_merchant: boolean;
		ai_auto_reply_rider: boolean;
		auto_pause_ai_on_admin_reply: boolean;
		human_wait_reply: string;
	}

	let {
		policy,
		saving = false,
		onToggle
	}: {
		policy: LiveChatPolicy;
		saving?: boolean;
		onToggle: (patch: Partial<LiveChatPolicy>) => void;
	} = $props();

	const items: Array<{
		key: keyof Omit<LiveChatPolicy, 'human_wait_reply'>;
		label: string;
		hint: string;
		icon: any;
		accent: string;
	}> = [
		{
			key: 'ai_auto_reply_customer',
			label: 'Customer AI Auto-Reply',
			hint: 'Public & customer Kazi AI widget',
			icon: Bot,
			accent: 'text-indigo-600 dark:text-indigo-400 bg-indigo-50 dark:bg-indigo-950/60'
		},
		{
			key: 'ai_auto_reply_merchant',
			label: 'Merchant AI Auto-Reply',
			hint: 'Merchant portal assistant',
			icon: Store,
			accent: 'text-emerald-600 dark:text-emerald-400 bg-emerald-50 dark:bg-emerald-950/60'
		},
		{
			key: 'ai_auto_reply_rider',
			label: 'Rider AI Auto-Reply',
			hint: 'Rider portal assistant',
			icon: Bike,
			accent: 'text-amber-600 dark:text-amber-400 bg-amber-50 dark:bg-amber-950/60'
		},
		{
			key: 'auto_pause_ai_on_admin_reply',
			label: 'Auto-Pause AI on Admin Reply',
			hint: 'Switch thread to Human Takeover',
			icon: UserCheck,
			accent: 'text-violet-600 dark:text-violet-400 bg-violet-50 dark:bg-violet-950/60'
		}
	];
</script>

<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-3.5 shadow-2xs space-y-2.5">
	<div class="flex items-center justify-between gap-2">
		<div class="flex items-center gap-2">
			<span class="flex h-7 w-7 items-center justify-center rounded-lg bg-[#5845eb]/10 text-[#5845eb]">
				<ShieldCheck class="h-4 w-4" />
			</span>
			<div>
				<h2 class="text-xs font-black uppercase tracking-wider text-slate-900 dark:text-white">
					Global AI Auto-Reply Controls
				</h2>
				<p class="text-[11px] text-slate-500 dark:text-slate-400">
					Toggle AI ON/OFF per portal in real time. Turning OFF saves 100% of AI tokens and routes directly to Admins.
				</p>
			</div>
		</div>
		{#if saving}
			<span class="inline-flex items-center gap-1.5 rounded-full bg-indigo-50 dark:bg-indigo-950/60 px-2.5 py-1 text-[11px] font-bold text-[#5845eb]">
				<Loader2 class="h-3 w-3 animate-spin" /> Saving...
			</span>
		{/if}
	</div>

	<div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-2.5">
		{#each items as item (item.key)}
			{@const Icon = item.icon}
			{@const checked = Boolean(policy[item.key])}
			<div class="flex items-center justify-between gap-2.5 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/50 px-3 py-2.5">
				<div class="flex items-center gap-2.5 min-w-0">
					<span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg {item.accent}">
						<Icon class="h-4 w-4" />
					</span>
					<div class="min-w-0">
						<p class="text-xs font-bold text-slate-900 dark:text-white truncate">{item.label}</p>
						<p class="text-[10px] text-slate-500 dark:text-slate-400 truncate">{item.hint}</p>
					</div>
				</div>
				<Switch
					{checked}
					disabled={saving}
					onCheckedChange={(val) => onToggle({ [item.key]: val })}
				/>
			</div>
		{/each}
	</div>
</div>
