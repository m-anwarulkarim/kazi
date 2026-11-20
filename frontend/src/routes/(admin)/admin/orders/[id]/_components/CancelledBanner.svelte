<script lang="ts">
  import { XCircle } from "lucide-svelte";
  import { t } from "$lib/i18n/index.svelte.js";
  import type { OrderDetail } from "../_lib/types";

  interface Props {
    order: OrderDetail;
  }

  let {
    order,
  }: Props = $props();
</script>

		<!-- Cancelled Reason Alert Banner -->
		{#if order.cancel_reason}
			<div
				class="p-4 rounded-2xl bg-rose-50 border border-rose-200 text-rose-800 flex items-start gap-3"
			>
				<XCircle class="w-5 h-5 text-rose-600 shrink-0 mt-0.5" />
				<div class="text-xs space-y-0.5">
					<div class="font-bold text-rose-900">
						{t('ord_detail_cancelled_reason')}
						{#if order.cancelled_by}
							<span class="font-normal text-rose-600 ml-1">({order.cancelled_by})</span>
						{/if}
					</div>
					<p class="text-rose-700">{order.cancel_reason}</p>
				</div>
			</div>
		{/if}
