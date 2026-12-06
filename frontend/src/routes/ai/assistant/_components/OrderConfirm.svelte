<script lang="ts">
	import { Check, Clock, MapPin, Store, Wallet } from 'lucide-svelte';
  import { i18n } from '$lib/i18n/index.svelte.js';

  let {
    orderNumber = '',
    total = 0,
    merchantName = '',
    estimatedTime = 30
  }: {
    orderNumber?: string;
    total?: number;
    merchantName?: string;
    estimatedTime?: number;
  } = $props();

  function formatPrice(amount: number): string {
    return `৳${amount.toFixed(0)}`;
  }
</script>

<div class="order-confirm">
  <div class="confirm-icon"><Check class="h-8 w-8" strokeWidth={2.4} aria-hidden="true" /></div>
  <h3>{i18n.isBangla ? 'অর্ডার সফল!' : 'Order Placed Successfully!'}</h3>
  <p class="order-number">{i18n.isBangla ? 'অর্ডার নম্বর:' : 'Order Number:'} <strong>{orderNumber}</strong></p>
  <div class="order-details">
    <div class="detail-row">
      <Store class="h-4 w-4" strokeWidth={2} aria-hidden="true" />
      <span>{merchantName}</span>
    </div>
    <div class="detail-row">
      <Wallet class="h-4 w-4" strokeWidth={2} aria-hidden="true" />
      <span>{i18n.isBangla ? 'মোট:' : 'Total:'} {formatPrice(total)}</span>
    </div>
    <div class="detail-row">
      <Clock class="h-4 w-4" strokeWidth={2} aria-hidden="true" />
      <span>{i18n.isBangla ? `আনুমানিক সময়: ${estimatedTime} মিনিট` : `Estimated Time: ${estimatedTime} mins`}</span>
    </div>
  </div>
  <a href="/orders" class="track-btn"><MapPin class="h-4 w-4" strokeWidth={2} aria-hidden="true" /> {i18n.isBangla ? 'অর্ডার ট্র্যাক করুন' : 'Track Order'}</a>
</div>

<style>
  .order-confirm {
    background: linear-gradient(135deg, #f0fdf4, #dcfce7);
    border: 1px solid #86efac;
    border-radius: 12px;
    padding: 20px;
    text-align: center;
    max-width: 340px;
    margin: 8px 0;
  }
  .confirm-icon {
    font-size: 36px;
    margin-bottom: 8px;
  }
  h3 {
    margin: 0 0 8px;
    color: #15803d;
    font-size: 18px;
  }
  .order-number {
    font-size: 13px;
    color: #4b5563;
    margin: 0 0 12px;
  }
  .order-details {
    display: flex;
    flex-direction: column;
    gap: 6px;
    text-align: left;
    font-size: 14px;
  }
  .detail-row {
    display: flex;
    gap: 8px;
    align-items: center;
  }
  .track-btn {
    display: inline-block;
    margin-top: 14px;
    padding: 10px 20px;
    background: #22c55e;
    color: white;
    text-decoration: none;
    border-radius: 8px;
    font-weight: 600;
    font-size: 14px;
  }
  .track-btn:hover {
    background: #16a34a;
  }
</style>
