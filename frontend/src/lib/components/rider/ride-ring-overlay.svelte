<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { Car, MapPin, Flag, Check, X } from 'lucide-svelte';

	const browser = typeof window !== 'undefined';

	let visible = $state(false);
	let rideData = $state<any>(null);
	let countdown = $state(60);
	let showDeclineModal = $state(false);
	let declineReason = $state('');
	let submitting = $state(false);

	let countdownInterval: ReturnType<typeof setInterval> | null = null;
	let audioEl: HTMLAudioElement | null = null;

	const DECLINE_REASONS = [
		{ value: 'busy', label: 'Busy' },
		{ value: 'vehicle_issue', label: 'Vehicle issue' },
		{ value: 'too_far', label: 'Too far' },
		{ value: 'personal', label: 'Personal reason' }
	];

	function handleWsMessage(e: CustomEvent) {
		try {
			const data = typeof e.detail === 'string' ? JSON.parse(e.detail) : e.detail;
			const payload = data?.data ?? data;
			if (payload?.type === 'ride_ring') {
				rideData = payload;
				countdown = parseInt(payload.timeout_sec ?? '60', 10);
				visible = true;
				startCountdown();
				playRingSound();
			}
			if (payload?.type === 'ride_offer_expired' && visible) {
				dismiss();
			}
		} catch {}
	}

	function startCountdown() {
		stopCountdown();
		countdownInterval = setInterval(() => {
			countdown--;
			if (countdown <= 0) {
				dismiss();
			}
		}, 1000);
	}

	function stopCountdown() {
		if (countdownInterval) {
			clearInterval(countdownInterval);
			countdownInterval = null;
		}
	}

	function playRingSound() {
		if (!browser) return;
		try {
			if (!audioEl) {
				audioEl = new Audio('/sounds/ride-ring.mp3');
				audioEl.loop = true;
			}
			audioEl.currentTime = 0;
			audioEl.play().catch(() => {});
		} catch {}
	}

	function stopRingSound() {
		if (audioEl) {
			audioEl.pause();
			audioEl.currentTime = 0;
		}
	}

	function dismiss() {
		visible = false;
		stopCountdown();
		stopRingSound();
		rideData = null;
		showDeclineModal = false;
	}

	async function acceptOffer() {
		if (!rideData?.ride_id || submitting) return;
		submitting = true;
		try {
			await api.post(`/logistics/drivers/rides/${rideData.ride_id}/offer/accept`);
			dismiss();
		} catch (err: any) {
			console.error('Accept failed:', err);
		} finally {
			submitting = false;
		}
	}

	function openDeclineModal() {
		showDeclineModal = true;
		declineReason = '';
	}

	async function submitDecline() {
		if (!rideData?.ride_id || !declineReason || submitting) return;
		submitting = true;
		try {
			await api.post(`/logistics/drivers/rides/${rideData.ride_id}/offer/decline`, {
				reason: declineReason
			});
			dismiss();
		} catch (err: any) {
			console.error('Decline failed:', err);
		} finally {
			submitting = false;
		}
	}

	onMount(() => {
		if (browser) {
			window.addEventListener('kazi:ws:message', handleWsMessage as EventListener);
		}
	});

	onDestroy(() => {
		if (browser) {
			window.removeEventListener('kazi:ws:message', handleWsMessage as EventListener);
		}
		stopCountdown();
		stopRingSound();
	});
</script>

{#if visible && rideData}
	<!-- Fullscreen overlay -->
	<div class="ride-ring-overlay">
		<div class="ring-card">
			<!-- Countdown circle -->
			<div class="countdown-wrapper">
				<svg viewBox="0 0 100 100" class="countdown-svg">
					<circle cx="50" cy="50" r="45" fill="none" stroke="rgba(255,255,255,0.15)" stroke-width="6" />
					<circle
						cx="50" cy="50" r="45"
						fill="none"
						stroke={countdown > 15 ? '#4ade80' : '#ef4444'}
						stroke-width="6"
						stroke-linecap="round"
						stroke-dasharray={2 * Math.PI * 45}
						stroke-dashoffset={2 * Math.PI * 45 * (1 - countdown / (parseInt(rideData.timeout_sec ?? '60', 10) || 60))}
						transform="rotate(-90 50 50)"
						style="transition: stroke-dashoffset 1s linear, stroke 0.3s"
					/>
				</svg>
				<span class="countdown-text">{countdown}s</span>
			</div>

			<h2 class="ring-title inline-flex items-center justify-center gap-2">
				<Car class="w-5 h-5" />
				<span>New Ride!</span>
			</h2>

			<div class="ride-info">
				<div class="info-row">
					<span class="label inline-flex items-center gap-1"><MapPin class="w-3.5 h-3.5" /> Pickup</span>
					<span class="value">{rideData.pickup_address || 'Pickup'}</span>
				</div>
				<div class="info-row">
					<span class="label inline-flex items-center gap-1"><Flag class="w-3.5 h-3.5" /> Dropoff</span>
					<span class="value">{rideData.dropoff_address || 'Destination'}</span>
				</div>
				<div class="info-stats">
					<div class="stat">
						<span class="stat-value">{country.currencySymbol}{Math.round((parseInt(rideData.total_fare ?? '0') || 0) / 100)}</span>
						<span class="stat-label">Fare</span>
					</div>
					<div class="stat">
						<span class="stat-value">{rideData.distance_km ?? '?'} km</span>
						<span class="stat-label">Distance</span>
					</div>
					<div class="stat">
						<span class="stat-value">{rideData.vehicle_type || '—'}</span>
						<span class="stat-label">Vehicle Type</span>
					</div>
				</div>
			</div>

			<div class="actions">
				<button class="btn-accept inline-flex items-center justify-center gap-1.5" onclick={acceptOffer} disabled={submitting}>
					{#if submitting}
						<span>...</span>
					{:else}
						<Check class="w-4 h-4" />
						<span>Accept</span>
					{/if}
				</button>
				<button class="btn-decline inline-flex items-center justify-center gap-1.5" onclick={openDeclineModal} disabled={submitting}>
					<X class="w-4 h-4" />
					<span>Decline</span>
				</button>
			</div>
		</div>

		<!-- Decline reason modal -->
		{#if showDeclineModal}
			<div class="decline-modal">
				<div class="decline-card">
					<h3>Why are you declining?</h3>
					<div class="reason-options">
						{#each DECLINE_REASONS as reason}
							<button
								class="reason-btn"
								class:selected={declineReason === reason.value}
								onclick={() => (declineReason = reason.value)}
							>
								{reason.label}
							</button>
						{/each}
					</div>
					<div class="decline-actions">
						<button class="btn-cancel" onclick={() => (showDeclineModal = false)}>Cancel</button>
						<button
							class="btn-submit"
							onclick={submitDecline}
							disabled={!declineReason || submitting}
						>
							{submitting ? '...' : 'Submit'}
						</button>
					</div>
				</div>
			</div>
		{/if}
	</div>
{/if}

<style>
	.ride-ring-overlay {
		position: fixed;
		inset: 0;
		z-index: 9999;
		background: rgba(0, 0, 0, 0.92);
		display: flex;
		align-items: center;
		justify-content: center;
		animation: fadeIn 0.3s ease;
	}

	@keyframes fadeIn {
		from { opacity: 0; }
		to { opacity: 1; }
	}

	@keyframes pulse {
		0%, 100% { transform: scale(1); }
		50% { transform: scale(1.05); }
	}

	.ring-card {
		background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
		border-radius: 24px;
		padding: 2rem;
		max-width: 420px;
		width: 90vw;
		text-align: center;
		color: #fff;
		box-shadow: 0 20px 60px rgba(0,0,0,0.5);
		animation: pulse 2s ease-in-out infinite;
	}

	.countdown-wrapper {
		position: relative;
		width: 100px;
		height: 100px;
		margin: 0 auto 1rem;
	}

	.countdown-svg {
		width: 100%;
		height: 100%;
	}

	.countdown-text {
		position: absolute;
		inset: 0;
		display: flex;
		align-items: center;
		justify-content: center;
		font-size: 1.5rem;
		font-weight: 700;
		color: #fff;
	}

	.ring-title {
		font-size: 1.5rem;
		margin: 0 0 1rem;
	}

	.ride-info {
		background: rgba(255,255,255,0.08);
		border-radius: 16px;
		padding: 1rem;
		margin-bottom: 1.5rem;
		text-align: left;
	}

	.info-row {
		display: flex;
		gap: 0.5rem;
		margin-bottom: 0.5rem;
		align-items: flex-start;
	}

	.label {
		font-size: 0.85rem;
		color: rgba(255,255,255,0.6);
		white-space: nowrap;
	}

	.value {
		font-size: 0.9rem;
		color: #fff;
		word-break: break-word;
	}

	.info-stats {
		display: flex;
		justify-content: space-around;
		margin-top: 0.75rem;
		padding-top: 0.75rem;
		border-top: 1px solid rgba(255,255,255,0.1);
	}

	.stat {
		display: flex;
		flex-direction: column;
		align-items: center;
	}

	.stat-value {
		font-size: 1.1rem;
		font-weight: 700;
		color: #4ade80;
	}

	.stat-label {
		font-size: 0.75rem;
		color: rgba(255,255,255,0.5);
		margin-top: 2px;
	}

	.actions {
		display: flex;
		gap: 1rem;
	}

	.btn-accept {
		flex: 1;
		padding: 1rem;
		border: none;
		border-radius: 14px;
		background: linear-gradient(135deg, #22c55e, #16a34a);
		color: #fff;
		font-size: 1.1rem;
		font-weight: 700;
		cursor: pointer;
		transition: transform 0.15s;
	}

	.btn-accept:active { transform: scale(0.97); }
	.btn-accept:disabled { opacity: 0.6; }

	.btn-decline {
		flex: 1;
		padding: 1rem;
		border: none;
		border-radius: 14px;
		background: rgba(239, 68, 68, 0.2);
		border: 2px solid #ef4444;
		color: #ef4444;
		font-size: 1.1rem;
		font-weight: 700;
		cursor: pointer;
		transition: transform 0.15s;
	}

	.btn-decline:active { transform: scale(0.97); }
	.btn-decline:disabled { opacity: 0.6; }

	.decline-modal {
		position: fixed;
		inset: 0;
		z-index: 10000;
		background: rgba(0,0,0,0.6);
		display: flex;
		align-items: center;
		justify-content: center;
	}

	.decline-card {
		background: #1e293b;
		border-radius: 20px;
		padding: 1.5rem;
		max-width: 380px;
		width: 85vw;
		color: #fff;
	}

	.decline-card h3 {
		margin: 0 0 1rem;
		font-size: 1.1rem;
	}

	.reason-options {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		margin-bottom: 1rem;
	}

	.reason-btn {
		padding: 0.75rem 1rem;
		border-radius: 12px;
		border: 2px solid rgba(255,255,255,0.15);
		background: transparent;
		color: #fff;
		font-size: 0.95rem;
		cursor: pointer;
		text-align: left;
		transition: border-color 0.2s, background 0.2s;
	}

	.reason-btn.selected {
		border-color: #3b82f6;
		background: rgba(59, 130, 246, 0.15);
	}

	.decline-actions {
		display: flex;
		gap: 0.75rem;
	}

	.btn-cancel {
		flex: 1;
		padding: 0.75rem;
		border-radius: 12px;
		border: 1px solid rgba(255,255,255,0.2);
		background: transparent;
		color: #fff;
		cursor: pointer;
	}

	.btn-submit {
		flex: 1;
		padding: 0.75rem;
		border-radius: 12px;
		border: none;
		background: #ef4444;
		color: #fff;
		font-weight: 600;
		cursor: pointer;
	}

	.btn-submit:disabled { opacity: 0.5; }
</style>
