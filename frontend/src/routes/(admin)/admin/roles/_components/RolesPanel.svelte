<script lang="ts">
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Pencil, Plus, Trash2 } from 'lucide-svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import type { AdminRole, AdminUser } from './types';

	interface Props {
		roles: AdminRole[];
		admins: AdminUser[];
		ondelete: (r: AdminRole) => void;
	}

	let { roles, admins, ondelete }: Props = $props();

	const PREVIEW_PERMISSIONS = 6;
</script>

<div class="flex flex-wrap items-center justify-between gap-3">
	<p class="text-xs text-muted-foreground">{t('adm_team_roles_help', { n: roles.length })}</p>
	<Button href="/admin/roles/new" class="cursor-pointer gap-1.5"><Plus class="size-4" /> {t('adm_team_new_role')}</Button>
</div>

<div class="grid grid-cols-1 gap-3 lg:grid-cols-2">
	{#each roles as r (r.id)}
		{@const usage = admins.filter((a) => a.role_id === r.id).length}
		<article class="space-y-2 rounded-2xl border border-border bg-card p-4 shadow-sm">
			<div class="flex items-start justify-between gap-2">
				<div class="min-w-0">
					<h3 class="text-sm font-bold text-foreground">{r.display_name}</h3>
					<code class="font-mono text-[11px] text-muted-foreground">{r.name}</code>
					{#if r.description}<p class="mt-1 text-xs text-muted-foreground">{r.description}</p>{/if}
				</div>
				<div class="flex shrink-0 items-center gap-1">
					{#if r.is_system}<Badge variant="secondary">{t('adm_team_system')}</Badge>{/if}
					{#if !r.is_system && auth.hasPermission('admin.roles.edit')}
						<Button href="/admin/roles/{r.id}/edit" variant="ghost" size="icon-sm" aria-label={t('adm_team_edit_role', { name: r.display_name })}>
							<Pencil class="size-4" />
						</Button>
					{/if}
					{#if !r.is_system && auth.hasPermission('admin.roles.delete')}
						<Button variant="ghost" size="icon-sm" class="cursor-pointer text-red-600" aria-label={t('adm_team_delete_role', { name: r.display_name })} onclick={() => ondelete(r)}>
							<Trash2 class="size-4" />
						</Button>
					{/if}
				</div>
			</div>
			<div class="flex flex-wrap items-center gap-1.5">
				{#each (r.permissions ?? []).slice(0, PREVIEW_PERMISSIONS) as p (p)}
					<code class="rounded bg-secondary px-1.5 py-0.5 font-mono text-[10px] text-secondary-foreground">{p}</code>
				{/each}
				{#if (r.permissions?.length ?? 0) > PREVIEW_PERMISSIONS}
					<span class="text-[10px] font-bold text-muted-foreground">+{r.permissions.length - PREVIEW_PERMISSIONS}</span>
				{/if}
			</div>
			<p class="border-t border-border pt-2 text-xs text-muted-foreground">{t('adm_team_assigned', { n: usage })}</p>
		</article>
	{/each}
</div>
