<script lang="ts">
	import * as Table from '$lib/components/ui/table/index.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import {
		Crown, EllipsisVertical, Globe2, KeyRound, Lock, LogOut, ShieldCheck, Trash2, Unlock, UserCog
	} from 'lucide-svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { menuAccess } from './access';
	import { moduleLabel, relTime } from './labels';
	import type { AdminRole, AdminUser } from './types';

	interface Props {
		admins: AdminUser[];
		roles: AdminRole[];
		onedit: (a: AdminUser) => void;
		onreset: (a: AdminUser) => void;
		onrevoke: (a: AdminUser) => void;
		ontogglestatus: (a: AdminUser) => void;
		onremove: (a: AdminUser) => void;
	}

	let { admins, roles, onedit, onreset, onrevoke, ontogglestatus, onremove }: Props = $props();

	const PREVIEW_MENUS = 2;

	// Same visibility rules as before: super admin accounts are only manageable by super admins.
	const mayTouch = (a: AdminUser) => a.role !== 'super_admin' || auth.isSuperUser;
	const isSelf = (a: AdminUser) => auth.user?.id === a.id;
	const mayEdit = (a: AdminUser) => auth.hasPermission('admin.roles.edit') && mayTouch(a);
	const mayRemove = (a: AdminUser) =>
		auth.hasPermission('admin.roles.delete') && !isSelf(a) && mayTouch(a);
	const tierLabel = (a: AdminUser) =>
		a.role === 'super_admin' ? t('adm_team_super_admin') : t('adm_team_admin');
	const initial = (a: AdminUser) => (a.full_name || a.email || '?').trim().charAt(0).toUpperCase();
</script>

{#snippet roleCell(a: AdminUser)}
	<div class="flex flex-wrap items-center gap-1.5">
		<Badge class={a.role === 'super_admin' ? 'bg-primary text-primary-foreground' : 'bg-primary/10 text-primary'}>
			{#if a.role === 'super_admin'}<Crown class="size-3" />{/if}
			{tierLabel(a)}
		</Badge>
		{#if a.role_display && a.role !== 'super_admin'}
			<Badge variant="outline">{a.role_display}</Badge>
		{/if}
		{#if a.is_global_scope}
			<Badge variant="outline" class="text-sky-600"><Globe2 class="size-3" /> {t('adm_team_global')}</Badge>
		{:else if (a.scoped_country_ids?.length ?? 0) > 0}
			<Badge variant="outline" class="text-amber-600">
				<Globe2 class="size-3" /> {t('adm_team_countries', { n: a.scoped_country_ids?.length })}
			</Badge>
		{/if}
	</div>
{/snippet}

{#snippet accessCell(a: AdminUser)}
	{@const access = menuAccess(a, roles)}
	{#if access.full}
		<Badge class="bg-rose-500/10 text-rose-600"><ShieldCheck class="size-3" /> {t('adm_team_full_access')}</Badge>
	{:else if access.modules.length === 0}
		<span class="text-xs text-muted-foreground">{t('adm_team_no_menus')}</span>
	{:else}
		<div class="flex flex-wrap items-center gap-1" title={access.modules.map(moduleLabel).join(', ')}>
			{#each access.modules.slice(0, PREVIEW_MENUS) as m (m.key)}
				<Badge variant="secondary">{moduleLabel(m)}</Badge>
			{/each}
			{#if access.modules.length > PREVIEW_MENUS}
				<span class="text-xs font-bold text-primary">
					{t('adm_team_more', { n: access.modules.length - PREVIEW_MENUS })}
				</span>
			{/if}
		</div>
	{/if}
{/snippet}

{#snippet passwordCell(a: AdminUser)}
	{#if isSelf(a)}
		<span class="text-xs text-muted-foreground">{t('adm_team_own_password')}</span>
	{:else if mayEdit(a)}
		<Button variant="link" size="sm" class="h-auto cursor-pointer gap-1.5 px-0 text-xs" onclick={() => onreset(a)}>
			<KeyRound class="size-3.5" /> {t('adm_team_reset_password')}
		</Button>
	{:else}
		<span class="text-xs text-muted-foreground">—</span>
	{/if}
{/snippet}

{#snippet statusCell(a: AdminUser)}
	{#if a.status === 'suspended'}
		<Badge class="bg-red-500/10 text-red-600"><Lock class="size-3" /> {t('adm_team_suspended')}</Badge>
	{:else}
		<Badge class="bg-emerald-500/10 text-emerald-600">
			<ShieldCheck class="size-3" /> {a.status === 'invited' ? t('adm_team_invited') : t('adm_team_active')}
		</Badge>
	{/if}
{/snippet}

<div class="@container">
<Table.Root>
	<Table.Header>
		<Table.Row class="bg-muted hover:bg-muted">
			<Table.Head class="px-4">{t('adm_team_col_user')}</Table.Head>
			<Table.Head class="hidden @xl:table-cell">{t('adm_team_col_role')}</Table.Head>
			<Table.Head class="hidden @3xl:table-cell">{t('adm_team_col_access')}</Table.Head>
			<Table.Head class="hidden @5xl:table-cell">{t('adm_team_col_password')}</Table.Head>
			<Table.Head class="hidden @md:table-cell">{t('adm_team_col_status')}</Table.Head>
			<Table.Head class="w-16 px-4 text-right">{t('adm_team_col_action')}</Table.Head>
		</Table.Row>
	</Table.Header>
	<Table.Body>
		{#each admins as a (a.id)}
			<Table.Row>
				<Table.Cell class="px-4 py-3 whitespace-normal">
					<div class="flex items-center gap-3">
						<span class="grid size-10 shrink-0 place-items-center rounded-xl bg-primary/10 text-sm font-black text-primary" aria-hidden="true">
							{initial(a)}
						</span>
						<div class="min-w-0">
							<p class="truncate text-sm font-bold text-foreground">{a.full_name || t('adm_team_no_name')}</p>
							<p class="text-xs break-all text-muted-foreground">{a.email || '—'}</p>
							<p class="text-xs text-muted-foreground">{a.phone}</p>
							<p class="text-[11px] text-muted-foreground">{t('adm_team_last_login', { when: relTime(a.last_login_at) })}</p>
						</div>
					</div>
					<div class="mt-2 space-y-1.5 @3xl:hidden">
						<div class="@xl:hidden">{@render roleCell(a)}</div>
						{@render accessCell(a)}
						<div class="@md:hidden">{@render statusCell(a)}</div>
					</div>
				</Table.Cell>
				<Table.Cell class="hidden whitespace-normal @xl:table-cell">{@render roleCell(a)}</Table.Cell>
				<Table.Cell class="hidden whitespace-normal @3xl:table-cell">{@render accessCell(a)}</Table.Cell>
				<Table.Cell class="hidden @5xl:table-cell">{@render passwordCell(a)}</Table.Cell>
				<Table.Cell class="hidden @md:table-cell">{@render statusCell(a)}</Table.Cell>
				<Table.Cell class="px-4 text-right">
					{#if mayEdit(a) || mayRemove(a)}
						<DropdownMenu.Root>
							<DropdownMenu.Trigger>
								{#snippet child({ props })}
									<Button {...props} variant="ghost" size="icon" class="cursor-pointer" aria-label={t('adm_team_actions_for', { name: a.full_name })}>
										<EllipsisVertical class="size-4" />
									</Button>
								{/snippet}
							</DropdownMenu.Trigger>
							<DropdownMenu.Content align="end" class="w-64 rounded-2xl p-2">
								{#if mayEdit(a)}
									<DropdownMenu.Item class="cursor-pointer gap-2" onSelect={() => onedit(a)}>
										<UserCog class="size-4 text-primary" /> {t('adm_team_edit_menu')}
									</DropdownMenu.Item>
									{#if !isSelf(a)}
										<DropdownMenu.Item class="cursor-pointer gap-2" onSelect={() => onreset(a)}>
											<KeyRound class="size-4 text-amber-600" /> {t('adm_team_reset_password')}
										</DropdownMenu.Item>
									{/if}
									<DropdownMenu.Item class="cursor-pointer gap-2" onSelect={() => onrevoke(a)}>
										<LogOut class="size-4 text-muted-foreground" /> {t('adm_team_force_logout')}
									</DropdownMenu.Item>
									{#if !isSelf(a)}
										<DropdownMenu.Item class="cursor-pointer gap-2" onSelect={() => ontogglestatus(a)}>
											{#if a.status === 'suspended'}
												<Unlock class="size-4 text-emerald-600" /> {t('adm_team_unlock')}
											{:else}
												<Lock class="size-4 text-amber-600" /> {t('adm_team_lock')}
											{/if}
										</DropdownMenu.Item>
									{/if}
								{/if}
								<DropdownMenu.Separator />
								{#if mayRemove(a)}
									<DropdownMenu.Item variant="destructive" class="cursor-pointer gap-2" onSelect={() => onremove(a)}>
										<Trash2 class="size-4" /> {t('adm_team_remove')}
									</DropdownMenu.Item>
								{:else if isSelf(a)}
									<div class="flex items-start gap-2 rounded-xl border border-rose-500/20 bg-rose-500/10 p-2.5 text-rose-600">
										<ShieldCheck class="mt-0.5 size-4 shrink-0" />
										<div>
											<p class="text-xs font-bold">{t('adm_team_protected')}</p>
											<p class="text-[11px]">{t('adm_team_protected_self')}</p>
										</div>
									</div>
								{/if}
							</DropdownMenu.Content>
						</DropdownMenu.Root>
					{:else}
						<Lock class="ml-auto size-4 text-muted-foreground" aria-label={t('adm_team_protected')} />
					{/if}
				</Table.Cell>
			</Table.Row>
		{/each}
	</Table.Body>
</Table.Root>
</div>
