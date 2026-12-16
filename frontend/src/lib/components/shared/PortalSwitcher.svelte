<script lang="ts">
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth.svelte';
	import { managedMerchant } from '$lib/stores/managed-merchant.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Shield,
		Store,
		Bike,
		Globe,
		ChevronDown,
		Check,
		Loader2,
		LayoutGrid
	} from 'lucide-svelte';

	type PortalKey = 'admin' | 'merchant' | 'rider' | 'storefront';

	interface PortalOption {
		key: PortalKey;
		label: string;
		subtitle: string;
		href: string;
		icon: typeof Shield;
		colorClass: string;
		roleToSwitch?: 'merchant' | 'driver';
	}

	let {
		currentPortal,
		compact = false
	}: {
		currentPortal: PortalKey;
		compact?: boolean;
	} = $props();

	let open = $state(false);
	let switchingKey = $state<PortalKey | null>(null);

	const portals = $derived.by<PortalOption[]>(() => {
		const list: PortalOption[] = [];
		if (auth.isAdmin) {
			list.push({
				key: 'admin',
				label: 'Admin Panel',
				subtitle: 'Platform operations & control',
				href: '/admin',
				icon: Shield,
				colorClass: 'text-[#5B4DFF] bg-violet-50 dark:bg-violet-500/15'
			});
		}
		if (auth.isMerchant || auth.hasApprovedRole('merchant') || auth.canManageMerchantPanel) {
			const managedId = auth.canManageMerchantPanel ? managedMerchant.active?.id : undefined;
			list.push({
				key: 'merchant',
				label: 'Merchant Portal',
				subtitle: managedId && managedMerchant.active?.name
					? `Managing: ${managedMerchant.active.name}`
					: 'Orders, catalog & store KDS',
				href: managedId
					? `/merchant?manage_merchant_id=${encodeURIComponent(managedId)}`
					: '/merchant',
				icon: Store,
				colorClass: 'text-emerald-600 bg-emerald-50 dark:bg-emerald-500/15',
				roleToSwitch:
					!auth.canManageMerchantPanel && auth.hasApprovedRole('merchant') && !auth.isMerchant
						? 'merchant'
						: undefined
			});
		}
		if (auth.isRider || auth.hasApprovedRole('driver') || auth.isAdmin) {
			list.push({
				key: 'rider',
				label: 'Rider Portal',
				subtitle: 'Live deliveries & earnings',
				href: '/rider',
				icon: Bike,
				colorClass: 'text-sky-600 bg-sky-50 dark:bg-sky-500/15',
				roleToSwitch: auth.hasApprovedRole('driver') && !auth.isRider ? 'driver' : undefined
			});
		}
		list.push({
			key: 'storefront',
			label: 'Customer Storefront',
			subtitle: 'Live public marketplace',
			href: '/',
			icon: Globe,
			colorClass: 'text-amber-600 bg-amber-50 dark:bg-amber-500/15'
		});
		return list;
	});

	const currentMeta = $derived(
		portals.find((p) => p.key === currentPortal) ?? {
			key: currentPortal,
			label: 'Portals',
			subtitle: '',
			href: '/',
			icon: LayoutGrid,
			colorClass: 'text-[#5B4DFF] bg-violet-50'
		}
	);

	async function selectPortal(opt: PortalOption) {
		if (switchingKey) return;
		if (opt.key === currentPortal) {
			open = false;
			return;
		}
		switchingKey = opt.key;
		try {
			if (opt.roleToSwitch) {
				const res = await auth.switchRole(opt.roleToSwitch);
				if (!res.success) {
					toast.error(res.error || `Could not switch to ${opt.label}`);
					return;
				}
			}
			open = false;
			await goto(opt.href);
		} finally {
			switchingKey = null;
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && open) {
			open = false;
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if portals.length > 1}
	{@const CurrentIcon = currentMeta.icon}
	<div class="relative">
		<button
			type="button"
			onclick={() => (open = !open)}
			aria-expanded={open}
			aria-haspopup="menu"
			title="Switch Portal"
			class="inline-flex items-center gap-1.5 {compact
				? 'h-8 px-2.5'
				: 'h-9 px-3'} rounded-xl border border-slate-200/80 dark:border-slate-700 bg-slate-50/80 dark:bg-slate-800/70 hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 text-xs font-bold transition-colors cursor-pointer"
		>
			{#if switchingKey}
				<Loader2 class="w-3.5 h-3.5 animate-spin text-[#5B4DFF]" />
			{:else}
				<CurrentIcon class="w-3.5 h-3.5 text-[#5B4DFF]" />
			{/if}
			{#if !compact}
				<span class="hidden xl:inline max-w-[110px] truncate">{currentMeta.label}</span>
			{/if}
			<ChevronDown class="w-3.5 h-3.5 text-slate-400 transition-transform {open ? 'rotate-180' : ''}" />
		</button>

		{#if open}
			<button
				type="button"
				aria-label="Close portal switcher"
				onclick={() => (open = false)}
				class="fixed inset-0 z-40 cursor-default"
			></button>
			<div
				role="menu"
				class="absolute right-0 mt-2 w-64 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/90 dark:border-slate-800 shadow-xl z-50 p-2 space-y-1"
			>
				<div class="px-2.5 py-1.5 border-b border-slate-100 dark:border-slate-800">
					<p class="text-[10px] font-black uppercase tracking-wider text-slate-400">
						Switch Workspace
					</p>
				</div>
				{#each portals as opt (opt.key)}
					{@const Icon = opt.icon}
					{@const isCurrent = opt.key === currentPortal}
					{@const isBusy = switchingKey === opt.key}
					<button
						type="button"
						role="menuitem"
						disabled={Boolean(switchingKey)}
						onclick={() => void selectPortal(opt)}
						class="w-full flex items-center gap-2.5 px-2.5 py-2 rounded-xl text-left transition-colors cursor-pointer disabled:opacity-60 {isCurrent
							? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-violet-300'
							: 'hover:bg-slate-100/80 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200'}"
					>
						<div
							class="w-8 h-8 rounded-lg flex items-center justify-center shrink-0 {opt.colorClass}"
						>
							{#if isBusy}
								<Loader2 class="w-4 h-4 animate-spin" />
							{:else}
								<Icon class="w-4 h-4" />
							{/if}
						</div>
						<div class="min-w-0 flex-1">
							<p class="text-xs font-bold truncate">{opt.label}</p>
							<p class="text-[10px] text-slate-400 truncate">{opt.subtitle}</p>
						</div>
						{#if isCurrent}
							<Check class="w-4 h-4 shrink-0 text-[#5B4DFF]" />
						{/if}
					</button>
				{/each}
			</div>
		{/if}
	</div>
{/if}
