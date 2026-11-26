<script lang="ts">
	import { MapPin, Star } from 'lucide-svelte';
  import { createEventDispatcher } from 'svelte';

  interface Restaurant {
    id: string;
    name: string;
    rating: number;
    distance_km: number;
    cuisine_tags: string[];
    address: string;
  }

  let { restaurants = [] }: { restaurants?: Restaurant[] } = $props();

  const dispatch = createEventDispatcher();

  function selectRestaurant(r: Restaurant) {
    dispatch('select', r);
  }
</script>

{#if restaurants.length > 0}
  <div class="restaurant-list">
    {#each restaurants as r, i}
      <button class="restaurant-card" on:click={() => selectRestaurant(r)}>
        <div class="card-header">
          <span class="rank">#{i + 1}</span>
          <span class="name">{r.name}</span>
        </div>
        <div class="card-meta">
          {#if r.rating}
            <span class="rating"><Star class="h-3.5 w-3.5 fill-current" strokeWidth={0} aria-hidden="true" /> {r.rating.toFixed(1)}</span>
          {/if}
          {#if r.distance_km}
            <span class="distance"><MapPin class="h-3.5 w-3.5" strokeWidth={2} aria-hidden="true" /> {r.distance_km.toFixed(1)} km</span>
          {/if}
        </div>
        {#if r.cuisine_tags && r.cuisine_tags.length > 0}
          <div class="tags">
            {#each r.cuisine_tags.slice(0, 3) as tag}
              <span class="tag">{tag}</span>
            {/each}
          </div>
        {/if}
      </button>
    {/each}
  </div>
{/if}

<style>
  .restaurant-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin: 8px 0;
    max-width: 360px;
  }
  .restaurant-card {
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 12px;
    background: var(--card-bg, #f8f9fa);
    border: 1px solid var(--border, #e2e8f0);
    border-radius: 10px;
    cursor: pointer;
    text-align: left;
    font-family: inherit;
    transition: border-color 0.15s;
  }
  .restaurant-card:hover {
    border-color: #3b82f6;
  }
  .card-header {
    display: flex;
    gap: 8px;
    align-items: center;
  }
  .rank {
    font-size: 12px;
    font-weight: 700;
    color: #3b82f6;
    background: #eff6ff;
    padding: 2px 6px;
    border-radius: 4px;
  }
  .name {
    font-weight: 600;
    font-size: 14px;
  }
  .card-meta {
    display: flex;
    gap: 12px;
    font-size: 13px;
    color: var(--muted, #64748b);
  }
  .tags {
    display: flex;
    gap: 4px;
    flex-wrap: wrap;
  }
  .tag {
    font-size: 11px;
    background: #e2e8f0;
    padding: 2px 6px;
    border-radius: 4px;
    color: #475569;
  }
</style>
