<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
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
    user?: { id: string; name: string; email: string; phone: string };
    role?: AdminRole;
    created_at: string;
  }

  let roles = $state<AdminRole[]>([]);
  let userRoles = $state<UserRole[]>([]);
  let loading = $state(true);
  let activeTab = $state<"roles" | "assignments">("roles");
  let showRoleForm = $state(false);
  let showAssignForm = $state(false);
  let editingId = $state<string | null>(null);

  let roleForm = $state({
    name: "",
    display_name: "",
    description: "",
    permissions: "",
  });
  let assignForm = $state({ user_id: "", role_id: "" });

  function resetRoleForm() {
    roleForm = { name: "", display_name: "", description: "", permissions: "" };
    editingId = null;
    showRoleForm = false;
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
      toast.error("ডেটা লোড করতে ব্যর্থ");
    } finally {
      loading = false;
    }
  }

  async function saveRole() {
    const perms = roleForm.permissions
      .split(",")
      .map((p: string) => p.trim())
      .filter(Boolean);
    try {
      if (editingId) {
        await api.put(`/admin/roles/${editingId}`, {
          display_name: roleForm.display_name,
          description: roleForm.description,
          permissions: perms,
        });
        toast.success("রোল আপডেট হয়েছে");
      } else {
        await api.post("/admin/roles", {
          name: roleForm.name,
          display_name: roleForm.display_name,
          description: roleForm.description,
          permissions: perms,
        });
        toast.success("রোল তৈরি হয়েছে");
      }
      resetRoleForm();
      await loadData();
    } catch {
      toast.error("সেভ করতে ব্যর্থ");
    }
  }

  async function deleteRole(id: string) {
    if (!confirm("এই রোল মুছে ফেলতে চান?")) return;
    try {
      await api.delete(`/admin/roles/${id}`);
      toast.success("রোল মুছে ফেলা হয়েছে");
      await loadData();
    } catch {
      toast.error("সিস্টেম রোল মোছা যায় না");
    }
  }

  function editRole(r: AdminRole) {
    roleForm = {
      name: r.name,
      display_name: r.display_name,
      description: r.description || "",
      permissions: Array.isArray(r.permissions) ? r.permissions.join(", ") : "",
    };
    editingId = r.id;
    showRoleForm = true;
  }

  async function assignRole() {
    try {
      await api.post("/admin/user-roles", assignForm);
      toast.success("রোল অ্যাসাইন হয়েছে");
      showAssignForm = false;
      assignForm = { user_id: "", role_id: "" };
      await loadData();
    } catch {
      toast.error("অ্যাসাইন করতে ব্যর্থ");
    }
  }

  async function revokeRole(userId: string, roleId: string) {
    if (!confirm("রোল রিভোক করতে চান?")) return;
    try {
      await api.delete(`/admin/user-roles/${userId}/${roleId}`);
      toast.success("রোল রিভোক হয়েছে");
      await loadData();
    } catch {
      toast.error("রিভোক করতে ব্যর্থ");
    }
  }

  onMount(loadData);
</script>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div class="flex items-center gap-3">
      <div
        class="w-10 h-10 rounded-xl bg-amber-100 flex items-center justify-center"
      >
        <Crown class="w-5 h-5 text-amber-600" />
      </div>
      <div>
        <h2 class="text-lg font-bold text-slate-900">রোল ও পারমিশন</h2>
        <p class="text-sm text-slate-500">
          RBAC — অ্যাডমিন রোল ও ইউজার অ্যাসাইনমেন্ট
        </p>
      </div>
    </div>
    <Button variant="outline" size="sm" onclick={loadData}>
      <RefreshCw class="w-4 h-4 mr-1" /> রিফ্রেশ
    </Button>
  </div>

  <!-- Tabs -->
  <div class="flex gap-2 border-b border-slate-200 pb-2">
    <button
      class="px-4 py-2 text-sm font-semibold rounded-lg transition-colors {activeTab ===
      'roles'
        ? 'bg-[#5B4DFF] text-white'
        : 'text-slate-600 hover:bg-slate-100'}"
      onclick={() => {
        activeTab = "roles";
      }}
    >
      <Shield class="w-4 h-4 inline mr-1" /> রোলসমূহ ({roles.length})
    </button>
    <button
      class="px-4 py-2 text-sm font-semibold rounded-lg transition-colors {activeTab ===
      'assignments'
        ? 'bg-[#5B4DFF] text-white'
        : 'text-slate-600 hover:bg-slate-100'}"
      onclick={() => {
        activeTab = "assignments";
      }}
    >
      <UserPlus class="w-4 h-4 inline mr-1" /> অ্যাসাইনমেন্ট ({userRoles.length})
    </button>
  </div>

  {#if activeTab === "roles"}
    <div class="flex justify-end">
      <Button
        size="sm"
        onclick={() => {
          resetRoleForm();
          showRoleForm = true;
        }}
      >
        <Plus class="w-4 h-4 mr-1" /> নতুন রোল
      </Button>
    </div>

    {#if showRoleForm}
      <Card>
        <CardHeader
          ><CardTitle>{editingId ? "রোল এডিট" : "নতুন রোল"}</CardTitle
          ></CardHeader
        >
        <CardContent>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="text-sm font-medium text-slate-700 mb-1 block"
                >স্লাগ (ইংরেজি)</label
              >
              <Input
                bind:value={roleForm.name}
                placeholder="e.g. operations"
                disabled={!!editingId}
              />
            </div>
            <div>
              <label class="text-sm font-medium text-slate-700 mb-1 block"
                >ডিসপ্লে নাম</label
              >
              <Input
                bind:value={roleForm.display_name}
                placeholder="অপারেশনস"
              />
            </div>
            <div class="md:col-span-2">
              <label class="text-sm font-medium text-slate-700 mb-1 block"
                >পারমিশনস (কমা-আলাদা)</label
              >
              <Input
                bind:value={roleForm.permissions}
                placeholder="orders.*, catalog.read, analytics.*"
              />
            </div>
          </div>
          <div class="flex gap-2 mt-4">
            <Button onclick={saveRole}><Save class="w-4 h-4 mr-1" /> সেভ</Button
            >
            <Button variant="outline" onclick={resetRoleForm}
              ><X class="w-4 h-4 mr-1" /> বাতিল</Button
            >
          </div>
        </CardContent>
      </Card>
    {/if}

    <Card>
      <CardContent class="p-0">
        {#if loading}
          <div class="flex items-center justify-center py-12">
            <div
              class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"
            ></div>
          </div>
        {:else}
          <Table.Root>
            <Table.Header>
              <Table.Row>
                <Table.Head>নাম</Table.Head>
                <Table.Head>ডিসপ্লে</Table.Head>
                <Table.Head>পারমিশন</Table.Head>
                <Table.Head>ধরন</Table.Head>
                <Table.Head class="text-right">অ্যাকশন</Table.Head>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {#each roles as r}
                <Table.Row>
                  <Table.Cell class="font-mono text-sm">{r.name}</Table.Cell>
                  <Table.Cell class="font-medium">{r.display_name}</Table.Cell>
                  <Table.Cell class="max-w-[200px]">
                    <div class="flex flex-wrap gap-1">
                      {#each Array.isArray(r.permissions) ? r.permissions.slice(0, 3) : [] as p}
                        <Badge variant="outline" class="text-xs">{p}</Badge>
                      {/each}
                      {#if Array.isArray(r.permissions) && r.permissions.length > 3}
                        <Badge variant="secondary" class="text-xs"
                          >+{r.permissions.length - 3}</Badge
                        >
                      {/if}
                    </div>
                  </Table.Cell>
                  <Table.Cell>
                    {#if r.is_system}
                      <Badge class="bg-amber-100 text-amber-700">সিস্টেম</Badge>
                    {:else}
                      <Badge variant="outline">কাস্টম</Badge>
                    {/if}
                  </Table.Cell>
                  <Table.Cell class="text-right">
                    {#if !r.is_system}
                      <div class="flex items-center justify-end gap-1">
                        <Button
                          variant="ghost"
                          size="icon"
                          onclick={() => editRole(r)}
                        >
                          <Pencil class="w-4 h-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          onclick={() => deleteRole(r.id)}
                          class="text-rose-600"
                        >
                          <Trash2 class="w-4 h-4" />
                        </Button>
                      </div>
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
    <div class="flex justify-end">
      <Button
        size="sm"
        onclick={() => {
          showAssignForm = true;
        }}
      >
        <UserPlus class="w-4 h-4 mr-1" /> রোল অ্যাসাইন
      </Button>
    </div>

    {#if showAssignForm}
      <Card>
        <CardHeader><CardTitle>রোল অ্যাসাইন করুন</CardTitle></CardHeader>
        <CardContent>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="text-sm font-medium text-slate-700 mb-1 block"
                >ইমেইল / ফোন নম্বর / ইউজার ID</label
              >
              <Input
                bind:value={assignForm.user_id}
                placeholder="যেমন: admin@kazi.com বা 017XXXXXXXX"
              />
            </div>
            <div>
              <label class="text-sm font-medium text-slate-700 mb-1 block"
                >রোল</label
              >
              <select
                bind:value={assignForm.role_id}
                class="w-full h-10 rounded-md border border-input bg-background px-3 text-sm"
              >
                <option value="">রোল নির্বাচন করুন</option>
                {#each roles as r}
                  <option value={r.id}>{r.display_name}</option>
                {/each}
              </select>
            </div>
          </div>
          <div class="flex gap-2 mt-4">
            <Button onclick={assignRole}
              ><Save class="w-4 h-4 mr-1" /> অ্যাসাইন</Button
            >
            <Button
              variant="outline"
              onclick={() => {
                showAssignForm = false;
              }}><X class="w-4 h-4 mr-1" /> বাতিল</Button
            >
          </div>
        </CardContent>
      </Card>
    {/if}

    <Card>
      <CardContent class="p-0">
        {#if loading}
          <div class="flex items-center justify-center py-12">
            <div
              class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"
            ></div>
          </div>
        {:else if userRoles.length === 0}
          <div class="text-center py-12 text-slate-500">
            কোনো রোল অ্যাসাইন হয়নি
          </div>
        {:else}
          <Table.Root>
            <Table.Header>
              <Table.Row>
                <Table.Head>ইউজার</Table.Head>
                <Table.Head>রোল</Table.Head>
                <Table.Head>তারিখ</Table.Head>
                <Table.Head class="text-right">অ্যাকশন</Table.Head>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {#each userRoles as ur}
                <Table.Row>
                  <Table.Cell class="font-medium"
                    >{(ur.user as any)?.full_name ||
                      ur.user?.name ||
                      ur.user?.email ||
                      ur.user?.phone ||
                      ur.user_id}</Table.Cell
                  >
                  <Table.Cell>
                    <Badge class="bg-violet-100 text-violet-700"
                      >{ur.role?.display_name || ur.role_id}</Badge
                    >
                  </Table.Cell>
                  <Table.Cell class="text-sm text-slate-500"
                    >{new Date(ur.created_at).toLocaleDateString(
                      "bn-BD",
                    )}</Table.Cell
                  >
                  <Table.Cell class="text-right">
                    <Button
                      variant="ghost"
                      size="icon"
                      class="text-rose-600"
                      onclick={() => revokeRole(ur.user_id, ur.role_id)}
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
