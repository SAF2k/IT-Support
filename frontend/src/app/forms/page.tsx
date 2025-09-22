'use client';

import { useEffect, useState } from 'react';
import { formAPI } from '@/lib/api';
import { Card, CardHeader, CardContent, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import Link from 'next/link';

interface Template { id: string; name: string; version: string; }

export default function FormsPage() {
  const [templates, setTemplates] = useState<Template[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    async function load() {
      try {
        const res = await formAPI.get<Template[]>('/templates');
        setTemplates(res.data);
      } catch {
        setError('Failed to load forms. Please try again.');
      } finally {
        setLoading(false);
      }
    }
    load();
  }, []);

  if (loading) return <p>Loading forms…</p>;
  if (error) return <p className="text-red-600">{error}</p>;

  return (
    <div className="p-6 space-y-4">
      <h1 className="text-3xl font-bold">Exit Forms</h1>
      {templates.length === 0 ? (
        <p>No forms available at this time.</p>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          {templates.map(t => (
            <Card key={t.id}>
              <CardHeader>
                <CardTitle>
                  {t.name} <span className="text-sm text-gray-500">(v{t.version})</span>
                </CardTitle>
              </CardHeader>
              <CardContent>
                <Link href={`/forms/${t.id}`}>
                  <Button>Fill Form</Button>
                </Link>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
