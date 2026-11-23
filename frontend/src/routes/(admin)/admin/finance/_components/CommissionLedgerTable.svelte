<script lang="ts">
	import { Receipt, ExternalLink } from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { formatDateTime, formatTaka } from '../helpers';

	let { filteredLedger, ledgerTotals } = $props();
</script>

<!-- TAB 3: COMMISSION LEDGER TABLE -->
{#if filteredLedger.length === 0}
	<div class="py-16 px-6 text-center space-y-2">
		<Receipt class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-700" />
		<p class="text-sm font-bold text-slate-700 dark:text-slate-300">
			{i18n.isBangla ? 'কোনো কমিশন লেজার এন্ট্রি পাওয়া যায়নি' : 'No commission ledger entries found'}
		</p>
		<p class="text-xs text-slate-400 dark:text-slate-500">
			{i18n.isBangla ? 'অর্ডার ডেলিভার্ড হলে কমিশন লেজার স্বয়ংক্রিয়ভাবে যুক্ত হবে' : 'Commission ledger entries are automatically logged when orders are delivered'}
		</p>
	</div>
{:else}
	<div class="overflow-x-auto">
		<table class="w-full text-left border-collapse">
			<thead>
				<tr
					class="border-b border-slate-200 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-950/60 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider"
				>
					<th class="px-4 py-3">{i18n.isBangla ? 'অর্ডার নং' : 'Order #'}</th>
					<th class="px-4 py-3">{i18n.isBangla ? 'মার্চেন্ট' : 'Merchant'}</th>
					<th class="px-4 py-3 text-right">{i18n.isBangla ? 'অর্ডার মোট' : 'Order Total'}</th>
					<th class="px-4 py-3 text-center">{i18n.isBangla ? 'কমিশন হার' : 'Comm. Rate'}</th>
					<th class="px-4 py-3 text-right">{i18n.isBangla ? 'কমিশন আয়' : 'Commission'}</th>
					<th class="px-4 py-3 text-right">{i18n.isBangla ? 'মার্চেন্ট নেট' : 'Merchant Net'}</th>
					<th class="px-4 py-3 text-right">{i18n.isBangla ? 'তারিখ' : 'Date'}</th>
				</tr>
			</thead>
			<tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-xs">
				{#each filteredLedger as row (row.id)}
					<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors">
						<td class="px-4 py-3.5 font-mono font-bold whitespace-nowrap">
							{#if row.order_id}
								<a
									href="/admin/orders/{row.order_id}"
									class="inline-flex items-center gap-1 text-[#5B4DFF] dark:text-violet-400 hover:underline"
								>
									#{row.order_number}
									<ExternalLink class="w-3 h-3" />
								</a>
							{:else}
								<span class="text-slate-900 dark:text-white">#{row.order_number}</span>
							{/if}
						</td>
						<td class="px-4 py-3.5 font-semibold text-slate-800 dark:text-slate-200">
							{row.merchant_name}
						</td>
						<td class="px-4 py-3.5 text-right font-mono font-semibold text-slate-800 dark:text-slate-200">
							{formatTaka(row.order_total)}
						</td>
						<td class="px-4 py-3.5 text-center">
							<span
								class="inline-flex px-2 py-0.5 rounded-full text-[11px] font-bold bg-violet-100 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300"
							>
								{Number(row.commission_rate || 0).toFixed(1)}%
							</span>
						</td>
						<td class="px-4 py-3.5 text-right">
							<span class="font-mono font-bold text-emerald-700 dark:text-emerald-400">
								{formatTaka(row.commission_amt)}
							</span>
							{#if (row.tax_on_commission || 0) > 0}
								<span class="block text-[10px] text-slate-400">
									{i18n.isBangla ? 'ট্যাক্স:' : 'Tax:'} {formatTaka(row.tax_on_commission)}
								</span>
							{/if}
						</td>
						<td class="px-4 py-3.5 text-right font-mono font-bold text-slate-900 dark:text-white">
							{formatTaka(row.net_to_merchant)}
						</td>
						<td class="px-4 py-3.5 text-right text-[11px] text-slate-500 dark:text-slate-400 whitespace-nowrap">
							{formatDateTime(row.created_at)}
						</td>
					</tr>
				{/each}
			</tbody>
			<tfoot>
				<tr
					class="border-t-2 border-slate-200 dark:border-slate-700 bg-slate-50/90 dark:bg-slate-950/70 text-xs font-black"
				>
					<td colspan="2" class="px-4 py-3 text-slate-700 dark:text-slate-300">
						{i18n.isBangla ? `মোট (${filteredLedger.length}টি এন্ট্রি)` : `Total (${filteredLedger.length} entries)`}
					</td>
					<td class="px-4 py-3 text-right font-mono text-slate-900 dark:text-white">
						{formatTaka(ledgerTotals.orderTotal)}
					</td>
					<td class="px-4 py-3 text-center text-slate-400">—</td>
					<td class="px-4 py-3 text-right font-mono text-emerald-700 dark:text-emerald-400">
						{formatTaka(ledgerTotals.commissionTotal)}
					</td>
					<td class="px-4 py-3 text-right font-mono text-slate-900 dark:text-white">
						{formatTaka(ledgerTotals.merchantNetTotal)}
					</td>
					<td class="px-4 py-3"></td>
				</tr>
			</tfoot>
		</table>
	</div>
{/if}
