<script lang="ts">
	import { playground } from '$lib/state/playground.svelte';
	import { ChevronRight, Copy, Check, FileJson, AlertCircle } from 'lucide-svelte';

	let headersExpanded = $state(false);
	let copied = $state(false);

	function formatJson(str: string): string {
		try {
			return JSON.stringify(JSON.parse(str), null, 2);
		} catch {
			return str;
		}
	}

	function getStatusClass(status: number): string {
		if (status >= 200 && status < 300) return 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-300';
		if (status >= 300 && status < 400) return 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-300';
		return 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-300';
	}

	async function copyToClipboard(text: string) {
		await navigator.clipboard.writeText(text);
		copied = true;
		setTimeout(() => (copied = false), 2000);
	}

	function joinValues(values: unknown): string {
		return Array.isArray(values) ? values.join(', ') : String(values);
	}
</script>

<div class="flex flex-col h-full">
	<div class="mb-4">
		<h2 class="text-lg font-semibold mb-3">Response</h2>
	</div>

	{#if playground.response}
		{@const resp = playground.response}

		{#if !resp.ok && resp.error}
			<div class="bg-destructive/15 text-destructive px-4 py-3 rounded-md mb-4 flex items-center gap-2">
				<AlertCircle class="h-4 w-4" />
				{resp.error}
			</div>
		{/if}

		{#if resp.status > 0}
			<div class="flex items-center gap-4 mb-4 pb-4 border-b flex-wrap">
				<span class="px-3 py-1 rounded-md text-sm font-semibold {getStatusClass(resp.status)}">
					{resp.status} {resp.statusText}
				</span>
				<span class="text-sm text-muted-foreground">{resp.durationMs}ms</span>
				<span class="text-sm text-muted-foreground truncate max-w-[200px]">{resp.contentType || 'unknown'}</span>
			</div>

			<div class="mb-4">
				<button
					type="button"
					onclick={() => (headersExpanded = !headersExpanded)}
					aria-expanded={headersExpanded}
					class="flex items-center gap-2 text-sm font-medium w-full text-left py-2 hover:text-foreground/80 transition-colors"
				>
					<ChevronRight class="h-4 w-4 transition-transform {headersExpanded ? 'rotate-90' : ''}" />
					Response Headers ({Object.keys(resp.responseHeaders).length})
				</button>

				{#if headersExpanded}
					<div class="mt-2 border rounded-md overflow-hidden">
						<table class="w-full text-sm">
							<tbody>
								{#each Object.entries(resp.responseHeaders) as [key, values]}
									<tr class="border-b last:border-b-0">
										<td class="px-3 py-2 font-medium bg-muted/50 w-1/3">{key}</td>
										<td class="px-3 py-2 break-all">{joinValues(values)}</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			</div>

			<div class="flex-1 flex flex-col min-h-0">
				<div class="flex items-center justify-between mb-2">
					<h3 class="text-sm font-medium">Body</h3>
					{#if !resp.isBinary && resp.bodyText}
						<button
							type="button"
							onclick={() => copyToClipboard(resp.isJson ? formatJson(resp.bodyText ?? '') : resp.bodyText ?? '')}
							aria-label="Copy response body"
							class="inline-flex items-center justify-center rounded-md text-xs font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring border border-input bg-background hover:bg-accent hover:text-accent-foreground h-8 px-3"
						>
							{#if copied}
								<Check class="mr-1 h-3 w-3 text-green-500" />
								Copied
							{:else}
								<Copy class="mr-1 h-3 w-3" />
								Copy
							{/if}
						</button>
					{/if}
				</div>

				{#if resp.isBinary}
					<div class="bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-300 px-3 py-2 rounded-md text-sm flex items-center gap-2">
						<FileJson class="h-4 w-4" />
						Binary response ({resp.contentType})
					</div>
				{:else if resp.bodyText}
					<pre class="flex-1 bg-muted/50 p-4 rounded-md overflow-auto text-sm font-mono whitespace-pre-wrap break-words">{resp.isJson ? formatJson(resp.bodyText) : resp.bodyText}</pre>
				{:else}
					<p class="text-muted-foreground italic">No response body</p>
				{/if}
			</div>
		{:else}
			<div class="flex-1 flex items-center justify-center">
				<p class="text-muted-foreground italic">Request failed</p>
			</div>
		{/if}
	{:else}
		<div class="flex-1 flex flex-col items-center justify-center text-center p-4">
			<FileJson class="h-10 w-10 text-muted-foreground/30 mb-3" />
			<p class="text-muted-foreground">Send a request to see the response</p>
		</div>
	{/if}
</div>
