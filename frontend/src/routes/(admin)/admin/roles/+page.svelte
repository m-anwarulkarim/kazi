<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import {
		Plus, Pencil, Trash2, Shield, UserPlus, RefreshCw, Search, Users, Crown,
		Lock, Unlock, KeyRound, LogOut, Activity, AlertTriangle, Mail, Phone, Clock, Copy, MoreVertical
	} from 'lucide-svelte';
	import AdminDrawer from './_components/AdminDrawer.svelte';
	import MenuAccessPicker from './_components/MenuAccessPicker.svelte';

	interface AdminRole { id: string; name: string; display_name: string; description?: string; permissions: string[]; is_system: boolean }
	interface AdminUser {
		id: string; full_name: string; email: string; phone: string;
		role: string; status: string;
		last_login_at?: string | null; created_at: string;
		email_verified: boolean;
		role_id?: string | null; role_name?: string | null; role_display?: string | null;
	}
	interface ActivityRow {
		id: string; user_id: string; action: string; resource_type?: string;
		resource_id?: string; new_value: string; created_at: string;
		actor_name: string; actor_email: string;
	}

	let roles = $state<AdminRole[]>([]);
	let admins = $state<AdminUser[]>([]);
	let activity = $state<ActivityRow[]>([]);
	let loading = $state(true);

	let tab = $state<'admins' | 'roles' | 'activity'>('admins');
	let search = $state('');
	let roleFilter = $state('');

	let drawerOpen = $state(false);
	let showRoleForm = $state(false);
	let editingRoleId = $state<string | null>(null);
	let roleForm = $state({ name: '', display_name: '', description: '', permissions: [] as string[] });

	// Open/close drawer via URL (?new=admin) — makes it shareable + back-button friendly
	$effect(() => { drawerOpen = page.url.searchParams.get('new') === 'admin'; });
	function openCreate() { const u = new URL(page.url.href); u.searchParams.set('new', 'admin'); goto(u.pathname + u.search, { replace: false, reset: false }); }
	function closeCreate() { const u = new URL(page.url.href); u.searchParams.delete('new'); goto(u.pathname + u.search, { replace: true, reset: false }); }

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
			toast.error('Could not load admin management data');
		} finally {
			loading = false;
		}
	}
	onMount(loadAll);

	const filteredAdmins = $derived.by(() => {
		const q = search.trim().toLowerCase();
		return admins.filter((a) => {
			if (roleFilter && a.role !== roleFilter) return false;
			if (!q) return true;
			return (
				a.full_name.toLowerCase().includes(q) ||
				a.email.toLowerCase().includes(q) ||
				a.phone.includes(q) ||
				(a.role_display ?? '').toLowerCase().includes(q)
			);
		});
	});

	const summary = $derived.by(() => ({
		total: admins.length,
		active: admins.filter((a) => a.status === 'active').length,
		suspended: admins.filter((a) => a.status === 'suspended').length,
		roles: roles.length,
		systemRoles: roles.filter((r) => r.is_system).length
	}));

	function relTime(iso?: string | null): string {
		if (!iso) return 'never';
		const d = new Date(iso).getTime(); const now = Date.now();
		const s = Math.floor((now - d) / 1000);
		if (s < 60) return 'just now';
		if (s < 3600) return `${Math.floor(s / 60)}m ago`;
		if (s < 86400) return `${Math.floor(s / 3600)}h ago`;
		if (s < 2592000) return `${Math.floor(s / 86400)}d ago`;
		return new Date(iso).toLocaleDateString();
	}

	async function toggleStatus(a: AdminUser) {
		const next = a.status === 'suspended' ? 'active' : 'suspended';
		if (!confirm(`${next === 'suspended' ? 'Suspend' : 'Reactivate'} ${a.full_name}?`)) return;
		try {
			const res = await api.patch(`/admin/admins/${a.id}/status`, { status: next });
			if (res.success) {
				toast.success(`${a.full_name} ${next === 'suspended' ? 'suspended' : 'reactivated'}`);
				await loadAll();
			} else toast.error(res.error ?? 'Status update failed');
		} catch (e) { toast.error(e instanceof Error ? e.message : 'Request failed'); }
	}

	async function resetPassword(a: AdminUser) {
		if (!confirm(`Reset password for ${a.full_name}? A new temporary password will be generated.`)) return;
		try {
			const res = await api.post<{ temporary_password: string }>(`/admin/admins/${a.id}/reset-password`, {});
			if (res.success && res.data) {
				const txt = `New password for ${a.email}: ${res.data.temporary_password}\nUser must change it on first login.`;
				await navigator.clipboard.writeText(txt).catch(() => {});
				toast.success('Password reset — new password copied to clipboard');
			} else toast.error(res.error ?? 'Reset failed');
		} catch (e) { toast.error(e instanceof Error ? e.message : 'Request failed'); }
	}

	async function revokeSessions(a: AdminUser) {
		if (!confirm(`Sign ${a.full_name} out of every device?`)) return;
		try {
			const res = await api.delete(`/admin/admins/${a.id}/sessions`);
			if (res.success) toast.success('All sessions revoked'); else toast.error(res.error ?? 'Failed');
		} catch (e) { toast.error(e instanceof Error ? e.message : 'Request failed'); }
	}

	// Role form helpers
	function openRoleForm(r?: AdminRole) {
		if (r) {
			editingRoleId = r.id;
			roleForm = { name: r.name, display_name: r.display_name, description: r.description ?? '', permissions: [...r.permissions] };
		} else {
			editingRoleId = null;
			roleForm = { name: '', display_name: '', description: '', permissions: [] };
		}
		showRoleForm = true;
	}

	async function saveRole() {
		try {
			if (editingRoleId) {
				await api.put(`/admin/roles/${editingRoleId}`, {
					display_name: roleForm.display_name, description: roleForm.description, permissions: roleForm.permissions
				});
				toast.success('Role updated');
			} else {
				await api.post('/admin/roles', roleForm);
				toast.success('Role created');
			}
			showRoleForm = false; await loadAll();
		} catch (e) { toast.error(e instanceof Error ? e.message : 'Save failed'); }
	}

	async function deleteRole(r: AdminRole) {
		if (r.is_system) return toast.error('System roles cannot be deleted');
		if (!confirm(`Delete role "${r.display_name}"?`)) return;
		try {
			await api.delete(`/admin/roles/${r.id}`);
			toast.success('Role deleted'); await loadAll();
		} catch (e) { toast.error(e instanceof Error ? e.message : 'Delete failed'); }
	}

	function formatActivity(a: ActivityRow): string {
		const subject = a.actor_name || a.actor_email || 'Someone';
		switch (a.action) {
			case 'admin.user.create': return `${subject} created an admin user`;
			case 'admin.user.status_change': return `${subject} changed an admin's status`;
			case 'admin.user.reset_password': return `${subject} reset an admin's password`;
			case 'admin.user.sessions_revoked': return `${subject} revoked all sessions of an admin`;
			default: return `${subject} · ${a.action}`;
		}
	}
</script>

<svelte:head><title>Roles & Admins | KAZI Admin</title></svelte:head>

<div class="space-y-4 p-4 sm:p-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2">
				<Shield class="w-6 h-6 text-emerald-600" /> Roles & Admins
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">Create admins, control which menus they see, and audit who did what.</p>
		</div>
		<div class="flex items-center gap-2">
			<Button variant="outline" onclick={loadAll} class="h-9 px-3 text-xs cursor-pointer gap-1.5"><RefreshCw class="w-3.5 h-3.5" /> Refresh</Button>
			<Button onclick={openCreate} class="h-9 px-3 text-xs cursor-pointer gap-1.5 bg-emerald-600 hover:bg-emerald-700 text-white"><UserPlus class="w-3.5 h-3.5" /> Invite admin</Button>
		</div>
	</div>

	<!-- Summary chips -->
	<div class="flex flex-wrap gap-2 text-xs">
		<span class="px-3 py-1.5 rounded-xl bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-300 font-bold">{summary.total} admins</span>
		<span class="px-3 py-1.5 rounded-xl bg-slate-50 dark:bg-slate-900 text-slate-700 dark:text-slate-300 font-bold">{summary.active} active</span>
		<span class="px-3 py-1.5 rounded-xl bg-amber-50 dark:bg-amber-950/30 text-amber-700 dark:text-amber-300 font-bold">{summary.suspended} suspended</span>
		<span class="px-3 py-1.5 rounded-xl bg-indigo-50 dark:bg-indigo-950/30 text-indigo-700 dark:text-indigo-300 font-bold">{summary.roles} roles ({summary.systemRoles} system)</span>
	</div>

	<!-- Tabs -->
	<div class="flex items-center gap-1 border-b border-slate-200 dark:border-slate-800">
		{#each [{ k: 'admins', Icon: Users, label: 'Admins' }, { k: 'roles', Icon: Shield, label: 'Roles & permissions' }, { k: 'activity', Icon: Activity, label: 'Activity log' }] as { k, Icon, label } (k)}
			<button
				type="button"
				onclick={() => (tab = k as any)}
				class={['inline-flex items-center gap-2 px-4 py-2.5 text-xs font-bold border-b-2 -mb-px cursor-pointer transition', tab === k ? 'border-emerald-500 text-emerald-700 dark:text-emerald-300' : 'border-transparent text-slate-500 hover:text-slate-700'].join(' ')}
			>
				<Icon class="w-3.5 h-3.5" /> {label}
			</button>
		{/each}
	</div>

	{#if loading}
		<div class="py-16 flex items-center justify-center gap-2 text-slate-400">
			<RefreshCw class="w-5 h-5 animate-spin" /> <span class="text-sm">Loading…</span>
		</div>
	{:else if tab === 'admins'}
		<!-- Toolbar -->
		<div class="flex items-center gap-2 flex-wrap">
			<div class="relative flex-1 min-w-[220px] max-w-sm">
				<Search class="absolute left-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400" />
				<input type="text" bind:value={search} placeholder="Search admins…" class="w-full pl-8 pr-3 py-2 text-xs rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700" />
			</div>
			<select bind:value={roleFilter} class="px-3 py-2 text-xs rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700">
				<option value="">All account tiers</option>
				<option value="super_admin">Super admin</option>
				<option value="admin">Admin</option>
				<option value="manager">Manager</option>
				<option value="support">Support</option>
				<option value="finance">Finance</option>
				<option value="catalog_editor">Catalog editor</option>
			</select>
		</div>

		{#if filteredAdmins.length === 0}
			<Card class="rounded-3xl border-dashed border-slate-300 dark:border-slate-700">
				<CardContent class="py-12 text-center space-y-3">
					<Users class="w-10 h-10 text-slate-300 mx-auto" />
					<p class="text-sm font-bold text-slate-600">No admins match the current filter.</p>
					<Button onclick={openCreate} class="cursor-pointer bg-emerald-600 hover:bg-emerald-700 text-white"><UserPlus class="w-3.5 h-3.5 mr-1.5" /> Add the first admin</Button>
				</CardContent>
			</Card>
		{:else}
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
				{#each filteredAdmins as a (a.id)}
					<Card class="rounded-2xl border-slate-200 dark:border-slate-800">
						<CardContent class="p-4 space-y-2.5">
							<div class="flex items-start justify-between gap-2">
								<div class="min-w-0">
									<p class="font-bold text-sm text-slate-900 dark:text-white truncate">{a.full_name || '(no name)'}</p>
									<p class="text-[11px] text-slate-500 truncate flex items-center gap-1"><Mail class="w-3 h-3" />{a.email || '—'}</p>
									<p class="text-[11px] text-slate-500 truncate flex items-center gap-1"><Phone class="w-3 h-3" />{a.phone}</p>
								</div>
								{#if a.role === 'super_admin'}<Crown class="w-4 h-4 text-amber-500 shrink-0" />{/if}
							</div>
							<div class="flex items-center gap-1.5 flex-wrap">
								<Badge class="bg-indigo-100 text-indigo-700 border-indigo-200 text-[10px] font-bold uppercase">{a.role}</Badge>
								{#if a.role_display}<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">{a.role_display}</Badge>{/if}
								{#if a.status === 'suspended'}<Badge class="bg-red-100 text-red-700 border-red-200 text-[10px] font-bold">Suspended</Badge>
								{:else}<Badge class="bg-emerald-100 text-emerald-700 border-emerald-200 text-[10px] font-bold">Active</Badge>{/if}
							</div>
							<p class="text-[11px] text-slate-500 flex items-center gap-1"><Clock class="w-3 h-3" /> Last login {relTime(a.last_login_at)}</p>
							<div class="flex items-center gap-1.5 pt-1.5 border-t border-slate-100 dark:border-slate-800">
								<button type="button" onclick={() => resetPassword(a)} title="Reset password" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-600 cursor-pointer"><KeyRound class="w-3.5 h-3.5" /></button>
								<button type="button" onclick={() => revokeSessions(a)} title="Revoke all sessions" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-600 cursor-pointer"><LogOut class="w-3.5 h-3.5" /></button>
								<button type="button" onclick={() => toggleStatus(a)} title={a.status === 'suspended' ? 'Reactivate' : 'Suspend'} class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer {a.status === 'suspended' ? 'text-emerald-600' : 'text-amber-600'}">
									{#if a.status === 'suspended'}<Unlock class="w-3.5 h-3.5" />{:else}<Lock class="w-3.5 h-3.5" />{/if}
								</button>
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}
	{:else if tab === 'roles'}
		<div class="flex items-center justify-between">
			<p class="text-xs text-slate-500">{roles.length} role{roles.length === 1 ? '' : 's'} defined. System roles cannot be deleted.</p>
			<Button onclick={() => openRoleForm()} class="h-9 cursor-pointer bg-slate-900 text-white"><Plus class="w-3.5 h-3.5 mr-1.5" /> New role</Button>
		</div>

		<div class="grid grid-cols-1 lg:grid-cols-2 gap-3">
			{#each roles as r (r.id)}
				{@const usage = admins.filter((a) => a.role_id === r.id).length}
				<Card class="rounded-2xl border-slate-200 dark:border-slate-800">
					<CardContent class="p-4 space-y-2">
						<div class="flex items-start justify-between gap-2">
							<div>
								<p class="font-bold text-sm text-slate-900 dark:text-white">{r.display_name}</p>
								<code class="text-[11px] text-slate-400 font-mono">{r.name}</code>
								{#if r.description}<p class="text-[11px] text-slate-500 mt-1">{r.description}</p>{/if}
							</div>
							<div class="flex items-center gap-1 shrink-0">
								{#if r.is_system}<Badge class="bg-slate-100 text-slate-600 text-[10px] font-bold">System</Badge>{/if}
								<button type="button" onclick={() => openRoleForm(r)} class="p-1.5 rounded-lg hover:bg-slate-100 cursor-pointer" title="Edit"><Pencil class="w-3.5 h-3.5" /></button>
								{#if !r.is_system}<button type="button" onclick={() => deleteRole(r)} class="p-1.5 rounded-lg hover:bg-red-50 text-red-600 cursor-pointer" title="Delete"><Trash2 class="w-3.5 h-3.5" /></button>{/if}
							</div>
						</div>
						<div class="flex items-center gap-1.5 flex-wrap">
							{#each (r.permissions ?? []).slice(0, 6) as p}
								<code class="text-[10px] px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 font-mono">{p}</code>
							{/each}
							{#if (r.permissions?.length ?? 0) > 6}<span class="text-[10px] text-slate-400 font-bold">+{r.permissions.length - 6}</span>{/if}
						</div>
						<p class="text-[11px] text-slate-500 pt-1.5 border-t border-slate-100 dark:border-slate-800">{usage} admin{usage === 1 ? '' : 's'} assigned</p>
					</CardContent>
				</Card>
			{/each}
		</div>
	{:else if tab === 'activity'}
		{#if activity.length === 0}
			<Card class="rounded-3xl border-dashed">
				<CardContent class="py-12 text-center space-y-2">
					<Activity class="w-10 h-10 text-slate-300 mx-auto" />
					<p class="text-sm text-slate-500">No admin activity logged yet.</p>
				</CardContent>
			</Card>
		{:else}
			<Card class="rounded-2xl border-slate-200 dark:border-slate-800">
				<CardContent class="p-0 divide-y divide-slate-100 dark:divide-slate-800">
					{#each activity as a (a.id)}
						<div class="flex items-start justify-between gap-3 p-3">
							<div class="min-w-0">
								<p class="text-xs font-bold text-slate-900 dark:text-white">{formatActivity(a)}</p>
								<code class="text-[10px] text-slate-500 font-mono">{a.action}</code>
								{#if a.new_value && a.new_value !== '{}'}<p class="text-[11px] text-slate-500 truncate mt-0.5">{a.new_value}</p>{/if}
							</div>
							<span class="text-[11px] text-slate-400 shrink-0">{relTime(a.created_at)}</span>
						</div>
					{/each}
				</CardContent>
			</Card>
		{/if}
	{/if}
</div>

<!-- Role form modal -->
{#if showRoleForm}
	<div class="fixed inset-0 bg-slate-900/50 z-50 flex items-center justify-center p-4" role="dialog">
		<div class="bg-white dark:bg-slate-950 rounded-3xl shadow-2xl max-w-2xl w-full max-h-[90vh] overflow-y-auto">
			<div class="flex items-center justify-between p-4 border-b border-slate-200 dark:border-slate-800">
				<h2 class="font-black text-base">{editingRoleId ? 'Edit role' : 'New role'}</h2>
				<button type="button" onclick={() => (showRoleForm = false)} class="w-8 h-8 rounded-xl hover:bg-slate-100 flex items-center justify-center cursor-pointer" aria-label="Close">×</button>
			</div>
			<div class="p-4 space-y-3">
				<label class="block">
					<span class="text-xs font-bold text-slate-700 dark:text-slate-300">Slug (internal key)</span>
					<input type="text" bind:value={roleForm.name} disabled={!!editingRoleId} placeholder="finance_manager" class="mt-1 w-full px-3 py-2 text-sm rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 disabled:opacity-50" />
				</label>
				<label class="block">
					<span class="text-xs font-bold text-slate-700 dark:text-slate-300">Display name</span>
					<input type="text" bind:value={roleForm.display_name} placeholder="Finance Manager" class="mt-1 w-full px-3 py-2 text-sm rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700" />
				</label>
				<label class="block">
					<span class="text-xs font-bold text-slate-700 dark:text-slate-300">Description (optional)</span>
					<textarea bind:value={roleForm.description} rows="2" class="mt-1 w-full px-3 py-2 text-sm rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700"></textarea>
				</label>
				<div>
					<p class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">Permissions</p>
					<MenuAccessPicker bind:selected={roleForm.permissions} onchange={(n) => (roleForm.permissions = n)} />
				</div>
			</div>
			<div class="flex items-center justify-end gap-2 p-4 border-t border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-950">
				<Button variant="outline" onclick={() => (showRoleForm = false)} class="cursor-pointer">Cancel</Button>
				<Button onclick={saveRole} class="bg-emerald-600 hover:bg-emerald-700 text-white cursor-pointer">Save role</Button>
			</div>
		</div>
	</div>
{/if}

<AdminDrawer open={drawerOpen} {roles} onclose={closeCreate} oncreated={loadAll} />
