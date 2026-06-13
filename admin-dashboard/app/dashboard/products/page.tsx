'use client';

import { useState } from 'react';

export default function CreateProductPage() {
  const [name, setName] = useState('');
  const [slug, setSlug] = useState('');
  const [basePriceCents, setBasePriceCents] = useState('');
  const [message, setMessage] = useState('');

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setMessage('');
    const t = localStorage.getItem('token');
    if (!t) return;
    const res = await fetch('/api/v1/admin/products', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${t}`,
      },
      body: JSON.stringify({
        name,
        slug: slug || name.toLowerCase().replace(/\s+/g, '-'),
        base_price_cents: parseInt(basePriceCents, 10) || 0,
        currency: 'MRU',
        is_active: true,
      }),
    });
    const data = await res.json().catch(() => ({}));
    if (res.ok) {
      setMessage('Product created.');
      setName('');
      setSlug('');
      setBasePriceCents('');
    } else {
      setMessage(data.error || 'Failed to create product');
    }
  }

  return (
    <div>
      <h1 className="text-2xl font-semibold text-gray-800 mb-4">Create Product</h1>
      <form onSubmit={handleSubmit} className="max-w-md space-y-4">
        <div>
          <label className="block text-sm text-gray-600 mb-1">Name</label>
          <input
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            className="w-full border rounded px-3 py-2"
            required
          />
        </div>
        <div>
          <label className="block text-sm text-gray-600 mb-1">Slug</label>
          <input
            type="text"
            value={slug}
            onChange={(e) => setSlug(e.target.value)}
            className="w-full border rounded px-3 py-2"
            placeholder="auto from name"
          />
        </div>
        <div>
          <label className="block text-sm text-gray-600 mb-1">Base price (cents MRU)</label>
          <input
            type="number"
            value={basePriceCents}
            onChange={(e) => setBasePriceCents(e.target.value)}
            className="w-full border rounded px-3 py-2"
            required
          />
        </div>
        {message && <p className="text-sm text-green-600">{message}</p>}
        <button type="submit" className="bg-gray-800 text-white px-4 py-2 rounded hover:bg-gray-700">
          Create product
        </button>
      </form>
    </div>
  );
}
