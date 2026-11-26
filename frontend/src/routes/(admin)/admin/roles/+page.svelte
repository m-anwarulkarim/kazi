<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import {
    Card,
    CardHeader,
    CardTitle,
    CardContent,
  } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import * as Table from "$lib/components/ui/table/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { toast } from "svelte-sonner";
  import {
    Plus,
    Pencil,
    Trash2,
    X,
    Save,
    Crown,
    Shield,
    UserPlus,
    UserMinus,
    RefreshCw,
    Search,
    Users,
    Lock,
    ChevronDown,
    ChevronUp,
    AlertTriangle,
  } from "lucide-svelte";

  interface AdminRole {
    id: string;
    name: string;
    display_name: string;
    description?: string;
    permissions: string[];
    is_system: boolean;
  }

  interface UserRole {
    id: string;
    user_id: string;
    role_id: string;
    user?: { id: string; name: string; full_name?: string; email: string; phone: string };
    role?: AdminRole;
    created_at: string;
  }

  const PERMISSION_SUGGESTIONS = [
    "orders.*", "orders.read", "orders.write",
    "catalog.*", "catalog.read", "catalog.write",
    "analytics.*", "analytics.read",
    "users.*", "users.read", "users.write",
    "logistics.*", "logistics.read",
    "payments.*", "payments.read",
    "admin.*",
  ];

  let roles = $state<AdminRole[]>([]);
  let userRoles = $state<UserRole[]>([]);
  let loading = $state(true);
  let activeTab = $state<"roles" | "assignments">("roles");
  let showRoleForm = $state(false);
  let showAssignForm = $state(false);
  let editingId = $state<string | null>(null);
  let expandedRoleId = $state<string | null>(null);

  let roleSearch = $state("");
  let roleTypeFilter = $state<"all" | "system" | "custom">("all");
  let assignSearch = $state("");
  let assignRoleFilter = $state("");

  let confirmModal = $state<{
    open: boolean;
    title: string;
    message: string;
    onConfirm: () => void;
  }>({ open: false, title: "", message: "", onConfirm: () => {} });

  let roleForm = $state({
    name: "",
    display_name: "",
    description: "",
    permissionTags: [] as string[],
    permissionInput: "",
  });
  let assignForm = $state({ user_id: "", role_id: "" });

  function resetRoleForm() {
    roleForm = { name: "", display_name: "", description: "", permissionTags: [], permissionInput: "" };
    editingId = null;
    showRoleForm = false;
  }

  function addPermissionTag(raw: string) {
    const tags = raw.split(",").map((t) => t.trim()).filter(Boolean);
    for (const t of tags) {
      if (!roleForm.permissionTags.includes(t)) {
        roleForm.permissionTags = [...roleForm.permissionTags, t];
      }
    }
    roleForm.permissionInput = "";
  }

  function removePermissionTag(tag: string) {
    roleForm.permissionTags = roleForm.permissionTags.filter((t) => t !== tag);
  }

  function handlePermissionKeydown(e: KeyboardEvent) {
    if (e.key === "Enter" || e.key === ",") {
      e.preventDefault();
      if (roleForm.permissionInput.trim()) addPermissionTag(roleForm.permissionInput);
    } else if (e.key === "Backspace" && !roleForm.permissionInput && roleForm.permissionTags.length > 0) {
      roleForm.permissionTags = roleForm.permissionTags.slice(0, -1);
    }
  }

  function openConfirm(title: string, message: string, onConfirm: () => void) {
    confirmModal = { open: true, title, message, onConfirm };
  }

  function closeConfirm() {
    confirmModal = { ...confirmModal, open: false };
  }

  async function loadData() {
    loading = true;
    try {
      const [rolesRes, urRes] = await Promise.all([
        api.get("/admin/roles"),
        api.get("/admin/user-roles"),
      ]);
      roles = (rolesRes.data as AdminRole[]) || [];
      userRoles = (urRes.data as UserRole[]) || [];
    } catch {
      toast.error(t('p4_failed_to_load_data'));
    } finally {
      loading = false;
    }
  }

  async function saveRole() {
    const perms = [...roleForm.permissionTags];
    if (roleForm.permissionInput.trim()) {
      perms.push(...roleForm.permissionInput.split(",").map((p) => p.trim()).filter(Boolean));
    }
    try {
      if (editingId) {
        await api.put(`/admin/roles/${editingId}`, {
          display_name: roleForm.display_name,
          description: roleForm.description,
          permissions: perms,
        });
        toast.success(t('p4_role_updated_successfully'));
      } else {
        await api.post("/admin/roles", {
          name: roleForm.name,
          display_name: roleForm.display_name,
          description: roleForm.description,
          permissions: perms,
        });
        toast.success(t('p4_role_created_successfully'));
      }
      resetRoleForm();
      await loadData();
    } catch {
      toast.error(t('p4_failed_to_save'));
    }
  }

  async function deleteRole(id: string) {
    openConfirm(
      t('p4_delete_role'),
      t('p4_this_role_will_be_permanently_deleted'),
      async () => {
        closeConfirm();
        try {
          await api.delete(`/admin/roles/${id}`);
          toast.success(t('p4_role_deleted_successfully'));
          await loadData();
        } catch {
          toast.error(t('p4_system_roles_cannot_be_deleted'));
        }
      }
    );
  }

  function editRole(r: AdminRole) {
    roleForm = {
      name: r.name,
      display_name: r.display_name,
      description: r.description || "",
      permissionTags: Array.isArray(r.permissions) ? [...r.permissions] : [],
      permissionInput: "",
    };
    editingId = r.id;
    showRoleForm = true;
  }

  async function assignRole() {
    try {
      await api.post("/admin/user-roles", assignForm);
      toast.success(t('p4_role_assigned_successfully'));
      showAssignForm = false;
      assignForm = { user_id: "", role_id: "" };
      await loadData();
    } catch {
      toast.error(t('p4_failed_to_assign_role'));
    }
  }

  async function revokeRole(userId: string, roleId: string, userName: string) {
    openConfirm(
      t('p4_revoke_role'),
      t('p4_role_access_will_be_revoked_for', { p0: userName }),
      async () => {
        closeConfirm();
        try {
          await api.delete(`/admin/user-roles/${userId}/${roleId}`);
          toast.success(t('p4_role_revoked_successfully'));
          await loadData();
        } catch {
          toast.error(t('p4_failed_to_revoke_role'));
        }
      }
    );
  }

  function userInitials(ur: UserRole): string {
    const name = (ur.user as any)?.full_name || ur.user?.name || "";
    return name
      .split(" ")
      .slice(0, 2)
      .map((w: string) => w[0])
      .join("")
      .toUpperCase() || "?";
  }

  function formatDate(d: string) {
    return new Date(d).toLocaleDateString(i18n.isBangla ? "bn-BD" : "en-US", { day: "numeric", month: "short", year: "numeric" });
  }

  let filteredRoles = $derived(
    roles.filter((r) => {
      const matchSearch =
        !roleSearch ||
        r.name.toLowerCase().includes(roleSearch.toLowerCase()) ||
        r.display_name.toLowerCase().includes(roleSearch.toLowerCase());
      const matchType =
        roleTypeFilter === "all" ||
        (roleTypeFilter === "system" && r.is_system) ||
        (roleTypeFilter === "custom" && !r.is_system);
      return matchSearch && matchType;
    })
  );

  let filteredAssignments = $derived(
    userRoles.filter((ur) => {
      const name = (ur.user as any)?.full_name || ur.user?.name || ur.user?.email || ur.user?.phone || "";
      const matchSearch =
        !assignSearch ||
        name.toLowerCase().includes(assignSearch.toLowerCase()) ||
        (ur.user?.email || "").toLowerCase().includes(assignSearch.toLowerCase());
      const matchRole = !assignRoleFilter || ur.role_id === assignRoleFilter;
      return matchSearch && matchRole;
    })
  );

  const systemCount = $derived(roles.filter((r) => r.is_system).length);
  const customCount = $derived(roles.filter((r) => !r.is_system).length);

  onMount(loadData);
</script>

<!-- Confirm Modal -->
{#if confirmModal.open}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 backdrop-blur-sm">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-sm mx-4 p-6">
      <div class="flex items-center gap-3 mb-4">
        <div class="w-10 h-10 rounded-full bg-rose-100 flex items-center justify-center">
          <AlertTriangle class="w-5 h-5 text-rose-600" />
        </div>
        <h3 class="text-base font-bold text-slate-900">{confirmModal.title}</h3>
      </div>
      <p class="text-sm text-slate-600 mb-6">{confirmModal.message}</p>
      <div class="flex gap-3">
        <Button class="flex-1 bg-rose-600 hover:bg-rose-700" onclick={confirmModal.onConfirm}>{t('p4_confirm')}</Button>
        <Button variant="outline" class="flex-1" onclick={closeConfirm}>{t('p4_cancel')}</Button>
      </div>
    </div>
  </div>
{/if}

<div class="space-y-6">
  <!-- Header -->
  <div class="flex items-center justify-between">
    <div class="flex items-center gap-3">
      <div class="w-10 h-10 rounded-xl bg-amber-100 flex items-center justify-center">
        <Crown class="w-5 h-5 text-amber-600" />
      </div>
      <div>
        <h2 class="text-lg font-bold text-slate-900">{t('p4_roles_permissions')}</h2>
        <p class="text-sm text-slate-500">{t('p4_rbac_admin_roles_and_user_assignments')}</p>
      </div>
    </div>
    <Button variant="outline" size="sm" onclick={loadData}>
      <RefreshCw class="w-4 h-4 mr-1" /> {t('p4_refresh')}
    </Button>
  </div>

  <!-- KPI Cards -->
  <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
    <div class="bg-white rounded-xl border border-slate-200 p-4 flex items-center gap-3">
      <div class="w-9 h-9 rounded-lg bg-violet-100 flex items-center justify-center">
        <Shield class="w-4 h-4 text-violet-600" />
      </div>
      <div>
        <p class="text-xs text-slate-500">{t('p4_total_roles')}</p>
        <p class="text-xl font-bold text-slate-900">{roles.length}</p>
      </div>
    </div>
    <div class="bg-white rounded-xl border border-slate-200 p-4 flex items-center gap-3">
      <div class="w-9 h-9 rounded-lg bg-amber-100 flex items-center justify-center">
        <Lock class="w-4 h-4 text-amber-600" />
      </div>
      <div>
        <p class="text-xs text-slate-500">{t('p4_system_roles')}</p>
        <p class="text-xl font-bold text-slate-900">{systemCount}</p>
      </div>
    </div>
    <div class="bg-white rounded-xl border border-slate-200 p-4 flex items-center gap-3">
      <div class="w-9 h-9 rounded-lg bg-sky-100 flex items-center justify-center">
        <Crown class="w-4 h-4 text-sky-600" />
      </div>
      <div>
        <p class="text-xs text-slate-500">{t('p4_custom_roles')}</p>
        <p class="text-xl font-bold text-slate-900">{customCount}</p>
      </div>
    </div>
    <div class="bg-white rounded-xl border border-slate-200 p-4 flex items-center gap-3">
      <div class="w-9 h-9 rounded-lg bg-emerald-100 flex items-center justify-center">
        <Users class="w-4 h-4 text-emerald-600" />
      </div>
      <div>
        <p class="text-xs text-slate-500">{t('p4_assignments')}</p>
        <p class="text-xl font-bold text-slate-900">{userRoles.length}</p>
      </div>
    </div>
  </div>

  <!-- Tabs -->
  <div class="flex gap-2 border-b border-slate-200 pb-2">
    <button
      class="px-4 py-2 text-sm font-semibold rounded-lg transition-colors {activeTab === 'roles'
        ? 'bg-[#5B4DFF] text-white'
        : 'text-slate-600 hover:bg-slate-100'}"
      onclick={() => { activeTab = "roles"; }}
    >
      <Shield class="w-4 h-4 inline mr-1" /> {t('p4_roles_p0', { p0: roles.length })}
    </button>
    <button
      class="px-4 py-2 text-sm font-semibold rounded-lg transition-colors {activeTab === 'assignments'
        ? 'bg-[#5B4DFF] text-white'
        : 'text-slate-600 hover:bg-slate-100'}"
      onclick={() => { activeTab = "assignments"; }}
    >
      <UserPlus class="w-4 h-4 inline mr-1" /> {t('p4_assignments_p0', { p0: userRoles.length })}
    </button>
  </div>

  {#if activeTab === "roles"}
    <!-- Roles toolbar -->
    <div class="flex flex-wrap items-center gap-3">
      <div class="relative flex-1 min-w-[200px]">
        <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
        <Input bind:value={roleSearch} placeholder={t('p4_search_roles')} class="pl-9" />
      </div>
      <div class="flex gap-1 bg-slate-100 rounded-lg p-1">
        {#each [["all", t('p4_all')], ["system", t('p4_system')], ["custom", t('p4_custom')]] as [val, label]}
          <button
            class="px-3 py-1.5 text-xs font-medium rounded-md transition-colors {roleTypeFilter === val
              ? 'bg-white text-slate-900 shadow-sm'
              : 'text-slate-500 hover:text-slate-700'}"
            onclick={() => { roleTypeFilter = val as "all" | "system" | "custom"; }}
          >{label}</button>
        {/each}
      </div>
      <Button
        size="sm"
        onclick={() => { resetRoleForm(); showRoleForm = true; }}
      >
        <Plus class="w-4 h-4 mr-1" /> {t('p4_new_role')}
      </Button>
    </div>

    <!-- Role Form -->
    {#if showRoleForm}
      <Card class="border-[#5B4DFF]/30">
        <CardHeader>
          <CardTitle class="text-base">{editingId ? (t('p4_edit_role')) : (t('p4_create_new_role'))}</CardTitle>
        </CardHeader>
        <CardContent class="space-y-4">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="text-sm font-medium text-slate-700 mb-1 block">
                {t('p4_slug')} <span class="text-slate-400">({t('p4_lowercase')})</span>
              </label>
              <Input
                bind:value={roleForm.name}
                placeholder="e.g. operations"
                disabled={!!editingId}
                class={editingId ? "opacity-60 cursor-not-allowed" : ""}
              />
              <p class="text-xs text-slate-400 mt-1">{t('p4_lowercase_no_spaces')}</p>
            </div>
            <div>
              <label class="text-sm font-medium text-slate-700 mb-1 block">{t('p4_display_name')}</label>
              <Input bind:value={roleForm.display_name} placeholder={t('p4_operations')} />
            </div>
            <div class="md:col-span-2">
              <label class="text-sm font-medium text-slate-700 mb-1 block">
                {t('p4_description')} <span class="text-slate-400">({t('p4_optional')})</span>
              </label>
              <Input bind:value={roleForm.description} placeholder={t('p4_brief_description_of_role_responsibilities')} />
            </div>
          </div>

          <!-- Permission tag input -->
          <div>
            <label class="text-sm font-medium text-slate-700 mb-1 block">{t('p4_permissions')}</label>
            <div class="border border-input rounded-md min-h-[42px] flex flex-wrap gap-1.5 p-2 bg-background focus-within:ring-2 focus-within:ring-ring focus-within:ring-offset-2">
              {#each roleForm.permissionTags as tag}
                <span class="inline-flex items-center gap-1 bg-violet-100 text-violet-800 text-xs font-medium px-2 py-0.5 rounded-full">
                  {tag}
                  <button onclick={() => removePermissionTag(tag)} class="hover:text-rose-600 transition-colors">
                    <X class="w-3 h-3" />
                  </button>
                </span>
              {/each}
              <input
                bind:value={roleForm.permissionInput}
                onkeydown={handlePermissionKeydown}
                onblur={() => { if (roleForm.permissionInput.trim()) addPermissionTag(roleForm.permissionInput); }}
                placeholder={roleForm.permissionTags.length === 0 ? (t('p4_type_press_enter')) : ""}
                class="flex-1 min-w-[150px] outline-none bg-transparent text-sm"
              />
            </div>
            <div class="flex flex-wrap gap-1.5 mt-2">
              {#each PERMISSION_SUGGESTIONS.filter((s) => !roleForm.permissionTags.includes(s)) as suggestion}
                <button
                  onclick={() => addPermissionTag(suggestion)}
                  class="text-xs text-slate-500 border border-slate-200 rounded-full px-2 py-0.5 hover:bg-slate-100 hover:text-slate-700 transition-colors"
                >
                  + {suggestion}
                </button>
              {/each}
            </div>
            <p class="text-xs text-slate-400 mt-1">{t('p4_press_enter_or_comma_to_add')}</p>
          </div>

          <div class="flex gap-2 pt-2 border-t border-slate-100">
            <Button onclick={saveRole}><Save class="w-4 h-4 mr-1" /> {t('p4_save_3')}</Button>
            <Button variant="outline" onclick={resetRoleForm}><X class="w-4 h-4 mr-1" /> {t('p4_cancel')}</Button>
          </div>
        </CardContent>
      </Card>
    {/if}

    <!-- Roles Table -->
    <Card>
      <CardContent class="p-0">
        {#if loading}
          <div class="flex items-center justify-center py-16">
            <div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
          </div>
        {:else if filteredRoles.length === 0}
          <div class="text-center py-16">
            <Shield class="w-10 h-10 text-slate-300 mx-auto mb-3" />
            <p class="text-slate-500 font-medium">{t('p4_no_roles_found')}</p>
            <p class="text-sm text-slate-400 mt-1">{t('p4_change_filter_or_create_a_new')}</p>
          </div>
        {:else}
          <Table.Root>
            <Table.Header>
              <Table.Row class="bg-slate-50/50">
                <Table.Head class="pl-4">{t('p4_name')}</Table.Head>
                <Table.Head>{t('p4_description')}</Table.Head>
                <Table.Head>{t('p4_permissions_2')}</Table.Head>
                <Table.Head>{t('p4_type')}</Table.Head>
                <Table.Head class="text-right pr-4">{t('p4_action')}</Table.Head>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {#each filteredRoles as r}
                <Table.Row class="hover:bg-slate-50/50">
                  <Table.Cell class="pl-4">
                    <div>
                      <p class="font-mono text-xs text-slate-500">{r.name}</p>
                      <p class="font-semibold text-sm text-slate-900">{r.display_name}</p>
                    </div>
                  </Table.Cell>
                  <Table.Cell class="max-w-[180px]">
                    <p class="text-xs text-slate-500 truncate" title={r.description}>{r.description || "—"}</p>
                  </Table.Cell>
                  <Table.Cell class="max-w-[220px]">
                    {#if Array.isArray(r.permissions) && r.permissions.length > 0}
                      <div class="flex flex-wrap gap-1">
                        {#each (expandedRoleId === r.id ? r.permissions : r.permissions.slice(0, 3)) as p}
                          <Badge variant="outline" class="text-xs font-mono">{p}</Badge>
                        {/each}
                        {#if r.permissions.length > 3}
                          <button
                            onclick={() => { expandedRoleId = expandedRoleId === r.id ? null : r.id; }}
                            class="inline-flex items-center gap-0.5 text-xs text-[#5B4DFF] font-medium hover:underline"
                          >
                            {#if expandedRoleId === r.id}
                              <ChevronUp class="w-3 h-3" /> {t('p4_less')}
                            {:else}
                              <ChevronDown class="w-3 h-3" /> +{r.permissions.length - 3}
                            {/if}
                          </button>
                        {/if}
                      </div>
                    {:else}
                      <span class="text-xs text-slate-400">{t('p4_no_permissions')}</span>
                    {/if}
                  </Table.Cell>
                  <Table.Cell>
                    {#if r.is_system}
                      <Badge class="bg-amber-100 text-amber-700 border-amber-200">
                        <Lock class="w-3 h-3 mr-1" /> {t('p4_system')}
                      </Badge>
                    {:else}
                      <Badge variant="outline" class="text-slate-600">{t('p4_custom')}</Badge>
                    {/if}
                  </Table.Cell>
                  <Table.Cell class="text-right pr-4">
                    {#if !r.is_system}
                      <div class="flex items-center justify-end gap-1">
                        <Button variant="ghost" size="icon" onclick={() => editRole(r)} title={t('p4_edit')}>
                          <Pencil class="w-4 h-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          onclick={() => deleteRole(r.id)}
                          class="text-rose-500 hover:text-rose-700 hover:bg-rose-50"
                          title={t('p4_delete')}
                        >
                          <Trash2 class="w-4 h-4" />
                        </Button>
                      </div>
                    {:else}
                      <span class="text-xs text-slate-400 pr-2">{t('p4_protected')}</span>
                    {/if}
                  </Table.Cell>
                </Table.Row>
              {/each}
            </Table.Body>
          </Table.Root>
        {/if}
      </CardContent>
    </Card>

  {:else}
    <!-- Assignments toolbar -->
    <div class="flex flex-wrap items-center gap-3">
      <div class="relative flex-1 min-w-[200px]">
        <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
        <Input bind:value={assignSearch} placeholder={t('p4_search_users')} class="pl-9" />
      </div>
      <select
        bind:value={assignRoleFilter}
        class="h-10 rounded-md border border-input bg-background px-3 text-sm text-slate-700"
      >
        <option value="">{t('p4_all_roles')}</option>
        {#each roles as r}
          <option value={r.id}>{r.display_name}</option>
        {/each}
      </select>
      <Button size="sm" onclick={() => { showAssignForm = true; }}>
        <UserPlus class="w-4 h-4 mr-1" /> {t('p4_assign_role')}
      </Button>
    </div>

    {#if showAssignForm}
      <Card class="border-[#5B4DFF]/30">
        <CardHeader><CardTitle class="text-base">{t('p4_assign_role_2')}</CardTitle></CardHeader>
        <CardContent class="space-y-4">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="text-sm font-medium text-slate-700 mb-1 block">{t('p4_email_phone_user_id')}</label>
              <Input
                bind:value={assignForm.user_id}
                placeholder="admin@kazi.com / 017XXXXXXXX"
              />
              <p class="text-xs text-slate-400 mt-1">{t('p4_enter_user_email_phone_or_uuid')}</p>
            </div>
            <div>
              <label class="text-sm font-medium text-slate-700 mb-1 block">{t('p4_select_role')}</label>
              <select
                bind:value={assignForm.role_id}
                class="w-full h-10 rounded-md border border-input bg-background px-3 text-sm"
              >
                <option value="">{t('p4_choose_a_role')}</option>
                {#each roles as r}
                  <option value={r.id}>{r.display_name}{r.is_system ? " 🔒" : ""}</option>
                {/each}
              </select>
            </div>
          </div>
          <div class="flex gap-2 pt-2 border-t border-slate-100">
            <Button onclick={assignRole} disabled={!assignForm.user_id || !assignForm.role_id}>
              <Save class="w-4 h-4 mr-1" /> {t('p4_assign')}
            </Button>
            <Button variant="outline" onclick={() => { showAssignForm = false; }}>
              <X class="w-4 h-4 mr-1" /> {t('p4_cancel')}
            </Button>
          </div>
        </CardContent>
      </Card>
    {/if}

    <!-- Assignments Table -->
    <Card>
      <CardContent class="p-0">
        {#if loading}
          <div class="flex items-center justify-center py-16">
            <div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
          </div>
        {:else if filteredAssignments.length === 0}
          <div class="text-center py-16">
            <Users class="w-10 h-10 text-slate-300 mx-auto mb-3" />
            <p class="text-slate-500 font-medium">
              {userRoles.length === 0 ? (t('p4_no_roles_assigned_yet')) : (t('p4_no_results_found'))}
            </p>
            <p class="text-sm text-slate-400 mt-1">
              {userRoles.length === 0 ? (t('p4_assign_a_role_to_user_using')) : (t('p4_change_search_filter'))}
            </p>
          </div>
        {:else}
          <Table.Root>
            <Table.Header>
              <Table.Row class="bg-slate-50/50">
                <Table.Head class="pl-4">{t('p4_user')}</Table.Head>
                <Table.Head>{t('p4_role')}</Table.Head>
                <Table.Head>{t('p4_assigned_date')}</Table.Head>
                <Table.Head class="text-right pr-4">{t('p4_action')}</Table.Head>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {#each filteredAssignments as ur}
                {@const displayName = (ur.user as any)?.full_name || ur.user?.name || ur.user?.email || ur.user?.phone || ur.user_id}
                <Table.Row class="hover:bg-slate-50/50">
                  <Table.Cell class="pl-4">
                    <div class="flex items-center gap-3">
                      <div class="w-8 h-8 rounded-full bg-[#5B4DFF]/10 flex items-center justify-center text-[#5B4DFF] text-xs font-bold flex-shrink-0">
                        {userInitials(ur)}
                      </div>
                      <div class="min-w-0">
                        <p class="font-medium text-sm text-slate-900 truncate">{displayName}</p>
                        {#if ur.user?.email && ur.user.email !== displayName}
                          <p class="text-xs text-slate-400 truncate">{ur.user.email}</p>
                        {:else if ur.user?.phone && ur.user.phone !== displayName}
                          <p class="text-xs text-slate-400 truncate">{ur.user.phone}</p>
                        {/if}
                      </div>
                    </div>
                  </Table.Cell>
                  <Table.Cell>
                    <Badge class="bg-violet-100 text-violet-700 border-violet-200">
                      <Shield class="w-3 h-3 mr-1" />
                      {ur.role?.display_name || ur.role_id}
                    </Badge>
                  </Table.Cell>
                  <Table.Cell class="text-sm text-slate-500">{formatDate(ur.created_at)}</Table.Cell>
                  <Table.Cell class="text-right pr-4">
                    <Button
                      variant="ghost"
                      size="icon"
                      class="text-rose-500 hover:text-rose-700 hover:bg-rose-50"
                      onclick={() => revokeRole(ur.user_id, ur.role_id, displayName)}
                      title={t('p4_revoke_role')}
                    >
                      <UserMinus class="w-4 h-4" />
                    </Button>
                  </Table.Cell>
                </Table.Row>
              {/each}
            </Table.Body>
          </Table.Root>
        {/if}
      </CardContent>
    </Card>
  {/if}
</div>
