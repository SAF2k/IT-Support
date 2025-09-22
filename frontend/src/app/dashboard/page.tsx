// src/app/dashboard/page.tsx
'use client';

import { useEffect, useState } from 'react';
import { Card, CardHeader, CardContent, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import Link from 'next/link';

interface Counts { assetCount: number; formCount: number; }

export default function DashboardPage() {
  const [counts, setCounts] = useState<Counts | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    async function load() {
      try {
        const res = await fetch('/api/dashboard');
        if (!res.ok) throw new Error();
        setCounts(await res.json());
      } catch {
        setError('Failed to load dashboard data.');
      }
    }
    load();
  }, []);

  if (error) {
    return <div className="p-6 text-center text-red-600">{error}</div>;
  }
  if (!counts) {
    return (
      <div className="p-6 flex justify-center">
        <div className="h-12 w-12 animate-spin rounded-full border-t-4 border-blue-500" />
      </div>
    );
  }

  return (
    <div className="p-6 space-y-8">
      <h1 className="text-4xl font-extrabold">Dashboard</h1>
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-6">
        <Card className="hover:shadow-lg transition-shadow">
          <CardHeader><CardTitle>Total Assets</CardTitle></CardHeader>
          <CardContent className="flex flex-col items-center">
            <p className="text-5xl font-semibold">{counts.assetCount}</p>
            <Link href="/assets">
              <Button variant="outline" className="mt-4">Manage Assets</Button>
            </Link>
          </CardContent>
        </Card>

        <Card className="hover:shadow-lg transition-shadow">
          <CardHeader><CardTitle>Pending Forms</CardTitle></CardHeader>
          <CardContent className="flex flex-col items-center">
            <p className="text-5xl font-semibold">{counts.formCount}</p>
            <Link href="/forms">
              <Button variant="outline" className="mt-4">View Forms</Button>
            </Link>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
