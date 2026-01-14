<div class="home">
	<h1>Product inventory system</h1>
	<p>manage your products and stock easily</p>
	<div class="links">
		<a href="/products" class="card">
			<h2>Products</h2>
			<p>view all products</p>
		</a>
		<a href="/products/create" class="card">
			<h2>Create product</h2>
			<p>add new product with variants</p>
		</a>
		<a href="/stock" class="card">
			<h2>Stock management</h2>
			<p>add or remove stock</p>
		</a>
		<a href="/stock/report" class="card">
			<h2>Stock report</h2>
			<p>see stock movements</p>
		</a>
	</div>
</div>

<style>
	.home { max-width: 900px; margin: 20px auto; padding: 15px; text-align: center; }
	h1 { font-size: 28px; margin-bottom: 15px; }
	.links { display: grid; grid-template-columns: 1fr 1fr; gap: 15px; margin-top: 25px; }
	.card { padding: 15px; background: white; border: 1px solid #ccc; text-decoration: none; color: #000; }
	.card:hover { border-color: #666; }
	.card h2 { margin-top: 0; font-size: 18px; }
	.card p { font-size: 14px; }
</style>
