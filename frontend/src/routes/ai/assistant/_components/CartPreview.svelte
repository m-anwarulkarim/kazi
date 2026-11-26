<script lang="ts">
	import { Check, MapPin, ShoppingCart, X } from 'lucide-svelte';
  import { createEventDispatcher } from "svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";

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
    dispatch("confirm", cart);
  }

  function reject() {
    dispatch("reject");
  }

  function formatPrice(amount: number): string {
    return `৳${amount.toFixed(0)}`;
  }
</script>

<div class="cart-preview">
  <div class="cart-header">
    <span class="cart-icon"><ShoppingCart class="h-4 w-4" strokeWidth={2} aria-hidden="true" /></span>
    <h3>{cart.merchant_name}</h3>
  </div>

  <div class="cart-items">
    {#each cart.items as item}
      <div class="cart-item">
        <div class="item-info">
          <span class="item-name">{item.product_name}</span>
          <span class="item-qty">×{item.quantity}</span>
        </div>
        <span class="item-price"
          >{formatPrice(item.unit_price * item.quantity)}</span
        >
      </div>
    {/each}
  </div>

  <div class="cart-summary">
    <div class="summary-row">
      <span>{i18n.isBangla ? "সাবটোটাল" : "Subtotal"}</span>
      <span>{formatPrice(cart.subtotal)}</span>
    </div>
    <div class="summary-row">
      <span>{i18n.isBangla ? "ডেলিভারি ফি" : "Delivery Fee"}</span>
      <span>{formatPrice(cart.delivery_fee)}</span>
    </div>
    <div class="summary-row total">
      <span>{i18n.isBangla ? "মোট" : "Total"}</span>
      <span>{formatPrice(cart.total)}</span>
    </div>
    {#if cart.address}
      <div class="delivery-address">
        <MapPin class="h-3.5 w-3.5 shrink-0" strokeWidth={2} aria-hidden="true" /> {cart.address}
      </div>
    {/if}
  </div>

  <div class="cart-actions">
    <button class="btn-confirm" on:click={confirm}>
      <Check class="h-4 w-4" strokeWidth={2.4} aria-hidden="true" /> {i18n.isBangla ? "কনফার্ম অর্ডার" : "Confirm Order"}
    </button>
    <button class="btn-reject" on:click={reject}>
      <X class="h-4 w-4" strokeWidth={2.4} aria-hidden="true" /> {i18n.isBangla ? "বাতিল" : "Cancel"}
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
  }
  .cart-header h3 {
    margin: 0;
    font-size: 15px;
    font-weight: 700;
  }
  .cart-items {
    border-top: 1px dashed var(--border, #e2e8f0);
    border-bottom: 1px dashed var(--border, #e2e8f0);
    padding: 8px 0;
    margin-bottom: 10px;
  }
  .cart-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 4px 0;
    font-size: 13px;
  }
  .item-info {
    display: flex;
    gap: 8px;
  }
  .item-qty {
    color: #64748b;
  }
  .item-price {
    font-weight: 600;
  }
  .cart-summary {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 13px;
    margin-bottom: 12px;
  }
  .summary-row {
    display: flex;
    justify-content: space-between;
  }
  .summary-row.total {
    font-weight: 700;
    font-size: 14px;
    border-top: 1px solid var(--border, #e2e8f0);
    padding-top: 6px;
    margin-top: 4px;
  }
  .delivery-address {
    font-size: 11px;
    color: #64748b;
    margin-top: 4px;
    word-break: break-word;
  }
  .cart-actions {
    display: flex;
    gap: 8px;
  }
  .btn-confirm {
    flex: 1;
    background: #00eb79;
    color: #04110d;
    border: none;
    padding: 8px 12px;
    border-radius: 8px;
    font-weight: 700;
    font-size: 12px;
    cursor: pointer;
  }
  .btn-reject {
    background: #f1f5f9;
    color: #475569;
    border: none;
    padding: 8px 12px;
    border-radius: 8px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
  }
</style>
