<nav>
	<a href="/">home</a>
	<a href="/products">products</a>
	<a href="/products/create">create product</a>
	<a href="/stock">stock</a>
	<a href="/stock/report">report</a>
</nav>

<slot />

<style>
	nav { background: #ff6600; padding: 12px; margin-bottom: 15px; }
	nav a { color: white; text-decoration: none; margin-right: 15px; }
	nav a:hover { text-decoration: underline; }
	:global(body) { margin: 0; font-family: Arial, sans-serif; background: white; color: #222; }
</style>
