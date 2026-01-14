<script>
	import { onMount } from 'svelte';
	import { getProducts, addStock, removeStock } from '$lib/api.js';

	let allProducts = [];
	let displayedProducts = [];
	let selectedSubVariant = null;
	let quantity = '';
	let message = '';
	let mode = 'add';
	let loading = true;
	let currentPage = 1;
	let itemsPerPage = 3;
	let totalItems = 0;
	let totalPages = 0;

	async function loadProducts() {
		loading = true;
		// Load all products with their sub-variants
		const data = await getProducts(1, 100);
		allProducts = data.products || [];
		
		totalItems = allProducts.length;
		totalPages = Math.ceil(totalItems / itemsPerPage);
		updateDisplayedItems();
		loading = false;
	}

	function updateDisplayedItems() {
		const startIndex = (currentPage - 1) * itemsPerPage;
		const endIndex = startIndex + itemsPerPage;
		displayedProducts = allProducts.slice(startIndex, endIndex);
	}

	onMount(() => {
		loadProducts();
	});

	async function handleStockOperation() {
		if (!selectedSubVariant || !quantity) {
			message = 'please select a sub-variant and enter quantity';
			return;
		}

		try {
			const result = mode === 'add' 
				? await addStock(selectedSubVariant, quantity)
				: await removeStock(selectedSubVariant, quantity);
			
			if (result.message) {
				message = result.message;
				quantity = '';
				selectedSubVariant = null;
				await loadProducts();
			} else {
				message = 'error: ' + (result.error || 'unknown error');
			}
		} catch (error) {
			message = 'error: ' + error.message;
		}
	}

	function goToPage(page) {
		if (page >= 1 && page <= totalPages) {
			currentPage = page;
			updateDisplayedItems();
		}
	}

	function changeItemsPerPage() {
		currentPage = 1;
		totalPages = Math.ceil(totalItems / itemsPerPage);
		updateDisplayedItems();
	}
</script>

<div class="container">
	<h1>Stock management</h1>

	{#if message}
		<div class="message">{message}</div>
	{/if}

	<div class="tabs">
		<button class:active={mode === 'add'} on:click={() => mode = 'add'}>add stock</button>
		<button class:active={mode === 'remove'} on:click={() => mode = 'remove'}>remove stock</button>
		<button on:click={loadProducts} class="refresh-tab" disabled={loading}>
			{loading ? 'loading...' : 'refresh'}
		</button>
	</div>

	{#if loading}
		<p>loading products...</p>
	{:else}
		<div class="form">
		{#each displayedProducts as product}
			<div class="product-group">
				<div class="product-header">
					{product.product_name} <span>({product.product_code})</span>
				</div>
				<table>
					<thead>
						<tr>
							<th>sku</th>
							<th>current stock</th>
							<th>action</th>
						</tr>
					</thead>
					<tbody>
						{#each product.sub_variants || [] as sv}
							<tr>
								<td>{sv.sku}</td>
								<td>{sv.stock}</td>
								<td>
									<input 
										type="number" 
										placeholder="qty" 
										min="1"
										on:focus={() => selectedSubVariant = sv.id}
										on:input={(e) => quantity = e.target.value}
										class="qty-input"
									/>
									<button on:click={handleStockOperation} class="action-btn">
										{mode === 'add' ? 'add' : 'remove'}
									</button>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/each}

		<!-- Pagination Controls -->
		<div class="pagination">
			<div class="pagination-info">
				showing {((currentPage - 1) * itemsPerPage) + 1} to {Math.min(currentPage * itemsPerPage, totalItems)} of {totalItems} products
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
					products per page:
					<select bind:value={itemsPerPage} on:change={changeItemsPerPage}>
						<option value={3}>3</option>
						<option value={5}>5</option>
						<option value={10}>10</option>
					</select>
				</label>
			</div>
		</div>
	</div>
	{/if}
</div>

<style>
	.container { max-width: 1300px; margin: 25px auto; padding: 15px; }
	.message { padding: 8px; background: #f0f0f0; border: 1px solid #ccc; margin-bottom: 15px; }
	.tabs { margin-bottom: 15px; display: flex; gap: 4px; }
	.tabs button { padding: 8px 15px; border: none; background: #f0f0f0; cursor: pointer; }
	.tabs button.active { background: #ff6600; color: white; }
	.tabs .refresh-tab { background: #222; color: white; margin-left: auto; }
	.tabs .refresh-tab:disabled { opacity: 0.6; }
	table { width: 100%; border-collapse: collapse; }
	th, td { padding: 10px; text-align: left; border-bottom: 1px solid #ddd; }
	th { background: #f0f0f0; }
	.product-group { margin-bottom: 20px; border: 1px solid #ddd; padding: 10px; background: white; }
	.product-header { font-weight: bold; margin-bottom: 10px; font-size: 14px; }
	.product-header span { color: #666; font-weight: normal; }
	
	.qty-input { width: 75px; padding: 5px; margin-right: 4px; border: 1px solid #ccc; }
	.action-btn { padding: 5px 10px; background: #ff6600; color: white; border: none; cursor: pointer; }
	
	.pagination { display: flex; justify-content: space-between; margin-top: 15px; padding: 10px 0; border-top: 1px solid #ddd; }
	.pagination-info { color: #666; font-size: 13px; }
	.pagination-controls { display: flex; gap: 4px; }
	.pagination-controls button { padding: 6px 10px; border: 1px solid #ccc; background: white; cursor: pointer; }
	.pagination-controls button:hover:not(:disabled) { background: #f5f5f5; }
	.pagination-controls button.active { background: #ff6600; color: white; border-color: #ff6600; }
	.pagination-controls button:disabled { opacity: 0.5; }
	.pagination-controls span { padding: 6px; }
	.items-per-page select { padding: 5px 8px; border: 1px solid #ccc; }
</style>
