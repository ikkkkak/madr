'use client';

import { useState } from 'react';

export default function CreateDiscountPage() {
  const [code, setCode] = useState('');
  const [type, setType] = useState<'percentage' | 'fixed'>('percentage');
  const [value, setValue] = useState('');
  const [validFrom, setValidFrom] = useState('');
  const [validTo, setValidTo] = useState('');
  const [message, setMessage] = useState('');

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setMessage('');
    const t = localStorage.getItem('token');
    if (!t) return;
    const res = await fetch('/api/v1/admin/discounts', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${t}`,
      },
      body: JSON.stringify({
        code,
        type,
        value: parseInt(value, 10) || 0,
        valid_from: validFrom ? new Date(validFrom).toISOString() : new Date().toISOString(),
        valid_to: validTo ? new Date(validTo).toISOString() : new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString(),
      }),
    });
    const data = await res.json().catch(() => ({}));
    if (res.ok) {
      setMessage('Discount code created.');
      setCode('');
      setValue('');
    } else {
      setMessage(data.error || 'Failed to create discount');
    }
  }

  return (
    <div>
      <h1 className="text-2xl font-semibold text-gray-800 mb-4">Create Discount Code</h1>
      <form onSubmit={handleSubmit} className="max-w-md space-y-4">
        <div>
          <label className="block text-sm text-gray-600 mb-1">Code</label>
          <input
            type="text"
            value={code}
            onChange={(e) => setCode(e.target.value.toUpperCase())}
            className="w-full border rounded px-3 py-2"
            required
          />
        </div>
        <div>
          <label className="block text-sm text-gray-600 mb-1">Type</label>
          <select
            value={type}
            onChange={(e) => setType(e.target.value as 'percentage' | 'fixed')}
            className="w-full border rounded px-3 py-2"
          >
            <option value="percentage">Percentage</option>
            <option value="fixed">Fixed (cents)</option>
          </select>
        </div>
        <div>
          <label className="block text-sm text-gray-600 mb-1">Value {type === 'percentage' ? '(%)' : '(cents)'}</label>
          <input
            type="number"
            value={value}
            onChange={(e) => setValue(e.target.value)}
            className="w-full border rounded px-3 py-2"
            required
          />
        </div>
        <div>
          <label className="block text-sm text-gray-600 mb-1">Valid from (RFC3339)</label>
          <input
            type="datetime-local"
            value={validFrom}
            onChange={(e) => setValidFrom(e.target.value)}
            className="w-full border rounded px-3 py-2"
          />
        </div>
        <div>
          <label className="block text-sm text-gray-600 mb-1">Valid to (RFC3339)</label>
          <input
            type="datetime-local"
            value={validTo}
            onChange={(e) => setValidTo(e.target.value)}
            className="w-full border rounded px-3 py-2"
          />
        </div>
        {message && <p className="text-sm text-green-600">{message}</p>}
        <button type="submit" className="bg-gray-800 text-white px-4 py-2 rounded hover:bg-gray-700">
          Create discount
        </button>
      </form>
    </div>
  );
}
