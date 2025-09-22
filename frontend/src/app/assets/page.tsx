'use client';

import { useEffect, useState } from 'react';
import { assetAPI } from '@/lib/api';
import { Table, TableHeader, TableRow, TableHead, TableBody, TableCell } from '@/components/ui/table';
import { Button } from '@/components/ui/button';
import Link from 'next/link';

interface Asset { id: string; asset_tag: string; status: string; }

export default function AssetsPage() {
  const [assets, setAssets] = useState<Asset[]>([]);

  useEffect(() => {
    assetAPI.get<Asset[]>('/assets').then(res => setAssets(res.data));
  }, []);

  return (
    <div className="p-6">
      <h1 className="text-3xl font-bold mb-4">Assets</h1>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Tag</TableHead>
            <TableHead>Status</TableHead>
            <TableHead>Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {assets.map(a => (
            <TableRow key={a.id}>
              <TableCell>{a.asset_tag}</TableCell>
              <TableCell>{a.status}</TableCell>
              <TableCell>
                <Link href={`/assets/${a.id}`}>
                  <Button size="sm">View</Button>
                </Link>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}
