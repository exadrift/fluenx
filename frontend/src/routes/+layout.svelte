<script lang="ts">
	import favicon from '#lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';
	import { checkBackendHealth } from '#lib/backend.js';

	let { children }: LayoutProps = $props();

	// The app waits for the backend health endpoint before rendering
	// anything else, so users never see a broken UI when the API is down.
	let state = $state<'checking' | 'healthy' | 'unhealthy'>('checking');

	async function checkBackend(): Promise<void> {
		state = 'checking';
		state = (await checkBackendHealth()) ? 'healthy' : 'unhealthy';
	}

	$effect(() => {
		void checkBackend();
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{#if state === 'healthy'}
	{@render children()}
{:else if state === 'checking'}
	<p>Checking backend health…</p>
{:else}
	<p>Could not reach the backend. Is the fluenx server running?</p>
	<button type="button" onclick={checkBackend}>Retry</button>
{/if}
