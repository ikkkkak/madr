'use client';

import { useEffect, useMemo, useState } from 'react';

type PageSlug =
  | 'privacy-policy'
  | 'terms-of-service'
  | 'about-us'
  | 'return-policy'
  | 'secure-payment'
  | 'store-pickup';

const PAGES: { slug: PageSlug; label: string }[] = [
  { slug: 'privacy-policy', label: 'Privacy policy' },
  { slug: 'terms-of-service', label: 'Terms of service' },
  { slug: 'about-us', label: 'About us' },
  { slug: 'return-policy', label: 'Return policy' },
  { slug: 'secure-payment', label: 'Secure payment' },
  { slug: 'store-pickup', label: 'Store pickup' },
];

type Page = {
  slug: string;
  title_en?: string | null;
  title_fr?: string | null;
  title_ar?: string | null;
  body_en?: string | null;
  body_fr?: string | null;
  body_ar?: string | null;
  updated_at?: string;
};

function getToken() {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem('token');
}

export default function ContentPages() {
  const [slug, setSlug] = useState<PageSlug>('privacy-policy');
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState('');
  const [page, setPage] = useState<Page | null>(null);

  const token = useMemo(() => getToken(), []);

  async function load() {
    setLoading(true);
    setMessage('');
    try {
      const res = await fetch(`/api/v1/admin/pages/${slug}`, {
        headers: { Authorization: `Bearer ${token}` },
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || 'Failed to load page');
      setPage(data.page);
    } catch (e: any) {
      setMessage(e?.message || 'Failed to load page');
      setPage(null);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    if (!token) return;
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [slug, token]);

  async function save() {
    if (!token) return;
    setLoading(true);
    setMessage('');
    try {
      const res = await fetch(`/api/v1/admin/pages/${slug}`, {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({
          title_en: page?.title_en ?? '',
          title_fr: page?.title_fr ?? '',
          title_ar: page?.title_ar ?? '',
          body_en: page?.body_en ?? '',
          body_fr: page?.body_fr ?? '',
          body_ar: page?.body_ar ?? '',
        }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || 'Failed to save');
      setPage(data.page);
      setMessage('Saved.');
    } catch (e: any) {
      setMessage(e?.message || 'Failed to save');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold text-gray-800">Content pages</h1>
        <div className="flex items-center gap-2">
          <select
            className="border rounded px-3 py-2"
            value={slug}
            onChange={(e) => setSlug(e.target.value as PageSlug)}
          >
            {PAGES.map((p) => (
              <option key={p.slug} value={p.slug}>
                {p.label}
              </option>
            ))}
          </select>
          <button
            onClick={save}
            disabled={loading || !page}
            className="bg-gray-800 text-white px-4 py-2 rounded hover:bg-gray-700 disabled:opacity-60"
          >
            Save
          </button>
        </div>
      </div>

      {message ? (
        <div className="text-sm text-gray-700 bg-gray-50 border rounded p-3">
          {message}
        </div>
      ) : null}

      {!page ? (
        <div className="text-gray-600">{loading ? 'Loading…' : 'No data.'}</div>
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
          {([
            ['English', 'en'],
            ['French', 'fr'],
            ['Arabic', 'ar'],
          ] as const).map(([label, lang]) => (
            <div key={lang} className="bg-white border rounded p-4 space-y-3">
              <div className="font-semibold text-gray-800">{label}</div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">Title</label>
                <input
                  className="w-full border rounded px-3 py-2"
                  value={(page as any)[`title_${lang}`] ?? ''}
                  onChange={(e) =>
                    setPage((p) => ({ ...(p || { slug }), [`title_${lang}`]: e.target.value }))
                  }
                />
              </div>
              <div>
                <label className="block text-sm text-gray-600 mb-1">Body</label>
                <textarea
                  className="w-full border rounded px-3 py-2 min-h-[260px]"
                  value={(page as any)[`body_${lang}`] ?? ''}
                  onChange={(e) =>
                    setPage((p) => ({ ...(p || { slug }), [`body_${lang}`]: e.target.value }))
                  }
                />
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

