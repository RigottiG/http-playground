<script lang="ts">
	import { playground } from '$lib/state/playground.svelte';
	import type { HistoryItem } from '$lib/state/playground.svelte';
	import { Trash2, X, Clock } from 'lucide-svelte';

	function formatDate(timestamp: number): string {
		const date = new Date(timestamp);
		return date.toLocaleDateString() + ' ' + date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
	}

	function getMethodColor(method: string): string {
		const colors: Record<string, string> = {
			GET: 'bg-green-500',
			POST: 'bg-blue-500',
			PUT: 'bg-orange-500',
			PATCH: 'bg-purple-500',
			DELETE: 'bg-red-500'
		};
		return colors[method] || 'bg-gray-500';
	}
</script>

<div class="flex flex-col h-full">
	<div class="flex items-center justify-between mb-3">
		<h2 class="text-lg font-semibold">History</h2>
		{#if playground.history.length > 0}
			<button
				type="button"
				onclick={() => playground.clearHistory()}
				aria-label="Clear all history"
				class="inline-flex items-center justify-center rounded-md text-xs font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring border border-input bg-background hover:bg-accent hover:text-accent-foreground h-7 px-2"
			>
				<Trash2 class="mr-1 h-3 w-3" />
				Clear
			</button>
		{/if}
	</div>

	{#if playground.history.length === 0}
		<div class="flex-1 flex flex-col items-center justify-center text-center p-4">
			<Clock class="h-8 w-8 text-muted-foreground/50 mb-2" />
			<p class="text-muted-foreground text-sm">No requests yet</p>
		</div>
	{:else}
		<div class="flex-1 space-y-2 overflow-y-auto">
			{#each playground.history as item (item.id)}
				<div class="relative group">
					<button
						type="button"
						onclick={() => playground.loadFromHistory(item)}
						aria-label="Load request: {item.method} {item.url}"
						class="w-full text-left p-3 rounded-md border bg-card hover:bg-accent transition-colors pr-8"
					>
						<div class="flex items-center justify-between mb-1">
							<span class="px-2 py-0.5 rounded text-xs font-semibold text-white uppercase {getMethodColor(item.method)}">
								{item.method}
							</span>
							<span class="text-xs text-muted-foreground">{formatDate(item.timestamp)}</span>
						</div>
						<span class="block text-xs text-muted-foreground truncate">{item.url}</span>
					</button>
					<button
						type="button"
						onclick={() => playground.removeHistoryItem(item.id)}
						aria-label="Remove from history"
						class="absolute top-1 right-1 p-1.5 rounded opacity-0 group-hover:opacity-100 hover:bg-destructive hover:text-destructive-foreground transition-all"
					>
						<X class="h-3 w-3" />
					</button>
				</div>
			{/each}
		</div>
	{/if}
</div>
