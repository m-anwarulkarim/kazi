// Shared shape for the sticky category slider. Food-mode items are built at
// runtime from the real `/restaurants/cuisines` API response (see
// +page.svelte) instead of being hardcoded here.
export interface FoodCuisineItem {
  id: string;
  title: string;
  subtitle: string;
  imageUrl: string;
}
