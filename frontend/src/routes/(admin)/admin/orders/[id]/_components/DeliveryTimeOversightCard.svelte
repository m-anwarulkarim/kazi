<script lang="ts">
	import { api } from "$lib/api";
	import { i18n } from "$lib/i18n/index.svelte.js";
	import { toast } from "svelte-sonner";
	import { Clock, AlertTriangle, CheckCircle2, RotateCcw, Sliders, Bell, Loader2 } from "lucide-svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import { Input } from "$lib/components/ui/input/index.js";
	import { Badge } from "$lib/components/ui/badge/index.js";
	import type { OrderDetail } from "../_lib/types";

	interface Props {
		order: OrderDetail;
		onRefresh: () => Promise<void>;
	}

	let { order, onRefresh }: Props = $props();

	let showAdjustModal = $state(false);
	let newMinutes = $state(order.eta_extended_minutes ?? 10);
	let adminNotes = $state("");
	let submitting = $state(false);

	let hasExtension = $derived(Number(order.eta_extended_minutes) > 0);
	let arrivalAlertSent = $derived(Boolean(order.arrival_alert_sent_at));

	async function handleRevert() {
		if (submitting) return;
		submitting = true;
		try {
			const res = await api.post(`/logistics/admin/orders/${order.id}/override-eta`, {
				action: "revert",
				notes: "অ্যাডমিন কর্তৃক পূর্বের টাইম এক্সটেনশন বাতিল করা হয়েছে",
			});
			if (res.success) {
				toast.success(
					i18n.isBangla
						? "টাইম এক্সটেনশন সফলভাবে বাতিল করা হয়েছে"
						: "Time extension successfully reverted"
				);
				await onRefresh();
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? "ব্যর্থ হয়েছে" : "Action failed"));
			}
		} catch {
			toast.error(i18n.isBangla ? "সার্ভারে যোগাযোগ ব্যর্থ হয়েছে" : "Server error");
		} finally {
			submitting = false;
		}
	}

	async function handleAdjust() {
		if (submitting) return;
		submitting = true;
		try {
			const res = await api.post(`/logistics/admin/orders/${order.id}/override-eta`, {
				action: "adjust",
				new_eta_minutes: Number(newMinutes) || 0,
				notes: adminNotes.trim() || "Admin adjusted ETA",
			});
			if (res.success) {
				toast.success(
					i18n.isBangla
						? "ডেলিভারি সময় সফলভাবে সমন্বয় করা হয়েছে"
						: "Delivery time adjusted successfully"
				);
				showAdjustModal = false;
				adminNotes = "";
				await onRefresh();
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? "ব্যর্থ হয়েছে" : "Action failed"));
			}
		} catch {
			toast.error(i18n.isBangla ? "সার্ভারে যোগাযোগ ব্যর্থ হয়েছে" : "Server error");
		} finally {
			submitting = false;
		}
	}
</script>

<div class="rounded-2xl border border-slate-200/80 bg-white p-6 shadow-xs space-y-4">
	<div class="flex items-center justify-between border-b border-slate-100 pb-3">
		<div class="flex items-center gap-2 text-slate-900 font-extrabold text-sm">
			<div class="w-8 h-8 rounded-xl bg-violet-100 text-violet-700 flex items-center justify-center">
				<Clock class="w-4 h-4" />
			</div>
			<span>{i18n.isBangla ? "ডেলিভারি সময় ও এক্সটেনশন মনিটরিং" : "Delivery Time & Extension Oversight"}</span>
		</div>
		<div>
			{#if hasExtension}
				<Badge class="bg-amber-100 text-amber-800 border-amber-200 font-bold text-xs flex items-center gap-1">
					<AlertTriangle class="w-3 h-3" />
					<span>+{order.eta_extended_minutes} {i18n.isBangla ? "মি. বর্ধিত" : "m extended"}</span>
				</Badge>
			{:else}
				<Badge class="bg-emerald-100 text-emerald-800 border-emerald-200 font-bold text-xs">
					{i18n.isBangla ? "অন-টাইম" : "On-Time"}
				</Badge>
			{/if}
		</div>
	</div>

	<!-- Information rows -->
	<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
		<div class="p-3 rounded-xl bg-slate-50 border border-slate-100 space-y-1">
			<span class="text-slate-500 font-semibold flex items-center gap-1.5">
				<Clock class="w-3.5 h-3.5 text-slate-400" />
				{i18n.isBangla ? "রাইডারের বর্ধিত সময়:" : "Rider Added Time:"}
			</span>
			<p class="font-bold text-slate-900 text-sm">
				{#if hasExtension}
					+{order.eta_extended_minutes} {i18n.isBangla ? "মিনিট (অটো-অ্যাপ্রুভড)" : "minutes (auto-applied)"}
				{:else}
					{i18n.isBangla ? "কোনো অতিরিক্ত সময় চাওয়া হয়নি" : "No extension requested"}
				{/if}
			</p>
			{#if order.eta_extension_reason}
				<p class="text-[11px] text-amber-800 font-medium bg-amber-50/60 p-1.5 rounded-lg border border-amber-100 mt-1">
					<span class="font-bold">{i18n.isBangla ? "কারণ:" : "Reason:"}</span> {order.eta_extension_reason}
				</p>
			{/if}
		</div>

		<div class="p-3 rounded-xl bg-slate-50 border border-slate-100 space-y-1">
			<span class="text-slate-500 font-semibold flex items-center gap-1.5">
				<Bell class="w-3.5 h-3.5 text-slate-400" />
				{i18n.isBangla ? "গ্রাহক প্রক্সিমিটি অ্যালার্ট:" : "Customer Proximity Alert:"}
			</span>
			{#if arrivalAlertSent}
				<p class="font-bold text-emerald-700 flex items-center gap-1.5 text-xs">
					<CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
					<span>{i18n.isBangla ? "সতর্কবার্তা গ্রাহককে পৌঁছেছে" : "Arrival alert sent to customer"}</span>
				</p>
			{:else}
				<p class="font-bold text-slate-700 text-xs">
					{i18n.isBangla
						? `পৌঁছানোর ${order.arrival_alert_minutes ?? 5} মিনিট আগে অটো পাঠানো হবে`
						: `Will trigger ${order.arrival_alert_minutes ?? 5}m before arrival`}
				</p>
			{/if}
		</div>
	</div>

	<!-- Admin Control Actions -->
	<div class="flex items-center gap-2 pt-1 flex-wrap">
		<Button
			variant="outline"
			size="sm"
			class="h-8.5 rounded-xl border-slate-200 text-xs font-bold text-slate-700 hover:bg-slate-50 gap-1.5"
			onclick={() => {
				newMinutes = order.eta_extended_minutes ?? 10;
				showAdjustModal = true;
			}}
		>
			<Sliders class="w-3.5 h-3.5 text-violet-600" />
			<span>{i18n.isBangla ? "সময় পরিবর্তন/সমন্বয়" : "Adjust Time"}</span>
		</Button>

		{#if hasExtension}
			<Button
				variant="outline"
				size="sm"
				class="h-8.5 rounded-xl border-rose-200 text-rose-700 hover:bg-rose-50 text-xs font-bold gap-1.5"
				onclick={handleRevert}
				disabled={submitting}
			>
				<RotateCcw class="w-3.5 h-3.5 text-rose-600" />
				<span>{i18n.isBangla ? "এক্সটেনশন বাতিল করুন" : "Revert Extension"}</span>
			</Button>
		{/if}
	</div>
</div>

<!-- Modal to adjust ETA -->
{#if showAdjustModal}
	<div class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4">
		<div
			class="bg-white rounded-3xl shadow-2xl max-w-sm w-full border border-slate-100 p-6 space-y-4 animate-in fade-in zoom-in-95 duration-150"
			role="dialog"
			aria-modal="true"
		>
			<div class="flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-2xl bg-violet-100 text-violet-600 flex items-center justify-center shrink-0">
					<Sliders class="w-5 h-5" />
				</div>
				<div>
					<h3 class="font-extrabold text-sm text-slate-900">
						{i18n.isBangla ? "ডেলিভারি সময় সমন্বয়" : "Adjust Delivery Time"}
					</h3>
					<p class="text-[11px] text-slate-500">
						{i18n.isBangla ? "নতুন অতিরিক্ত সময় ও কারণ উল্লেখ করুন" : "Set override minutes and admin note"}
					</p>
				</div>
			</div>

			<div class="space-y-3">
				<div>
					<label for="override-minutes" class="block text-xs font-bold text-slate-700 mb-1">
						{i18n.isBangla ? "অতিরিক্ত মিনিট (০ দিলে বাতিল হবে):" : "Extra minutes (0 to remove):"}
					</label>
					<Input
						id="override-minutes"
						type="number"
						min="0"
						max="120"
						bind:value={newMinutes}
						class="h-10 rounded-xl"
					/>
				</div>

				<div>
					<label for="admin-notes" class="block text-xs font-bold text-slate-700 mb-1">
						{i18n.isBangla ? "অ্যাডমিন নোট / কারণ:" : "Admin note / reason:"}
					</label>
					<Input
						id="admin-notes"
						type="text"
						placeholder={i18n.isBangla ? "যেমন: ট্রাফিকের কারণে ১০ মিনিট অনুমোদন" : "e.g. Approved 10m for rain"}
						bind:value={adminNotes}
						class="h-10 rounded-xl"
					/>
				</div>
			</div>

			<div class="flex items-center justify-end gap-2 pt-2">
				<Button
					variant="ghost"
					size="sm"
					class="rounded-xl text-xs font-bold"
					onclick={() => (showAdjustModal = false)}
					disabled={submitting}
				>
					{i18n.isBangla ? "বাতিল" : "Cancel"}
				</Button>
				<Button
					size="sm"
					class="bg-violet-600 hover:bg-violet-700 text-white rounded-xl text-xs font-bold gap-1.5"
					onclick={handleAdjust}
					disabled={submitting}
				>
					{#if submitting}
						<Loader2 class="w-3.5 h-3.5 animate-spin" />
					{/if}
					<span>{i18n.isBangla ? "সংরক্ষণ করুন" : "Save Changes"}</span>
				</Button>
			</div>
		</div>
	</div>
{/if}
