<script lang="ts">
	import { playground } from '$lib/state/playground.svelte';
	import { Send, Plus, Trash2, Braces, Loader2 } from 'lucide-svelte';

	const methods = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE'];

	function handleSubmit(e: Event) {
		e.preventDefault();
		playground.sendRequest();
	}

	function handleKeydown(e: KeyboardEvent) {
		if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
			e.preventDefault();
			playground.sendRequest();
		}
	}

	function formatBody() {
		try {
			if (playground.body.trim()) {
				const parsed = JSON.parse(playground.body);
				playground.body = JSON.stringify(parsed, null, 2);
			}
		} catch {
			alert('Invalid JSON');
		}
	}
</script>

<form onsubmit={handleSubmit} class="flex flex-col h-full">
	<div class="mb-4">
		<h2 class="text-lg font-semibold mb-3">Request</h2>
		<div class="flex gap-2">
			<label class="sr-only" for="method-select">HTTP Method</label>
			<select
				id="method-select"
				class="flex h-10 w-28 items-center justify-between rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
				bind:value={playground.method}
			>
				{#each methods as m}
					<option value={m}>{m}</option>
				{/each}
			</select>

			<label class="sr-only" for="url-input">URL</label>
			<input
				id="url-input"
				type="url"
				bind:value={playground.url}
				placeholder="https://api.example.com/endpoint"
				class="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50"
			/>

			<button
				type="submit"
				disabled={playground.loading}
				aria-label="Send request"
				class="inline-flex items-center justify-center rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50 bg-primary text-primary-foreground hover:bg-primary/90 h-10 px-4 py-2"
			>
				{#if playground.loading}
					<Loader2 class="mr-2 h-4 w-4 animate-spin" />
					Sending...
				{:else}
					<Send class="mr-2 h-4 w-4" />
					Send
					<span class="ml-2 text-xs opacity-60 hidden sm:inline">Ctrl+Enter</span>
				{/if}
			</button>
		</div>
	</div>

	<div class="mb-4">
		<div class="flex items-center justify-between mb-2">
			<h3 class="text-sm font-medium">Headers</h3>
			<button
				type="button"
				onclick={() => playground.addHeader()}
				aria-label="Add header"
				class="inline-flex items-center justify-center rounded-md text-xs font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring border border-input bg-background hover:bg-accent hover:text-accent-foreground h-8 px-3"
			>
				<Plus class="mr-1 h-3 w-3" />
				Add
			</button>
		</div>

		<div class="space-y-2">
			{#each playground.headers as header, i (header.key + i)}
				<div class="flex gap-2">
					<label class="sr-only" for="header-key-{i}">Header name</label>
					<input
						id="header-key-{i}"
						type="text"
						placeholder="Name"
						value={header.key}
						oninput={(e) => playground.updateHeader(i, 'key', e.currentTarget.value)}
						class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-sm transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
					/>
					<label class="sr-only" for="header-value-{i}">Header value</label>
					<input
						id="header-value-{i}"
						type="text"
						placeholder="Value"
						value={header.value}
						oninput={(e) => playground.updateHeader(i, 'value', e.currentTarget.value)}
						class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm shadow-sm transition-colors placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
					/>
					<button
						type="button"
						onclick={() => playground.removeHeader(i)}
						disabled={playground.headers.length <= 1}
						aria-label="Remove header"
						class="inline-flex items-center justify-center rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50 border border-input bg-background hover:bg-accent hover:text-accent-foreground h-9 w-9"
					>
						<Trash2 class="h-4 w-4" />
					</button>
				</div>
			{/each}
		</div>
	</div>

	<div class="flex-1 flex flex-col min-h-0">
		<div class="flex items-center justify-between mb-2">
			<h3 class="text-sm font-medium">Body</h3>
			<button
				type="button"
				onclick={formatBody}
				aria-label="Format JSON"
				class="inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground transition-colors"
			>
				<Braces class="h-3 w-3" />
				Format JSON
			</button>
		</div>
		<label class="sr-only" for="body-input">Request body</label>
		<textarea
			id="body-input"
			bind:value={playground.body}
			placeholder="JSON body"
			class="flex-1 w-full rounded-md border border-input bg-background px-3 py-2 text-sm shadow-sm placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring font-mono resize-none"
		></textarea>
	</div>
</form>
