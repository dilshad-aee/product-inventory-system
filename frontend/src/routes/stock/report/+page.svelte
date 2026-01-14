<script>
	import { onMount } from 'svelte';
	import { getStockReport } from '$lib/api.js';

	let from = '';
	let to = '';
	let report = [];
	let loading = false;

	onMount(() => {
		const today = new Date().toISOString().split('T')[0];
		const monthAgo = new Date(Date.now() - 30*24*60*60*1000).toISOString().split('T')[0];
		from = monthAgo;
		to = today;
	});

	async function loadReport() {
		if (!from || !to) return;
		loading = true;
		const data = await getStockReport(from, to);
		report = data.report || [];
		loading = false;
	}
</script>

<div class="container">
	<h1>Stock report</h1>

	<div class="filters">
		<label>from: <input type="date" bind:value={from} /></label>
		<label>to: <input type="date" bind:value={to} /></label>
		<button on:click={loadReport}>generate report</button>
	</div>

	{#if loading}
		<p>loading...</p>
	{:else if report.length === 0}
		<p>no data for selected date range. click "generate report" to load data.</p>
	{:else}
		<table>
			<thead>
				<tr>
					<th>product</th>
					<th>sku</th>
					<th>stock in</th>
					<th>stock out</th>
					<th>net change</th>
				</tr>
			</thead>
			<tbody>
				{#each report as item}
					<tr>
						<td>{item.product_name}</td>
						<td>{item.sku}</td>
						<td>+{item.stock_in}</td>
						<td>-{item.stock_out}</td>
						<td>{item.net_change}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{/if}
</div>

<style>
	.container { max-width: 1100px; margin: 25px auto; padding: 15px; }
	.filters { margin-bottom: 15px; }
	.filters label { margin-right: 12px; }
	.filters input { padding: 6px; margin-left: 4px; border: 1px solid #ccc; }
	.filters button { padding: 6px 14px; background: #ff6600; color: white; border: none; cursor: pointer; }
	table { width: 100%; border-collapse: collapse; }
	th, td { padding: 10px; text-align: left; border-bottom: 1px solid #ddd; }
	th { background: #f0f0f0; }
</style>
