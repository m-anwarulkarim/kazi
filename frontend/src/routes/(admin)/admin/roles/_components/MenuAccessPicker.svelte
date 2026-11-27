<script lang="ts">
	import { Search, Check, Square, CheckSquare, Minus } from 'lucide-svelte';

	interface MenuItem {
		key: string;
		title: string;
		children?: MenuItem[];
	}

	interface Props {
		selected: string[];
		onchange: (next: string[]) => void;
	}

	let { selected = $bindable([]), onchange }: Props = $props();

	const TREE: MenuItem[] = [
		{ key: 'dashboard.*', title: 'Dashboard & Analytics', children: [
			{ key: 'dashboard.overview', title: 'Overview' },
			{ key: 'dashboard.my_activity', title: 'My activity' },
			{ key: 'dashboard.visitors', title: 'Visitor analytics' },
			{ key: 'dashboard.bot_activity', title: 'Bot activity' }
		]},
		{ key: 'orders.*', title: 'Orders & Dispatch', children: [
			{ key: 'orders.read',  title: 'View orders' },
			{ key: 'orders.write', title: 'Update orders (status, refunds)' },
			{ key: 'bookings.*',   title: 'All bookings (rides, parcel)' },
			{ key: 'verticals.*',  title: 'Service verticals' },
			{ key: 'dispatch.*',   title: 'Dispatch center' },
			{ key: 'courier_hub.*',title: 'Courier hub' },
			{ key: 'triggers.*',   title: 'Smart triggers' }
		]},
		{ key: 'catalog.*', title: 'Catalog & Stores', children: [
			{ key: 'catalog.products.read',  title: 'View products' },
			{ key: 'catalog.products.write', title: 'Edit products' },
			{ key: 'catalog.categories.*',   title: 'Categories' },
			{ key: 'stores.*',               title: 'Merchant stores' },
			{ key: 'gallery.*',              title: 'Gallery' }
		]},
		{ key: 'marketing.*', title: 'Marketing', children: [
			{ key: 'ads.*',           title: 'Ads manager' },
			{ key: 'campaigns.*',     title: 'Campaigns & coupons' },
			{ key: 'loyalty.*',       title: 'Loyalty & missions' },
			{ key: 'subscriptions.*', title: 'Subscription boxes' },
			{ key: 'reels.*',         title: 'Reels & creators' }
		]},
		{ key: 'users.*', title: 'Users & Support', children: [
			{ key: 'users.read',          title: 'View customers' },
			{ key: 'users.write',         title: 'Edit customers' },
			{ key: 'support_tickets.*',   title: 'Support tickets' },
			{ key: 'refund_claims.*',     title: 'Refund claims' },
			{ key: 'kyc.*',               title: 'KYC verification' }
		]},
		{ key: 'admin.*', title: 'Admin & Security', children: [
			{ key: 'admin.roles.*',     title: 'Roles & admins' },
			{ key: 'admin.approvals.*', title: 'Approvals queue' },
			{ key: 'admin.security.*',  title: 'IP blocklist / security' },
			{ key: 'admin.audit.*',     title: 'Audit log (read-only)' }
		]},
		{ key: 'finance.*', title: 'Finance', children: [
			{ key: 'finance.read',            title: 'View finance dashboards' },
			{ key: 'finance.reconcile.*',     title: 'Reconciliation & backfill' },
			{ key: 'finance.cash_deposits.*', title: 'Rider cash deposits' },
			{ key: 'payments.read',           title: 'View payments' },
			{ key: 'payments.write',          title: 'Issue refunds / adjustments' }
		]},
		{ key: 'settings.*', title: 'Settings', children: [
			{ key: 'settings.courier.*',        title: 'Courier settings' },
			{ key: 'settings.email.*',          title: 'Email / SMTP' },
			{ key: 'settings.payments.*',       title: 'Payment gateways' },
			{ key: 'settings.facebook_pixel.*', title: 'Facebook Pixel / CAPI' },
			{ key: 'settings.blog_posts.*',     title: 'Blog & CMS' }
		]}
	];

	const PRESETS: Record<string, { label: string; tokens: string[] }> = {
		full:      { label: 'Full access (super admin)', tokens: ['*'] },
		finance:   { label: 'Finance manager', tokens: ['dashboard.read','finance.*','payments.read','orders.read'] },
		support:   { label: 'Customer support', tokens: ['dashboard.read','users.read','support_tickets.*','refund_claims.*','orders.read'] },
		catalog:   { label: 'Catalog editor', tokens: ['dashboard.read','catalog.*','stores.read'] },
		marketing: { label: 'Marketing manager', tokens: ['dashboard.read','marketing.*','campaigns.*','ads.*','loyalty.*'] },
		ops:       { label: 'Dispatch / rider ops', tokens: ['dashboard.read','orders.*','dispatch.*','courier_hub.*','bookings.*'] },
		readonly:  { label: 'Read-only analyst', tokens: ['dashboard.read','orders.read','catalog.products.read','users.read','payments.read'] }
	};

	let search = $state('');

	function isChecked(key: string): boolean {
		if (selected.includes('*')) return true;
		if (selected.includes(key)) return true;
		if (!key.endsWith('*')) {
			const parent = key.split('.')[0] + '.*';
			return selected.includes(parent);
		}
		return false;
	}

	function childrenKeys(item: MenuItem): string[] {
		return item.children?.map((c) => c.key) ?? [];
	}

	function groupState(item: MenuItem): 'all' | 'partial' | 'none' {
		const kids = childrenKeys(item);
		if (!kids.length) return isChecked(item.key) ? 'all' : 'none';
		const checked = kids.filter(isChecked).length;
		if (checked === 0) return 'none';
		if (checked === kids.length) return 'all';
		return 'partial';
	}

	function toggle(key: string, checked: boolean) {
		let next = [...selected.filter((t) => t !== '*')];
		if (checked) {
			if (!next.includes(key)) next.push(key);
		} else {
			next = next.filter((t) => t !== key);
		}
		onchange(next);
	}

	function toggleGroup(item: MenuItem, state: 'all' | 'partial' | 'none') {
		const kids = childrenKeys(item);
		if (!kids.length) return;
		let next = [...selected.filter((t) => t !== '*' && !kids.includes(t))];
		if (state !== 'all') next.push(...kids);
		onchange(next);
	}

	function applyPreset(tokens: string[]) { onchange([...tokens]); }
	function clearAll() { onchange([]); }
	function selectAll() { onchange(['*']); }

	const summary = $derived.by(() => {
		if (selected.includes('*')) return 'Full access (every menu)';
		let g = 0;
		for (const item of TREE) if (groupState(item) !== 'none') g++;
		return `${selected.length} permissions · ${g} of ${TREE.length} menu groups`;
	});

	function matches(item: MenuItem): boolean {
		if (!search.trim()) return true;
		const s = search.toLowerCase();
		if (item.title.toLowerCase().includes(s) || item.key.toLowerCase().includes(s)) return true;
		return (item.children ?? []).some((c) => c.title.toLowerCase().includes(s) || c.key.toLowerCase().includes(s));
	}
</script>

<div class="space-y-3">
	<div>
		<p class="text-[11px] font-bold text-slate-500 uppercase tracking-wider mb-1.5">Start from a template</p>
		<div class="flex flex-wrap gap-1.5">
			{#each Object.entries(PRESETS) as [k, p] (k)}
				<button type="button" onclick={() => applyPreset(p.tokens)} class="px-2.5 py-1 rounded-lg text-[11px] font-bold border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-emerald-50 dark:hover:bg-emerald-900/30 hover:border-emerald-300 cursor-pointer">{p.label}</button>
			{/each}
			<button type="button" onclick={clearAll} class="px-2.5 py-1 rounded-lg text-[11px] font-bold border border-slate-200 bg-slate-50 hover:bg-slate-100 cursor-pointer">None</button>
			<button type="button" onclick={selectAll} class="px-2.5 py-1 rounded-lg text-[11px] font-bold border border-slate-200 bg-slate-50 hover:bg-slate-100 cursor-pointer">All</button>
		</div>
	</div>

	<div class="relative">
		<Search class="absolute left-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400" />
		<input type="text" bind:value={search} placeholder="Search menu…" class="w-full pl-8 pr-3 py-2 text-xs rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/40" />
	</div>

	<div class="max-h-[50vh] overflow-y-auto border border-slate-200 dark:border-slate-700 rounded-2xl divide-y divide-slate-100 dark:divide-slate-800">
		{#each TREE as item (item.key)}
			{@const state = groupState(item)}
			{#if matches(item)}
				<div class="p-2.5">
					<button type="button" onclick={() => toggleGroup(item, state)} class="flex items-center gap-2 w-full text-left cursor-pointer">
						{#if state === 'all'}
							<CheckSquare class="w-4 h-4 text-emerald-600 shrink-0" />
						{:else if state === 'partial'}
							<span class="relative w-4 h-4 shrink-0">
								<Square class="w-4 h-4 text-slate-400" />
								<Minus class="absolute inset-0 w-4 h-4 text-emerald-600" />
							</span>
						{:else}
							<Square class="w-4 h-4 text-slate-400 shrink-0" />
						{/if}
						<span class="font-bold text-sm text-slate-900 dark:text-white">{item.title}</span>
						<code class="text-[10px] text-slate-400 font-mono">{item.key}</code>
					</button>
					<div class="ml-6 mt-1.5 space-y-1">
						{#each item.children ?? [] as child (child.key)}
							{#if !search.trim() || child.title.toLowerCase().includes(search.toLowerCase()) || item.title.toLowerCase().includes(search.toLowerCase())}
								<label class="flex items-center gap-2 text-xs text-slate-700 dark:text-slate-300 cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-900/50 rounded px-1 py-0.5">
									<input type="checkbox" checked={isChecked(child.key)} onchange={(e) => toggle(child.key, (e.currentTarget as HTMLInputElement).checked)} class="w-3.5 h-3.5 accent-emerald-600" />
									<span>{child.title}</span>
									<code class="text-[10px] text-slate-400 font-mono ml-auto">{child.key}</code>
								</label>
							{/if}
						{/each}
					</div>
				</div>
			{/if}
		{/each}
	</div>

	<div class="flex items-center justify-between text-xs text-slate-600 dark:text-slate-400">
		<span>{summary}</span>
		<span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400 font-bold"><Check class="w-3 h-3" /> Ready</span>
	</div>
</div>
