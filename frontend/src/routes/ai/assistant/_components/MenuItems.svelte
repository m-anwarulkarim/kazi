<script lang="ts">
	import { ClipboardList, ShoppingCart } from 'lucide-svelte';
  import { createEventDispatcher } from "svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";

  interface MenuItem {
    id: string;
    name: string;
    name_bn?: string;
    price: number;
    category?: string;
    prep_time_min?: number;
  }

  let {
    items = [],
    merchantName = "",
  }: {
    items?: MenuItem[];
    merchantName?: string;
  } = $props();

  const dispatch = createEventDispatcher();

  let selectedItems: Map<string, number> = new Map();

  function toggleItem(item: MenuItem) {
    if (selectedItems.has(item.id)) {
      selectedItems.delete(item.id);
    } else {
      selectedItems.set(item.id, 1);
    }
    selectedItems = new Map(selectedItems);
  }

  function updateQty(id: string, delta: number) {
    const current = selectedItems.get(id) || 0;
    const next = current + delta;
    if (next <= 0) {
      selectedItems.delete(id);
    } else {
      selectedItems.set(id, next);
    }
    selectedItems = new Map(selectedItems);
  }

  function addToCart() {
    const selected = items
      .filter((i) => selectedItems.has(i.id))
      .map((i) => ({
        product_id: i.id,
        product_name: i.name,
        quantity: selectedItems.get(i.id) || 1,
        unit_price: i.price,
      }));
    dispatch("addToCart", selected);
  }

  function formatPrice(amount: number): string {
    return `৳${amount.toFixed(0)}`;
  }

  let totalSelected = $derived(
    Array.from(selectedItems.values()).reduce((s, q) => s + q, 0),
  );
</script>

<div class="menu-container">
  <div class="menu-header">
    <h3><ClipboardList class="h-4 w-4" strokeWidth={2} aria-hidden="true" /> {merchantName} {i18n.isBangla ? 'মেনু' : 'Menu'}</h3>
  </div>

  <div class="menu-items">
    {#each items as item}
      <button
        class="menu-item"
        class:selected={selectedItems.has(item.id)}
        on:click={() => toggleItem(item)}
      >
        <div class="item-main">
          <span class="item-name">{i18n.isBangla && item.name_bn ? item.name_bn : item.name}</span>
          <span class="item-price">{formatPrice(item.price)}</span>
        </div>
        {#if selectedItems.has(item.id)}
          <div class="qty-control" on:click|stopPropagation>
            <button class="qty-btn" on:click={() => updateQty(item.id, -1)}
              >−</button
            >
            <span class="qty">{selectedItems.get(item.id)}</span>
            <button class="qty-btn" on:click={() => updateQty(item.id, 1)}
              >+</button
            >
          </div>
        {/if}
      </button>
    {/each}
  </div>

  {#if totalSelected > 0}
    <button class="add-btn" on:click={addToCart}>
      <ShoppingCart class="h-4 w-4" strokeWidth={2} aria-hidden="true" /> {i18n.isBangla ? `${totalSelected}টি আইটেম কার্টে যোগ করো` : `Add ${totalSelected} item(s) to Cart`}
    </button>
  {/if}
</div>

<style>
  .menu-container {
    background: var(--card-bg, #f8f9fa);
    border: 1px solid var(--border, #e2e8f0);
    border-radius: 12px;
    padding: 16px;
    margin: 8px 0;
    max-width: 360px;
  }
  .menu-header h3 {
    margin: 0 0 10px;
    font-size: 15px;
    font-weight: 700;
  }
  .menu-items {
    display: flex;
    flex-direction: column;
    gap: 6px;
    max-height: 220px;
    overflow-y: auto;
  }
  .menu-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px 10px;
    border-radius: 8px;
    border: 1px solid var(--border, #e2e8f0);
    background: white;
    cursor: pointer;
    text-align: left;
    transition: all 0.15s;
    width: 100%;
  }
  .menu-item.selected {
    border-color: #00eb79;
    background: #f0fdf4;
  }
  .item-main {
    display: flex;
    justify-content: space-between;
    flex: 1;
    margin-right: 8px;
    font-size: 13px;
  }
  .item-name {
    font-weight: 500;
  }
  .item-price {
    font-weight: 700;
    color: #059669;
  }
  .qty-control {
    display: flex;
    align-items: center;
    gap: 4px;
    background: white;
    border-radius: 6px;
    padding: 2px 4px;
    border: 1px solid #cbd5e1;
  }
  .qty-btn {
    width: 20px;
    height: 20px;
    border: none;
    background: #f1f5f9;
    border-radius: 4px;
    cursor: pointer;
    font-size: 12px;
    line-height: 1;
  }
  .qty {
    font-size: 12px;
    font-weight: 700;
    min-width: 16px;
    text-align: center;
  }
  .add-btn {
    width: 100%;
    margin-top: 10px;
    padding: 9px;
    background: #00eb79;
    color: #04110d;
    border: none;
    border-radius: 8px;
    font-weight: 700;
    font-size: 13px;
    cursor: pointer;
  }
</style>
