<script lang="ts">
	import RequestEditor from '$lib/components/RequestEditor.svelte';
	import ResponseViewer from '$lib/components/ResponseViewer.svelte';
	import HistoryPanel from '$lib/components/HistoryPanel.svelte';
	import { Sun, Moon } from 'lucide-svelte';

	let isDark = $state(false);

	$effect(() => {
		if (typeof window !== 'undefined') {
			isDark = document.documentElement.classList.contains('dark');
		}
	});

	function toggleTheme() {
		isDark = !isDark;
		document.documentElement.classList.toggle('dark', isDark);
	}
</script>

<svelte:head>
	<title>HTTP Playground</title>
</svelte:head>

<div class="min-h-screen bg-muted/30 p-4 md:p-6">
	<header class="mb-6 flex justify-between items-center">
		<div>
			<h1 class="text-2xl font-bold tracking-tight">HTTP Playground</h1>
			<p class="text-muted-foreground text-sm">Test your APIs without CORS issues.</p>
		</div>
		<button
			type="button"
			onclick={toggleTheme}
			aria-label={isDark ? 'Switch to light mode' : 'Switch to dark mode'}
			class="inline-flex items-center justify-center rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring border border-input bg-background hover:bg-accent hover:text-accent-foreground h-9 w-9"
		>
			{#if isDark}
				<Sun class="h-4 w-4" />
			{:else}
				<Moon class="h-4 w-4" />
			{/if}
		</button>
	</header>

	<div class="grid grid-cols-1 lg:grid-cols-12 gap-4 lg:gap-6" style="height: calc(100vh - 140px);">
		<div class="lg:col-span-5 bg-card border rounded-lg p-4 overflow-auto">
			<RequestEditor />
		</div>

		<div class="lg:col-span-5 bg-card border rounded-lg p-4 overflow-auto">
			<ResponseViewer />
		</div>

		<div class="lg:col-span-2 bg-card border rounded-lg p-4 overflow-auto">
			<HistoryPanel />
		</div>
	</div>
</div>
