<script lang="ts">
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
      toast.error(i18n.isBangla ? "ডেটা লোড করতে ব্যর্থ" : "Failed to load data");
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
        toast.success(i18n.isBangla ? "রোল আপডেট হয়েছে" : "Role updated successfully");
      } else {
        await api.post("/admin/roles", {
          name: roleForm.name,
          display_name: roleForm.display_name,
          description: roleForm.description,
          permissions: perms,
        });
        toast.success(i18n.isBangla ? "রোল তৈরি হয়েছে" : "Role created successfully");
      }
      resetRoleForm();
      await loadData();
    } catch {
      toast.error(i18n.isBangla ? "সেভ করতে ব্যর্থ" : "Failed to save");
    }
  }

  async function deleteRole(id: string) {
    openConfirm(
      i18n.isBangla ? "রোল মুছুন" : "Delete Role",
      i18n.isBangla ? "এই রোলটি স্থায়ীভাবে মুছে যাবে। নিশ্চিত?" : "This role will be permanently deleted. Are you sure?",
      async () => {
        closeConfirm();
        try {
          await api.delete(`/admin/roles/${id}`);
          toast.success(i18n.isBangla ? "রোল মুছে ফেলা হয়েছে" : "Role deleted successfully");
          await loadData();
        } catch {
          toast.error(i18n.isBangla ? "সিস্টেম রোল মোছা যায় না" : "System roles cannot be deleted");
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
      toast.success(i18n.isBangla ? "রোল অ্যাসাইন হয়েছে" : "Role assigned successfully");
      showAssignForm = false;
      assignForm = { user_id: "", role_id: "" };
      await loadData();
    } catch {
      toast.error(i18n.isBangla ? "অ্যাসাইন করতে ব্যর্থ" : "Failed to assign role");
    }
  }

  async function revokeRole(userId: string, roleId: string, userName: string) {
    openConfirm(
      i18n.isBangla ? "রোল রিভোক করুন" : "Revoke Role",
      i18n.isBangla ? `${userName}-এর রোল অ্যাক্সেস বাতিল হবে। নিশ্চিত?` : `Role access will be revoked for ${userName}. Are you sure?`,
      async () => {
        closeConfirm();
        try {
          await api.delete(`/admin/user-roles/${userId}/${roleId}`);
          toast.success(i18n.isBangla ? "রোল রিভোক হয়েছে" : "Role revoked successfully");
          await loadData();
        } catch {
          toast.error(i18n.isBangla ? "রিভোক করতে ব্যর্থ" : "Failed to revoke role");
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
        <Button class="flex-1 bg-rose-600 hover:bg-rose-700" onclick={confirmModal.onConfirm}>{i18n.isBangla ? 'নিশ্চিত করুন' : 'Confirm'}</Button>
        <Button variant="outline" class="flex-1" onclick={closeConfirm}>{i18n.isBangla ? 'বাতিল' : 'Cancel'}</Button>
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
        <h2 class="text-lg font-bold text-slate-900">{i18n.isBangla ? 'রোল ও পারমিশন' : 'Roles & Permissions'}</h2>
        <p class="text-sm text-slate-500">{i18n.isBangla ? 'RBAC — অ্যাডমিন রোল ও ইউজার অ্যাসাইনমেন্ট' : 'RBAC — Admin roles and user assignments'}</p>
      </div>
    </div>
    <Button variant="outline" size="sm" onclick={loadData}>
      <RefreshCw class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
    </Button>
  </div>

  <!-- KPI Cards -->
  <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
    <div class="bg-white rounded-xl border border-slate-200 p-4 flex items-center gap-3">
      <div class="w-9 h-9 rounded-lg bg-violet-100 flex items-center justify-center">
        <Shield class="w-4 h-4 text-violet-600" />
      </div>
      <div>
        <p class="text-xs text-slate-500">{i18n.isBangla ? 'মোট রোল' : 'Total Roles'}</p>
        <p class="text-xl font-bold text-slate-900">{roles.length}</p>
      </div>
    </div>
    <div class="bg-white rounded-xl border border-slate-200 p-4 flex items-center gap-3">
      <div class="w-9 h-9 rounded-lg bg-amber-100 flex items-center justify-center">
        <Lock class="w-4 h-4 text-amber-600" />
      </div>
      <div>
        <p class="text-xs text-slate-500">{i18n.isBangla ? 'সিস্টেম রোল' : 'System Roles'}</p>
        <p class="text-xl font-bold text-slate-900">{systemCount}</p>
      </div>
    </div>
    <div class="bg-white rounded-xl border border-slate-200 p-4 flex items-center gap-3">
      <div class="w-9 h-9 rounded-lg bg-sky-100 flex items-center justify-center">
        <Crown class="w-4 h-4 text-sky-600" />
      </div>
      <div>
        <p class="text-xs text-slate-500">{i18n.isBangla ? 'কাস্টম রোল' : 'Custom Roles'}</p>
        <p class="text-xl font-bold text-slate-900">{customCount}</p>
      </div>
    </div>
    <div class="bg-white rounded-xl border border-slate-200 p-4 flex items-center gap-3">
      <div class="w-9 h-9 rounded-lg bg-emerald-100 flex items-center justify-center">
        <Users class="w-4 h-4 text-emerald-600" />
      </div>
      <div>
        <p class="text-xs text-slate-500">{i18n.isBangla ? 'অ্যাসাইনমেন্ট' : 'Assignments'}</p>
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
      <Shield class="w-4 h-4 inline mr-1" /> {i18n.isBangla ? `রোলসমূহ (${roles.length})` : `Roles (${roles.length})`}
    </button>
    <button
      class="px-4 py-2 text-sm font-semibold rounded-lg transition-colors {activeTab === 'assignments'
        ? 'bg-[#5B4DFF] text-white'
        : 'text-slate-600 hover:bg-slate-100'}"
      onclick={() => { activeTab = "assignments"; }}
    >
      <UserPlus class="w-4 h-4 inline mr-1" /> {i18n.isBangla ? `অ্যাসাইনমেন্ট (${userRoles.length})` : `Assignments (${userRoles.length})`}
    </button>
  </div>

  {#if activeTab === "roles"}
    <!-- Roles toolbar -->
    <div class="flex flex-wrap items-center gap-3">
      <div class="relative flex-1 min-w-[200px]">
        <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
        <Input bind:value={roleSearch} placeholder={i18n.isBangla ? 'রোল খুঁজুন...' : 'Search roles...'} class="pl-9" />
      </div>
      <div class="flex gap-1 bg-slate-100 rounded-lg p-1">
        {#each [["all", i18n.isBangla ? "সব" : "All"], ["system", i18n.isBangla ? "সিস্টেম" : "System"], ["custom", i18n.isBangla ? "কাস্টম" : "Custom"]] as [val, label]}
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
        <Plus class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'নতুন রোল' : 'New Role'}
      </Button>
    </div>

    <!-- Role Form -->
    {#if showRoleForm}
      <Card class="border-[#5B4DFF]/30">
        <CardHeader>
          <CardTitle class="text-base">{editingId ? (i18n.isBangla ? "রোল এডিট করুন" : "Edit Role") : (i18n.isBangla ? "নতুন রোল তৈরি করুন" : "Create New Role")}</CardTitle>
        </CardHeader>
        <CardContent class="space-y-4">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="text-sm font-medium text-slate-700 mb-1 block">
                {i18n.isBangla ? 'স্লাগ' : 'Slug'} <span class="text-slate-400">({i18n.isBangla ? 'ইংরেজি' : 'lowercase'})</span>
              </label>
              <Input
                bind:value={roleForm.name}
                placeholder="e.g. operations"
                disabled={!!editingId}
                class={editingId ? "opacity-60 cursor-not-allowed" : ""}
              />
              <p class="text-xs text-slate-400 mt-1">{i18n.isBangla ? 'ছোট হাতে, স্পেস ছাড়া' : 'lowercase, no spaces'}</p>
            </div>
            <div>
              <label class="text-sm font-medium text-slate-700 mb-1 block">{i18n.isBangla ? 'ডিসপ্লে নাম' : 'Display Name'}</label>
              <Input bind:value={roleForm.display_name} placeholder={i18n.isBangla ? "অপারেশনস" : "Operations"} />
            </div>
            <div class="md:col-span-2">
              <label class="text-sm font-medium text-slate-700 mb-1 block">
                {i18n.isBangla ? 'বিবরণ' : 'Description'} <span class="text-slate-400">({i18n.isBangla ? 'ঐচ্ছিক' : 'optional'})</span>
              </label>
              <Input bind:value={roleForm.description} placeholder={i18n.isBangla ? "এই রোলের কাজ সংক্ষেপে লিখুন" : "Brief description of role responsibilities"} />
            </div>
          </div>

          <!-- Permission tag input -->
          <div>
            <label class="text-sm font-medium text-slate-700 mb-1 block">{i18n.isBangla ? 'পারমিশনস' : 'Permissions'}</label>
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
                placeholder={roleForm.permissionTags.length === 0 ? (i18n.isBangla ? "টাইপ করুন + Enter চাপুন..." : "Type + press Enter...") : ""}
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
            <p class="text-xs text-slate-400 mt-1">{i18n.isBangla ? 'Enter বা কমা চেপে একটি পারমিশন যোগ করুন' : 'Press Enter or comma to add a permission'}</p>
          </div>

          <div class="flex gap-2 pt-2 border-t border-slate-100">
            <Button onclick={saveRole}><Save class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'সেভ করুন' : 'Save'}</Button>
            <Button variant="outline" onclick={resetRoleForm}><X class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'বাতিল' : 'Cancel'}</Button>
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
            <p class="text-slate-500 font-medium">{i18n.isBangla ? 'কোনো রোল পাওয়া যায়নি' : 'No roles found'}</p>
            <p class="text-sm text-slate-400 mt-1">{i18n.isBangla ? 'ফিল্টার পরিবর্তন করুন অথবা নতুন রোল তৈরি করুন' : 'Change filter or create a new role'}</p>
          </div>
        {:else}
          <Table.Root>
            <Table.Header>
              <Table.Row class="bg-slate-50/50">
                <Table.Head class="pl-4">{i18n.isBangla ? 'নাম' : 'Name'}</Table.Head>
                <Table.Head>{i18n.isBangla ? 'বিবরণ' : 'Description'}</Table.Head>
                <Table.Head>{i18n.isBangla ? 'পারমিশন' : 'Permissions'}</Table.Head>
                <Table.Head>{i18n.isBangla ? 'ধরন' : 'Type'}</Table.Head>
                <Table.Head class="text-right pr-4">{i18n.isBangla ? 'অ্যাকশন' : 'Action'}</Table.Head>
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
                              <ChevronUp class="w-3 h-3" /> {i18n.isBangla ? 'কম' : 'less'}
                            {:else}
                              <ChevronDown class="w-3 h-3" /> +{r.permissions.length - 3}
                            {/if}
                          </button>
                        {/if}
                      </div>
                    {:else}
                      <span class="text-xs text-slate-400">{i18n.isBangla ? 'কোনো পারমিশন নেই' : 'No permissions'}</span>
                    {/if}
                  </Table.Cell>
                  <Table.Cell>
                    {#if r.is_system}
                      <Badge class="bg-amber-100 text-amber-700 border-amber-200">
                        <Lock class="w-3 h-3 mr-1" /> {i18n.isBangla ? 'সিস্টেম' : 'System'}
                      </Badge>
                    {:else}
                      <Badge variant="outline" class="text-slate-600">{i18n.isBangla ? 'কাস্টম' : 'Custom'}</Badge>
                    {/if}
                  </Table.Cell>
                  <Table.Cell class="text-right pr-4">
                    {#if !r.is_system}
                      <div class="flex items-center justify-end gap-1">
                        <Button variant="ghost" size="icon" onclick={() => editRole(r)} title={i18n.isBangla ? "এডিট করুন" : "Edit"}>
                          <Pencil class="w-4 h-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          onclick={() => deleteRole(r.id)}
                          class="text-rose-500 hover:text-rose-700 hover:bg-rose-50"
                          title={i18n.isBangla ? "মুছুন" : "Delete"}
                        >
                          <Trash2 class="w-4 h-4" />
                        </Button>
                      </div>
                    {:else}
                      <span class="text-xs text-slate-400 pr-2">{i18n.isBangla ? 'সুরক্ষিত' : 'Protected'}</span>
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
        <Input bind:value={assignSearch} placeholder={i18n.isBangla ? 'ইউজার খুঁজুন...' : 'Search users...'} class="pl-9" />
      </div>
      <select
        bind:value={assignRoleFilter}
        class="h-10 rounded-md border border-input bg-background px-3 text-sm text-slate-700"
      >
        <option value="">{i18n.isBangla ? 'সব রোল' : 'All Roles'}</option>
        {#each roles as r}
          <option value={r.id}>{r.display_name}</option>
        {/each}
      </select>
      <Button size="sm" onclick={() => { showAssignForm = true; }}>
        <UserPlus class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'রোল অ্যাসাইন' : 'Assign Role'}
      </Button>
    </div>

    {#if showAssignForm}
      <Card class="border-[#5B4DFF]/30">
        <CardHeader><CardTitle class="text-base">{i18n.isBangla ? 'রোল অ্যাসাইন করুন' : 'Assign Role'}</CardTitle></CardHeader>
        <CardContent class="space-y-4">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="text-sm font-medium text-slate-700 mb-1 block">{i18n.isBangla ? 'ইমেইল / ফোন / ইউজার ID' : 'Email / Phone / User ID'}</label>
              <Input
                bind:value={assignForm.user_id}
                placeholder="admin@kazi.com / 017XXXXXXXX"
              />
              <p class="text-xs text-slate-400 mt-1">{i18n.isBangla ? 'ইউজারের ইমেইল, ফোন বা UUID দিন' : 'Enter user email, phone or UUID'}</p>
            </div>
            <div>
              <label class="text-sm font-medium text-slate-700 mb-1 block">{i18n.isBangla ? 'রোল নির্বাচন করুন' : 'Select Role'}</label>
              <select
                bind:value={assignForm.role_id}
                class="w-full h-10 rounded-md border border-input bg-background px-3 text-sm"
              >
                <option value="">{i18n.isBangla ? 'রোল বেছে নিন...' : 'Choose a role...'}</option>
                {#each roles as r}
                  <option value={r.id}>{r.display_name}{r.is_system ? " 🔒" : ""}</option>
                {/each}
              </select>
            </div>
          </div>
          <div class="flex gap-2 pt-2 border-t border-slate-100">
            <Button onclick={assignRole} disabled={!assignForm.user_id || !assignForm.role_id}>
              <Save class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'অ্যাসাইন করুন' : 'Assign'}
            </Button>
            <Button variant="outline" onclick={() => { showAssignForm = false; }}>
              <X class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'বাতিল' : 'Cancel'}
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
              {userRoles.length === 0 ? (i18n.isBangla ? "কোনো রোল অ্যাসাইন হয়নি" : "No roles assigned yet") : (i18n.isBangla ? "কোনো ফলাফল নেই" : "No results found")}
            </p>
            <p class="text-sm text-slate-400 mt-1">
              {userRoles.length === 0 ? (i18n.isBangla ? "উপরের বাটন থেকে ইউজারকে রোল দিন" : "Assign a role to user using the button above") : (i18n.isBangla ? "ফিল্টার পরিবর্তন করুন" : "Change search filter")}
            </p>
          </div>
        {:else}
          <Table.Root>
            <Table.Header>
              <Table.Row class="bg-slate-50/50">
                <Table.Head class="pl-4">{i18n.isBangla ? 'ইউজার' : 'User'}</Table.Head>
                <Table.Head>{i18n.isBangla ? 'রোল' : 'Role'}</Table.Head>
                <Table.Head>{i18n.isBangla ? 'অ্যাসাইন তারিখ' : 'Assigned Date'}</Table.Head>
                <Table.Head class="text-right pr-4">{i18n.isBangla ? 'অ্যাকশন' : 'Action'}</Table.Head>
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
                      title={i18n.isBangla ? "রোল রিভোক করুন" : "Revoke Role"}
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
