<script lang="ts">
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Users, UserPlus, Trash2, Shield, Edit3 } from 'lucide-svelte';

	let loading = $state(true);
	let staff = $state<any[]>([]);
	let showForm = $state(false);
	let adding = $state(false);
	let editingId = $state<string | null>(null);

	let form = $state({
		user_id: '',
		role: 'staff',
		permissions: [] as string[]
	});

	let editForm = $state({
		role: '',
		is_active: true
	});

	const roleLabels: Record<string, { labelBn: string; labelEn: string; color: string }> = {
		owner: { labelBn: 'মালিক', labelEn: 'Owner', color: 'bg-purple-100 text-purple-700' },
		manager: { labelBn: 'ম্যানেজার', labelEn: 'Manager', color: 'bg-blue-100 text-blue-700' },
		cashier: { labelBn: 'ক্যাশিয়ার', labelEn: 'Cashier', color: 'bg-emerald-100 text-emerald-700' },
		staff: { labelBn: 'স্টাফ', labelEn: 'Staff', color: 'bg-slate-100 text-slate-700' },
		kitchen: { labelBn: 'কিচেন', labelEn: 'Kitchen', color: 'bg-amber-100 text-amber-700' }
	};

	async function loadStaff() {
		loading = true;
		try {
			const res = await api.get<any[]>('/restaurants/my/staff');
			if (res.success) staff = res.data || [];
		} catch {
			toast.error(t('failed_to_load_staff_list'));
		} finally {
			loading = false;
		}
	}

	async function addStaff() {
		if (!form.user_id.trim()) {
			toast.error(t('please_provide_staff_phone_number_email_or_user_id'));
			return;
		}
		adding = true;
		try {
			const res = await api.post<any>('/restaurants/my/staff', form);
			if (res.success) {
				toast.success(t('staff_member_added_successfully'));
				showForm = false;
				form = { user_id: '', role: 'staff', permissions: [] };
				loadStaff();
			} else {
				toast.error(res.error || res.message || (t('could_not_add_staff_member')));
			}
		} catch {
			toast.error(t('an_error_occurred'));
		} finally {
			adding = false;
		}
	}

	async function updateStaff(staffId: string) {
		try {
			const res = await api.put(`/restaurants/my/staff/${staffId}`, editForm);
			if (res.success) {
				toast.success(t('staff_member_updated_successfully'));
				editingId = null;
				loadStaff();
			} else {
				toast.error(res.error || res.message || (t('an_error_occurred')));
			}
		} catch {
			toast.error(t('an_error_occurred'));
		}
	}

	async function removeStaff(staffId: string) {
		if (!confirm(t('are_you_sure_you_want_to_remove_this_staff_member'))) return;
		try {
			const res = await api.delete(`/restaurants/my/staff/${staffId}`);
			if (res.success) {
				toast.success(t('staff_member_removed'));
				loadStaff();
			}
		} catch {
			toast.error(t('an_error_occurred'));
		}
	}

	$effect(() => { loadStaff(); });
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-xl font-black text-slate-900">
				{t('staff_management')}
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				{t('manage_employee_roles_and_permissions')}
			</p>
		</div>
		<Button class="bg-[#5B4DFF] hover:bg-[#4F3FE6] text-white font-bold h-9 px-4 rounded-xl text-xs gap-1.5 cursor-pointer"
			onclick={() => showForm = !showForm}>
			<UserPlus class="w-3.5 h-3.5" />
			{t('add_staff')}
		</Button>
	</div>

	{#if showForm}
		<div class="bg-white rounded-2xl border border-slate-200 p-5 space-y-4">
			<h3 class="text-sm font-bold text-slate-800">
				{t('add_new_staff_member')}
			</h3>
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">
						{t('phone_number_email_user_id')}
					</label>
					<input type="text" bind:value={form.user_id} placeholder={t('eg_017xxxxxxxx_or_emailexamplecom')}
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
				</div>
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">
						{t('role')}
					</label>
					<select bind:value={form.role}
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none bg-white">
						<option value="manager">{t('manager')}</option>
						<option value="cashier">{t('cashier')}</option>
						<option value="staff">{t('staff')}</option>
						<option value="kitchen">{t('kitchen')}</option>
					</select>
				</div>
			</div>
			<div class="flex gap-2">
				<Button class="bg-[#5B4DFF] hover:bg-[#4F3FE6] text-white font-bold h-9 px-5 rounded-xl text-xs cursor-pointer" disabled={adding} onclick={addStaff}>
					{adding ? (t('adding')) : (t('add_staff_member'))}
				</Button>
				<Button variant="outline" class="h-9 px-4 rounded-xl text-xs cursor-pointer" onclick={() => showForm = false}>
					{t('cancel')}
				</Button>
			</div>
		</div>
	{/if}

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else}
		<div class="space-y-3">
			{#each staff as member}
				{@const rl = roleLabels[member.role] || roleLabels.staff}
				<div class="bg-white rounded-2xl border border-slate-200 p-4">
					<div class="flex items-center justify-between">
						<div class="flex items-center gap-3">
							<div class="w-10 h-10 rounded-full bg-violet-100 flex items-center justify-center">
								<Shield class="w-5 h-5 text-[#5B4DFF]" />
							</div>
							<div>
								<p class="text-sm font-bold text-slate-900">{member.user?.full_name || member.user?.name || (t('user'))}</p>
								<p class="text-[11px] text-slate-500">{member.user?.phone || member.user?.email || member.user_id}</p>
							</div>
						</div>
						<div class="flex items-center gap-2">
							<Badge class="{rl.color} text-[10px] font-bold">
								{i18n.isBangla ? rl.labelBn : rl.labelEn}
							</Badge>
							<Badge class="{member.is_active ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-500'} text-[10px]">
								{member.is_active ? (t('active')) : (t('inactive'))}
							</Badge>
							<button class="p-1.5 hover:bg-slate-100 rounded-lg cursor-pointer"
								title={t('edit')}
								onclick={() => { editingId = editingId === member.id ? null : member.id; editForm = { role: member.role, is_active: member.is_active }; }}>
								<Edit3 class="w-4 h-4 text-slate-500" />
							</button>
							<button class="p-1.5 hover:bg-red-50 rounded-lg text-red-500 cursor-pointer"
								title={t('delete')}
								onclick={() => removeStaff(member.id)}>
								<Trash2 class="w-4 h-4" />
							</button>
						</div>
					</div>

					{#if editingId === member.id}
						<div class="mt-3 pt-3 border-t border-slate-100 flex items-end gap-3">
							<div class="flex-1">
								<label class="block text-xs font-bold text-slate-600 mb-1">
									{t('role')}
								</label>
								<select bind:value={editForm.role}
									class="w-full px-2 py-1.5 rounded-lg border border-slate-200 text-sm bg-white">
									<option value="manager">{t('manager')}</option>
									<option value="cashier">{t('cashier')}</option>
									<option value="staff">{t('staff')}</option>
									<option value="kitchen">{t('kitchen')}</option>
								</select>
							</div>
							<label class="flex items-center gap-2 text-xs">
								<input type="checkbox" bind:checked={editForm.is_active} class="rounded" />
								<span class="font-medium text-slate-600">{t('active')}</span>
							</label>
							<Button class="bg-[#5B4DFF] text-white font-bold h-8 px-4 rounded-lg text-xs cursor-pointer" onclick={() => updateStaff(member.id)}>
								{t('save')}
							</Button>
						</div>
					{/if}
				</div>
			{:else}
				<div class="bg-white rounded-2xl border border-slate-200 p-12 text-center">
					<Users class="w-10 h-10 mx-auto mb-3 text-slate-300" />
					<p class="text-sm text-slate-500">
						{t('no_staff_members_added_yet')}
					</p>
				</div>
			{/each}
		</div>
	{/if}
</div>