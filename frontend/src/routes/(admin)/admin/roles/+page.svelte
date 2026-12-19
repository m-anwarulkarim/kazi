<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import { Activity, Plus, RefreshCw, Search, Shield, ShieldCheck, Users } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { t } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as NativeSelect from '$lib/components/ui/native-select/index.js';
	import { assignedRoleIds } from './_components/access';
	import AdminDialog from './_components/AdminDialog.svelte';
	import AdminTable from './_components/AdminTable.svelte';
	import RolesPanel from './_components/RolesPanel.svelte';
	import ActivityPanel from './_components/ActivityPanel.svelte';
	import type { ActivityRow, AdminRole, AdminUser } from './_components/types';

	type Tab = 'admins' | 'roles' | 'activity';
	type StatusView = 'all' | 'active' | 'suspended';

	const TABS = [
		{ key: 'admins', Icon: Users, label: 'adm_team_tab_admins' },
		{ key: 'roles', Icon: Shield, label: 'adm_team_tab_roles' },
		{ key: 'activity', Icon: Activity, label: 'adm_team_tab_activity' }
	] as const;
	const STATUS_VIEWS: StatusView[] = ['all', 'active', 'suspended'];

	let roles = $state<AdminRole[]>([]);
	let admins = $state<AdminUser[]>([]);
	let activity = $state<ActivityRow[]>([]);
	let loading = $state(true);

	let tab = $state<Tab>('admins');
	let search = $state('');
	let roleFilter = $state('');
	let statusView = $state<StatusView>('all');

	let dialogOpen = $state(false);
	let editingAdmin = $state<AdminUser | null>(null);

	// Sync tab from URL query param (?tab=roles|admins|activity) and dialog (?new=admin)
	$effect(() => {
		const param = page.url.searchParams.get('tab');
		if (param === 'admins' || param === 'roles' || param === 'activity') tab = param;
		if (page.url.searchParams.get('new') === 'admin') openDialog(null);
	});

	function openDialog(admin: AdminUser | null) {
		editingAdmin = admin;
		dialogOpen = true;
	}

	function closeDialog() {
		dialogOpen = false;
		editingAdmin = null;
		if (page.url.searchParams.has('new')) {
			const u = new URL(page.url.href);
			u.searchParams.delete('new');
			goto(u.pathname + u.search, { replace: true, reset: false });
		}
	}

	async function loadAll() {
		loading = true;
		try {
			const [rolesRes, adminsRes, activityRes] = await Promise.all([
				api.get<AdminRole[]>('/admin/roles'),
				api.get<AdminUser[]>('/admin/admins'),
				api.get<ActivityRow[]>('/admin/admin-activity?limit=100')
			]);
			roles = rolesRes.data ?? [];
			admins = adminsRes.data ?? [];
			activity = activityRes.data ?? [];
		} catch {
			toast.error(t('adm_team_err_load'));
		} finally {
			loading = false;
		}
	}
	onMount(loadAll);

	const matchesRole = (a: AdminUser) =>
		!roleFilter || a.role === roleFilter || assignedRoleIds(a).includes(roleFilter);

	const inView = (a: AdminUser, view: StatusView) =>
		view === 'all' || (view === 'suspended') === (a.status === 'suspended');

	const filteredAdmins = $derived.by(() => {
		const q = search.trim().toLowerCase();
		return admins.filter((a) => {
			if (!matchesRole(a) || !inView(a, statusView)) return false;
			if (!q) return true;
			return [a.full_name, a.email, a.phone, a.role, a.role_display ?? '']
				.some((value) => value.toLowerCase().includes(q));
		});
	});

	async function run(request: () => Promise<{ success: boolean; error?: string }>, done: () => void) {
		try {
			const res = await request();
			if (res.success) done();
			else toast.error(res.error ?? t('adm_team_err_request'));
		} catch (e) {
			toast.error(e instanceof Error ? e.message : t('adm_team_err_request'));
		}
	}

	function toggleStatus(a: AdminUser) {
		const next = a.status === 'suspended' ? 'active' : 'suspended';
		const question = next === 'suspended' ? 'adm_team_confirm_lock' : 'adm_team_confirm_unlock';
		if (!confirm(t(question, { name: a.full_name }))) return;
		run(() => api.patch(`/admin/admins/${a.id}/status`, { status: next }), () => {
			toast.success(t('adm_team_status_updated'));
			loadAll();
		});
	}

	async function resetPassword(a: AdminUser) {
		if (!confirm(t('adm_team_confirm_reset', { name: a.full_name }))) return;
		try {
			const res = await api.post<{ temporary_password: string }>(`/admin/admins/${a.id}/reset-password`, {});
			if (!res.success || !res.data) return toast.error(res.error ?? t('adm_team_err_request'));
			const password = res.data.temporary_password;
			const text = `New password for ${a.email}: ${password}\nUser must change it on first login.`;
			await navigator.clipboard
				.writeText(text)
				.then(() => toast.success(t('adm_team_reset_done')))
				// The server shows this password only once, so it must not be lost if copying is blocked.
				.catch(() => window.prompt(t('adm_team_copy_failed'), password));
		} catch (e) {
			toast.error(e instanceof Error ? e.message : t('adm_team_err_request'));
		}
	}

	function revokeSessions(a: AdminUser) {
		if (!confirm(t('adm_team_confirm_logout', { name: a.full_name }))) return;
		run(() => api.delete(`/admin/admins/${a.id}/sessions`), () => toast.success(t('adm_team_logged_out')));
	}

	function removeAdmin(a: AdminUser) {
		if (!confirm(t('adm_team_confirm_remove', { name: a.full_name }))) return;
		run(() => api.delete(`/admin/admins/${a.id}`), () => {
			toast.success(t('adm_team_removed', { name: a.full_name }));
			loadAll();
		});
	}

	function deleteRole(r: AdminRole) {
		if (r.is_system) return toast.error(t('adm_team_system_locked'));
		if (!confirm(t('adm_team_confirm_delete_role', { name: r.display_name }))) return;
		run(() => api.delete(`/admin/roles/${r.id}`), () => {
			toast.success(t('adm_team_role_deleted'));
			loadAll();
		});
	}
</script>

<svelte:head><title>{t('adm_team_title')} | KAZI Admin</title></svelte:head>

<div class="mx-auto max-w-7xl space-y-4 p-4 sm:p-6">
	<header class="flex flex-wrap items-center justify-between gap-4 rounded-3xl border border-border bg-card p-4 shadow-sm sm:p-6">
		<div class="flex min-w-0 items-center gap-4">
			<span class="grid size-14 shrink-0 place-items-center rounded-2xl bg-primary/10 text-primary" aria-hidden="true">
				<ShieldCheck class="size-7" />
			</span>
			<div class="min-w-0">
				<div class="flex flex-wrap items-center gap-2">
					<h1 class="text-xl font-black text-foreground sm:text-2xl">{t('adm_team_title')}</h1>
					<Badge variant="outline" class="h-auto border-primary/30 bg-primary/10 whitespace-normal text-primary">{t('adm_team_badge')}</Badge>
				</div>
				<p class="mt-0.5 text-sm text-muted-foreground">{t('adm_team_subtitle')}</p>
			</div>
		</div>
		<div class="flex w-full items-center gap-2 sm:w-auto">
			<Button variant="outline" size="icon-lg" class="cursor-pointer" aria-label={t('adm_team_refresh')} onclick={loadAll}>
				<RefreshCw class={loading ? 'size-4 animate-spin' : 'size-4'} />
			</Button>
			<Button size="lg" class="h-auto min-h-10 flex-1 cursor-pointer gap-2 py-2 whitespace-normal sm:flex-none" onclick={() => openDialog(null)}>
				<Plus class="size-4" /> {t('adm_team_add')}
			</Button>
		</div>
	</header>

	<nav class="flex flex-wrap gap-x-1 border-b border-border" aria-label={t('adm_team_title')}>
		{#each TABS as { key, Icon, label } (key)}
			<button
				type="button"
				aria-current={tab === key ? 'page' : undefined}
				onclick={() => (tab = key)}
				class={[
					'-mb-px inline-flex shrink-0 cursor-pointer items-center gap-2 border-b-2 px-4 py-2.5 text-xs font-bold transition-colors',
					tab === key ? 'border-primary text-primary' : 'border-transparent text-muted-foreground hover:text-foreground'
				]}
			>
				<Icon class="size-4" /> {t(label)}
				{#if key === 'roles' && !loading}<Badge variant="secondary">{roles.length}</Badge>{/if}
			</button>
		{/each}
	</nav>

	{#if loading}
		<div class="flex items-center justify-center gap-2 py-16 text-muted-foreground" role="status">
			<RefreshCw class="size-5 animate-spin" /> <span class="text-sm">{t('adm_team_loading')}</span>
		</div>
	{:else if tab === 'admins'}
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div class="flex w-full flex-wrap items-center gap-2 sm:w-auto sm:flex-1">
				<div class="relative min-w-52 flex-1 sm:max-w-sm">
					<Search class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
					<Input type="search" bind:value={search} class="h-10 bg-card pl-9 text-foreground hover:bg-card focus:bg-card" placeholder={t('adm_team_search')} aria-label={t('adm_team_search')} />
				</div>
				<NativeSelect.Root bind:value={roleFilter} aria-label={t('adm_team_filter_role')}>
					<NativeSelect.Option value="">{t('adm_team_all_roles')}</NativeSelect.Option>
					<NativeSelect.Option value="super_admin">{t('adm_team_super_admin')}</NativeSelect.Option>
					<NativeSelect.Option value="admin">{t('adm_team_admin')}</NativeSelect.Option>
					{#each roles.filter((r) => r.name !== 'super_admin') as r (r.id)}
						<NativeSelect.Option value={r.id}>{r.display_name}</NativeSelect.Option>
					{/each}
				</NativeSelect.Root>
			</div>
			<div class="flex gap-1 rounded-2xl border border-border bg-card p-1" role="group" aria-label={t('adm_team_col_status')}>
				{#each STATUS_VIEWS as view (view)}
					<Button
						variant={statusView === view ? 'default' : 'ghost'}
						size="sm"
						class="cursor-pointer rounded-xl"
						aria-pressed={statusView === view}
						onclick={() => (statusView = view)}
					>
						{t(`adm_team_${view}`)} ({t('adm_team_count', { n: admins.filter((a) => inView(a, view)).length })})
					</Button>
				{/each}
			</div>
		</div>

		<div class="overflow-hidden rounded-2xl border border-border bg-card shadow-sm">
			{#if filteredAdmins.length === 0}
				<div class="space-y-3 py-12 text-center">
					<Users class="mx-auto size-10 text-muted-foreground" />
					<p class="text-sm font-bold text-muted-foreground">{t('adm_team_empty')}</p>
					<Button class="cursor-pointer gap-1.5" onclick={() => openDialog(null)}><Plus class="size-4" /> {t('adm_team_add')}</Button>
				</div>
			{:else}
				<AdminTable
					admins={filteredAdmins}
					{roles}
					onedit={openDialog}
					onreset={resetPassword}
					onrevoke={revokeSessions}
					ontogglestatus={toggleStatus}
					onremove={removeAdmin}
				/>
			{/if}
		</div>
	{:else if tab === 'roles'}
		<RolesPanel {roles} {admins} ondelete={deleteRole} />
	{:else}
		<ActivityPanel {activity} />
	{/if}
</div>

<AdminDialog open={dialogOpen} {roles} editTarget={editingAdmin} onclose={closeDialog} onsaved={loadAll} />
