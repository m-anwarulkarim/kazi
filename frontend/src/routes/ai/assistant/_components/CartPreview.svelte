<script lang="ts">
  import { createEventDispatcher } from 'svelte';

  interface CartItem {
    product_id: string;
    product_name: string;
    quantity: number;
    unit_price: number;
    merchant_id: string;
    merchant_name: string;
  }

  interface CartData {
    merchant_id: string;
    merchant_name: string;
    items: CartItem[];
    subtotal: number;
    delivery_fee: number;
    total: number;
    address: string;
  }

  let { cart }: { cart: CartData } = $props();

  const dispatch = createEventDispatcher();

  function confirm() {
    dispatch('confirm', cart);
  }

  function reject() {
    dispatch('reject');
  }

  function formatPrice(amount: number): string {
    return `৳${amount.toFixed(0)}`;
  }
</script>

<div class="cart-preview">
  <div class="cart-header">
    <span class="cart-icon">🛒</span>
    <h3>{cart.merchant_name}</h3>
  </div>

  <div class="cart-items">
    {#each cart.items as item}
      <div class="cart-item">
        <div class="item-info">
          <span class="item-name">{item.product_name}</span>
          <span class="item-qty">×{item.quantity}</span>
        </div>
        <span class="item-price">{formatPrice(item.unit_price * item.quantity)}</span>
      </div>
    {/each}
  </div>

  <div class="cart-summary">
    <div class="summary-row">
      <span>সাবটোটাল</span>
      <span>{formatPrice(cart.subtotal)}</span>
    </div>
    <div class="summary-row">
      <span>ডেলিভারি ফি</span>
      <span>{formatPrice(cart.delivery_fee)}</span>
    </div>
    <div class="summary-row total">
      <span>মোট</span>
      <span>{formatPrice(cart.total)}</span>
    </div>
    {#if cart.address}
      <div class="delivery-address">
        📍 {cart.address}
      </div>
    {/if}
  </div>

  <div class="cart-actions">
    <button class="btn-confirm" on:click={confirm}>
      ✅ কনফার্ম অর্ডার
    </button>
    <button class="btn-reject" on:click={reject}>
      ❌ বাতিল
    </button>
  </div>
</div>

<style>
  .cart-preview {
    background: var(--card-bg, #f8f9fa);
    border: 1px solid var(--border, #e2e8f0);
    border-radius: 12px;
    padding: 16px;
    margin: 8px 0;
    max-width: 360px;
  }
  .cart-header {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
    padding-bottom: 8px;
    border-bottom: 1px solid var(--border, #e2e8f0);
  }
  .cart-header h3 {
    margin: 0;
    font-size: 15px;
    font-weight: 600;
  }
  .cart-icon {
    font-size: 20px;
  }
  .cart-items {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin-bottom: 12px;
  }
  .cart-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 14px;
  }
  .item-info {
    display: flex;
    gap: 6px;
  }
  .item-qty {
    color: var(--muted, #64748b);
    font-size: 13px;
  }
  .item-price {
    font-weight: 500;
    white-space: nowrap;
  }
  .cart-summary {
    border-top: 1px solid var(--border, #e2e8f0);
    padding-top: 8px;
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 14px;
  }
  .summary-row {
    display: flex;
    justify-content: space-between;
  }
  .summary-row.total {
    font-weight: 700;
    font-size: 16px;
    margin-top: 4px;
    padding-top: 6px;
    border-top: 1px dashed var(--border, #e2e8f0);
  }
  .delivery-address {
    font-size: 12px;
    color: var(--muted, #64748b);
    margin-top: 6px;
  }
  .cart-actions {
    display: flex;
    gap: 8px;
    margin-top: 12px;
  }
  .btn-confirm {
    flex: 1;
    padding: 10px;
    border: none;
    border-radius: 8px;
    background: #22c55e;
    color: white;
    font-weight: 600;
    font-size: 14px;
    cursor: pointer;
  }
  .btn-confirm:hover {
    background: #16a34a;
  }
  .btn-reject {
    padding: 10px 16px;
    border: 1px solid var(--border, #e2e8f0);
    border-radius: 8px;
    background: transparent;
    color: var(--fg, #334155);
    font-size: 14px;
    cursor: pointer;
  }
  .btn-reject:hover {
    background: #fee2e2;
    border-color: #fca5a5;
  }
</style>
