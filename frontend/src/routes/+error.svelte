<script lang="ts">
	import { page } from '$app/state';
	import { AlertCircle, RotateCcw, Home, ArrowLeft } from 'lucide-svelte';
</script>

<svelte:head>
	<title>{page.status} - সমস্যা দেখা দিয়েছে | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 flex items-center justify-center p-6 text-slate-800">
	<div class="max-w-md w-full bg-white rounded-3xl shadow-xl border border-slate-200/80 p-8 text-center">
		<!-- Icon Badge -->
		<div class="w-16 h-16 rounded-2xl bg-rose-50 text-rose-500 border border-rose-200/60 flex items-center justify-center mx-auto mb-5 shadow-xs">
			<AlertCircle class="w-8 h-8 stroke-[2.2]" />
		</div>

		<!-- Status & Message -->
		<div class="inline-block px-3 py-1 rounded-full bg-slate-100 text-slate-600 font-mono text-xs font-bold mb-3">
			HTTP Error {page.status}
		</div>

		<h1 class="text-xl font-extrabold text-slate-900 tracking-tight mb-2">
			{#if page.status === 404}
				পৃষ্ঠাটি খুঁজে পাওয়া যায়নি
			{:else}
				সার্ভারে সাময়িক সমস্যা হয়েছে
			{/if}
		</h1>

		<p class="text-xs text-slate-500 leading-relaxed mb-6">
			{page.error?.message || 'একটি অপ্রত্যাশিত ত্রুটি ঘটেছে। দয়া করে পেজটি রিফ্রেশ করুন অথবা ড্যাশবোর্ডে ফিরে যান।'}
		</p>

		<!-- Action Buttons -->
		<div class="flex flex-col sm:flex-row items-center justify-center gap-3">
			<button
				type="button"
				onclick={() => window.location.reload()}
				class="w-full sm:w-auto px-5 py-2.5 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold transition-all shadow-md shadow-[#5B4DFF]/25 flex items-center justify-center gap-2 cursor-pointer active:scale-95"
			>
				<RotateCcw class="w-3.5 h-3.5" />
				<span>রিলোড করুন</span>
			</button>

			<a
				href="/admin"
				class="w-full sm:w-auto px-5 py-2.5 rounded-xl border border-slate-200/80 bg-white hover:bg-slate-50 text-slate-700 text-xs font-bold transition-all flex items-center justify-center gap-2 cursor-pointer active:scale-95 shadow-2xs"
			>
				<Home class="w-3.5 h-3.5" />
				<span>এডমিন ড্যাশবোর্ড</span>
			</a>
		</div>
	</div>
</div>
