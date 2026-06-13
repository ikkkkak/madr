'use client';

import { useEffect, useMemo, useState } from 'react';

type FAQ = {
  id: string;
  order: number;
  is_active: boolean;
  question_en?: string | null;
  question_fr?: string | null;
  question_ar?: string | null;
  answer_en?: string | null;
  answer_fr?: string | null;
  answer_ar?: string | null;
};

function getToken() {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem('token');
}

export default function FAQsPage() {
  const token = useMemo(() => getToken(), []);
  const [faqs, setFaqs] = useState<FAQ[]>([]);
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState('');

  async function load() {
    if (!token) return;
    setLoading(true);
    setMessage('');
    try {
      const res = await fetch('/api/v1/admin/faqs', {
        headers: { Authorization: `Bearer ${token}` },
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || 'Failed to load FAQs');
      setFaqs(data.faqs || []);
    } catch (e: any) {
      setMessage(e?.message || 'Failed to load FAQs');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [token]);

  function update(id: string, patch: Partial<FAQ>) {
    setFaqs((prev) => prev.map((f) => (f.id === id ? { ...f, ...patch } : f)));
  }

  async function saveRow(f: FAQ) {
    if (!token) return;
    setLoading(true);
    setMessage('');
    try {
      const res = await fetch(`/api/v1/admin/faqs/${f.id}`, {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({
          order: Number(f.order) || 1,
          is_active: !!f.is_active,
          question_en: f.question_en ?? '',
          question_fr: f.question_fr ?? '',
          question_ar: f.question_ar ?? '',
          answer_en: f.answer_en ?? '',
          answer_fr: f.answer_fr ?? '',
          answer_ar: f.answer_ar ?? '',
        }),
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

  async function addNew() {
    if (!token) return;
    setLoading(true);
    setMessage('');
    try {
      const res = await fetch('/api/v1/admin/faqs', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({
          order: faqs.length + 1,
          is_active: true,
          question_en: '',
          question_fr: '',
          question_ar: '',
          answer_en: '',
          answer_fr: '',
          answer_ar: '',
        }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || 'Failed to create');
      setMessage('Created.');
      await load();
    } catch (e: any) {
      setMessage(e?.message || 'Failed to create');
    } finally {
      setLoading(false);
    }
  }

  async function remove(id: string) {
    if (!token) return;
    if (!confirm('Delete this FAQ?')) return;
    setLoading(true);
    setMessage('');
    try {
      const res = await fetch(`/api/v1/admin/faqs/${id}`, {
        method: 'DELETE',
        headers: { Authorization: `Bearer ${token}` },
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || 'Failed to delete');
      setMessage('Deleted.');
      await load();
    } catch (e: any) {
      setMessage(e?.message || 'Failed to delete');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold text-gray-800">FAQs</h1>
        <button
          onClick={addNew}
          disabled={loading}
          className="bg-gray-800 text-white px-4 py-2 rounded hover:bg-gray-700 disabled:opacity-60"
        >
          Add FAQ
        </button>
      </div>

      {message ? (
        <div className="text-sm text-gray-700 bg-gray-50 border rounded p-3">
          {message}
        </div>
      ) : null}

      {loading && faqs.length === 0 ? (
        <div className="text-gray-600">Loading…</div>
      ) : (
        <div className="space-y-6">
          {faqs.map((f) => (
            <div key={f.id} className="bg-white border rounded p-4 space-y-3">
              <div className="flex flex-wrap items-center gap-3">
                <div className="text-sm text-gray-600">Order</div>
                <input
                  type="number"
                  className="border rounded px-2 py-1 w-24"
                  value={f.order ?? 1}
                  onChange={(e) => update(f.id, { order: Number(e.target.value) })}
                />
                <label className="flex items-center gap-2 text-sm text-gray-700">
                  <input
                    type="checkbox"
                    checked={!!f.is_active}
                    onChange={(e) => update(f.id, { is_active: e.target.checked })}
                  />
                  Active
                </label>
                <div className="ml-auto flex items-center gap-2">
                  <button
                    onClick={() => saveRow(f)}
                    disabled={loading}
                    className="bg-gray-800 text-white px-3 py-2 rounded hover:bg-gray-700 disabled:opacity-60"
                  >
                    Save
                  </button>
                  <button
                    onClick={() => remove(f.id)}
                    disabled={loading}
                    className="border px-3 py-2 rounded hover:bg-gray-50 disabled:opacity-60"
                  >
                    Delete
                  </button>
                </div>
              </div>

              <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
                {([
                  ['English', 'en'],
                  ['French', 'fr'],
                  ['Arabic', 'ar'],
                ] as const).map(([label, lang]) => (
                  <div key={lang} className="border rounded p-3 space-y-2">
                    <div className="font-semibold text-gray-800">{label}</div>
                    <div>
                      <div className="text-sm text-gray-600 mb-1">Question</div>
                      <textarea
                        className="w-full border rounded px-3 py-2 min-h-[70px]"
                        value={(f as any)[`question_${lang}`] ?? ''}
                        onChange={(e) =>
                          update(f.id, { [`question_${lang}`]: e.target.value } as any)
                        }
                      />
                    </div>
                    <div>
                      <div className="text-sm text-gray-600 mb-1">Answer</div>
                      <textarea
                        className="w-full border rounded px-3 py-2 min-h-[110px]"
                        value={(f as any)[`answer_${lang}`] ?? ''}
                        onChange={(e) =>
                          update(f.id, { [`answer_${lang}`]: e.target.value } as any)
                        }
                      />
                    </div>
                  </div>
                ))}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

