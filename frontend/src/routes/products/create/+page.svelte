<script>
	import { createProduct, getProducts } from '$lib/api.js';

	let productName = '';
	let productCode = '';
	let hsnCode = '';
	let flavors = [''];
	let sizes = [''];
	let subVariants = [];
	let message = '';

	function addFlavor() {
		flavors = [...flavors, ''];
	}

	function addSize() {
		sizes = [...sizes, ''];
	}

	function generateSubVariants() {
		const validFlavors = flavors.filter(f => f.trim());
		const validSizes = sizes.filter(s => s.trim());

		if (!validFlavors.length || !validSizes.length) {
			message = 'Please add at least one flavor and one size';
			return;
		}

		subVariants = [];
		for (const flavor of validFlavors) {
			for (const size of validSizes) {
				const sku = `${productCode}-${flavor.replace(/\s+/g, '')}-${size.charAt(0)}`.toUpperCase();
				subVariants.push({
					sku,
					flavor,
					size,
					display: `${flavor} - ${size}`
				});
			}
		}

		message = `Generated ${subVariants.length} products (${validFlavors.length} flavors × ${validSizes.length} sizes)`;
	}

	async function handleSubmit() {
		if (!productName || !productCode) {
			message = 'Please fill product name and code';
			return;
		}

		if (!subVariants.length) {
			message = 'Please generate sub-variants first';
			return;
		}

		const validFlavors = flavors.filter(f => f.trim());
		const validSizes = sizes.filter(s => s.trim());

		const data = {
			product_name: productName,
			product_code: productCode,
			hsn_code: hsnCode,
			active: true,
			is_favourite: false,
			variants: [
				{ name: 'Flavor', options: validFlavors },
				{ name: 'Size', options: validSizes }
			],
			sub_variants: subVariants.map(sv => ({
				sku: sv.sku
			}))
		};

		try {
			message = 'Creating product...';
			const result = await createProduct(data);
			
			if (result.data) {
				message = 'Product created successfully!';
				setTimeout(async () => {
					const products = await getProducts(1, 100);
					const created = products.products.find(p => p.id === result.data.id);
					if (created) {
						message = `Created: ${created.product_name} with ${created.sub_variants.length} items`;
					}
				}, 500);
			} else if (result.error) {
				message = 'Error: ' + result.error;
			} else {
				message = 'Error: ' + JSON.stringify(result);
			}
		} catch (error) {
			message = 'Error: ' + error.message;
		}
	}
</script>

<div class="container">
	<h1>create product</h1>
	<p class="help">fill in the details below to create a new product</p>

	{#if message}
		<div class="message">{message}</div>
	{/if}

	<div class="form">
		<div class="field">
			<label>product name</label>
			<input type="text" bind:value={productName} placeholder="Cake" />
		</div>

		<div class="field">
			<label>product code</label>
			<input type="text" bind:value={productCode} placeholder="CAKE-001" />
		</div>

		<div class="field">
			<label>hsn code (optional)</label>
			<input type="text" bind:value={hsnCode} placeholder="1905" />
		</div>

		<div class="section">
			<h3>variants</h3>
			<p class="help-text">add variant types like flavor, size, etc</p>
			{#each flavors as flavor, i}
				<input type="text" bind:value={flavors[i]} placeholder="e.g., Black Forest" class="variant-input" />
			{/each}
			<button type="button" on:click={addFlavor} class="add-btn">Add Flavor</button>
		</div>

		<div class="section">
			<h3>sizes</h3>
			<p class="help-text">add different sizes</p>
			{#each sizes as size, i}
				<input type="text" bind:value={sizes[i]} placeholder="e.g., Small" class="variant-input" />
			{/each}
			<button type="button" on:click={addSize} class="add-btn">add size</button>
		</div>

		<button type="button" on:click={generateSubVariants} class="generate-btn">
			generate all combinations
		</button>

		{#if subVariants.length}
			<div class="preview">
				<h3>preview - {subVariants.length} items will be created</h3>
				<div class="grid">
					{#each subVariants as sv}
						<div class="item">
							<div class="sku">{sv.sku}</div>
							<div class="desc">{sv.display}</div>
						</div>
					{/each}
				</div>
			</div>

			<button type="button" on:click={handleSubmit} class="submit-btn">
				create product
			</button>
		{/if}
	</div>
</div>

<style>
	.container { max-width: 750px; margin: 25px auto; padding: 15px; }
	h1 { margin-bottom: 8px; font-size: 24px; }
	.help { color: #666; font-size: 13px; margin-bottom: 15px; }
	.message { padding: 10px; background: #f0f0f0; border: 1px solid #ccc; margin-bottom: 15px; }
	.field { margin-bottom: 12px; }
	label { display: block; margin-bottom: 4px; font-weight: bold; }
	input { width: 100%; padding: 8px; border: 1px solid #ccc; font-size: 14px; }
	
	.section { background: #f5f5f5; padding: 15px; margin: 15px 0; border: 1px solid #ddd; }
	.section h3 { margin-top: 0; font-size: 16px; }
	.help-text { color: #666; font-size: 12px; margin-bottom: 8px; }
	.variant-input { margin-bottom: 6px; }
	
	button { padding: 8px 15px; margin: 6px 3px; border: none; cursor: pointer; font-size: 13px; }
	.add-btn { background: #444; color: white; }
	.generate-btn { background: #222; color: white; width: 100%; padding: 12px; margin-top: 8px; }
	.submit-btn { background: #ff6600; color: white; width: 100%; padding: 12px; margin-top: 15px; }
	
	.preview { background: white; padding: 15px; border: 1px solid #ccc; margin: 15px 0; }
	.preview h3 { margin-top: 0; font-size: 15px; }
	.grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(180px, 1fr)); gap: 8px; }
	.item { background: #f5f5f5; padding: 10px; border-left: 2px solid #ff6600; }
	.sku { font-weight: bold; font-size: 11px; margin-bottom: 3px; }
	.desc { font-size: 12px; color: #666; }
</style>
