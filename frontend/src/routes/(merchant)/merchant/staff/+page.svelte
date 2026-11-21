<script lang="ts">
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';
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
			toast.error(i18n.isBangla ? 'স্টাফ তথ্য লোড করতে সমস্যা' : 'Failed to load staff list');
		} finally {
			loading = false;
		}
	}

	async function addStaff() {
		if (!form.user_id.trim()) {
			toast.error(i18n.isBangla ? 'স্টাফের ফোন নম্বর, ইমেইল বা ইউজার ID দিন' : 'Please provide staff phone number, email or user ID');
			return;
		}
		adding = true;
		try {
			const res = await api.post<any>('/restaurants/my/staff', form);
			if (res.success) {
				toast.success(i18n.isBangla ? 'স্টাফ যোগ করা হয়েছে!' : 'Staff member added successfully!');
				showForm = false;
				form = { user_id: '', role: 'staff', permissions: [] };
				loadStaff();
			} else {
				toast.error(res.error || res.message || (i18n.isBangla ? 'স্টাফ যোগ করা যায়নি' : 'Could not add staff member'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সমস্যা হয়েছে' : 'An error occurred');
		} finally {
			adding = false;
		}
	}

	async function updateStaff(staffId: string) {
		try {
			const res = await api.put(`/restaurants/my/staff/${staffId}`, editForm);
			if (res.success) {
				toast.success(i18n.isBangla ? 'স্টাফ আপডেট হয়েছে' : 'Staff member updated successfully');
				editingId = null;
				loadStaff();
			} else {
				toast.error(res.error || res.message || (i18n.isBangla ? 'সমস্যা হয়েছে' : 'An error occurred'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সমস্যা হয়েছে' : 'An error occurred');
		}
	}

	async function removeStaff(staffId: string) {
		if (!confirm(i18n.isBangla ? 'এই স্টাফকে সরাতে চান?' : 'Are you sure you want to remove this staff member?')) return;
		try {
			const res = await api.delete(`/restaurants/my/staff/${staffId}`);
			if (res.success) {
				toast.success(i18n.isBangla ? 'স্টাফ সরানো হয়েছে' : 'Staff member removed');
				loadStaff();
			}
		} catch {
			toast.error(i18n.isBangla ? 'সমস্যা হয়েছে' : 'An error occurred');
		}
	}

	$effect(() => { loadStaff(); });
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-xl font-black text-slate-900">
				{i18n.isBangla ? 'স্টাফ ম্যানেজমেন্ট' : 'Staff Management'}
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				{i18n.isBangla ? 'কর্মীদের ভূমিকা ও অনুমতি পরিচালনা' : 'Manage employee roles and permissions'}
			</p>
		</div>
		<Button class="bg-[#5B4DFF] hover:bg-[#4F3FE6] text-white font-bold h-9 px-4 rounded-xl text-xs gap-1.5 cursor-pointer"
			onclick={() => showForm = !showForm}>
			<UserPlus class="w-3.5 h-3.5" />
			{i18n.isBangla ? 'স্টাফ যোগ' : 'Add Staff'}
		</Button>
	</div>

	{#if showForm}
		<div class="bg-white rounded-2xl border border-slate-200 p-5 space-y-4">
			<h3 class="text-sm font-bold text-slate-800">
				{i18n.isBangla ? 'নতুন স্টাফ যোগ করুন' : 'Add New Staff Member'}
			</h3>
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">
						{i18n.isBangla ? 'ফোন নম্বর / ইমেইল / ইউজার ID *' : 'Phone Number / Email / User ID *'}
					</label>
					<input type="text" bind:value={form.user_id} placeholder={i18n.isBangla ? 'যেমন: 017XXXXXXXX বা email@example.com' : 'e.g. 017XXXXXXXX or email@example.com'}
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
				</div>
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">
						{i18n.isBangla ? 'ভূমিকা' : 'Role'}
					</label>
					<select bind:value={form.role}
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none bg-white">
						<option value="manager">{i18n.isBangla ? 'ম্যানেজার' : 'Manager'}</option>
						<option value="cashier">{i18n.isBangla ? 'ক্যাশিয়ার' : 'Cashier'}</option>
						<option value="staff">{i18n.isBangla ? 'স্টাফ' : 'Staff'}</option>
						<option value="kitchen">{i18n.isBangla ? 'কিচেন' : 'Kitchen'}</option>
					</select>
				</div>
			</div>
			<div class="flex gap-2">
				<Button class="bg-[#5B4DFF] hover:bg-[#4F3FE6] text-white font-bold h-9 px-5 rounded-xl text-xs cursor-pointer" disabled={adding} onclick={addStaff}>
					{adding ? (i18n.isBangla ? 'যোগ হচ্ছে...' : 'Adding...') : (i18n.isBangla ? 'স্টাফ যোগ করুন' : 'Add Staff Member')}
				</Button>
				<Button variant="outline" class="h-9 px-4 rounded-xl text-xs cursor-pointer" onclick={() => showForm = false}>
					{i18n.isBangla ? 'বাতিল' : 'Cancel'}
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
								<p class="text-sm font-bold text-slate-900">{member.user?.full_name || member.user?.name || (i18n.isBangla ? 'ইউজার' : 'User')}</p>
								<p class="text-[11px] text-slate-500">{member.user?.phone || member.user?.email || member.user_id}</p>
							</div>
						</div>
						<div class="flex items-center gap-2">
							<Badge class="{rl.color} text-[10px] font-bold">
								{i18n.isBangla ? rl.labelBn : rl.labelEn}
							</Badge>
							<Badge class="{member.is_active ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-500'} text-[10px]">
								{member.is_active ? (i18n.isBangla ? 'সক্রিয়' : 'Active') : (i18n.isBangla ? 'নিষ্ক্রিয়' : 'Inactive')}
							</Badge>
							<button class="p-1.5 hover:bg-slate-100 rounded-lg cursor-pointer"
								title={i18n.isBangla ? 'এডিট করুন' : 'Edit'}
								onclick={() => { editingId = editingId === member.id ? null : member.id; editForm = { role: member.role, is_active: member.is_active }; }}>
								<Edit3 class="w-4 h-4 text-slate-500" />
							</button>
							<button class="p-1.5 hover:bg-red-50 rounded-lg text-red-500 cursor-pointer"
								title={i18n.isBangla ? 'মুছে ফেলুন' : 'Delete'}
								onclick={() => removeStaff(member.id)}>
								<Trash2 class="w-4 h-4" />
							</button>
						</div>
					</div>

					{#if editingId === member.id}
						<div class="mt-3 pt-3 border-t border-slate-100 flex items-end gap-3">
							<div class="flex-1">
								<label class="block text-xs font-bold text-slate-600 mb-1">
									{i18n.isBangla ? 'ভূমিকা' : 'Role'}
								</label>
								<select bind:value={editForm.role}
									class="w-full px-2 py-1.5 rounded-lg border border-slate-200 text-sm bg-white">
									<option value="manager">{i18n.isBangla ? 'ম্যানেজার' : 'Manager'}</option>
									<option value="cashier">{i18n.isBangla ? 'ক্যাশিয়ার' : 'Cashier'}</option>
									<option value="staff">{i18n.isBangla ? 'স্টাফ' : 'Staff'}</option>
									<option value="kitchen">{i18n.isBangla ? 'কিচেন' : 'Kitchen'}</option>
								</select>
							</div>
							<label class="flex items-center gap-2 text-xs">
								<input type="checkbox" bind:checked={editForm.is_active} class="rounded" />
								<span class="font-medium text-slate-600">{i18n.isBangla ? 'সক্রিয়' : 'Active'}</span>
							</label>
							<Button class="bg-[#5B4DFF] text-white font-bold h-8 px-4 rounded-lg text-xs cursor-pointer" onclick={() => updateStaff(member.id)}>
								{i18n.isBangla ? 'সেভ' : 'Save'}
							</Button>
						</div>
					{/if}
				</div>
			{:else}
				<div class="bg-white rounded-2xl border border-slate-200 p-12 text-center">
					<Users class="w-10 h-10 mx-auto mb-3 text-slate-300" />
					<p class="text-sm text-slate-500">
						{i18n.isBangla ? 'কোনো স্টাফ যোগ করা হয়নি' : 'No staff members added yet'}
					</p>
				</div>
			{/each}
		</div>
	{/if}
</div>