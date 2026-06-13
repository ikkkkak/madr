'use client';

import { useEffect, useState } from 'react';

type Order = {
  id: string;
  order_number: string;
  status: string;
  total_cents: number;
  shipping_fee_cents: number;
  created_at: string;
};

export default function OrdersPage() {
  const [orders, setOrders] = useState<Order[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const t = localStorage.getItem('token');
    if (!t) return;
    fetch('/api/v1/admin/orders?limit=50', {
      headers: { Authorization: `Bearer ${t}` },
    })
      .then((r) => r.json())
      .then((d) => {
        setOrders(d.orders || []);
      })
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <p>Loading...</p>;

  return (
    <div>
      <h1 className="text-2xl font-semibold text-gray-800 mb-4">Orders</h1>
      <div className="bg-white rounded shadow overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b bg-gray-50">
              <th className="text-left p-3">Order #</th>
              <th className="text-left p-3">Status</th>
              <th className="text-right p-3">Total (MRU)</th>
              <th className="text-left p-3">Created</th>
            </tr>
          </thead>
          <tbody>
            {orders.map((o) => (
              <tr key={o.id} className="border-b">
                <td className="p-3">{o.order_number}</td>
                <td className="p-3">{o.status}</td>
                <td className="p-3 text-right">{(o.total_cents / 100).toFixed(2)}</td>
                <td className="p-3">{new Date(o.created_at).toLocaleString()}</td>
              </tr>
            ))}
          </tbody>
        </table>
        {orders.length === 0 && <p className="p-4 text-gray-500">No orders yet.</p>}
      </div>
    </div>
  );
}
