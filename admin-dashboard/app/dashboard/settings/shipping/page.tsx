'use client';

import { useEffect, useMemo, useState } from 'react';

function getToken() {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem('token');
}

export default function ShippingSettings() {
  const token = useMemo(() => getToken(), []);
  const [value, setValue] = useState<string>('500000');
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState('');

  async function load() {
    if (!token) return;
    setLoading(true);
    setMessage('');
    try {
      const res = await fetch('/api/v1/admin/settings/free-shipping-threshold', {
        headers: { Authorization: `Bearer ${token}` },
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || 'Failed to load');
      setValue(String(data.free_shipping_threshold_cents ?? 500000));
    } catch (e: any) {
      setMessage(e?.message || 'Failed to load');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [token]);

  async function save() {
    if (!token) return;
    setLoading(true);
    setMessage('');
    try {
      const cents = parseInt(value || '0', 10) || 0;
      const res = await fetch('/api/v1/admin/settings/free-shipping-threshold', {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({ free_shipping_threshold_cents: cents }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || 'Failed to save');
      setMessage('Saved.');
      await load();
    } catch (e: any) {
      setMessage(e?.message || 'Failed to save');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="space-y-4 max-w-xl">
      <div className="flex items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold text-gray-800">Shipping</h1>
        <button
          onClick={save}
          disabled={loading}
          className="bg-gray-800 text-white px-4 py-2 rounded hover:bg-gray-700 disabled:opacity-60"
        >
          Save
        </button>
      </div>

      {message ? (
        <div className="text-sm text-gray-700 bg-gray-50 border rounded p-3">
          {message}
        </div>
      ) : null}

      <div className="bg-white border rounded p-4 space-y-2">
        <div className="text-sm text-gray-700 font-medium">
          Free shipping threshold (cents)
        </div>
        <div className="text-sm text-gray-600">
          Example: 500000 = 5000.00 MRU
        </div>
        <input
          type="number"
          className="w-full border rounded px-3 py-2"
          value={value}
          onChange={(e) => setValue(e.target.value)}
        />
      </div>
    </div>
  );
}

