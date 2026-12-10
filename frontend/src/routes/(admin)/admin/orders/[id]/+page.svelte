<script lang="ts">
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import { api } from "$lib/api";
	import { t, i18n } from "$lib/i18n/index.svelte.js";
	import { toast } from "svelte-sonner";
	import { RefreshCw, AlertCircle, ArrowLeft } from "lucide-svelte";
	import { printContent } from "$lib/utils/print";
	import { generateReceipt } from "$lib/components/print/receipt-template";
	import type { OrderDetail, FleetDriverOption } from "./_lib/types";
	import { getStatusLabel } from "./_lib/order-format";
	import OrderHeaderControls from "./_components/OrderHeaderControls.svelte";
	import CancelledBanner from "./_components/CancelledBanner.svelte";
	import CustomerInfoCard from "./_components/CustomerInfoCard.svelte";
	import OrderItemsCard from "./_components/OrderItemsCard.svelte";
	import BillingCard from "./_components/BillingCard.svelte";
	import SecurityPinsCard from "./_components/SecurityPinsCard.svelte";
	import StatusTimelineCard from "./_components/StatusTimelineCard.svelte";
	import FraudRiskCard from "./_components/FraudRiskCard.svelte";
	import CallVerificationCard from "./_components/CallVerificationCard.svelte";
	import RiderAssignmentCard from "./_components/RiderAssignmentCard.svelte";
	import SteadfastCard from "./_components/SteadfastCard.svelte";
	import DeliveryTimeOversightCard from "./_components/DeliveryTimeOversightCard.svelte";
	import CancelOrderModal from "./_components/CancelOrderModal.svelte";
	import ConfirmStatusModal from "./_components/ConfirmStatusModal.svelte";
	import ConfirmRiderModal from "./_components/ConfirmRiderModal.svelte";
	import ConfirmPaymentModal from "./_components/ConfirmPaymentModal.svelte";
	import ConfirmFieldEditModal from "./_components/ConfirmFieldEditModal.svelte";
	import PresenceAvatars from "$lib/components/shared/PresenceAvatars.svelte";
	import { presence } from "$lib/stores/presence.svelte";

	let loading = $state(true);
	let updatingStatus = $state(false);
	let updatingPayment = $state(false);
	let savingNotes = $state(false);
	let bookingCourier = $state(false);
	let order = $state<OrderDetail | null>(null);
	let fleetDrivers = $state<FleetDriverOption[]>([]);
	let selectedRiderId = $state('');
	let assigningRider = $state(false);

	// Editable forms
	let callStatus = $state('PENDING');
	let staffNotes = $state('');
	let courierCOD = $state(0);
	let courierProvider = $state('steadfast');
	let courierZone = $state('inside_dhaka');

	// Cancel confirmation modal state
	let showCancelModal = $state(false);
	let cancelReason = $state('');

	// Order status confirmation modal state
	let showStatusModal = $state(false);
	let targetStatus = $state('');

	// Rider assignment confirmation modal state
	let showRiderModal = $state(false);
	let selectedRiderObj = $derived(
		fleetDrivers.find((d) => String(d.id) === String(selectedRiderId)) || null
	);

	// Payment status confirmation modal state
	let showPaymentModal = $state(false);
	let pendingPaymentStatus = $state<'paid' | 'pending'>('paid');

	// Inline field edit (double-click on the detail page) confirmation modal state
	let showFieldEditModal = $state(false);
	let savingFieldEdit = $state(false);
	let pendingFieldEdit = $state<{ field: string; label: string; oldValue: string; newValue: string } | null>(null);
	let updatingItemId = $state<string | null>(null);

	const UUID_REGEX = /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;
	let orderId = $derived(page.params.id);
	let isValidOrderId = $derived(Boolean(orderId && UUID_REGEX.test(orderId)));

	let ordStatus = $derived((order?.status || '').toUpperCase());
	let isLocked = $derived(
		ordStatus === 'DELIVERED' || ordStatus === 'CANCELLED' || ordStatus === 'REFUNDED'
	);
	let canEditItems = $derived(
		ordStatus === 'PENDING' || ordStatus === 'CONFIRMED' || ordStatus === 'PREPARING'
	);
	let isPaid = $derived((order?.payment_status || '').toLowerCase() === 'paid');
	let isRefunded = $derived((order?.payment_status || '').toLowerCase() === 'refunded');

	async function loadOrderDetail(opts: { silent?: boolean } = {}) {
		if (!isValidOrderId) {
			loading = false;
			toast.error(
				t('order_not_found_invalid_order_id')
			);
			return;
		}
		try {
			if (!opts.silent) loading = true;
			const res = await api.get<OrderDetail>(`/admin/orders/${orderId}`);
			if (res.success && res.data) {
				const d = res.data;
				order = {
					...d,
					items_total: d.items_total ?? d.subtotal ?? 0,
					delivery_fee: d.delivery_fee ?? 0,
					platform_fee: d.platform_fee ?? d.service_fee ?? 0,
					tax_amount: d.tax_amount ?? 0,
					discount_amount: d.discount_amount ?? d.discount ?? 0,
					rider_tip: d.rider_tip ?? d.tip ?? 0,
					grand_total: d.grand_total ?? d.total_amount ?? 0,
					payment_method: d.payment_method || 'cod',
					payment_status: d.payment_status || 'pending'
				};
				callStatus = d.call_status || 'PENDING';
				staffNotes = d.staff_notes || '';
				courierCOD = order.grand_total;
				const assignedId = d.driver_id || d.driver?.id;
				if (assignedId) {
					selectedRiderId = String(assignedId);
				}
			} else if (res.error?.toLowerCase().includes('not found')) {
				order = null;
				toast.error(t('order_not_found'));
			} else {
				toast.error(
					t('failed_to_load_order_details')
				);
			}
		} catch (err: any) {
			if (err?.status === 404) {
				order = null;
				toast.error(t('order_not_found'));
			} else {
				toast.error(
					t('could_not_connect_to_server')
				);
			}
		} finally {
			if (!opts.silent) loading = false;
		}
	}

	/** API messages are "English | Bangla" — show the half that matches the UI language. */
	function pickLang(msg?: string | null): string {
		if (!msg) return '';
		const parts = msg.split(' | ');
		if (parts.length < 2) return msg;
		return i18n.isBangla ? parts[parts.length - 1].trim() : parts[0].trim();
	}

	async function loadFleetDrivers() {
		try {
			// Light endpoint, sorted by distance to this order's pickup (nearest assignable rider first)
			const res = await api.get<{ drivers?: FleetDriverOption[] }>(
				`/admin/dispatch/drivers?entity_type=order&entity_id=${orderId}`
			);
			if (res.success && Array.isArray(res.data?.drivers)) {
				fleetDrivers = res.data.drivers;
				if (!selectedRiderId && !order?.driver_id && !order?.driver?.id) {
					const best = fleetDrivers.find((d) => d.assignable !== false && d.status === 'online');
					selectedRiderId = best?.id || '';
				}
			} else {
				console.warn('Could not load fleet drivers:', res.error);
				toast.error(
					t('failed_to_load_fleet_drivers')
				);
			}
		} catch (err) {
			console.error('Failed to load fleet drivers:', err);
			toast.error(
				t('error_loading_fleet_drivers')
			);
		}
	}

	async function doAssign(forceOffline = false) {
		if (isLocked) return;
		if (!selectedRiderId) {
			toast.error(
				t('please_select_a_rider_first')
			);
			return;
		}
		assigningRider = true;
		try {
			const res = await api.post<{ driver?: { full_name?: string } }>('/admin/dispatch/assign', {
				entity_type: 'order',
				entity_id: orderId,
				driver_id: selectedRiderId,
				force_offline: forceOffline || undefined,
				// stops two admins from silently overwriting each other's assignment
				expected_driver_id: order?.driver_id ?? order?.driver?.id ?? null
			});
			toast.success(
				pickLang(res.message) ||
					(t('rider_assigned_successfully'))
			);
			await loadOrderDetail({ silent: true });
		} catch (err: any) {
			const code = err?.code as string | undefined;
			if (code === 'driver_offline') {
				const ok = window.confirm(
					t('this_rider_is_offline_and_may_not_see_the_order_as')
				);
				if (ok) await doAssign(true);
			} else if (code === 'order_not_confirmed') {
				const ok = window.confirm(
					t('this_order_is_not_confirmed_yet_confirm_it_and_ass')
				);
				if (ok) {
					try {
						await api.put(`/admin/orders/${orderId}/status`, { status: 'confirmed' });
						await doAssign(forceOffline);
					} catch (e: any) {
						toast.error(
							pickLang(e?.message) ||
								(t('could_not_confirm_the_order'))
						);
					}
				}
			} else if (code === 'assignment_conflict') {
				const who = err?.extra?.current_driver_name ? `: ${err.extra.current_driver_name}` : '';
				toast.error(
					t('ui_another_admin_already_assigned_a_rider_ref', { p0: who })
				);
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(
					pickLang(err?.message) ||
						(t('failed_to_assign_rider'))
				);
			}
		} finally {
			assigningRider = false;
		}
	}

	function requestRiderAssign() {
		if (isLocked) return;
		if (!selectedRiderId) {
			toast.error(
				t('please_select_a_rider_first')
			);
			return;
		}
		showRiderModal = true;
	}

	async function confirmRiderAssign(forceOffline = false) {
		showRiderModal = false;
		await doAssign(forceOffline);
	}

	function assignKaziRider() {
		return requestRiderAssign();
	}

	function requestStatusChange(status: string) {
		if (isLocked) return;
		targetStatus = status;
		showStatusModal = true;
	}

	async function confirmStatusChange(status: string, note?: string) {
		await updateOrderStatus(status, note);
		showStatusModal = false;
	}

	async function updateOrderStatus(newStatus: string, reasonOrNote?: string) {
		try {
			updatingStatus = true;
			const payload: Record<string, string> = { status: newStatus };
			if (newStatus.toUpperCase() === 'CANCELLED') {
				if (reasonOrNote && reasonOrNote.trim()) {
					payload.cancel_reason = reasonOrNote.trim();
				}
			} else if (reasonOrNote && reasonOrNote.trim()) {
				payload.note = reasonOrNote.trim();
			}
			const res = await api.put(`/admin/orders/${orderId}/status`, payload);
			if (res.success) {
				const label = getStatusLabel(newStatus);
				toast.success(
					t('ui_order_status_updated_to', { p0: label })
				);
				showCancelModal = false;
				showStatusModal = false;
				cancelReason = '';
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(
					res.error ||
						(t('failed_to_update_order_status'))
				);
			}
		} catch {
			toast.error(
				t('error_updating_order_status')
			);
		} finally {
			updatingStatus = false;
		}
	}

	function togglePaymentStatus() {
		if (!order) return;
		if (isRefunded) {
			toast.error(
				t('cannot_change_payment_status_of_an_already_refunde')
			);
			return;
		}
		pendingPaymentStatus = isPaid ? 'pending' : 'paid';
		showPaymentModal = true;
	}

	async function confirmPaymentStatus(nextStatus: string, note?: string) {
		try {
			updatingPayment = true;
			const payload: Record<string, string> = { payment_status: nextStatus };
			if (note && note.trim()) {
				payload.note = note.trim();
			}
			const res = await api.put(`/admin/orders/${orderId}/payment-status`, payload);
			if (res.success) {
				toast.success(
					nextStatus === 'paid'
						? t('payment_marked_as_paid')
						: t('payment_marked_as_unpaid')
				);
				showPaymentModal = false;
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(
					res.error ||
						(t('failed_to_update_payment_status'))
				);
			}
		} catch {
			toast.error(
				t('error_updating_payment_status')
			);
		} finally {
			updatingPayment = false;
		}
	}

	function requestFieldEdit(field: string, label: string, oldValue: string, newValue: string) {
		pendingFieldEdit = { field, label, oldValue, newValue };
		showFieldEditModal = true;
	}

	async function confirmFieldEdit() {
		if (!pendingFieldEdit) return;
		try {
			savingFieldEdit = true;
			const res = await api.put(`/admin/orders/${orderId}/field`, {
				field: pendingFieldEdit.field,
				value: pendingFieldEdit.newValue
			});
			if (res.success) {
				toast.success(
					t('ui_updated_successfully', { p0: pendingFieldEdit.label })
				);
				showFieldEditModal = false;
				pendingFieldEdit = null;
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(res.error || (t('ui_failed_to_save_the_change')));
			}
		} catch (err: any) {
			toast.error(
				pickLang(err?.message) ||
					(t('ui_failed_to_save_the_change'))
			);
		} finally {
			savingFieldEdit = false;
		}
	}

	async function handleUpdateItemQty(itemId: string, newQty: number) {
		if (!orderId || newQty < 1 || updatingItemId) return;
		updatingItemId = itemId;
		try {
			const res = await api.put(`/admin/orders/${orderId}/items/${itemId}`, { quantity: newQty });
			if (res.success) {
				toast.success(t('ui_item_quantity_updated'));
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(pickLang(res.error) || (t('ui_failed_to_update_item')));
			}
		} catch (err: any) {
			toast.error(pickLang(err?.message) || (t('ui_failed_to_update_item')));
		} finally {
			updatingItemId = null;
		}
	}

	async function handleRemoveItem(itemId: string, itemName: string) {
		if (!orderId || updatingItemId) return;
		const confirmed = typeof window !== 'undefined' && window.confirm(
			t('ui_remove_from_this_order', { p0: itemName })
		);
		if (!confirmed) return;
		updatingItemId = itemId;
		try {
			const res = await api.delete(`/admin/orders/${orderId}/items/${itemId}`);
			if (res.success) {
				toast.success(t('ui_item_removed_from_order'));
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(pickLang(res.error) || (t('ui_failed_to_remove_item')));
			}
		} catch (err: any) {
			toast.error(pickLang(err?.message) || (t('ui_failed_to_remove_item')));
		} finally {
			updatingItemId = null;
		}
	}

	async function saveCallVerification() {
		try {
			savingNotes = true;
			const res = await api.put(`/admin/orders/${orderId}/call-status`, {
				call_status: callStatus,
				staff_notes: staffNotes
			});
			if (res.success) {
				toast.success(
					t('call_status_and_staff_notes_saved')
				);
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(
					res.error ||
						(t('failed_to_save_call_notes'))
				);
			}
		} catch {
			toast.error(
				t('error_saving_call_verification')
			);
		} finally {
			savingNotes = false;
		}
	}

	async function bookSteadfast() {
		if (isLocked) return;
		try {
			bookingCourier = true;
			const res = await api.post(`/admin/orders/${orderId}/book-courier`, {
				courier_provider: courierProvider,
				delivery_zone: courierZone,
				cod_amount: courierCOD,
				delivery_notes: order?.delivery_notes || ''
			});
			if (res.success) {
				toast.success(
					t('ui_lbl_3pl_courier_booked_successfully', { p0: courierProvider.toUpperCase() })
				);
				await loadOrderDetail({ silent: true });
			} else {
				toast.error(
					res.error ||
						(t('failed_to_book_courier'))
				);
			}
		} catch {
			toast.error(
				t('error_booking_courier')
			);
		} finally {
			bookingCourier = false;
		}
	}

	function handlePrintReceipt() {
		if (!order) return;
		printContent(
			generateReceipt(
				{
					...order,
					items_total: order.items_total ?? 0,
					delivery_fee: order.delivery_fee ?? 0,
					platform_fee: order.platform_fee ?? order.service_fee ?? 0,
					discount_amount: order.discount_amount ?? order.discount ?? 0,
					rider_tip: order.rider_tip ?? order.tip ?? 0,
					amountsInTaka: true
				},
				{
					name: order.restaurant_name || order.merchant_name || 'KAZI',
					phone: order.restaurant_phone || order.merchant_phone || '',
					address: order.restaurant_address || order.merchant_address || ''
				}
			),
			`${t('ord_detail_btn_receipt')} #${order.order_number}`
		);
	}

	async function copyToClipboard(text: string, label: string) {
		if (!text) return;
		try {
			await navigator.clipboard.writeText(text);
			toast.success(
				t('ui_copied_to_clipboard_2', { p0: label })
			);
		} catch {
			toast.error(
				t('ui_failed_to_copy', { p0: label })
			);
		}
	}

	function handleModalKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			if (!updatingStatus && !assigningRider && !updatingPayment && !savingFieldEdit) {
				showCancelModal = false;
				showStatusModal = false;
				showRiderModal = false;
				showPaymentModal = false;
				showFieldEditModal = false;
			}
		}
	}

	let orderViewers = $derived(orderId ? presence.othersOnEntity(orderId) : []);

	$effect(() => {
		if (orderId && isValidOrderId) {
			presence.setPresenceContext({
				routeKey: '/admin/orders',
				entityId: orderId,
				entityLabel: order?.order_number ? `Order #${order.order_number}` : `Order ${orderId.slice(0, 8)}`
			});
		}
	});

	onMount(() => {
		loadOrderDetail();
		loadFleetDrivers();
	});

</script>

<svelte:window onkeydown={handleModalKeydown} />

<svelte:head>
	<title>{t('admin_col_order_no')} #{order?.order_number || orderId} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	{#if orderViewers.length > 0}
		<div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-amber-200 bg-amber-50/90 px-4 py-2.5 text-xs font-semibold text-amber-900 shadow-2xs">
			<div class="flex items-center gap-2.5">
				<PresenceAvatars users={orderViewers} size="sm" max={4} />
				<span>
					{orderViewers.map((u) => `${u.name} (${u.role.replace(/_/g, ' ')})`).join(', ')}
					{orderViewers.length === 1 ? 'is' : 'are'} also viewing this order right now — coordinate before changing status.
				</span>
			</div>
		</div>
	{/if}

	<OrderHeaderControls
		bind:cancelReason
		{handlePrintReceipt}
		{isLocked}
		{ordStatus}
		{order}
		bind:showCancelModal
		{updateOrderStatus}
		{updatingStatus}
		onRequestStatusChange={requestStatusChange}
		onArchiveChanged={() => loadOrderDetail({ silent: true })}
	/>

	{#if loading}
		<div class="py-24 text-center text-slate-400">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto text-[#5B4DFF] mb-3" />
			<p class="text-sm">{t('ord_detail_loading')}</p>
		</div>
	{:else if order}
		<CancelledBanner {order} />

		<!-- Main 2-Column Layout -->
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- LEFT COLUMN (65%): Customer Info, Items, Billing, Security PINs, Timeline -->
			<div class="lg:col-span-2 space-y-6">
				<CustomerInfoCard {copyToClipboard} {order} onFieldEdit={requestFieldEdit} />

				<OrderItemsCard
					{order}
					{canEditItems}
					{updatingItemId}
					onUpdateQty={handleUpdateItemQty}
					onRemoveItem={handleRemoveItem}
				/>

				<BillingCard {isPaid} {isRefunded} {isLocked} {order} {togglePaymentStatus} {updatingPayment} onFieldEdit={requestFieldEdit} />

				<SecurityPinsCard {order} />

				<StatusTimelineCard {order} />
			</div>

			<!-- RIGHT COLUMN (35%): Fraud Risk, Call Desk, In-House Rider, Steadfast 3PL -->
			<div class="space-y-6">
				<DeliveryTimeOversightCard {order} onRefresh={() => loadOrderDetail({ silent: true })} />

				<FraudRiskCard {order} />

				<CallVerificationCard bind:callStatus {saveCallVerification} {savingNotes} bind:staffNotes />

				<RiderAssignmentCard
					{assignKaziRider}
					{assigningRider}
					{copyToClipboard}
					{fleetDrivers}
					{isLocked}
					{order}
					bind:selectedRiderId
					onRequestAssignRider={requestRiderAssign}
				/>

				<SteadfastCard {bookSteadfast} {bookingCourier} {copyToClipboard} bind:courierCOD bind:courierProvider bind:courierZone {isLocked} {order} />
			</div>
		</div>
	{:else}
		<div class="py-16 text-center bg-white rounded-2xl border border-slate-200/80 shadow-xs p-8 max-w-md mx-auto space-y-4 my-8">
			<div class="w-14 h-14 rounded-2xl bg-rose-50 text-rose-500 border border-rose-200 flex items-center justify-center mx-auto shadow-xs">
				<AlertCircle class="w-7 h-7" />
			</div>
			<div>
				<h2 class="text-base font-bold text-slate-900">
					{t('order_not_found_62')}
				</h2>
				<p class="text-xs text-slate-500 mt-1">
					{t('the_requested_order_id_does_not_exist_or_has_been')}
				</p>
				<p class="text-[11px] font-mono text-slate-400 mt-2 bg-slate-50 py-1 px-2.5 rounded-lg inline-block">
					ID: {orderId}
				</p>
			</div>
			<div class="pt-2 flex items-center justify-center gap-3">
				<button
					type="button"
					onclick={() => loadOrderDetail()}
					class="px-4 py-2 rounded-xl border border-slate-200 text-xs font-semibold text-slate-700 hover:bg-slate-50 flex items-center gap-1.5 cursor-pointer"
				>
					<RefreshCw class="w-3.5 h-3.5" />
					<span>{t('pm_retry')}</span>
				</button>
				<a
					href="/admin/orders"
					class="px-4 py-2 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-semibold flex items-center gap-1.5 shadow-sm shadow-[#5B4DFF]/25 cursor-pointer"
				>
					<ArrowLeft class="w-3.5 h-3.5" />
					<span>{t('admin_tab_all')}</span>
				</a>
			</div>
		</div>
	{/if}
</div>

<CancelOrderModal bind:cancelReason bind:showCancelModal {updateOrderStatus} {updatingStatus} />

<ConfirmStatusModal
	bind:show={showStatusModal}
	{targetStatus}
	{order}
	{updatingStatus}
	onConfirm={confirmStatusChange}
	onCancel={() => (showStatusModal = false)}
/>

<ConfirmRiderModal
	bind:show={showRiderModal}
	rider={selectedRiderObj}
	{order}
	{assigningRider}
	onConfirm={confirmRiderAssign}
	onCancel={() => (showRiderModal = false)}
/>

<ConfirmPaymentModal
	bind:show={showPaymentModal}
	targetStatus={pendingPaymentStatus}
	{order}
	{updatingPayment}
	onConfirm={confirmPaymentStatus}
	onCancel={() => (showPaymentModal = false)}
/>

<ConfirmFieldEditModal
	bind:show={showFieldEditModal}
	label={pendingFieldEdit?.label || ''}
	oldValue={pendingFieldEdit?.oldValue || ''}
	newValue={pendingFieldEdit?.newValue || ''}
	saving={savingFieldEdit}
	onConfirm={confirmFieldEdit}
	onCancel={() => { showFieldEditModal = false; pendingFieldEdit = null; }}
/>
