'use client';

import { useEffect, useState } from 'react';
import { formAPI } from '@/lib/api';
import { Card, CardHeader, CardContent, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import Link from 'next/link';

interface Template {
  id: string;
  name: string;
  version: string;
}

export default function TemplatesPage() {
  const [templates, setTemplates] = useState<Template[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    async function fetchTemplates() {
      try {
        const res = await formAPI.get<Template[]>('/templates');
        setTemplates(res.data);
      } catch (err) {
        console.error(err);
        setError('Failed to load templates.');
      } finally {
        setLoading(false);
      }
    }
    fetchTemplates();
  }, []);

  if (loading) {
    return <p className="p-6 text-center">Loading templates…</p>;
  }
  if (error) {
    return <p className="p-6 text-center text-red-600">{error}</p>;
  }

  return (
    <div className="p-6 space-y-6">
      <div className="flex justify-between items-center">
        <h1 className="text-3xl font-bold">Form Templates</h1>
        <Link href="/templates/new">
          <Button variant="outline">+ New Template</Button>
        </Link>
      </div>
      {templates.length === 0 ? (
        <p>No templates found.</p>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          {templates.map((t) => (
            <Card key={t.id} className="hover:shadow-lg transition-shadow">
              <CardHeader>
                <CardTitle>
                  {t.name} <span className="text-sm text-gray-500">(v{t.version})</span>
                </CardTitle>
              </CardHeader>
              <CardContent className="flex justify-end">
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
