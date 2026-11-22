<script lang="ts">
  import { createEventDispatcher } from "svelte";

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
    <h3>📋 {merchantName} মেনু</h3>
  </div>

  <div class="menu-items">
    {#each items as item}
      <button
        class="menu-item"
        class:selected={selectedItems.has(item.id)}
        on:click={() => toggleItem(item)}
      >
        <div class="item-main">
          <span class="item-name">{item.name_bn || item.name}</span>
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
      🛒 {totalSelected}টি আইটেম কার্টে যোগ করো
    </button>
  {/if}
</div>

<style>
  .menu-container {
    max-width: 360px;
    margin: 8px 0;
  }
  .menu-header h3 {
    margin: 0 0 8px;
    font-size: 15px;
  }
  .menu-items {
    display: flex;
    flex-direction: column;
    gap: 4px;
    max-height: 300px;
    overflow-y: auto;
  }
  .menu-item {
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 10px 12px;
    background: var(--card-bg, #f8f9fa);
    border: 1px solid var(--border, #e2e8f0);
    border-radius: 8px;
    cursor: pointer;
    text-align: left;
    font-family: inherit;
    transition: all 0.15s;
  }
  .menu-item.selected {
    border-color: #3b82f6;
    background: #eff6ff;
  }
  .item-main {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .item-name {
    font-size: 14px;
  }
  .item-price {
    font-weight: 600;
    font-size: 14px;
    color: #059669;
  }
  .qty-control {
    display: flex;
    align-items: center;
    gap: 12px;
    justify-content: center;
  }
  .qty-btn {
    width: 28px;
    height: 28px;
    border: 1px solid #cbd5e1;
    border-radius: 6px;
    background: white;
    cursor: pointer;
    font-size: 16px;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .qty {
    font-weight: 600;
    min-width: 20px;
    text-align: center;
  }
  .add-btn {
    width: 100%;
    margin-top: 8px;
    padding: 10px;
    border: none;
    border-radius: 8px;
    background: #3b82f6;
    color: white;
    font-weight: 600;
    font-size: 14px;
    cursor: pointer;
  }
  .add-btn:hover {
    background: #2563eb;
  }
</style>
