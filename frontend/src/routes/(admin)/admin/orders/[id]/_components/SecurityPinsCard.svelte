<script lang="ts">
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { KeyRound, ShieldCheck } from "lucide-svelte";
  import { t } from "$lib/i18n/index.svelte.js";
  import type { OrderDetail } from "../_lib/types";

  interface Props {
    order: OrderDetail;
  }

  let {
    order,
  }: Props = $props();
</script>

				<!-- 4. Security Verification PINs Card (Handover PIN & Delivery OTP) -->
				<Card
					class="rounded-2xl shadow-xs bg-gradient-to-r from-violet-50 to-indigo-50 border-violet-100"
				>
					<CardContent class="p-6 grid grid-cols-1 sm:grid-cols-2 gap-6">
						<!-- Handover PIN -->
						<div class="bg-white p-4 rounded-xl border border-violet-200/60 shadow-2xs">
							<div class="flex items-center gap-2 text-xs font-semibold text-slate-500">
								<KeyRound class="w-4 h-4 text-[#5B4DFF]" />
								<span>{t('ord_detail_handover_pin')}</span>
							</div>
							<div class="mt-2 text-3xl font-black tracking-widest text-[#5B4DFF] font-mono">
								{order.handover_pin || '----'}
							</div>
							<p class="text-[10px] text-slate-400 mt-1">
								{t('ord_detail_handover_pin_desc')}
							</p>
						</div>

						<!-- Delivery OTP -->
						<div class="bg-white p-4 rounded-xl border border-emerald-200/60 shadow-2xs">
							<div class="flex items-center gap-2 text-xs font-semibold text-slate-500">
								<ShieldCheck class="w-4 h-4 text-emerald-600" />
								<span>{t('ord_detail_delivery_otp')}</span>
							</div>
							<div class="mt-2 text-3xl font-black tracking-widest text-emerald-600 font-mono">
								{order.delivery_otp || '----'}
							</div>
							<p class="text-[10px] text-slate-400 mt-1">
								{t('ord_detail_delivery_otp_desc')}
							</p>
						</div>
					</CardContent>
				</Card>
