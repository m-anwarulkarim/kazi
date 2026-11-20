<script lang="ts">
  import { Camera, Flame, Loader, Mic, MicOff, Search, X } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { RestaurantItem } from "./types";

  interface Props {
    detectedFoods: string[];
    handleClose: (...args: any[]) => any;
    handleSearchSubmit: (...args: any[]) => any;
    inputEl: HTMLInputElement | null;
    isApiSearching: boolean;
    isImageSearching: boolean;
    isListening: boolean;
    restaurants: RestaurantItem[];
    searchQuery: string;
    startVoice: (...args: any[]) => any;
    stopVoice: (...args: any[]) => any;
    triggerImageUpload: (...args: any[]) => any;
    voiceSupported: boolean;
  }

  let {
    detectedFoods = $bindable(),
    handleClose,
    handleSearchSubmit,
    inputEl = $bindable(),
    isApiSearching,
    isImageSearching,
    isListening,
    restaurants,
    searchQuery = $bindable(),
    startVoice,
    stopVoice,
    triggerImageUpload,
    voiceSupported,
  }: Props = $props();
</script>

		<!-- ── HEADER: Search input + Voice + Image + Close ── -->
		<div class="p-3 sm:p-3.5 bg-white dark:bg-slate-900 border-b border-slate-100 dark:border-slate-800 flex items-center gap-2 shrink-0">
			<!-- Search pill -->
			<div
				class="flex-1 relative flex items-center bg-slate-100/90 hover:bg-slate-100 dark:bg-slate-800/80 dark:hover:bg-slate-800 focus-within:bg-white dark:focus-within:bg-slate-800/90 focus-within:ring-2 focus-within:ring-[#00EB79]/30 rounded-2xl border border-slate-200/80 dark:border-slate-700 transition-all px-3 py-2"
			>
				<div
					class="w-6 h-6 rounded-lg bg-gradient-to-tr from-[#072B1F] to-[#0B3D2C] border border-[#00EB79]/20 text-white flex items-center justify-center shrink-0 shadow-2xs mr-2"
				>
					<Flame class="w-3.5 h-3.5" />
				</div>

				<input
					bind:this={inputEl}
					type="text"
					bind:value={searchQuery}
					onkeydown={(e) => {
						if (e.key === 'Enter') {
							e.preventDefault();
							handleSearchSubmit();
						}
					}}
					placeholder={i18n.isBangla ? 'খাবার, রেস্তোরাঁ বা গ্রোসারি খুঁজুন...' : 'Search food, restaurants, or groceries...'}
					class="w-full bg-transparent text-xs sm:text-sm text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none"
				/>

				{#if isApiSearching}
					<Loader class="w-3.5 h-3.5 text-slate-400 animate-spin shrink-0 ml-1" />
				{:else if searchQuery}
					<button
						type="button"
						onclick={() => {
							searchQuery = '';
							detectedFoods = [];
							inputEl?.focus();
						}}
						aria-label="Clear query"
						class="w-5 h-5 rounded-full bg-slate-200 dark:bg-slate-700 hover:bg-slate-300 dark:hover:bg-slate-600 text-slate-600 dark:text-slate-300 flex items-center justify-center text-xs shrink-0 transition-colors ml-1 cursor-pointer"
					>
						<X class="w-3 h-3" />
					</button>

					<button
						type="button"
						onclick={() => handleSearchSubmit()}
						aria-label="Search"
						title={i18n.isBangla ? 'খুঁজুন (Enter)' : 'Search (Enter)'}
						class="w-7 h-7 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#081C15] flex items-center justify-center text-xs shrink-0 transition-all ml-1 cursor-pointer shadow-xs"
					>
						<Search class="w-3.5 h-3.5" />
					</button>
				{/if}
			</div>

			<!-- Voice button -->
			{#if voiceSupported}
				<button
					type="button"
					onclick={isListening ? stopVoice : startVoice}
					title={isListening ? (i18n.isBangla ? 'থামান' : 'Stop') : (i18n.isBangla ? 'ভয়েসে বলুন (যেমন: কাচ্চি)' : 'Voice search (e.g. Biryani)')}
					aria-label="Voice search"
					class={[
						'w-9 h-9 rounded-2xl flex items-center justify-center transition-all shrink-0 cursor-pointer',
						isListening
							? 'bg-red-500 text-white animate-pulse shadow-lg shadow-red-200 dark:shadow-red-950'
							: 'bg-slate-100 dark:bg-slate-800 hover:bg-violet-100 dark:hover:bg-violet-900/40 text-slate-500 dark:text-slate-400 hover:text-[#00EB79] dark:hover:text-violet-300'
					].join(' ')}
				>
					{#if isListening}
						<MicOff class="w-4 h-4" />
					{:else}
						<Mic class="w-4 h-4" />
					{/if}
				</button>
			{/if}

			<!-- Image search button -->
			<button
				type="button"
				onclick={triggerImageUpload}
				disabled={isImageSearching}
				title={i18n.isBangla ? 'ছবি দিয়ে খাবার খুঁজুন' : 'Search food by photo'}
				aria-label="Image search"
				class={[
					'w-9 h-9 rounded-2xl flex items-center justify-center transition-all shrink-0 cursor-pointer',
					isImageSearching
						? 'bg-violet-100 dark:bg-violet-900/40 text-[#00EB79] dark:text-violet-300'
						: 'bg-slate-100 dark:bg-slate-800 hover:bg-violet-100 dark:hover:bg-violet-900/40 text-slate-500 dark:text-slate-400 hover:text-[#00EB79] dark:hover:text-violet-300'
				].join(' ')}
			>
				{#if isImageSearching}
					<Loader class="w-4 h-4 animate-spin text-[#00EB79] dark:text-violet-400" />
				{:else}
					<Camera class="w-4 h-4" />
				{/if}
			</button>

			<!-- Close button -->
			<button
				type="button"
				onclick={handleClose}
				aria-label="Close search"
				class="w-9 h-9 rounded-2xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-white flex items-center justify-center transition-colors shrink-0 cursor-pointer"
			>
				<X class="w-4 h-4" />
			</button>
		</div>

