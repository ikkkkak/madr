'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useEffect } from 'react';

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const router = useRouter();
  useEffect(() => {
    const t = localStorage.getItem('token');
    if (!t) router.replace('/');
  }, [router]);

  return (
    <div className="flex min-h-screen">
      <aside className="w-48 bg-gray-900 text-white p-4">
        <Link href="/dashboard" className="block font-semibold mb-4">Maison Adrar</Link>
        <nav className="space-y-1">
          <Link href="/dashboard/orders" className="block py-2 px-2 rounded hover:bg-gray-700">Orders</Link>
          <Link href="/dashboard/products" className="block py-2 px-2 rounded hover:bg-gray-700">Products</Link>
          <Link href="/dashboard/discounts" className="block py-2 px-2 rounded hover:bg-gray-700">Discounts</Link>
          <div className="pt-3 mt-3 border-t border-gray-700/50" />
          <Link href="/dashboard/content/pages" className="block py-2 px-2 rounded hover:bg-gray-700">Content pages</Link>
          <Link href="/dashboard/content/faqs" className="block py-2 px-2 rounded hover:bg-gray-700">FAQs</Link>
          <Link href="/dashboard/settings/shipping" className="block py-2 px-2 rounded hover:bg-gray-700">Shipping</Link>
        </nav>
        <button
          onClick={() => {
            localStorage.removeItem('token');
            router.replace('/');
          }}
          className="mt-4 text-sm text-gray-400 hover:text-white"
        >
          Sign out
        </button>
      </aside>
      <main className="flex-1 p-6">{children}</main>
    </div>
  );
}
