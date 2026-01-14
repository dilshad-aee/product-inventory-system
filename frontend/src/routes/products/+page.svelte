<script>
	import { onMount } from 'svelte';
	import { getProducts } from '$lib/api.js';

	let products = [];
	let loading = true;
	let expandedProduct = null;
	let currentPage = 1;
	let itemsPerPage = 10;
	let totalProducts = 0;
	let totalPages = 0;

	async function loadProducts() {
		loading = true;
		const data = await getProducts(currentPage, itemsPerPage);
		products = data.products || [];
		totalProducts = data.total || 0;
		totalPages = Math.ceil(totalProducts / itemsPerPage);
		loading = false;
	}

	onMount(() => {
		loadProducts();
	});

	function toggleExpand(productId) {
		expandedProduct = expandedProduct === productId ? null : productId;
	}

	function goToPage(page) {
		if (page >= 1 && page <= totalPages) {
			currentPage = page;
			loadProducts();
		}
	}

	function changeItemsPerPage() {
		currentPage = 1;
		loadProducts();
	}

</script>

<div class="container">
	<h1>Products</h1>
	<div class="actions">
		<button on:click={loadProducts} class="refresh-btn" disabled={loading}>
			{loading ? 'loading...' : 'refresh'}
		</button>
		<a href="/products/create" class="btn">create product</a>
	</div>

	{#if loading}
		<p>loading...</p>
	{:else if products.length === 0}
		<p>no products found. <a href="/products/create">create one</a></p>
	{:else}
		<table>
			<thead>
				<tr>
					<th></th>
					<th>product code</th>
					<th>product name</th>
					<th>total stock</th>
					<th>actions</th>
				</tr>
			</thead>
			<tbody>
				{#each products as product}
					<tr>
						<td>
							<button on:click={() => toggleExpand(product.id)} class="expand-btn">
								{expandedProduct === product.id ? '▼' : '▶'}
							</button>
						</td>
						<td>{product.product_code}</td>
						<td>{product.product_name}</td>
						<td>{product.total_stock}</td>
					</tr>
					{#if expandedProduct === product.id}
						<tr class="expanded">
							<td colspan="4">
								<div class="subvariants">
									<h4>Sub-Variants:</h4>
									<table class="nested">
										<thead>
											<tr>
												<th>sku</th>
												<th>stock</th>
											</tr>
										</thead>
										<tbody>
											{#each product.sub_variants || [] as sv}
												<tr>
													<td>{sv.sku}</td>
													<td>{sv.stock}</td>
												</tr>
											{/each}
										</tbody>
									</table>
								</div>
							</td>
						</tr>
					{/if}
				{/each}
			</tbody>
		</table>

		<!-- Pagination Controls -->
		<div class="pagination">
			<div class="pagination-info">
				showing {((currentPage - 1) * itemsPerPage) + 1} to {Math.min(currentPage * itemsPerPage, totalProducts)} of {totalProducts} products
			</div>
			
			<div class="pagination-controls">
				<button on:click={() => goToPage(currentPage - 1)} disabled={currentPage === 1 || loading}>
					previous
				</button>
				
				{#if totalPages <= 7}
					{#each Array(totalPages) as _, i}
						<button 
							class:active={currentPage === i + 1}
							on:click={() => goToPage(i + 1)}
							disabled={loading}
						>
							{i + 1}
						</button>
					{/each}
				{:else}
					<button class:active={currentPage === 1} on:click={() => goToPage(1)} disabled={loading}>1</button>
					
					{#if currentPage > 3}
						<span>...</span>
					{/if}
					
					{#each Array(5) as _, i}
						{@const page = currentPage - 2 + i}
						{#if page > 1 && page < totalPages}
							<button 
								class:active={currentPage === page}
								on:click={() => goToPage(page)}
								disabled={loading}
							>
								{page}
							</button>
						{/if}
					{/each}
					
					{#if currentPage < totalPages - 2}
						<span>...</span>
					{/if}
					
					<button class:active={currentPage === totalPages} on:click={() => goToPage(totalPages)} disabled={loading}>
						{totalPages}
					</button>
				{/if}
				
				<button on:click={() => goToPage(currentPage + 1)} disabled={currentPage === totalPages || loading}>
					next
				</button>
			</div>

			<div class="items-per-page">
				<label>
					items per page:
					<select bind:value={itemsPerPage} on:change={changeItemsPerPage}>
						<option value={10}>10</option>
						<option value={20}>20</option>
						<option value={50}>50</option>
					</select>
				</label>
			</div>
		</div>
	{/if}
</div>

<style>
	.container { max-width: 1100px; margin: 25px auto; padding: 15px; }
	h1 { margin-bottom: 15px; font-size: 24px; }
	.actions { margin-bottom: 15px; display: flex; gap: 8px; justify-content: flex-end; }
	.btn { padding: 8px 15px; background: #ff6600; color: white; text-decoration: none; }
	.refresh-btn { padding: 8px 15px; background: #222; color: white; border: none; cursor: pointer; }
	.refresh-btn:disabled { opacity: 0.6; }
	table { width: 100%; border-collapse: collapse; margin-top: 15px; }
	th, td { padding: 10px; text-align: left; border-bottom: 1px solid #ddd; }
	th { background: #f0f0f0; }
	.expand-btn { background: none; border: none; cursor: pointer; }
	.expanded { background: #fafafa; }
	.subvariants { padding: 12px; }
	.nested { margin-top: 8px; }
	.nested th, .nested td { padding: 6px; }
	
	.pagination { display: flex; justify-content: space-between; margin-top: 15px; padding: 12px 0; border-top: 1px solid #ddd; }
	.pagination-info { color: #666; font-size: 13px; }
	.pagination-controls { display: flex; gap: 4px; }
	.pagination-controls button { padding: 6px 10px; border: 1px solid #ccc; background: white; cursor: pointer; }
	.pagination-controls button:hover:not(:disabled) { background: #f5f5f5; }
	.pagination-controls button.active { background: #ff6600; color: white; border-color: #ff6600; }
	.pagination-controls button:disabled { opacity: 0.5; }
	.pagination-controls span { padding: 6px; }
	.items-per-page select { padding: 5px 8px; border: 1px solid #ccc; }
</style>
