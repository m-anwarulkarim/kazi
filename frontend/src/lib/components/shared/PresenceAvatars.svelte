<script lang="ts">
	import {
		getPresenceColor,
		normalizePresenceRoute,
		type PresenceEntry
	} from '$lib/stores/presence.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { Users } from 'lucide-svelte';

	let {
		users = [],
		max = 3,
		size = 'sm',
		label = '',
		showPopover = false,
		routeTitles = {}
	}: {
		users?: PresenceEntry[];
		max?: number;
		size?: 'xs' | 'sm' | 'md';
		label?: string;
		showPopover?: boolean;
		routeTitles?: Record<string, string>;
	} = $props();

	let popoverOpen = $state(false);
	let failedAvatars = $state<Record<string, boolean>>({});

	function hasAvatar(u: PresenceEntry): boolean {
		return Boolean(u.avatar_url && u.avatar_url.trim() !== '' && !failedAvatars[u.user_id]);
	}

	function markAvatarFailed(userId: string) {
		if (!failedAvatars[userId]) {
			failedAvatars = { ...failedAvatars, [userId]: true };
		}
	}

	let visible = $derived(users.slice(0, max));
	let overflow = $derived(Math.max(0, users.length - max));

	const sizeClasses: Record<'xs' | 'sm' | 'md', string> = {
		xs: 'h-5 w-5 text-[9px]',
		sm: 'h-6 w-6 text-[10px]',
		md: 'h-7 w-7 text-[11px]'
	};

	function resolveRouteTitle(routeKey: string): string {
		const norm = normalizePresenceRoute(routeKey).routeKey;
		if (routeTitles[norm]) return routeTitles[norm];
		// Longest prefix match for nested detail/edit routes (excluding /admin & /merchant roots)
		let bestKey = '';
		for (const key of Object.keys(routeTitles)) {
			if (key === '/' || key === '/admin' || key === '/merchant') continue;
			if (norm.startsWith(key + '/') && key.length > bestKey.length) {
				bestKey = key;
			}
		}
		if (bestKey) return routeTitles[bestKey];
		const route = (norm || '/').replace(/^\/(admin|merchant)\/?/, '') || 'Dashboard';
		return route
			.split('/')
			.map((s) =>
				s
					.split('-')
					.map((w) => (w ? w.charAt(0).toUpperCase() + w.slice(1) : ''))
					.join(' ')
			)
			.join(' / ');
	}

	function formatRole(role?: string): string {
		if (!role) return '';
		return role
			.replace(/_/g, ' ')
			.split(' ')
			.map((w) => (w ? w.charAt(0).toUpperCase() + w.slice(1) : ''))
			.join(' ');
	}

	function formatLocation(u: PresenceEntry): string {
		const parts = [resolveRouteTitle(u.route_key || '/')];
		if (u.sub_tab) parts.push(u.sub_tab.toUpperCase());
		if (u.entity_label) parts.push(u.entity_label);
		return parts.join(' · ');
	}

	function formatTooltip(u: PresenceEntry): string {
		const role = u.role ? ` (${formatRole(u.role)})` : '';
		return `${u.name}${role} — ${formatLocation(u)}`;
	}
</script>

{#if users.length > 0}
	{#if showPopover}
		<div class="relative">
			<button
				type="button"
				onclick={() => (popoverOpen = !popoverOpen)}
				class="inline-flex cursor-pointer items-center gap-2 rounded-xl border border-emerald-200/80 bg-emerald-50/70 px-2.5 py-1 text-xs font-bold text-emerald-800 transition hover:bg-emerald-100/80 dark:border-emerald-500/30 dark:bg-emerald-950/40 dark:text-emerald-200"
				title="Active team members online right now"
			>
				<span class="relative flex h-2 w-2 shrink-0">
					<span class="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-75"></span>
					<span class="relative inline-flex h-2 w-2 rounded-full bg-emerald-500"></span>
				</span>
				<span class="hidden xl:inline">{label || 'Team Online'}</span>
				<div class="flex items-center -space-x-1.5">
					{#each visible as u (u.user_id)}
						<span
							title={formatTooltip(u)}
							class="inline-flex items-center justify-center overflow-hidden rounded-full font-extrabold ring-2 ring-white dark:ring-slate-900 {sizeClasses[size]} {getPresenceColor(u.user_id)}"
						>
							{#if hasAvatar(u)}
								<img
									src={mediaUrl(u.avatar_url)}
									alt={u.name}
									class="h-full w-full object-cover"
									onerror={() => markAvatarFailed(u.user_id)}
								/>
							{:else}
								{u.initials}
							{/if}
						</span>
					{/each}
					{#if overflow > 0}
						<span class="inline-flex items-center justify-center rounded-full bg-slate-200 font-bold text-slate-700 ring-2 ring-white dark:bg-slate-700 dark:text-slate-200 dark:ring-slate-900 {sizeClasses[size]}">
							+{overflow}
						</span>
					{/if}
				</div>
			</button>

			{#if popoverOpen}
				<button
					type="button"
					aria-label="Close team presence list"
					class="fixed inset-0 z-40 cursor-default"
					onclick={() => (popoverOpen = false)}
				></button>
				<div class="absolute right-0 top-full z-50 mt-2 w-72 overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xl dark:border-slate-700 dark:bg-slate-900">
					<div class="flex items-center justify-between border-b border-slate-100 px-3.5 py-2.5 dark:border-slate-800">
						<span class="flex items-center gap-1.5 text-xs font-extrabold text-slate-900 dark:text-white">
							<Users class="h-3.5 w-3.5 text-emerald-600" />
							<span>Team Online ({users.length})</span>
						</span>
						<span class="text-[10px] font-semibold text-emerald-600">LIVE</span>
					</div>
					<div class="max-h-64 divide-y divide-slate-100 overflow-y-auto dark:divide-slate-800">
						{#each users as u (u.user_id)}
							<div class="flex items-start gap-2.5 px-3.5 py-2.5">
								<span class="relative mt-0.5 inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-[10px] font-extrabold {getPresenceColor(u.user_id)}">
									{#if hasAvatar(u)}
										<img
											src={mediaUrl(u.avatar_url)}
											alt={u.name}
											class="h-full w-full rounded-full object-cover"
											onerror={() => markAvatarFailed(u.user_id)}
										/>
									{:else}
										{u.initials}
									{/if}
									<span class="absolute -right-0.5 -bottom-0.5 h-2.5 w-2.5 rounded-full bg-emerald-500 ring-2 ring-white dark:ring-slate-900"></span>
								</span>
								<div class="min-w-0 flex-1">
									<div class="flex items-center gap-1.5">
										<p class="truncate text-xs font-bold text-slate-900 dark:text-white">{u.name}</p>
										<span class="rounded bg-slate-100 px-1.5 py-0.5 text-[9px] font-bold uppercase text-slate-600 dark:bg-slate-800 dark:text-slate-300">
											{u.role.replace(/_/g, ' ')}
										</span>
									</div>
									<p class="mt-0.5 truncate text-[11px] font-medium text-slate-500 dark:text-slate-400">
										{formatLocation(u)}
									</p>
								</div>
							</div>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	{:else}
		<div class="inline-flex items-center gap-1.5" aria-label={users.map(formatTooltip).join(', ')}>
			<div class="flex items-center -space-x-1.5">
				{#each visible as u (u.user_id)}
					<span
						title={formatTooltip(u)}
						class="relative inline-flex shrink-0 items-center justify-center rounded-full font-extrabold ring-2 ring-white dark:ring-slate-900 {sizeClasses[size]} {getPresenceColor(u.user_id)}"
					>
						{#if hasAvatar(u)}
							<img
								src={mediaUrl(u.avatar_url)}
								alt={u.name}
								class="h-full w-full rounded-full object-cover"
								onerror={() => markAvatarFailed(u.user_id)}
							/>
						{:else}
							{u.initials}
						{/if}
						<span class="absolute -right-0.5 -bottom-0.5 h-1.5 w-1.5 rounded-full bg-emerald-400 ring-1 ring-white dark:ring-slate-900"></span>
					</span>
				{/each}
				{#if overflow > 0}
					<span class="inline-flex shrink-0 items-center justify-center rounded-full bg-slate-200 font-bold text-slate-700 ring-2 ring-white dark:bg-slate-700 dark:text-slate-200 dark:ring-slate-900 {sizeClasses[size]}">
						+{overflow}
					</span>
				{/if}
			</div>
			{#if label}
				<span class="text-[11px] font-semibold text-slate-600 dark:text-slate-300">{label}</span>
			{/if}
		</div>
	{/if}
{/if}
