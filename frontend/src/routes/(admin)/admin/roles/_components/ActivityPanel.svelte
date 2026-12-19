<script lang="ts">
	import { Activity } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { relTime } from './labels';
	import type { ActivityRow } from './types';

	let { activity }: { activity: ActivityRow[] } = $props();

	const ACTION_KEYS: Record<string, string> = {
		'admin.user.create': 'adm_team_log_create',
		'admin.user.update': 'adm_team_log_update',
		'admin.user.delete': 'adm_team_log_delete',
		'admin.user.status_change': 'adm_team_log_status',
		'admin.user.reset_password': 'adm_team_log_reset',
		'admin.user.sessions_revoked': 'adm_team_log_sessions'
	};

	function describe(a: ActivityRow): string {
		const name = a.actor_name || a.actor_email || t('adm_team_someone');
		const key = ACTION_KEYS[a.action];
		return key ? t(key, { name }) : `${name} · ${a.action}`;
	}
</script>

{#if activity.length === 0}
	<div class="space-y-2 rounded-3xl border border-dashed border-border bg-card py-12 text-center">
		<Activity class="mx-auto size-10 text-muted-foreground" />
		<p class="text-sm text-muted-foreground">{t('adm_team_no_activity')}</p>
	</div>
{:else}
	<ul class="divide-y divide-border rounded-2xl border border-border bg-card shadow-sm">
		{#each activity as a (a.id)}
			<li class="flex items-start justify-between gap-3 p-3 sm:px-4">
				<div class="min-w-0">
					<p class="text-xs font-bold text-foreground">{describe(a)}</p>
					<code class="font-mono text-[10px] text-muted-foreground">{a.action}</code>
					{#if a.new_value && a.new_value !== '{}'}<p class="mt-0.5 truncate text-[11px] text-muted-foreground">{a.new_value}</p>{/if}
				</div>
				<span class="shrink-0 text-[11px] text-muted-foreground">{relTime(a.created_at)}</span>
			</li>
		{/each}
	</ul>
{/if}
