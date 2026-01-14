const API_BASE = 'http://localhost:8056/api';

export async function createProduct(data) {
    const res = await fetch(`${API_BASE}/products`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
    });
    return res.json();
}

export async function getProducts(page = 1, limit = 20) {
    const res = await fetch(`${API_BASE}/products?page=${page}&limit=${limit}`);
    return res.json();
}

export async function addStock(sub_variant_id, quantity) {
    const res = await fetch(`${API_BASE}/stock/add`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ sub_variant_id, quantity: String(quantity) })
    });
    return res.json();
}

export async function removeStock(sub_variant_id, quantity) {
    const res = await fetch(`${API_BASE}/stock/remove`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ sub_variant_id, quantity: String(quantity) })
    });
    return res.json();
}

export async function getStockReport(from, to) {
    const res = await fetch(`${API_BASE}/stock/report?from=${from}&to=${to}`);
    return res.json();
}
