<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import { Card, CardContent, CardHeader, CardTitle } from "$lib/components/ui/card/index.js";
  import { CheckCircle2, PhoneCall } from "lucide-svelte";
  import { Textarea } from "$lib/components/ui/textarea/index.js";
  import { t } from "$lib/i18n/index.svelte.js";

  interface Props {
    callStatus: string;
    saveCallVerification: (...args: any[]) => any;
    savingNotes: boolean;
    staffNotes: string;
  }

  let {
    callStatus = $bindable(),
    saveCallVerification,
    savingNotes,
    staffNotes = $bindable(),
  }: Props = $props();
</script>

				<!-- 2. Staff Call Verification Desk -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<PhoneCall class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('ord_detail_call_desk_title')}</span>
						</CardTitle>
						<p class="text-xs text-slate-400 mt-0.5">
							{t('ord_detail_call_desk_sub')}
						</p>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div>
							<label
								for="call-status-select"
								class="text-xs font-semibold text-slate-700 block mb-1.5"
							>
								{t('ord_detail_select_call_status')}
							</label>
							<select
								id="call-status-select"
								bind:value={callStatus}
								class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
							>
								<option value="PENDING">{t('admin_call_pending')}</option>
								<option value="CONFIRMED_BY_PHONE">{t('admin_call_confirmed')}</option>
								<option value="BUSY">{t('admin_call_busy')}</option>
								<option value="NO_RESPONSE">{t('admin_call_no_resp')}</option>
								<option value="CANCELLED_BY_CUSTOMER">
									{t('ord_call_cancelled_by_customer')}
								</option>
							</select>
						</div>

						<div>
							<label
								for="staff-notes-input"
								class="text-xs font-semibold text-slate-700 block mb-1.5"
							>
								{t('ord_detail_staff_notes')}
							</label>
							<Textarea
								id="staff-notes-input"
								bind:value={staffNotes}
								placeholder={t('ord_detail_staff_notes_ph')}
								class="min-h-24 text-xs rounded-xl border-slate-200 bg-slate-50 focus-visible:ring-[#5B4DFF]"
							/>
						</div>

						<Button
							class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-10 font-medium shadow-sm"
							onclick={saveCallVerification}
							disabled={savingNotes}
						>
							<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
							<span>{t('ord_detail_save_call_btn')}</span>
						</Button>
					</CardContent>
				</Card>
