<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { Users, Plus, Trash2, Receipt, Wallet, CheckCircle2 } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let employees = $state<any[]>([]);
	let invoices = $state<any[]>([]);
	let myAllowance = $state<any>(null);

	let empEmail = $state('');
	let empName = $state('');
	let empDept = $state('Engineering');
	let empCostCenter = $state('CC-01');
	let dailyLimit = $state(500);
	let monthlyLimit = $state(11000);
	let adding = $state(false);

	onMount(loadAll);

	async function loadAll() {
		const [eRes, iRes, aRes] = await Promise.all([
			api.get<{ employees: any[] }>('/verticals/corporate/employees').catch(() => null),
			api.get<{ invoices: any[] }>('/verticals/corporate/invoices').catch(() => null),
			api.get<any>('/verticals/corporate/my-allowance').catch(() => null)
		]);
		if (eRes?.success && eRes.data?.employees) employees = eRes.data.employees;
		if (iRes?.success && iRes.data?.invoices) invoices = iRes.data.invoices;
		if (aRes?.success && aRes.data?.eligible) myAllowance = aRes.data;
	}

	async function addEmployee() {
		if (!empEmail.trim()) {
			toast.error(isBn ? 'কর্মচারীর ইমেইল লিখুন' : 'Employee email is required');
			return;
		}
		adding = true;
		try {
			const res = await api.post('/verticals/corporate/employees', {
				email: empEmail.trim(),
				full_name: empName.trim(),
				department: empDept.trim(),
				cost_center: empCostCenter.trim(),
				daily_allowance_bdt: Number(dailyLimit),
				monthly_allowance_bdt: Number(monthlyLimit)
			});
			if (res.success) {
				toast.success(isBn ? 'কর্মচারী যুক্ত হয়েছে!' : 'Employee added to corporate allowance!');
				empEmail = '';
				empName = '';
				await loadAll();
			} else {
				toast.error(res.message || 'Failed');
			}
		} finally {
			adding = false;
		}
	}

	async function removeEmployee(id: string) {
		await api.delete(`/verticals/corporate/employees/${id}`);
		toast.success(isBn ? 'কর্মচারী সরানো হয়েছে' : 'Employee removed');
		await loadAll();
	}

	async function payInvoice(id: string) {
		const res = await api.post(`/verticals/corporate/invoices/${id}/pay`, {});
		if (res.success) {
			toast.success(isBn ? 'ইনভয়েস পরিশোধ হয়েছে!' : 'Corporate invoice marked paid!');
			await loadAll();
		}
	}
</script>

<div class="space-y-6">
	{#if myAllowance?.eligible}
		<div class="rounded-2xl border border-emerald-200 bg-emerald-50/70 p-5">
			<div class="flex flex-wrap items-center justify-between gap-4">
				<div>
					<p class="flex items-center gap-1.5 text-xs font-bold uppercase tracking-wider text-emerald-700">
						<Wallet class="h-4 w-4" /> {isBn ? 'আমার কর্পোরেট এলাউন্স' : 'My Active Corporate Allowance'}
					</p>
					<h3 class="mt-1 text-lg font-black text-slate-900">
						{myAllowance.allowance.company_name} • {myAllowance.allowance.department}
					</h3>
				</div>
				<div class="flex gap-4 text-right">
					<div>
						<p class="text-[11px] text-slate-500">{isBn ? 'আজকের অবশিষ্ট' : 'Remaining Today'}</p>
						<p class="text-lg font-black text-emerald-700">{formatPrice(Math.round((myAllowance.remaining_daily || 0) / 100))}</p>
					</div>
					<div>
						<p class="text-[11px] text-slate-500">{isBn ? 'মাসিক অবশিষ্ট' : 'Remaining Month'}</p>
						<p class="text-lg font-black text-indigo-700">{formatPrice(Math.round((myAllowance.remaining_monthly || 0) / 100))}</p>
					</div>
				</div>
			</div>
		</div>
	{/if}

	<!-- Employee Invite & Allowance Table -->
	<div class="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
		<h3 class="mb-4 flex items-center gap-2 text-lg font-extrabold text-slate-900">
			<Users class="h-5 w-5 text-indigo-600" />
			{isBn ? 'কর্পোরেট কর্মচারী ও ডেইলি/মান্থলি এলাউন্স' : 'Corporate Employees & Allowance Limits'}
		</h3>

		<div class="mb-5 grid grid-cols-1 gap-2.5 rounded-xl border border-slate-100 bg-slate-50 p-4 sm:grid-cols-6">
			<Input bind:value={empName} placeholder={isBn ? 'নাম' : 'Full Name'} class="bg-white sm:col-span-1" />
			<Input bind:value={empEmail} placeholder="email@company.com" class="bg-white sm:col-span-2" />
			<Input bind:value={empDept} placeholder="Department" class="bg-white sm:col-span-1" />
			<Input type="number" bind:value={dailyLimit} placeholder="Daily BDT" class="bg-white sm:col-span-1" />
			<Button class="bg-indigo-600 font-bold text-white hover:bg-indigo-500 sm:col-span-1" disabled={adding} onclick={addEmployee}>
				<Plus class="mr-1 h-4 w-4" /> {isBn ? 'যুক্ত' : 'Add'}
			</Button>
		</div>

		{#if employees.length === 0}
			<p class="py-6 text-center text-xs text-slate-400">
				{isBn ? 'এখনো কোনো কর্মচারী যুক্ত করা হয়নি। উপরে কর্পোরেট অ্যাকাউন্ট সেভ করে কর্মচারী যুক্ত করুন।' : 'No employees added yet. Activate your corporate account above, then invite employees.'}
			</p>
		{:else}
			<div class="overflow-x-auto">
				<table class="w-full text-left text-xs">
					<thead>
						<tr class="border-b border-slate-200 text-slate-500">
							<th class="py-2 pr-4 font-bold">{isBn ? 'কর্মচারী' : 'Employee'}</th>
							<th class="py-2 pr-4 font-bold">{isBn ? 'ডিপার্টমেন্ট' : 'Dept / CC'}</th>
							<th class="py-2 pr-4 font-bold">{isBn ? 'দৈনিক লিমিট' : 'Daily Limit'}</th>
							<th class="py-2 pr-4 font-bold">{isBn ? 'মাসিক খরচ / লিমিট' : 'Spent / Monthly'}</th>
							<th class="py-2 font-bold"></th>
						</tr>
					</thead>
					<tbody class="divide-y divide-slate-100">
						{#each employees as emp (emp.id)}
							<tr>
								<td class="py-2.5 pr-4">
									<p class="font-bold text-slate-900">{emp.full_name}</p>
									<p class="text-[11px] text-slate-500">{emp.email}</p>
								</td>
								<td class="py-2.5 pr-4">{emp.department} ({emp.cost_center || 'CC'})</td>
								<td class="py-2.5 pr-4 font-bold">{formatPrice(Math.round((emp.daily_allowance || 0) / 100))}</td>
								<td class="py-2.5 pr-4">
									<b class="text-indigo-700">{formatPrice(Math.round((emp.spent_this_month || 0) / 100))}</b>
									<span class="text-slate-400"> / {formatPrice(Math.round((emp.monthly_allowance || 0) / 100))}</span>
								</td>
								<td class="py-2.5 text-right">
									<button type="button" onclick={() => removeEmployee(emp.id)} class="rounded-lg p-1.5 text-rose-500 hover:bg-rose-50">
										<Trash2 class="h-4 w-4" />
									</button>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</div>

	<!-- Monthly Corporate Invoices -->
	{#if invoices.length > 0}
		<div class="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
			<h3 class="mb-3 flex items-center gap-2 text-base font-extrabold text-slate-900">
				<Receipt class="h-4 w-4 text-emerald-600" />
				{isBn ? 'মাসিক কর্পোরেট ইনভয়েস' : 'Monthly Corporate Invoices'}
			</h3>
			<div class="space-y-2.5">
				{#each invoices as inv (inv.id)}
					<div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-100 bg-slate-50 p-3.5 text-xs">
						<div>
							<p class="font-extrabold text-slate-900">Billing Cycle: {inv.billing_month}</p>
							<p class="text-slate-500">Total: <b>{formatPrice(Math.round((inv.total_amount || 0) / 100))}</b></p>
						</div>
						<div class="flex items-center gap-2">
							<Badge class={inv.status === 'paid' ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800'}>{inv.status.toUpperCase()}</Badge>
							{#if inv.status !== 'paid'}
								<Button size="sm" class="bg-emerald-600 text-white" onclick={() => payInvoice(inv.id)}>
									<CheckCircle2 class="mr-1 h-3.5 w-3.5" /> {isBn ? 'পরিশোধ' : 'Mark Paid'}
								</Button>
							{/if}
						</div>
					</div>
				{/each}
			</div>
		</div>
	{/if}
</div>
